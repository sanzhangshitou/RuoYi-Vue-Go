// Package repositories 定时任务仓储（对应 Java 版 SysJobMapper.xml）。
package repositories

import (
	"time"

	"gorm.io/gorm"

	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
)

// JobRepo 定时任务仓储
type JobRepo struct {
	db *gorm.DB
}

// NewJobRepo 构造
func NewJobRepo(db *gorm.DB) *JobRepo { return &JobRepo{db: db} }

// WithTx 事务绑定（对应 Java @Transactional 中的同连接操作）
func (r *JobRepo) WithTx(tx *gorm.DB) *JobRepo { return &JobRepo{db: tx} }

// SelectJobList 查询调度任务列表（对应 selectJobList：jobName/invokeTarget 模糊、jobGroup/status 精确）。
// pg 为 nil 时不分页（对应导出时的全量查询）。
func (r *JobRepo) SelectJobList(q *models.SysJob, pg *page.Domain) ([]models.SysJob, int64, error) {
	tx := r.db.Model(&models.SysJob{})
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
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if pg != nil {
		tx.Limit(pg.Limit()).Offset(pg.Offset())
	}
	var list []models.SysJob
	err := tx.Find(&list).Error
	return list, total, err
}

// SelectJobAll 查询全部调度任务（对应 selectJobAll，调度器初始化装载用）
func (r *JobRepo) SelectJobAll() ([]models.SysJob, error) {
	var list []models.SysJob
	err := r.db.Find(&list).Error
	return list, err
}

// SelectJobById 主键查询（对应 selectJobById；未找到返回 nil,nil，对应 MyBatis 返回 null）
func (r *JobRepo) SelectJobById(jobId int64) (*models.SysJob, error) {
	var m models.SysJob
	err := r.db.First(&m, jobId).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

// InsertJob 新增调度任务（对应 insertJob：动态列插入 + create_time=sysdate()）
func (r *JobRepo) InsertJob(job *models.SysJob) (int64, error) {
	now := time.Now()
	job.CreateTime = &now
	tx := r.db.Create(job)
	return tx.RowsAffected, tx.Error
}

// UpdateJob 修改调度任务（对应 updateJob 的动态 <set>：非空列才更新，update_time 固定为当前时间）
func (r *JobRepo) UpdateJob(job *models.SysJob) (int64, error) {
	sets := map[string]any{
		"update_time": time.Now(), // update_time = sysdate()
	}
	if job.JobName != "" {
		sets["job_name"] = job.JobName
	}
	if job.JobGroup != "" {
		sets["job_group"] = job.JobGroup
	}
	if job.InvokeTarget != "" {
		sets["invoke_target"] = job.InvokeTarget
	}
	if job.CronExpression != "" {
		sets["cron_expression"] = job.CronExpression
	}
	if job.MisfirePolicy != "" {
		sets["misfire_policy"] = job.MisfirePolicy
	}
	if job.Concurrent != "" {
		sets["concurrent"] = job.Concurrent
	}
	if job.Status != "" {
		sets["status"] = job.Status
	}
	if job.Remark != "" {
		sets["remark"] = job.Remark
	}
	if job.UpdateBy != "" {
		sets["update_by"] = job.UpdateBy
	}
	tx := r.db.Model(&models.SysJob{}).Where("job_id = ?", job.JobId).Updates(sets)
	return tx.RowsAffected, tx.Error
}

// DeleteJobById 删除调度任务（对应 deleteJobById）
func (r *JobRepo) DeleteJobById(jobId int64) (int64, error) {
	tx := r.db.Delete(&models.SysJob{}, jobId)
	return tx.RowsAffected, tx.Error
}

// DeleteJobByIds 批量删除调度任务（对应 deleteJobByIds）
func (r *JobRepo) DeleteJobByIds(jobIds []int64) (int64, error) {
	tx := r.db.Delete(&models.SysJob{}, jobIds)
	return tx.RowsAffected, tx.Error
}
