// Package repositories 操作日志仓储（对应 SysOperLogMapper）。
package repositories

import (
	"gorm.io/gorm"

	models "ruoyi/app/Models/System"
)

// OperLogRepo 操作日志仓储
type OperLogRepo struct {
	db *gorm.DB
}

// NewOperLogRepo 构造
func NewOperLogRepo(db *gorm.DB) *OperLogRepo { return &OperLogRepo{db: db} }

// InsertOperlog 新增操作日志
func (r *OperLogRepo) InsertOperlog(oper *models.SysOperLog) error {
	return r.db.Create(oper).Error
}

// SelectOperLogList 操作日志列表（对应 selectOperLogList）
func (r *OperLogRepo) SelectOperLogList(q *models.SysOperLog, params map[string]string) ([]models.SysOperLog, int64, error) {
	tx := r.db.Model(&models.SysOperLog{})
	if q.Title != "" {
		tx.Where("title like ?", "%"+q.Title+"%")
	}
	if q.OperName != "" {
		tx.Where("oper_name like ?", "%"+q.OperName+"%")
	}
	if q.BusinessType != 0 {
		tx.Where("business_type = ?", q.BusinessType)
	}
	if q.OperIp != "" {
		tx.Where("oper_ip like ?", "%"+q.OperIp+"%")
	}
	if q.OperUrl != "" {
		tx.Where("oper_url like ?", "%"+q.OperUrl+"%")
	}
	if q.RequestMethod != "" {
		tx.Where("request_method = ?", q.RequestMethod)
	}
	if q.OperName != "" {
		tx.Where("oper_name like ?", "%"+q.OperName+"%")
	}
	if q.OperatorType != 0 {
		tx.Where("operator_type = ?", q.OperatorType)
	}
	if q.Status != nil {
		tx.Where("status = ?", *q.Status)
	}
	if params["beginTime"] != "" {
		tx.Where("date_format(oper_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx.Where("date_format(oper_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	var total int64
	tx.Count(&total)
	var list []models.SysOperLog
	err := tx.Order("oper_id desc").Find(&list).Error
	return list, total, err
}

// SelectOperLogById 主键查询
func (r *OperLogRepo) SelectOperLogById(id int64) (*models.SysOperLog, error) {
	var m models.SysOperLog
	err := r.db.First(&m, id).Error
	return &m, err
}

// DeleteOperLogByIds 批量删除
func (r *OperLogRepo) DeleteOperLogByIds(ids []int64) error {
	return r.db.Delete(&models.SysOperLog{}, ids).Error
}

// CleanOperLog 清空日志
func (r *OperLogRepo) CleanOperLog() error {
	return r.db.Where("1 = 1").Delete(&models.SysOperLog{}).Error
}
