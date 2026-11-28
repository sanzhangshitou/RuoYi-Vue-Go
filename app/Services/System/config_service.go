package services

import (
	"sync"
	"time"

	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/text"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// ConfigService 参数配置业务（对应 SysConfigServiceImpl）
type ConfigService struct {
	repo *repos.ConfigRepo
}

var configServiceOnce sync.Once

// ConfigSvc 全局配置服务（懒加载）
var configSvc *ConfigService

func ConfigServiceInstance() *ConfigService {
	configServiceOnce.Do(func() {
		configSvc = &ConfigService{repo: repos.NewConfigRepo(newDB())}
	})
	return configSvc
}

// SelectConfigById 主键查询
func (s *ConfigService) SelectConfigById(id int64) (*models.SysConfig, error) {
	return s.repo.SelectConfigById(id)
}

// SelectConfigByKey 根据键查询参数值（带缓存，对应 @Cacheable）
func (s *ConfigService) SelectConfigByKey(key string) string {
	cacheKey := "sys_config:" + key
	if v, ok := redisx.GetCacheStr(cacheKey); ok {
		return v
	}
	value := s.repo.SelectConfigByKey(key)
	if value != "" {
		redisx.SetCacheStr(cacheKey, value, 0)
	}
	return value
}

// SelectCaptchaEnabled 是否开启验证码
func (s *ConfigService) SelectCaptchaEnabled() bool {
	return s.SelectConfigByKey("sys.account.captchaEnabled") == "true"
}

// SelectConfigList 列表
func (s *ConfigService) SelectConfigList(q *models.SysConfig, params map[string]string) ([]models.SysConfig, error) {
	return s.repo.SelectConfigList(q, params)
}

// InsertConfig 新增
func (s *ConfigService) InsertConfig(c *models.SysConfig) error {
	validateConfig(c)
	c.CreateTime = ptrTime()
	return s.repo.InsertConfig(c)
}

// UpdateConfig 更新
func (s *ConfigService) UpdateConfig(c *models.SysConfig) error {
	validateConfig(c)
	return s.repo.UpdateConfig(c)
}

// validateConfig 必填校验（对应 SysConfig 上的 Bean Validation 注解）
func validateConfig(c *models.SysConfig) {
	if text.IsEmpty(c.ConfigName) {
		panic(exception.NewBizError("参数名称不能为空"))
	}
	if text.IsEmpty(c.ConfigKey) {
		panic(exception.NewBizError("参数键名长度不能为空"))
	}
	if text.IsEmpty(c.ConfigValue) {
		panic(exception.NewBizError("参数键值不能为空"))
	}
}

// DeleteConfigByIds 批量删除
func (s *ConfigService) DeleteConfigByIds(ids []int64) error {
	return s.repo.DeleteConfigByIds(ids)
}

// ClearConfigCache 清理缓存
func (s *ConfigService) ClearConfigCache() { s.repo.ClearConfigCache() }

// ResetConfigCache 刷新参数缓存（对应 resetConfigCache）
func (s *ConfigService) ResetConfigCache() { s.repo.ResetConfigCache() }

// CheckConfigKeyUnique 校验参数键名是否唯一（对应 checkConfigKeyUnique）
func (s *ConfigService) CheckConfigKeyUnique(c *models.SysConfig) bool {
	existing := s.repo.CheckConfigKeyUnique(c.ConfigKey)
	return existing == nil || existing.ConfigId == c.ConfigId
}

// ConfigExportRow 参数配置导出行（对应 SysConfig @Excel）
type ConfigExportRow struct {
	ConfigId    int64      `excel:"参数主键"`
	ConfigName  string     `excel:"参数名称"`
	ConfigKey   string     `excel:"参数键名"`
	ConfigValue string     `excel:"参数键值"`
	ConfigType  string     `excel:"系统内置"`
	CreateBy    string     `excel:"创建者"`
	CreateTime  *time.Time `excel:"创建时间"`
	Remark      string     `excel:"备注"`
}

// BuildConfigExportRows 构建参数导出数据
func (s *ConfigService) BuildConfigExportRows(list []models.SysConfig) []ConfigExportRow {
	rows := make([]ConfigExportRow, 0, len(list))
	for _, item := range list {
		configType := item.ConfigType
		switch configType {
		case "Y":
			configType = "是"
		case "N":
			configType = "否"
		}
		rows = append(rows, ConfigExportRow{
			ConfigId: item.ConfigId, ConfigName: item.ConfigName, ConfigKey: item.ConfigKey,
			ConfigValue: item.ConfigValue, ConfigType: configType, CreateBy: item.CreateBy,
			CreateTime: item.CreateTime, Remark: item.Remark,
		})
	}
	return rows
}
