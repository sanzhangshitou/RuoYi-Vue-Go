// Package console 定时任务调度器（对应 Java 版 Quartz Scheduler + ScheduleUtils + AbstractQuartzJob）。
package console

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/logger"

	"ruoyi/app/Console/Tasks"
	models "ruoyi/app/Models/System"
	repositories "ruoyi/app/Repositories/Quartz"
)

// 任务调度通用常量（对应 com.ruoyi.common.constant.ScheduleConstants / Constants）
const (
	// StatusNormal 正常（ScheduleConstants.Status.NORMAL）
	StatusNormal = "0"
	// StatusPause 暂停（ScheduleConstants.Status.PAUSE）
	StatusPause = "1"
	// ConcurrentAllow 允许并发执行
	ConcurrentAllow = "0"
	// ConcurrentForbid 禁止并发执行
	ConcurrentForbid = "1"
	// JobLogSuccess 通用成功标识（Constants.SUCCESS）
	JobLogSuccess = "0"
	// JobLogFail 通用失败标识（Constants.FAIL）
	JobLogFail = "1"
)

// jobEntry 单个任务的调度条目（对应 Quartz JobDetail + CronTrigger 的运行时状态）
type jobEntry struct {
	job      models.SysJob // 任务快照（对应 JobDataMap.TASK_PROPERTIES）
	schedule *cronSchedule // cron 计划（对应 CronTrigger）
	next     time.Time     // 下一次触发时间
	paused   bool          // 是否暂停（对应 scheduler.pauseJob）
	running  atomic.Bool   // 是否正在执行（禁止并发时的重叠跳过标志）
}

// Scheduler 调度器（对应 org.quartz.Scheduler，内存态；sys_job 为持久化数据源）
type Scheduler struct {
	db      *gorm.DB
	logRepo *repositories.JobLogRepo
	mu      sync.Mutex
	entries map[int64]*jobEntry
}

var (
	schedulerOnce sync.Once
	sched         *Scheduler
)

// Init 初始化并启动调度器（对应 SysJobServiceImpl.init 的 @PostConstruct：
// 项目启动时初始化定时器，防止手动修改数据库导致未同步到定时任务处理）。
// 需要在 bootstrap 中调用（见 routes/monitor_job.go 顶部注释）。
func Init() {
	schedulerOnce.Do(func() {
		s := &Scheduler{
			db:      dbpkg.DB(),
			entries: make(map[int64]*jobEntry),
		}
		s.logRepo = repositories.NewJobLogRepo(s.db)
		sched = s
		s.load()
		s.start()
	})
}

// getScheduler 返回全局调度器；未初始化时返回 nil（调度操作安全降级为 no-op）
func getScheduler() *Scheduler { return sched }

// load 启动装载：读取 sys_job 全部任务并创建调度
// （对应 init()：scheduler.clear() + jobMapper.selectJobAll() + createScheduleJob）
func (s *Scheduler) load() {
	repo := repositories.NewJobRepo(s.db)
	jobs, err := repo.SelectJobAll()
	if err != nil {
		logger.Error("初始化定时任务调度器失败", zap.Error(err))
		return
	}
	for i := range jobs {
		s.CreateJob(&jobs[i])
	}
}

// start 启动秒级触发循环
func (s *Scheduler) start() {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			s.tick()
		}
	}()
}

// tick 每秒扫描到期的任务并触发（对应 Quartz 触发线程）
func (s *Scheduler) tick() {
	now := time.Now()
	var fire []func()
	s.mu.Lock()
	for _, e := range s.entries {
		if e.paused || e.next.IsZero() || e.next.After(now) {
			continue
		}
		// 计算下一次触发时间（misfire 策略未实现：错过的触发不补跑，语义等同 MISFIRE_DO_NOTHING）
		if next, ok := e.schedule.Next(now); ok {
			e.next = next
		} else {
			e.next = time.Time{} // 未来无可执行时间，置空不再触发
		}
		job := e.job
		entry := e
		fire = append(fire, func() { s.execute(job, entry) })
	}
	s.mu.Unlock()
	for _, f := range fire {
		f()
	}
}

// execute 执行任务并记录日志（对应 AbstractQuartzJob.execute：before → doExecute → after）
func (s *Scheduler) execute(job models.SysJob, e *jobEntry) {
	// 并发禁止（concurrent='1'）：重叠执行直接跳过
	//（对应 QuartzDisallowConcurrentExecution 的非并发语义，robfig/cron 亦为 Skip 策略）
	if job.Concurrent == ConcurrentForbid {
		if !e.running.CompareAndSwap(false, true) {
			return
		}
		defer e.running.Store(false)
	}
	// before：记录开始时间（对应 AbstractQuartzJob.before 的 threadLocal）
	startTime := time.Now()
	var execErr error
	func() {
		defer func() {
			if r := recover(); r != nil {
				execErr = fmt.Errorf("%v", r)
			}
		}()
		// doExecute：解析 invokeTarget 并调用（对应 JobInvokeUtil.invokeMethod）
		execErr = tasks.InvokeTarget(job.InvokeTarget)
	}()
	if execErr != nil {
		logger.Error("任务执行异常  - ：", zap.Error(execErr))
	}
	// after：写入 sys_job_log（对应 AbstractQuartzJob.after）
	s.recordJobLog(&job, startTime, execErr)
}

