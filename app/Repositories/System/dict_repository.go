// Package repositories 字典维护仓储（对应 SysDictTypeMapper + SysDictDataMapper）。
package repositories

import (
	"gorm.io/gorm"

	models "ruoyi/app/Models/System"
)

// DictRepo 字典仓储（类型与数据）
type DictRepo struct {
	db *gorm.DB
}

// NewDictRepo 构造
func NewDictRepo(db *gorm.DB) *DictRepo { return &DictRepo{db: db} }

// SelectDictTypeList 查询字典类型列表（对应 selectDictTypeList）
func (r *DictRepo) SelectDictTypeList(q *models.SysDictType, params map[string]string) ([]models.SysDictType, error) {
	tx := r.db.Model(&models.SysDictType{})
	if q.DictName != "" {
		tx.Where("dict_name like ?", "%"+q.DictName+"%")
	}
	if q.Status != "" {
		tx.Where("status = ?", q.Status)
	}
	if q.DictType != "" {
		tx.Where("dict_type like ?", "%"+q.DictType+"%")
	}
	if params["beginTime"] != "" {
		tx.Where("date_format(create_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx.Where("date_format(create_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	var list []models.SysDictType
	err := tx.Order("dict_id").Find(&list).Error
	return list, err
}

// SelectDictTypeAll 查询所有字典类型（对应 selectDictTypeAll）
func (r *DictRepo) SelectDictTypeAll() ([]models.SysDictType, error) {
	var list []models.SysDictType
	err := r.db.Order("dict_id").Find(&list).Error
	return list, err
}

// SelectDictTypeById 主键查询字典类型（对应 selectDictTypeById）
func (r *DictRepo) SelectDictTypeById(dictId int64) (*models.SysDictType, error) {
	var t models.SysDictType
	err := r.db.First(&t, dictId).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// SelectDictTypeByType 根据类型查询字典类型（对应 selectDictTypeByType）
func (r *DictRepo) SelectDictTypeByType(dictType string) *models.SysDictType {
	var t models.SysDictType
	if err := r.db.Where("dict_type = ?", dictType).First(&t).Error; err != nil {
		return nil
	}
	return &t
}

// InsertDictType 新增字典类型
func (r *DictRepo) InsertDictType(t *models.SysDictType) (int64, error) {
	err := r.db.Create(t).Error
	return t.DictId, err
}

// UpdateDictType 修改字典类型
func (r *DictRepo) UpdateDictType(t *models.SysDictType) (int64, error) {
	result := r.db.Model(&models.SysDictType{}).Where("dict_id = ?", t.DictId).
		Updates(map[string]any{
			"dict_name":   t.DictName,
			"dict_type":   t.DictType,
			"status":      t.Status,
			"update_by":   t.UpdateBy,
			"update_time": t.UpdateTime,
			"remark":      t.Remark,
		})
	return result.RowsAffected, result.Error
}

// DeleteDictTypeByIds 批量删除字典类型
func (r *DictRepo) DeleteDictTypeByIds(ids []int64) error {
	return r.db.Delete(&models.SysDictType{}, ids).Error
}

// SelectDictDataList 查询字典数据列表（对应 selectDictDataList）
func (r *DictRepo) SelectDictDataList(q *models.SysDictData) ([]models.SysDictData, error) {
	tx := r.db.Model(&models.SysDictData{})
	if q.DictType != "" {
		tx.Where("dict_type = ?", q.DictType)
	}
	if q.DictLabel != "" {
		tx.Where("dict_label like ?", "%"+q.DictLabel+"%")
	}
	if q.Status != "" {
		tx.Where("status = ?", q.Status)
	}
	var list []models.SysDictData
	err := tx.Order("dict_sort").Find(&list).Error
	return list, err
}

// SelectDictDataById 主键查询字典数据
func (r *DictRepo) SelectDictDataById(dictCode int64) (*models.SysDictData, error) {
	var d models.SysDictData
	err := r.db.First(&d, dictCode).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// SelectDictDataByType 根据字典类型查询字典数据（对应 selectDictDataByType：仅正常状态，按排序）
func (r *DictRepo) SelectDictDataByType(dictType string) ([]models.SysDictData, error) {
	var list []models.SysDictData
	err := r.db.Where("status = '0' and dict_type = ?", dictType).Order("dict_sort").Find(&list).Error
	return list, err
}

// SelectDictDataAll 查询全部字典数据（用于装载缓存，对应 selectDictDataAll）
func (r *DictRepo) SelectDictDataAll() ([]models.SysDictData, error) {
	var list []models.SysDictData
	err := r.db.Order("dict_sort").Find(&list).Error
	return list, err
}

// InsertDictData 新增字典数据
func (r *DictRepo) InsertDictData(d *models.SysDictData) (int64, error) {
	err := r.db.Create(d).Error
	return d.DictCode, err
}

// UpdateDictData 修改字典数据
func (r *DictRepo) UpdateDictData(d *models.SysDictData) (int64, error) {
	result := r.db.Model(&models.SysDictData{}).Where("dict_code = ?", d.DictCode).
		Updates(map[string]any{
			"dict_sort":   d.DictSort,
			"dict_label":  d.DictLabel,
			"dict_value":  d.DictValue,
			"dict_type":   d.DictType,
			"css_class":   d.CssClass,
			"list_class":  d.ListClass,
			"is_default":  d.IsDefault,
			"status":      d.Status,
			"update_by":   d.UpdateBy,
			"update_time": d.UpdateTime,
			"remark":      d.Remark,
		})
	return result.RowsAffected, result.Error
}

// DeleteDictDataByIds 批量删除字典数据
func (r *DictRepo) DeleteDictDataByIds(ids []int64) error {
	return r.db.Delete(&models.SysDictData{}, ids).Error
}

// DeleteDictDataByTypes 根据字典类型批量删除字典数据（删除字典类型时联动）
func (r *DictRepo) DeleteDictDataByTypes(dictTypes []string) error {
	if len(dictTypes) == 0 {
		return nil
	}
	return r.db.Where("dict_type in ?", dictTypes).Delete(&models.SysDictData{}).Error
}

// CountDictDataByType 统计字典类型下的数据量（对应 countDictDataByType）
func (r *DictRepo) CountDictDataByType(dictType string) int64 {
	var count int64
	r.db.Model(&models.SysDictData{}).Where("dict_type = ?", dictType).Count(&count)
	return count
}

// UpdateDictDataByType 字典类型变更时同步更新字典数据的 dict_type
func (r *DictRepo) UpdateDictDataByType(newType, oldType string) error {
	return r.db.Model(&models.SysDictData{}).Where("dict_type = ?", oldType).
		Update("dict_type", newType).Error
}
