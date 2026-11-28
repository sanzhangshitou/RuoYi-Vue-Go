// Package quartz 定时任务调度日志业务（对应 Java 版 SysJobLogServiceImpl）。
package quartz

import (
	"sync"

	"gorm.io/gorm"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
	repositories "ruoyi/app/Repositories/Quartz"
)

// JobLogService 定时任务调度日志业务（对应 SysJobLogServiceImpl）
type JobLogService struct {
	db   *gorm.DB
	repo *repositories.JobLogRepo
}

var (
	jobLogSvcOnce sync.Once
	jobLogSvc     *JobLogService
)

// JobLogServiceInstance 获取调度日志业务实例（懒加载）
func JobLogServiceInstance() *JobLogService {
	jobLogSvcOnce.Do(func() {
		jobLogSvc = &JobLogService{db: dbpkg.DB(), repo: repositories.NewJobLogRepo(dbpkg.DB())}
	})
	return jobLogSvc
}

// SelectJobLogPageList 分页查询调度日志列表（对应 selectJobLogList + BaseController.startPage）
func (s *JobLogService) SelectJobLogPageList(q *models.SysJobLog, params map[string]string, pg *page.Domain) ([]repositories.JobLog, int64, error) {
	return s.repo.SelectJobLogList(q, params, pg)
}

// SelectJobLogList 全量查询调度日志列表（对应 selectJobLogList，导出用）
func (s *JobLogService) SelectJobLogList(q *models.SysJobLog, params map[string]string) ([]repositories.JobLog, error) {
	list, _, err := s.repo.SelectJobLogList(q, params, nil)
	return list, err
}

// SelectJobLogById 通过调度任务日志ID查询调度信息（对应 selectJobLogById）
func (s *JobLogService) SelectJobLogById(jobLogId int64) (*repositories.JobLog, error) {
	return s.repo.SelectJobLogById(jobLogId)
}

// AddJobLog 新增任务日志（对应 addJobLog）
func (s *JobLogService) AddJobLog(log *repositories.JobLog) error {
	return s.repo.InsertJobLog(log)
}

// DeleteJobLogById 删除任务日志（对应 deleteJobLogById）
func (s *JobLogService) DeleteJobLogById(jobLogId int64) (int64, error) {
	return s.repo.DeleteJobLogById(jobLogId)
}

// DeleteJobLogByIds 批量删除调度日志信息（对应 deleteJobLogByIds）
func (s *JobLogService) DeleteJobLogByIds(logIds []int64) (int64, error) {
	return s.repo.DeleteJobLogByIds(logIds)
}

// CleanJobLog 清空任务日志（对应 cleanJobLog）
func (s *JobLogService) CleanJobLog() error {
	return s.repo.CleanJobLog()
}
