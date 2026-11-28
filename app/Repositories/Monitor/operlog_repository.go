// Package repositories 监控模块仓储。
// OperLogRepo 操作日志仓储（分页版，对应 SysOperLogMapper.selectOperLogList + PageHelper 分页）。
package repositories

import (
	"gorm.io/gorm"

	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
)

// OperLogRepo 操作日志仓储
type OperLogRepo struct {
	db *gorm.DB
}

// NewOperLogRepo 构造
func NewOperLogRepo(db *gorm.DB) *OperLogRepo { return &OperLogRepo{db: db} }

// applyListCondition 拼接操作日志查询条件（对应 SysOperLogMapper.xml 的 <where> 片段）
func (r *OperLogRepo) applyListCondition(tx *gorm.DB, q *models.SysOperLog, params map[string]string) *gorm.DB {
	if q.OperIp != "" {
		tx.Where("oper_ip like ?", "%"+q.OperIp+"%")
	}
	if q.Title != "" {
		tx.Where("title like ?", "%"+q.Title+"%")
	}
	if q.BusinessType != 0 {
		tx.Where("business_type = ?", q.BusinessType)
	}
	if q.Status != nil {
		tx.Where("status = ?", *q.Status)
	}
	if q.OperName != "" {
		tx.Where("oper_name like ?", "%"+q.OperName+"%")
	}
	if params["beginTime"] != "" {
		tx.Where("date_format(oper_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx.Where("date_format(oper_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	return tx
}

// SelectOperLogPage 操作日志列表（分页；pd 为 nil 时不分页，用于导出）
// 返回 列表、总数、错误（对应 startPage + selectOperLogList，默认按 oper_id desc 排序）
func (r *OperLogRepo) SelectOperLogPage(q *models.SysOperLog, params map[string]string, pd *page.Domain) ([]models.SysOperLog, int64, error) {
	tx := r.applyListCondition(r.db.Model(&models.SysOperLog{}), q, params)
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if pd != nil {
		tx = tx.Offset(pd.Offset()).Limit(pd.Limit())
	}
	orderBy := "oper_id desc"
	if pd != nil && pd.OrderBy() != "" {
		orderBy = pd.OrderBy()
	}
	var list []models.SysOperLog
	err := tx.Order(orderBy).Find(&list).Error
	return list, total, err
}

// DeleteOperLogByIds 批量删除操作日志（返回受影响行数，供 toAjax 使用）
func (r *OperLogRepo) DeleteOperLogByIds(ids []int64) (int64, error) {
	result := r.db.Delete(&models.SysOperLog{}, ids)
	return result.RowsAffected, result.Error
}
