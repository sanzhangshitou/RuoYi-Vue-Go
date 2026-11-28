// Package quartz 定时任务调度业务（对应 Java 版 SysJobServiceImpl）。
package quartz

import (
	"sync"

	"gorm.io/gorm"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/page"

	"ruoyi/app/Console"
	models "ruoyi/app/Models/System"
	repositories "ruoyi/app/Repositories/Quartz"
)

// JobService 定时任务调度业务（对应 SysJobServiceImpl）
type JobService struct {
	db   *gorm.DB
	repo *repositories.JobRepo
}

var (
	jobSvcOnce sync.Once
	jobSvc     *JobService
)

// JobServiceInstance 获取定时任务业务实例（懒加载）
func JobServiceInstance() *JobService {
	jobSvcOnce.Do(func() {
		jobSvc = &JobService{db: dbpkg.DB(), repo: repositories.NewJobRepo(dbpkg.DB())}
	})
	return jobSvc
}

// SelectJobPageList 分页查询调度任务列表（对应 selectJobList + BaseController.startPage）
func (s *JobService) SelectJobPageList(q *models.SysJob, pg *page.Domain) ([]models.SysJob, int64, error) {
	return s.repo.SelectJobList(q, pg)
}

// SelectJobList 全量查询调度任务列表（对应 selectJobList，导出用）
func (s *JobService) SelectJobList(q *models.SysJob) ([]models.SysJob, error) {
	list, _, err := s.repo.SelectJobList(q, nil)
	return list, err
}

// SelectJobById 通过调度任务ID查询调度信息（对应 selectJobById）
func (s *JobService) SelectJobById(jobId int64) (*models.SysJob, error) {
	return s.repo.SelectJobById(jobId)
}

// PauseJob 暂停任务（对应 pauseJob：状态置为暂停并暂停调度）
func (s *JobService) PauseJob(job *models.SysJob) (int64, error) {
	job.Status = console.StatusPause
	rows, err := s.repo.UpdateJob(job)
	if err != nil {
		return 0, err
	}
	if rows > 0 {
		console.PauseJob(job.JobId)
	}
	return rows, nil
}

// ResumeJob 恢复任务（对应 resumeJob：状态置为正常并恢复调度）
func (s *JobService) ResumeJob(job *models.SysJob) (int64, error) {
	job.Status = console.StatusNormal
	rows, err := s.repo.UpdateJob(job)
	if err != nil {
		return 0, err
	}
	if rows > 0 {
		console.ResumeJob(job.JobId)
	}
	return rows, nil
}

// ChangeStatus 任务调度状态修改（对应 changeStatus：正常→恢复，暂停→暂停）
func (s *JobService) ChangeStatus(job *models.SysJob) (int64, error) {
	switch job.Status {
	case console.StatusNormal:
		return s.ResumeJob(job)
	case console.StatusPause:
		return s.PauseJob(job)
	}
	return 0, nil
}

// Run 立即运行任务（对应 run：任务存在于调度器时触发执行一次）
func (s *JobService) Run(job *models.SysJob) bool {
	properties, err := s.SelectJobById(job.JobId)
	if err != nil || properties == nil {
		return false
	}
	if console.CheckJobExists(job.JobId) {
		console.TriggerOnce(properties)
		return true
	}
	return false
}

// InsertJob 新增任务（对应 insertJob：默认暂停状态入库并创建调度任务）
func (s *JobService) InsertJob(job *models.SysJob) (int64, error) {
	job.Status = console.StatusPause
	rows, err := s.repo.InsertJob(job)
	if err != nil {
		return 0, err
	}
	if rows > 0 {
		console.CreateJob(job)
	}
	return rows, nil
}

// UpdateJob 更新任务的时间表达式（对应 updateJob + updateSchedulerJob：先移除旧调度再重建）
func (s *JobService) UpdateJob(job *models.SysJob) (int64, error) {
	rows, err := s.repo.UpdateJob(job)
	if err != nil {
		return 0, err
	}
	if rows > 0 {
		// 防止创建时存在数据问题，先移除然后再执行创建操作（对应 updateSchedulerJob）
		console.RemoveJob(job.JobId)
		console.CreateJob(job)
	}
	return rows, nil
}

// DeleteJobById 删除任务（对应 deleteJob：删除数据后同步删除调度任务）
func (s *JobService) DeleteJobById(jobId int64) (int64, error) {
	rows, err := s.repo.DeleteJobById(jobId)
	if err != nil {
		return 0, err
	}
	if rows > 0 {
		console.RemoveJob(jobId)
	}
	return rows, nil
}

// DeleteJobByIds 批量删除调度信息（对应 deleteJobByIds：循环查询并删除，事务包裹）
func (s *JobService) DeleteJobByIds(jobIds []int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		for _, jobId := range jobIds {
			job, err := repo.SelectJobById(jobId)
			if err != nil {
				return err
			}
			if job == nil {
				// Java 此处对不存在的任务会触发空指针异常；Go 容错跳过该条
				continue
			}
			if _, err := repo.DeleteJobById(jobId); err != nil {
				return err
			}
		}
		for _, jobId := range jobIds {
			console.RemoveJob(jobId)
		}
		return nil
	})
}

// CheckCronExpressionIsValid 校验cron表达式是否有效（对应 checkCronExpressionIsValid）
func (s *JobService) CheckCronExpressionIsValid(cronExpression string) bool {
	return console.CronIsValid(cronExpression)
}
