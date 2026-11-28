// Package services 字典业务层（对应 SysDictTypeServiceImpl + SysDictDataServiceImpl + DictUtils）。
package services

import (
	"time"

	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/text"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// 字典缓存 key 前缀（对应 CacheConstants.SYS_DICT_KEY）
const sysDictKey = "sys_dict:"

// dictCacheKey 字典缓存键（对应 DictUtils.getCacheKey）
func dictCacheKey(dictType string) string { return sysDictKey + dictType }

// DictTypeService 字典类型业务（对应 SysDictTypeServiceImpl）
type DictTypeService struct {
	repo *repos.DictRepo
}

// NewDictTypeService 构造
func NewDictTypeService() *DictTypeService {
	return &DictTypeService{repo: repos.NewDictRepo(newDB())}
}

// SelectDictTypeList 查询字典类型列表（对应 selectDictTypeList）
func (s *DictTypeService) SelectDictTypeList(q *models.SysDictType, params map[string]string) ([]models.SysDictType, error) {
	return s.repo.SelectDictTypeList(q, params)
}

// SelectDictTypeAll 查询所有字典类型（对应 selectDictTypeAll）
func (s *DictTypeService) SelectDictTypeAll() ([]models.SysDictType, error) {
	return s.repo.SelectDictTypeAll()
}

// SelectDictTypeById 主键查询（对应 selectDictTypeById）
func (s *DictTypeService) SelectDictTypeById(dictId int64) (*models.SysDictType, error) {
	return s.repo.SelectDictTypeById(dictId)
}

// CheckDictTypeUnique 校验字典类型是否唯一（对应 checkDictTypeUnique）
func (s *DictTypeService) CheckDictTypeUnique(t *models.SysDictType) bool {
	existing := s.repo.SelectDictTypeByType(t.DictType)
	return existing == nil || existing.DictId == t.DictId
}

// InsertDictType 新增字典类型（对应 insertDictType）
func (s *DictTypeService) InsertDictType(t *models.SysDictType) (int64, error) {
	validateDictType(t)
	t.CreateTime = ptrTime()
	return s.repo.InsertDictType(t)
}

// validateDictType 必填校验（对应 SysDictType 上的 Bean Validation 注解）
func validateDictType(t *models.SysDictType) {
	if text.IsEmpty(t.DictName) {
		panic(exception.NewBizError("字典名称不能为空"))
	}
	if text.IsEmpty(t.DictType) {
		panic(exception.NewBizError("字典类型不能为空"))
	}
}

// validateDictData 必填校验（对应 SysDictData 上的 Bean Validation 注解）
func validateDictData(d *models.SysDictData) {
	if text.IsEmpty(d.DictLabel) {
		panic(exception.NewBizError("字典标签不能为空"))
	}
	if text.IsEmpty(d.DictValue) {
		panic(exception.NewBizError("字典键值不能为空"))
	}
	if text.IsEmpty(d.DictType) {
		panic(exception.NewBizError("字典类型不能为空"))
	}
}

// UpdateDictType 修改字典类型（对应 updateDictType，同时刷新相关缓存）
func (s *DictTypeService) UpdateDictType(t *models.SysDictType) (int64, error) {
	validateDictType(t)
	// 旧值必须按主键查询：按新编码查时改名场景恒为 nil，导致字典数据不同步
	old, _ := s.repo.SelectDictTypeById(t.DictId)
	t.UpdateTime = ptrTime()
	rows, err := s.repo.UpdateDictType(t)
	if err != nil {
		return rows, err
	}
	// 类型变更：更新字典数据中的 dict_type 并清理缓存（对应 updateDictDataType）
	if old != nil && old.DictType != t.DictType {
		_ = s.repo.UpdateDictDataByType(t.DictType, old.DictType)
		redisx.DeleteObject(dictCacheKey(old.DictType))
	}
	redisx.DeleteObject(dictCacheKey(t.DictType))
	return rows, nil
}

// DeleteDictTypeByIds 批量删除字典类型（对应 deleteDictTypeByIds：存在字典数据时抛错）
func (s *DictTypeService) DeleteDictTypeByIds(dictIds []int64) error {
	var types []string
	for _, id := range dictIds {
		t, err := s.repo.SelectDictTypeById(id)
		if err != nil || t == nil {
			continue
		}
		if s.repo.CountDictDataByType(t.DictType) > 0 {
			panic(exception.NewBizError(t.DictName + "已分配,不能删除"))
		}
		types = append(types, t.DictType)
	}
	if err := s.repo.DeleteDictTypeByIds(dictIds); err != nil {
		return err
	}
	for _, t := range types {
		redisx.DeleteObject(dictCacheKey(t))
	}
	return nil
}

// ResetDictCache 重置字典缓存（对应 resetDictCache：清空后重新装载全部字典数据）
func (s *DictTypeService) ResetDictCache() {
	clearDictCache()
	s.loadingDictCache()
}

// SelectDictDataByType 根据字典类型查询字典数据（对应 selectDictDataByType，优先读缓存）
func (s *DictTypeService) SelectDictDataByType(dictType string) []models.SysDictData {
	key := dictCacheKey(dictType)
	if cached, ok := redisx.GetCacheObject[[]models.SysDictData](key); ok {
		return cached
	}
	// 缓存未命中：查库并写入缓存
	list, err := s.repo.SelectDictDataByType(dictType)
	if err != nil {
		return nil
	}
	redisx.SetCacheObject(key, list)
	return list
}

// clearDictCache 清空字典缓存（对应 DictUtils.clearDictCache）
func clearDictCache() {
	keys := redisx.Keys(sysDictKey + "*")
	if len(keys) > 0 {
		redisx.DeleteObject(keys...)
	}
}

// loadingDictCache 装载全部字典数据到缓存（对应 DictUtils.loadingDictCache）
func (s *DictTypeService) loadingDictCache() {
	list, err := s.repo.SelectDictDataAll()
	if err != nil {
		return
	}
	grouped := map[string][]models.SysDictData{}
	for _, d := range list {
		grouped[d.DictType] = append(grouped[d.DictType], d)
	}
	for dictType, data := range grouped {
		redisx.SetCacheObject(dictCacheKey(dictType), data)
	}
}

// DictDataService 字典数据业务（对应 SysDictDataServiceImpl）
type DictDataService struct {
	repo    *repos.DictRepo
	typeSvc *DictTypeService
}

// NewDictDataService 构造
func NewDictDataService() *DictDataService {
	return &DictDataService{repo: repos.NewDictRepo(newDB()), typeSvc: NewDictTypeService()}
}

// SelectDictDataList 查询字典数据列表（对应 selectDictDataList）
func (s *DictDataService) SelectDictDataList(q *models.SysDictData) ([]models.SysDictData, error) {
	return s.repo.SelectDictDataList(q)
}

// SelectDictDataById 主键查询（对应 selectDictDataById）
func (s *DictDataService) SelectDictDataById(dictCode int64) (*models.SysDictData, error) {
	return s.repo.SelectDictDataById(dictCode)
}

// InsertDictData 新增字典数据（对应 insertDictData，写入后刷新缓存）
func (s *DictDataService) InsertDictData(d *models.SysDictData) (int64, error) {
	validateDictData(d)
	d.CreateTime = ptrTime()
	code, err := s.repo.InsertDictData(d)
	if err == nil {
		redisx.DeleteObject(dictCacheKey(d.DictType))
	}
	return code, err
}

// UpdateDictData 修改字典数据（对应 updateDictData，写入后刷新缓存）
func (s *DictDataService) UpdateDictData(d *models.SysDictData) (int64, error) {
	validateDictData(d)
	d.UpdateTime = ptrTime()
	// 类型可能变更，旧类型缓存一并清理
	old, _ := s.repo.SelectDictDataById(d.DictCode)
	rows, err := s.repo.UpdateDictData(d)
	if err != nil {
		return rows, err
	}
	if old != nil && old.DictType != d.DictType {
		redisx.DeleteObject(dictCacheKey(old.DictType))
	}
	redisx.DeleteObject(dictCacheKey(d.DictType))
	return rows, nil
}

// DeleteDictDataByIds 批量删除字典数据（对应 deleteDictDataByIds，删除后刷新缓存）
func (s *DictDataService) DeleteDictDataByIds(dictCodes []int64) error {
	types := map[string]bool{}
	for _, code := range dictCodes {
		if d, err := s.repo.SelectDictDataById(code); err == nil && d != nil {
			types[d.DictType] = true
		}
	}
	if err := s.repo.DeleteDictDataByIds(dictCodes); err != nil {
		return err
	}
	for t := range types {
		redisx.DeleteObject(dictCacheKey(t))
	}
	return nil
}

// DictTypeExportRow 字典类型导出行（对应 SysDictType @Excel）
type DictTypeExportRow struct {
	DictId     int64      `excel:"字典主键"`
	DictName   string     `excel:"字典名称"`
	DictType   string     `excel:"字典类型"`
	Status     string     `excel:"状态"`
	CreateBy   string     `excel:"创建者"`
	CreateTime *time.Time `excel:"创建时间"`
	Remark     string     `excel:"备注"`
}

// BuildDictTypeExportRows 构建字典类型导出数据
func (s *DictTypeService) BuildDictTypeExportRows(list []models.SysDictType) []DictTypeExportRow {
	rows := make([]DictTypeExportRow, 0, len(list))
	for _, item := range list {
		rows = append(rows, DictTypeExportRow{
			DictId: item.DictId, DictName: item.DictName, DictType: item.DictType,
			Status: dictStatusText(item.Status), CreateBy: item.CreateBy,
			CreateTime: item.CreateTime, Remark: item.Remark,
		})
	}
	return rows
}

// DictDataExportRow 字典数据导出行（对应 SysDictData @Excel）
type DictDataExportRow struct {
	DictCode   int64      `excel:"字典编码"`
	DictSort   int        `excel:"字典排序"`
	DictLabel  string     `excel:"字典标签"`
	DictValue  string     `excel:"字典键值"`
	DictType   string     `excel:"字典类型"`
	CssClass   string     `excel:"样式属性"`
	ListClass  string     `excel:"表格回显样式"`
	IsDefault  string     `excel:"是否默认"`
	Status     string     `excel:"状态"`
	CreateBy   string     `excel:"创建者"`
	CreateTime *time.Time `excel:"创建时间"`
	Remark     string     `excel:"备注"`
}

// BuildDictDataExportRows 构建字典数据导出数据
func (s *DictDataService) BuildDictDataExportRows(list []models.SysDictData) []DictDataExportRow {
	rows := make([]DictDataExportRow, 0, len(list))
	for _, item := range list {
		rows = append(rows, DictDataExportRow{
			DictCode: item.DictCode, DictSort: item.DictSort, DictLabel: item.DictLabel,
			DictValue: item.DictValue, DictType: item.DictType, CssClass: item.CssClass,
			ListClass: item.ListClass, IsDefault: item.IsDefault, Status: dictStatusText(item.Status),
			CreateBy: item.CreateBy, CreateTime: item.CreateTime, Remark: item.Remark,
		})
	}
	return rows
}

// dictStatusText 字典状态转换（0正常 1停用）
func dictStatusText(status string) string {
	switch status {
	case "0":
		return "正常"
	case "1":
		return "停用"
	default:
		return status
	}
}
