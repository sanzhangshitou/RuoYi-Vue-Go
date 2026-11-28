package repositories

import (
	"gorm.io/gorm"

	"ruoyi/app/Infrastructure/redisx"
	models "ruoyi/app/Models/System"
)

// ConfigRepo 参数配置仓储（对应 SysConfigMapper）
type ConfigRepo struct {
	db *gorm.DB
}

// NewConfigRepo 构造
func NewConfigRepo(db *gorm.DB) *ConfigRepo { return &ConfigRepo{db: db} }

// SelectConfigById 主键查询
func (r *ConfigRepo) SelectConfigById(id int64) (*models.SysConfig, error) {
	var c models.SysConfig
	err := r.db.First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// SelectConfigByKey 键查询（无缓存版本）
func (r *ConfigRepo) SelectConfigByKey(key string) string {
	var value string
	r.db.Raw("select config_value from sys_config where config_key = ? limit 1", key).Scan(&value)
	return value
}

// SelectConfigList 列表（含模糊条件与创建时间范围）
func (r *ConfigRepo) SelectConfigList(q *models.SysConfig, params map[string]string) ([]models.SysConfig, error) {
	tx := r.db.Model(&models.SysConfig{})
	if q.ConfigName != "" {
		tx.Where("config_name like ?", "%"+q.ConfigName+"%")
	}
	if q.ConfigType != "" {
		tx.Where("config_type = ?", q.ConfigType)
	}
	if q.ConfigKey != "" {
		tx.Where("config_key like ?", "%"+q.ConfigKey+"%")
	}
	if params["beginTime"] != "" {
		tx = tx.Where("date_format(create_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx = tx.Where("date_format(create_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	var list []models.SysConfig
	err := tx.Order("config_id").Find(&list).Error
	return list, err
}

// InsertConfig 新增
func (r *ConfigRepo) InsertConfig(c *models.SysConfig) error { return r.db.Create(c).Error }

// UpdateConfig 更新
func (r *ConfigRepo) UpdateConfig(c *models.SysConfig) error {
	return r.db.Model(c).Updates(c).Error
}

// DeleteConfigByIds 批量删除
func (r *ConfigRepo) DeleteConfigByIds(ids []int64) error {
	return r.db.Delete(&models.SysConfig{}, ids).Error
}

// ClearConfigCache 清理参数缓存（对应 SysConfigServiceImpl 清 cache）
func (r *ConfigRepo) ClearConfigCache() {
	redisx.DeleteObject(redisx.Keys("sys_config:*")...)
}

// ResetConfigCache 重载参数缓存
func (r *ConfigRepo) ResetConfigCache() {
	r.ClearConfigCache()
}

// SelectCaptchaEnabled 是否开启验证码（对应 ISysConfigService.selectCaptchaEnabled）
func (r *ConfigRepo) SelectCaptchaEnabled() bool {
	return r.SelectConfigByKey("sys.account.captchaEnabled") == "true"
}

// CheckConfigKeyUnique 校验参数键名是否唯一（对应 checkConfigKeyUnique），返回已存在记录（不存在为 nil）
func (r *ConfigRepo) CheckConfigKeyUnique(configKey string) *models.SysConfig {
	var c models.SysConfig
	err := r.db.Raw("select config_id, config_key, config_name from sys_config where config_key = ? limit 1", configKey).Scan(&c).Error
	if err != nil || c.ConfigId == 0 {
		return nil
	}
	return &c
}
