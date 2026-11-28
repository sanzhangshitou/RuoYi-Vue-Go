// Package services 业务逻辑层。
// 本文件对应 Java 版 com.ruoyi.system.service.impl.SysDeptServiceImpl。
package services

import (
	"strconv"
	"strings"

	"gorm.io/gorm"

	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/text"

	entities "ruoyi/app/Entities"
	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// 部门状态（对应 UserConstants.DEPT_NORMAL / DEPT_DISABLE）
const (
	deptStatusNormal  = "0"
	deptStatusDisable = "1"
)

// SysDeptService 部门业务（对应 SysDeptServiceImpl）
type SysDeptService struct {
	db       *gorm.DB
	deptRepo *repos.DeptRepo
	roleRepo *repos.RoleRepo
}

// NewSysDeptService 构造
func NewSysDeptService() *SysDeptService {
	db := newDB()
	return &SysDeptService{
		db:       db,
		deptRepo: repos.NewDeptRepo(db),
		roleRepo: repos.NewRoleRepo(db),
	}
}

// SelectDeptList 查询部门管理数据（对应 selectDeptList，@DataScope(deptAlias="d")）
func (s *SysDeptService) SelectDeptList(dept *models.SysDept, loginUser *models.SysUser) ([]models.SysDept, error) {
	dataScope := buildDataScope(loginUser, "d", "")
	return s.deptRepo.SelectDeptList(dept, dataScope)
}

// SelectDeptTreeList 查询部门树结构信息（对应 selectDeptTreeList，内部经 selectDeptList 应用数据权限）
func (s *SysDeptService) SelectDeptTreeList(dept *models.SysDept, loginUser *models.SysUser) ([]entities.TreeSelect, error) {
	depts, err := s.SelectDeptList(dept, loginUser)
	if err != nil {
		return nil, err
	}
	return s.BuildDeptTreeSelect(depts), nil
}

// BuildDeptTree 构建前端所需要树结构（对应 buildDeptTree）
func (s *SysDeptService) BuildDeptTree(depts []models.SysDept) []models.SysDept {
	var returnList []models.SysDept
	// 临时容器：已存在的部门ID集合
	tempMap := map[int64]bool{}
	for _, dept := range depts {
		tempMap[dept.DeptId] = true
	}
	for i := range depts {
		// 如果是顶级节点, 遍历该父节点的所有子节点
		if !tempMap[depts[i].ParentId] {
			s.recursionFn(depts, &depts[i])
			returnList = append(returnList, depts[i])
		}
	}
	if len(returnList) == 0 {
		returnList = depts
	}
	return returnList
}

// BuildDeptTreeSelect 构建前端所需要下拉树结构（对应 buildDeptTreeSelect）
func (s *SysDeptService) BuildDeptTreeSelect(depts []models.SysDept) []entities.TreeSelect {
	deptTrees := s.BuildDeptTree(depts)
	return s.deptsToTreeSelect(deptTrees)
}

// deptsToTreeSelect 部门列表转下拉树结构（对应 TreeSelect(SysDept) 构造）
func (s *SysDeptService) deptsToTreeSelect(depts []models.SysDept) []entities.TreeSelect {
	if len(depts) == 0 {
		return nil
	}
	trees := make([]entities.TreeSelect, 0, len(depts))
	for _, dept := range depts {
		trees = append(trees, entities.TreeSelect{
			Id:       dept.DeptId,
			Label:    dept.DeptName,
			Children: s.deptsToTreeSelect(dept.Children),
		})
	}
	return trees
}

// SelectDeptListByRoleId 根据角色ID查询部门树信息（对应 selectDeptListByRoleId）
func (s *SysDeptService) SelectDeptListByRoleId(roleId int64) ([]int64, error) {
	role, err := s.roleRepo.SelectRoleById(roleId)
	if err != nil {
		return nil, err
	}
	deptCheckStrictly := role != nil && role.DeptCheckStrictly
	return s.deptRepo.SelectDeptListByRoleId(roleId, deptCheckStrictly)
}

// SelectDeptById 根据部门ID查询信息（对应 selectDeptById）
func (s *SysDeptService) SelectDeptById(deptId int64) (*models.SysDept, error) {
	return s.deptRepo.SelectDeptById(deptId)
}

// SelectNormalChildrenDeptById 根据ID查询所有子部门数量（对应 selectNormalChildrenDeptById）
func (s *SysDeptService) SelectNormalChildrenDeptById(deptId int64) (int, error) {
	return s.deptRepo.SelectNormalChildrenDeptById(deptId)
}

// HasChildByDeptId 是否存在子节点（对应 hasChildByDeptId）
func (s *SysDeptService) HasChildByDeptId(deptId int64) bool {
	return s.deptRepo.HasChildByDeptId(deptId)
}

// CheckDeptExistUser 查询部门是否存在用户（对应 checkDeptExistUser）
func (s *SysDeptService) CheckDeptExistUser(deptId int64) bool {
	return s.deptRepo.CheckDeptExistUser(deptId)
}

// CheckDeptNameUnique 校验部门名称是否唯一（对应 checkDeptNameUnique）
func (s *SysDeptService) CheckDeptNameUnique(dept *models.SysDept) bool {
	deptId := dept.DeptId
	if deptId == 0 {
		deptId = -1
	}
	info := s.deptRepo.CheckDeptNameUnique(dept.DeptName, dept.ParentId)
	if info != nil && info.DeptId != deptId {
		return false
	}
	return true
}

// CheckDeptDataScope 校验部门是否有数据权限（对应 checkDeptDataScope）
func (s *SysDeptService) CheckDeptDataScope(deptId int64, loginUser *models.SysUser) {
	if !loginUser.IsAdmin() && deptId != 0 {
		depts, err := s.SelectDeptList(&models.SysDept{DeptId: deptId}, loginUser)
		if err == nil && len(depts) == 0 {
			panic(exception.NewBizError("没有权限访问部门数据！"))
		}
	}
}

// InsertDept 新增保存部门信息（对应 insertDept）
func (s *SysDeptService) InsertDept(dept *models.SysDept) (int64, error) {
	info, err := s.deptRepo.SelectDeptById(dept.ParentId)
	if err != nil {
		return 0, err
	}
	// 如果父节点不为正常状态,则不允许新增子节点
	if info == nil || info.Status != deptStatusNormal {
		panic(exception.NewBizError("部门停用，不允许新增"))
	}
	dept.Ancestors = info.Ancestors + "," + strconv.FormatInt(dept.ParentId, 10)
	return s.deptRepo.InsertDept(dept)
}

// UpdateDept 修改保存部门信息（对应 updateDept，含子部门祖级更新与上级部门状态联动）
func (s *SysDeptService) UpdateDept(dept *models.SysDept) (int64, error) {
	var result int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		deptRepo := repos.NewDeptRepo(tx)
		newParentDept, _ := deptRepo.SelectDeptById(dept.ParentId)
		oldDept, _ := deptRepo.SelectDeptById(dept.DeptId)
		if newParentDept != nil && oldDept != nil {
			newAncestors := newParentDept.Ancestors + "," + strconv.FormatInt(newParentDept.DeptId, 10)
			oldAncestors := oldDept.Ancestors
			dept.Ancestors = newAncestors
			if err := s.updateDeptChildren(deptRepo, dept.DeptId, newAncestors, oldAncestors); err != nil {
				return err
			}
		}
		r, err := deptRepo.UpdateDept(dept)
		if err != nil {
			return err
		}
		result = r
		if dept.Status == deptStatusNormal && dept.Ancestors != "" && dept.Ancestors != "0" {
			// 如果该部门是启用状态，则启用该部门的所有上级部门
			s.updateParentDeptStatusNormal(deptRepo, dept)
		}
		return nil
	})
	return result, err
}

