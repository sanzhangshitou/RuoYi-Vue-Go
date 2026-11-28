package repositories

import (
	"gorm.io/gorm"

	models "ruoyi/app/Models/System"
)

// LogininforRepo 登录日志仓储（对应 SysLogininforMapper）
type LogininforRepo struct {
	db *gorm.DB
}

// NewLogininforRepo 构造
func NewLogininforRepo(db *gorm.DB) *LogininforRepo { return &LogininforRepo{db: db} }

// InsertLogininfor 新增登录日志（对应 insertLogininfor）
func (r *LogininforRepo) InsertLogininfor(info *models.SysLogininfor) error {
	return r.db.Create(info).Error
}

// SelectLogininforList 登录日志列表（含条件）
func (r *LogininforRepo) SelectLogininforList(q *models.SysLogininfor, params map[string]string) ([]models.SysLogininfor, int64, error) {
	tx := r.db.Model(&models.SysLogininfor{})
	if q.Ipaddr != "" {
		tx.Where("ipaddr like ?", "%"+q.Ipaddr+"%")
	}
	if q.UserName != "" {
		tx.Where("user_name like ?", "%"+q.UserName+"%")
	}
	if q.Status != "" {
		tx.Where("status = ?", q.Status)
	}
	if params["beginTime"] != "" {
		tx.Where("date_format(login_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx.Where("date_format(login_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	var total int64
	tx.Count(&total)
	var list []models.SysLogininfor
	err := tx.Order("info_id desc").Find(&list).Error
	return list, total, err
}

// DeleteLogininforByIds 批量删除
func (r *LogininforRepo) DeleteLogininforByIds(ids []int64) error {
	return r.db.Delete(&models.SysLogininfor{}, ids).Error
}

// UnlockLogininforByUserName 清空登录失败日志（对应 unlock/passwd? Java: deleteLogininforByUserName? 实际为 unlock: delete where user_name = ? and status = '1'）
func (r *LogininforRepo) DeleteLogininforByUserName(userName string) error {
	return r.db.Where("user_name = ?", userName).Delete(&models.SysLogininfor{}).Error
}

// EmptyLogininfor 清空日志
func (r *LogininforRepo) EmptyLogininfor() error {
	return r.db.Where("1 = 1").Delete(&models.SysLogininfor{}).Error
}
