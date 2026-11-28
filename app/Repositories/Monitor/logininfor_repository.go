// Package repositories 监控模块仓储（对应 Java 版 SysLogininforMapper / SysOperLogMapper 中
// 需要分页与受影响行数的新增方法；仅对既有 app/Repositories/System 做包装补充，不修改原文件）。
package repositories

import (
	"gorm.io/gorm"

	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
)

// LogininforRepo 登录日志仓储（分页版，对应 SysLogininforMapper.selectLogininforList + PageHelper 分页）
type LogininforRepo struct {
	db *gorm.DB
}

// NewLogininforRepo 构造
func NewLogininforRepo(db *gorm.DB) *LogininforRepo { return &LogininforRepo{db: db} }

// applyListCondition 拼接登录日志查询条件（对应 SysLogininforMapper.xml 的 <where> 片段）
func (r *LogininforRepo) applyListCondition(tx *gorm.DB, q *models.SysLogininfor, params map[string]string) *gorm.DB {
	if q.Ipaddr != "" {
		tx.Where("ipaddr like ?", "%"+q.Ipaddr+"%")
	}
	if q.Status != "" {
		tx.Where("status = ?", q.Status)
	}
	if q.UserName != "" {
		tx.Where("user_name like ?", "%"+q.UserName+"%")
	}
	if params["beginTime"] != "" {
		tx.Where("date_format(login_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx.Where("date_format(login_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	return tx
}

// SelectLogininforPage 登录日志列表（分页；pd 为 nil 时不分页，用于导出）
// 返回 列表、总数、错误（对应 startPage + selectLogininforList，默认按 info_id desc 排序）
func (r *LogininforRepo) SelectLogininforPage(q *models.SysLogininfor, params map[string]string, pd *page.Domain) ([]models.SysLogininfor, int64, error) {
	tx := r.applyListCondition(r.db.Model(&models.SysLogininfor{}), q, params)
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if pd != nil {
		tx = tx.Offset(pd.Offset()).Limit(pd.Limit())
	}
	orderBy := "info_id desc"
	if pd != nil && pd.OrderBy() != "" {
		orderBy = pd.OrderBy()
	}
	var list []models.SysLogininfor
	err := tx.Order(orderBy).Find(&list).Error
	return list, total, err
}

// DeleteLogininforByIds 批量删除登录日志（返回受影响行数，供 toAjax 使用）
func (r *LogininforRepo) DeleteLogininforByIds(ids []int64) (int64, error) {
	result := r.db.Delete(&models.SysLogininfor{}, ids)
	return result.RowsAffected, result.Error
}