// updateParentDeptStatusNormal 修改该部门的父级部门状态（对应 updateParentDeptStatusNormal）
func (s *SysDeptService) updateParentDeptStatusNormal(deptRepo *repos.DeptRepo, dept *models.SysDept) {
	ancestors := dept.Ancestors
	var deptIds []int64
	for _, part := range strings.Split(ancestors, ",") {
		if part == "" {
			continue
		}
		if id, err := strconv.ParseInt(part, 10, 64); err == nil {
			deptIds = append(deptIds, id)
		}
	}
	_ = deptRepo.UpdateDeptStatusNormal(deptIds)
}

// updateDeptChildren 修改子元素关系（对应 updateDeptChildren）
func (s *SysDeptService) updateDeptChildren(deptRepo *repos.DeptRepo, deptId int64, newAncestors, oldAncestors string) error {
	children, err := deptRepo.SelectChildrenDeptById(deptId)
	if err != nil {
		return err
	}
	for i := range children {
		children[i].Ancestors = strings.Replace(children[i].Ancestors, oldAncestors, newAncestors, 1)
	}
	if len(children) > 0 {
		return deptRepo.UpdateDeptChildren(children)
	}
	return nil
}

// UpdateDeptSort 保存部门排序（对应 updateDeptSort，事务）
func (s *SysDeptService) UpdateDeptSort(deptIds, orderNums []string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		deptRepo := repos.NewDeptRepo(tx)
		for i := range deptIds {
			deptId, err := strconv.ParseInt(deptIds[i], 10, 64)
			if err != nil {
				panic(exception.NewBizError("保存排序异常，请联系管理员"))
			}
			orderNum, err := strconv.Atoi(orderNums[i])
			if err != nil {
				panic(exception.NewBizError("保存排序异常，请联系管理员"))
			}
			if err := deptRepo.UpdateDeptSort(deptId, orderNum); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteDeptById 删除部门管理信息（对应 deleteDeptById）
func (s *SysDeptService) DeleteDeptById(deptId int64) (int64, error) {
	return s.deptRepo.DeleteDeptById(deptId)
}

// recursionFn 递归列表（对应 SysDeptServiceImpl.recursionFn）
func (s *SysDeptService) recursionFn(list []models.SysDept, t *models.SysDept) {
	// 得到子节点列表
	childList := s.getChildList(list, t)
	t.Children = childList
	for i := range childList {
		if s.hasChild(list, &childList[i]) {
			s.recursionFn(list, &childList[i])
		}
	}
}

// getChildList 得到子节点列表（对应 getChildList）
func (s *SysDeptService) getChildList(list []models.SysDept, t *models.SysDept) []models.SysDept {
	var tlist []models.SysDept
	for i := range list {
		if list[i].ParentId == t.DeptId {
			tlist = append(tlist, list[i])
		}
	}
	return tlist
}

// hasChild 判断是否有子节点（对应 hasChild）
func (s *SysDeptService) hasChild(list []models.SysDept, t *models.SysDept) bool {
	return len(s.getChildList(list, t)) > 0
}

// ValidateDept 部门字段校验（对应 SysDept 上的 Bean Validation 注解）
func (s *SysDeptService) ValidateDept(dept *models.SysDept) {
	if dept.DeptName == "" {
		panic(exception.NewBizError("部门名称不能为空"))
	}
	if utf8Len(dept.DeptName) > 30 {
		panic(exception.NewBizError("部门名称长度不能超过30个字符"))
	}
	if utf8Len(dept.Phone) > 11 {
		panic(exception.NewBizError("联系电话长度不能超过11个字符"))
	}
	if dept.Email != "" && !text.EmailValid(dept.Email) {
		panic(exception.NewBizError("邮箱格式不正确"))
	}
	if utf8Len(dept.Email) > 50 {
		panic(exception.NewBizError("邮箱长度不能超过50个字符"))
	}
}