// recordJobLog 记录任务执行日志（对应 AbstractQuartzJob.after）
func (s *Scheduler) recordJobLog(job *models.SysJob, startTime time.Time, err error) {
	endTime := time.Now()
	runMs := endTime.Sub(startTime).Milliseconds()
	log := &repositories.JobLog{
		SysJobLog: models.SysJobLog{
			JobName:      job.JobName,
			JobGroup:     job.JobGroup,
			InvokeTarget: job.InvokeTarget,
			JobMessage:   fmt.Sprintf("%s 总共耗时：%d毫秒", job.JobName, runMs),
			Status:       JobLogSuccess,
		},
		StartTime: &startTime,
		EndTime:   &endTime,
	}
	if err != nil {
		log.Status = JobLogFail
		// 截断 2000 字符（对应 StringUtils.substring(msg, 0, 2000)）
		log.ExceptionInfo = truncateRunes(err.Error(), 2000)
	}
	if insertErr := s.logRepo.InsertJobLog(log); insertErr != nil {
		logger.Error("写入任务调度日志失败", zap.Error(insertErr))
	}
}

// CreateJob 创建调度任务（对应 ScheduleUtils.createScheduleJob）：
// 已存在则先移除再创建；任务过期（未来无可执行时间）不注册调度；暂停状态注册后不触发。
func (s *Scheduler) CreateJob(job *models.SysJob) {
	schedule, err := ParseCron(job.CronExpression)
	if err != nil {
		logger.Error(fmt.Sprintf("定时任务 cron 表达式不合法: job_id=%d %q", job.JobId, job.CronExpression), zap.Error(err))
		return
	}
	// 判断任务是否过期（对应 CronUtils.getNextExecution 为 null 则不调度）
	next, ok := schedule.Next(time.Now())
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[job.JobId] = &jobEntry{
		job:      *job,
		schedule: schedule,
		next:     next,
		paused:   job.Status == StatusPause, // 暂停任务注册但不触发（对应 createScheduleJob 后置 pauseJob）
	}
}

// RemoveJob 删除调度任务（对应 scheduler.deleteJob：删除任务后对应触发器也一并删除）
func (s *Scheduler) RemoveJob(jobId int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, jobId)
}

// PauseJob 暂停任务（对应 scheduler.pauseJob）
func (s *Scheduler) PauseJob(jobId int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.entries[jobId]; ok {
		e.paused = true
	}
}

// ResumeJob 恢复任务（对应 scheduler.resumeJob）：重新计算下一次触发时间
func (s *Scheduler) ResumeJob(jobId int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.entries[jobId]; ok {
		if next, ok := e.schedule.Next(time.Now()); ok {
			e.next = next
		}
		e.paused = false
	}
}

// CheckJobExists 任务是否已注册（对应 scheduler.checkExists）
func (s *Scheduler) CheckJobExists(jobId int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.entries[jobId]
	return ok
}

// TriggerOnce 立即执行一次（对应 scheduler.triggerJob：不改变下一次计划触发时间）
func (s *Scheduler) TriggerOnce(job *models.SysJob) {
	s.mu.Lock()
	e, ok := s.entries[job.JobId]
	s.mu.Unlock()
	if !ok || e == nil {
		return
	}
	go s.execute(*job, e)
}

// ---------------- 包级操作入口（供 Service 层调用；调度器未初始化时安全降级为 no-op） ----------------

// CreateJob 创建调度任务（对应 ScheduleUtils.createScheduleJob）
func CreateJob(job *models.SysJob) {
	if s := getScheduler(); s != nil {
		s.CreateJob(job)
	}
}

// RemoveJob 删除调度任务（对应 scheduler.deleteJob）
func RemoveJob(jobId int64) {
	if s := getScheduler(); s != nil {
		s.RemoveJob(jobId)
	}
}

// PauseJob 暂停任务（对应 scheduler.pauseJob）
func PauseJob(jobId int64) {
	if s := getScheduler(); s != nil {
		s.PauseJob(jobId)
	}
}

// ResumeJob 恢复任务（对应 scheduler.resumeJob）
func ResumeJob(jobId int64) {
	if s := getScheduler(); s != nil {
		s.ResumeJob(jobId)
	}
}

// CheckJobExists 任务是否已注册（对应 scheduler.checkExists）
func CheckJobExists(jobId int64) bool {
	if s := getScheduler(); s != nil {
		return s.CheckJobExists(jobId)
	}
	return false
}

// TriggerOnce 立即执行一次（对应 scheduler.triggerJob）
func TriggerOnce(job *models.SysJob) {
	if s := getScheduler(); s != nil {
		s.TriggerOnce(job)
	}
}

// truncateRunes 按 rune 截断字符串（对应 Java substring 的字符语义）
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
