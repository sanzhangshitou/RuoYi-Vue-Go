// Package repositories 定时任务调度日志仓储（对应 Java 版 SysJobLogMapper.xml）。
package repositories

import (
	"time"

	"gorm.io/gorm"

	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
)

// JobLog 调度日志行：models.SysJobLog 未包含 start_time/end_time 列，
// 此结构在保留其序列化字段的基础上补全两列（对应 SysJobLogMapper 的 resultMap）。
type JobLog struct {
	models.SysJobLog
	StartTime *time.Time `json:"startTime" gorm:"column:start_time"`
	EndTime   *time.Time `json:"endTime" gorm:"column:end_time"`
}

// TableName 表名
func (JobLog) TableName() string { return "sys_job_log" }

// JobLogRepo 调度日志仓储
type JobLogRepo struct {
	db *gorm.DB
}

// NewJobLogRepo 构造
func NewJobLogRepo(db *gorm.DB) *JobLogRepo { return &JobLogRepo{db: db} }

// WithTx 事务绑定
func (r *JobLogRepo) WithTx(tx *gorm.DB) *JobLogRepo { return &JobLogRepo{db: tx} }

// SelectJobLogList 查询调度日志列表（对应 selectJobLogList：
// jobName/invokeTarget 模糊、jobGroup/status 精确、params.beginTime/params.endTime 时间范围，按 create_time 倒序）。
// pg 为 nil 时不分页（对应导出时的全量查询）。
func (r *JobLogRepo) SelectJobLogList(q *models.SysJobLog, params map[string]string, pg *page.Domain) ([]JobLog, int64, error) {
	tx := r.db.Model(&JobLog{})
	if q.JobName != "" {
		tx.Where("job_name like ?", "%"+q.JobName+"%")
	}
	if q.JobGroup != "" {
		tx.Where("job_group = ?", q.JobGroup)
	}
	if q.Status != "" {
		tx.Where("status = ?", q.Status)
	}
	if q.InvokeTarget != "" {
		tx.Where("invoke_target like ?", "%"+q.InvokeTarget+"%")
	}
	if params["beginTime"] != "" {
		tx.Where("date_format(create_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx.Where("date_format(create_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if pg != nil {
		tx.Limit(pg.Limit()).Offset(pg.Offset())
	}
	var list []JobLog
	err := tx.Order("create_time desc").Find(&list).Error
	return list, total, err
}

// SelectJobLogById 主键查询（对应 selectJobLogById；未找到返回 nil,nil）
func (r *JobLogRepo) SelectJobLogById(jobLogId int64) (*JobLog, error) {
	var m JobLog
	err := r.db.First(&m, jobLogId).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

// InsertJobLog 新增调度日志（对应 insertJobLog：create_time=sysdate()）
func (r *JobLogRepo) InsertJobLog(log *JobLog) error {
	now := time.Now()
	log.CreateTime = &now
	return r.db.Create(log).Error
}

// DeleteJobLogById 删除调度日志（对应 deleteJobLogById）
func (r *JobLogRepo) DeleteJobLogById(jobLogId int64) (int64, error) {
	tx := r.db.Delete(&JobLog{}, jobLogId)
	return tx.RowsAffected, tx.Error
}

// DeleteJobLogByIds 批量删除调度日志（对应 deleteJobLogByIds）
func (r *JobLogRepo) DeleteJobLogByIds(jobLogIds []int64) (int64, error) {
	tx := r.db.Delete(&JobLog{}, jobLogIds)
	return tx.RowsAffected, tx.Error
}

// CleanJobLog 清空调度日志（对应 cleanJobLog 的 truncate table sys_job_log）
func (r *JobLogRepo) CleanJobLog() error {
	return r.db.Exec("TRUNCATE TABLE sys_job_log").Error
}
