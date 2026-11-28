// Package services 业务逻辑层。
// 本文件对应 Java 版 com.ruoyi.system.service.impl.SysRoleServiceImpl。
package services

import (
	"fmt"

	"gorm.io/gorm"

	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// SysRoleService 角色业务（对应 SysRoleServiceImpl）
type SysRoleService struct {
	db       *gorm.DB
	roleRepo *repos.RoleRepo
	userRepo *repos.UserRepo
}

// NewSysRoleService 构造
func NewSysRoleService() *SysRoleService {
	db := newDB()
	return &SysRoleService{
		db:       db,
		roleRepo: repos.NewRoleRepo(db),
		userRepo: repos.NewUserRepo(db),
	}
}

// SelectRoleList 根据条件分页查询角色数据（对应 selectRoleList，@DataScope(deptAlias="d")）
// loginUser 为当前登录用户；pd 为 nil 时不分页
func (s *SysRoleService) SelectRoleList(role *models.SysRole, loginUser *models.SysUser, pd *page.Domain) ([]models.SysRole, int64, error) {
	dataScope := buildDataScope(loginUser, "d", "")
	return s.roleRepo.SelectRoleList(role, dataScope, pd)
}

// SelectRolePermissionByUserId 根据用户ID查询角色（对应 selectRolePermissionByUserId）
func (s *SysRoleService) SelectRolePermissionByUserId(userId int64) ([]models.SysRole, error) {
	return s.roleRepo.SelectRolePermissionByUserId(userId)
}

// SelectRolesByUserId 根据用户ID查询角色并标记（对应 selectRolesByUserId）
// 返回全量角色（当前登录用户数据权限范围内），用户已拥有的角色 flag=true
func (s *SysRoleService) SelectRolesByUserId(userId int64, loginUser *models.SysUser) ([]models.SysRole, error) {
	userRoles, err := s.roleRepo.SelectRolePermissionByUserId(userId)
	if err != nil {
		return nil, err
	}
	roles, err := s.SelectRoleAll(loginUser)
	if err != nil {
		return nil, err
	}
	for i := range roles {
		for _, userRole := range userRoles {
			if roles[i].RoleId == userRole.RoleId {
				roles[i].Flag = true
				break
			}
		}
	}
	return roles, nil
}

// SelectRoleAll 查询所有角色（对应 selectRoleAll，经 selectRoleList 应用当前用户数据权限）
func (s *SysRoleService) SelectRoleAll(loginUser *models.SysUser) ([]models.SysRole, error) {
	roles, _, err := s.SelectRoleList(&models.SysRole{}, loginUser, nil)
	return roles, err
}

// SelectRoleListByUserId 根据用户ID获取角色选择框列表（对应 selectRoleListByUserId）
func (s *SysRoleService) SelectRoleListByUserId(userId int64) ([]int64, error) {
	return s.roleRepo.SelectRoleListByUserId(userId)
}

// SelectRoleById 通过角色ID查询角色（对应 selectRoleById）
func (s *SysRoleService) SelectRoleById(roleId int64) (*models.SysRole, error) {
	return s.roleRepo.SelectRoleById(roleId)
}

// CheckRoleNameUnique 校验角色名称是否唯一（对应 checkRoleNameUnique）
func (s *SysRoleService) CheckRoleNameUnique(role *models.SysRole) bool {
	roleId := role.RoleId
	if roleId == 0 {
		roleId = -1
	}
	info := s.roleRepo.CheckRoleNameUnique(role.RoleName)
	if info != nil && info.RoleId != roleId {
		return false
	}
	return true
}

// CheckRoleKeyUnique 校验角色权限字符是否唯一（对应 checkRoleKeyUnique）
func (s *SysRoleService) CheckRoleKeyUnique(role *models.SysRole) bool {
	roleId := role.RoleId
	if roleId == 0 {
		roleId = -1
	}
	info := s.roleRepo.CheckRoleKeyUnique(role.RoleKey)
	if info != nil && info.RoleId != roleId {
		return false
	}
	return true
}

// CheckRoleAllowed 校验角色是否允许操作（对应 checkRoleAllowed）
func (s *SysRoleService) CheckRoleAllowed(role *models.SysRole) {
	if role.RoleId != 0 && role.IsAdmin() {
		panic(exception.NewBizError("不允许操作超级管理员角色"))
	}
}

// CheckRoleDataScope 校验角色是否有数据权限（对应 checkRoleDataScope）
func (s *SysRoleService) CheckRoleDataScope(roleIds []int64, loginUser *models.SysUser) {
	if !loginUser.IsAdmin() {
		for _, roleId := range roleIds {
			roles, _, _ := s.SelectRoleList(&models.SysRole{RoleId: roleId}, loginUser, nil)
			if len(roles) == 0 {
				panic(exception.NewBizError("没有权限访问角色数据！"))
			}
		}
	}
}

// CountUserRoleByRoleId 通过角色ID查询角色使用数量（对应 countUserRoleByRoleId）
func (s *SysRoleService) CountUserRoleByRoleId(roleId int64) int {
	return s.userRepo.CountUserRoleByRoleId(roleId)
}

// ValidateRole 角色字段校验（对应 SysRole 上的 Bean Validation 注解）
func (s *SysRoleService) ValidateRole(role *models.SysRole) {
	if role.RoleName == "" {
		panic(exception.NewBizError("角色名称不能为空"))
	}
	if utf8Len(role.RoleName) > 30 {
		panic(exception.NewBizError("角色名称长度不能超过30个字符"))
	}
	if role.RoleKey == "" {
		panic(exception.NewBizError("权限字符不能为空"))
	}
	if utf8Len(role.RoleKey) > 100 {
		panic(exception.NewBizError("权限字符长度不能超过100个字符"))
	}
}

// InsertRole 新增保存角色信息（对应 insertRole，事务）
func (s *SysRoleService) InsertRole(role *models.SysRole) (int64, error) {
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		roleRepo := repos.NewRoleRepo(tx)
		// 新增角色信息
		if _, err := roleRepo.InsertRole(role); err != nil {
			return err
		}
		r, err := s.insertRoleMenu(roleRepo, role)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// UpdateRole 修改保存角色信息（对应 updateRole，事务）
func (s *SysRoleService) UpdateRole(role *models.SysRole) (int64, error) {
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		roleRepo := repos.NewRoleRepo(tx)
		// 修改角色信息
		if _, err := roleRepo.UpdateRole(role); err != nil {
			return err
		}
		// 删除角色与菜单关联
		if err := roleRepo.DeleteRoleMenuByRoleId(role.RoleId); err != nil {
			return err
		}
		r, err := s.insertRoleMenu(roleRepo, role)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// UpdateRoleStatus 修改角色状态（对应 updateRoleStatus）
func (s *SysRoleService) UpdateRoleStatus(role *models.SysRole) (int64, error) {
	// 请求体只带 roleId/status：先合并原排序与父子联动配置，
	// 避免 Java 动态 SQL 中 null 不更新的字段被清零
	if err := s.mergeRoleConfig(role); err != nil {
		return 0, err
	}
	return s.roleRepo.UpdateRole(role)
}

// mergeRoleConfig 补齐部分更新（状态/数据权限）时缺失的角色配置字段
func (s *SysRoleService) mergeRoleConfig(role *models.SysRole) error {
	existing, err := s.roleRepo.SelectRoleById(role.RoleId)
	if err != nil || existing == nil {
		return err
	}
	role.RoleSort = existing.RoleSort
	role.MenuCheckStrictly = existing.MenuCheckStrictly
	role.DeptCheckStrictly = existing.DeptCheckStrictly
	return nil
}

// AuthDataScope 修改数据权限信息（对应 authDataScope，事务）
func (s *SysRoleService) AuthDataScope(role *models.SysRole) (int64, error) {
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		roleRepo := repos.NewRoleRepo(tx)
		// 部分更新：保留原排序与父子联动配置
		existing, err := roleRepo.SelectRoleById(role.RoleId)
		if err != nil {
			return err
		}
		if existing != nil {
			role.RoleSort = existing.RoleSort
			role.MenuCheckStrictly = existing.MenuCheckStrictly
			role.DeptCheckStrictly = existing.DeptCheckStrictly
		}
		// 修改角色信息
		if _, err := roleRepo.UpdateRole(role); err != nil {
			return err
		}
		// 删除角色与部门关联
		if err := roleRepo.DeleteRoleDeptByRoleId(role.RoleId); err != nil {
			return err
		}
		// 新增角色和部门信息（数据权限）
		r, err := s.insertRoleDept(roleRepo, role)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// insertRoleMenu 新增角色菜单信息（对应 insertRoleMenu）
func (s *SysRoleService) insertRoleMenu(roleRepo *repos.RoleRepo, role *models.SysRole) (int64, error) {
	rows := int64(1)
	if len(role.MenuIds) > 0 {
		r, err := roleRepo.BatchRoleMenu(role.RoleId, role.MenuIds)
		if err != nil {
			return 0, err
		}
		rows = r
	}
	return rows, nil
}

// insertRoleDept 新增角色部门信息(数据权限)（对应 insertRoleDept）
func (s *SysRoleService) insertRoleDept(roleRepo *repos.RoleRepo, role *models.SysRole) (int64, error) {
	rows := int64(1)
	if len(role.DeptIds) > 0 {
		r, err := roleRepo.BatchRoleDept(role.RoleId, role.DeptIds)
		if err != nil {
			return 0, err
		}
		rows = r
	}
	return rows, nil
}

// DeleteRoleById 通过角色ID删除角色（对应 deleteRoleById，事务）
func (s *SysRoleService) DeleteRoleById(roleId int64) (int64, error) {
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		roleRepo := repos.NewRoleRepo(tx)
		// 删除角色与菜单关联
		if err := roleRepo.DeleteRoleMenuByRoleId(roleId); err != nil {
			return err
		}
		// 删除角色与部门关联
		if err := roleRepo.DeleteRoleDeptByRoleId(roleId); err != nil {
			return err
		}
		r, err := roleRepo.DeleteRoleById(roleId)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// DeleteRoleByIds 批量删除角色信息（对应 deleteRoleByIds，事务）
func (s *SysRoleService) DeleteRoleByIds(roleIds []int64, loginUser *models.SysUser) (int64, error) {
	for _, roleId := range roleIds {
		s.CheckRoleAllowed(&models.SysRole{RoleId: roleId})
		s.CheckRoleDataScope([]int64{roleId}, loginUser)
		role, _ := s.SelectRoleById(roleId)
		if s.CountUserRoleByRoleId(roleId) > 0 {
			roleName := ""
			if role != nil {
				roleName = role.RoleName
			}
			panic(exception.NewBizError(fmt.Sprintf("%s已分配,不能删除", roleName)))
		}
	}
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		roleRepo := repos.NewRoleRepo(tx)
		// 删除角色与菜单关联
		if err := roleRepo.DeleteRoleMenu(roleIds); err != nil {
			return err
		}
		// 删除角色与部门关联
		if err := roleRepo.DeleteRoleDept(roleIds); err != nil {
			return err
		}
		r, err := roleRepo.DeleteRoleByIds(roleIds)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// DeleteAuthUser 取消授权用户角色（对应 deleteAuthUser）
func (s *SysRoleService) DeleteAuthUser(userId, roleId int64) (int64, error) {
	return s.userRepo.DeleteUserRoleInfo(userId, roleId)
}

// DeleteAuthUsers 批量取消授权用户角色（对应 deleteAuthUsers）
func (s *SysRoleService) DeleteAuthUsers(roleId int64, userIds []int64) (int64, error) {
	return s.userRepo.DeleteUserRoleInfos(roleId, userIds)
}

// InsertAuthUsers 批量选择授权用户角色（对应 insertAuthUsers）
func (s *SysRoleService) InsertAuthUsers(roleId int64, userIds []int64) (int64, error) {
	return s.userRepo.BatchAuthUsers(roleId, userIds)
}

// ---------------- 导出转换（对应 @Excel 注解与 readConverterExp 字典转换） ----------------

// 角色数据范围/状态字典转换（对应 @Excel readConverterExp）
var (
	dataScopeExportMap = map[string]string{
		"1": "所有数据权限",
		"2": "自定义数据权限",
		"3": "本部门数据权限",
		"4": "本部门及以下数据权限",
		"5": "仅本人数据权限",
	}
	roleStatusExportMap = map[string]string{"0": "正常", "1": "停用"}
)

// convertDataScope 数据范围字典转换（导出）
func convertDataScope(dataScope string) string {
	if v, ok := dataScopeExportMap[dataScope]; ok {
		return v
	}
	return dataScope
}

// RoleExportRow 角色导出行（对应 SysRole 的 @Excel 导出列，含字典转换）
type RoleExportRow struct {
	RoleId    int64  `excel:"角色序号"`
	RoleName  string `excel:"角色名称"`
	RoleKey   string `excel:"角色权限"`
	RoleSort  int    `excel:"角色排序"`
	DataScope string `excel:"数据范围"`
	Status    string `excel:"角色状态"`
}

// BuildRoleExportRows 构建角色导出数据（对应 ExcelUtil.exportExcel 的数据转换）
func (s *SysRoleService) BuildRoleExportRows(list []models.SysRole) []RoleExportRow {
	rows := make([]RoleExportRow, 0, len(list))
	for _, role := range list {
		status := role.Status
		if v, ok := roleStatusExportMap[status]; ok {
			status = v
		}
		rows = append(rows, RoleExportRow{
			RoleId:    role.RoleId,
			RoleName:  role.RoleName,
			RoleKey:   role.RoleKey,
			RoleSort:  role.RoleSort,
			DataScope: convertDataScope(role.DataScope),
			Status:    status,
		})
	}
	return rows
}
