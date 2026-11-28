// Package repositories 数据访问层。
// 对应 Java 版 SysRoleMapper.xml + SysRoleMenuMapper.xml + SysRoleDeptMapper.xml。
package repositories

import (
	"strings"

	"gorm.io/gorm"

	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
)

// RoleRepo 角色仓储
type RoleRepo struct {
	db *gorm.DB
}

// NewRoleRepo 构造
func NewRoleRepo(db *gorm.DB) *RoleRepo { return &RoleRepo{db: db} }

const selectRoleVo = `select distinct r.role_id, r.role_name, r.role_key, r.role_sort, r.data_scope, r.menu_check_strictly, r.dept_check_strictly,
		r.status, r.del_flag, r.create_time, r.remark
		from sys_role r
		left join sys_user_role ur on ur.role_id = r.role_id
		left join sys_user u on u.user_id = ur.user_id
		left join sys_dept d on u.dept_id = d.dept_id`

// SelectRoleList 根据条件分页查询角色列表（对应 selectRoleList）
// dataScope 为数据权限 SQL 片段（对应 ${params.dataScope}）；pd 为 nil 时不分页
func (r *RoleRepo) SelectRoleList(q *models.SysRole, dataScope string, pd *page.Domain) ([]models.SysRole, int64, error) {
	sql := selectRoleVo + " where r.del_flag = '0'"
	args := []any{}
	if q.RoleId != 0 {
		sql += " and r.role_id = ?"
		args = append(args, q.RoleId)
	}
	if q.RoleName != "" {
		sql += " and r.role_name like concat('%', ?, '%')"
		args = append(args, q.RoleName)
	}
	if q.Status != "" {
		sql += " and r.status = ?"
		args = append(args, q.Status)
	}
	if q.RoleKey != "" {
		sql += " and r.role_key like concat('%', ?, '%')"
		args = append(args, q.RoleKey)
	}
	if beginTime := paramOf(q.Params, "beginTime"); beginTime != "" {
		sql += " and date_format(r.create_time,'%Y%m%d') >= date_format(?,'%Y%m%d')"
		args = append(args, beginTime)
	}
	if endTime := paramOf(q.Params, "endTime"); endTime != "" {
		sql += " and date_format(r.create_time,'%Y%m%d') <= date_format(?,'%Y%m%d')"
		args = append(args, endTime)
	}
	// 数据范围过滤
	sql += dataScope

	var roles []models.SysRole
	total, err := listQuery(r.db, &roles, sql, args, "order by r.role_sort", pd)
	return roles, total, err
}

// SelectRolePermissionByUserId 根据用户ID查询角色（对应 selectRolePermissionByUserId）
func (r *RoleRepo) SelectRolePermissionByUserId(userId int64) ([]models.SysRole, error) {
	var roles []models.SysRole
	err := r.db.Raw(selectRoleVo+" where r.del_flag = '0' and ur.user_id = ?", userId).Scan(&roles).Error
	return roles, err
}

// SelectRoleListByUserId 根据用户ID获取角色选择框列表（对应 selectRoleListByUserId）
func (r *RoleRepo) SelectRoleListByUserId(userId int64) ([]int64, error) {
	var roleIds []int64
	err := r.db.Raw(`select r.role_id
		from sys_role r
		left join sys_user_role ur on ur.role_id = r.role_id
		left join sys_user u on u.user_id = ur.user_id
		where u.user_id = ?`, userId).Scan(&roleIds).Error
	return roleIds, err
}

// SelectRoleById 通过角色ID查询角色（对应 selectRoleById）
func (r *RoleRepo) SelectRoleById(roleId int64) (*models.SysRole, error) {
	var role models.SysRole
	err := r.db.Raw(selectRoleVo+" where r.role_id = ?", roleId).Scan(&role).Error
	if err != nil {
		return nil, err
	}
	if role.RoleId == 0 {
		return nil, nil
	}
	return &role, nil
}

// SelectRolesByUserName 根据用户名查询角色（对应 selectRolesByUserName）
func (r *RoleRepo) SelectRolesByUserName(userName string) ([]models.SysRole, error) {
	var roles []models.SysRole
	err := r.db.Raw(selectRoleVo+" where r.del_flag = '0' and u.user_name = ?", userName).Scan(&roles).Error
	return roles, err
}

// CheckRoleNameUnique 校验角色名称是否唯一（对应 checkRoleNameUnique）
func (r *RoleRepo) CheckRoleNameUnique(roleName string) *models.SysRole {
	var role models.SysRole
	r.db.Raw(selectRoleVo+" where r.role_name = ? and r.del_flag = '0' limit 1", roleName).Scan(&role)
	if role.RoleId == 0 {
		return nil
	}
	return &role
}

// CheckRoleKeyUnique 校验角色权限字符是否唯一（对应 checkRoleKeyUnique）
func (r *RoleRepo) CheckRoleKeyUnique(roleKey string) *models.SysRole {
	var role models.SysRole
	r.db.Raw(selectRoleVo+" where r.role_key = ? and r.del_flag = '0' limit 1", roleKey).Scan(&role)
	if role.RoleId == 0 {
		return nil
	}
	return &role
}

// InsertRole 新增角色（对应 insertRole，动态列插入并回填自增主键）
func (r *RoleRepo) InsertRole(role *models.SysRole) (int64, error) {
	cols := []string{}
	vals := []any{}
	if role.RoleId != 0 {
		cols = append(cols, "role_id")
		vals = append(vals, role.RoleId)
	}
	if role.RoleName != "" {
		cols = append(cols, "role_name")
		vals = append(vals, role.RoleName)
	}
	if role.RoleKey != "" {
		cols = append(cols, "role_key")
		vals = append(vals, role.RoleKey)
	}
	cols = append(cols, "role_sort")
	vals = append(vals, role.RoleSort)
	if role.DataScope != "" {
		cols = append(cols, "data_scope")
		vals = append(vals, role.DataScope)
	}
	cols = append(cols, "menu_check_strictly")
	vals = append(vals, role.MenuCheckStrictly)
	cols = append(cols, "dept_check_strictly")
	vals = append(vals, role.DeptCheckStrictly)
	if role.Status != "" {
		cols = append(cols, "status")
		vals = append(vals, role.Status)
	}
	if role.Remark != "" {
		cols = append(cols, "remark")
		vals = append(vals, role.Remark)
	}
	if role.CreateBy != "" {
		cols = append(cols, "create_by")
		vals = append(vals, role.CreateBy)
	}
	cols = append(cols, "create_time")

	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(vals)), ", ")
	sql := "insert into sys_role(" + strings.Join(cols, ", ") + ") values (" + placeholders + ", sysdate())"
	if err := r.db.Exec(sql, vals...).Error; err != nil {
		return 0, err
	}
	// 回填自增主键（对应 useGeneratedKeys，事务内同连接有效）
	r.db.Raw("select last_insert_id()").Scan(&role.RoleId)
	return 1, nil
}

// UpdateRole 修改角色（对应 updateRole，动态 set）
func (r *RoleRepo) UpdateRole(role *models.SysRole) (int64, error) {
	sets := []string{}
	args := []any{}
	if role.RoleName != "" {
		sets = append(sets, "role_name = ?")
		args = append(args, role.RoleName)
	}
	if role.RoleKey != "" {
		sets = append(sets, "role_key = ?")
		args = append(args, role.RoleKey)
	}
	sets = append(sets, "role_sort = ?")
	args = append(args, role.RoleSort)
	if role.DataScope != "" {
		sets = append(sets, "data_scope = ?")
		args = append(args, role.DataScope)
	}
	sets = append(sets, "menu_check_strictly = ?")
	args = append(args, role.MenuCheckStrictly)
	sets = append(sets, "dept_check_strictly = ?")
	args = append(args, role.DeptCheckStrictly)
	if role.Status != "" {
		sets = append(sets, "status = ?")
		args = append(args, role.Status)
	}
	if role.Remark != "" {
		sets = append(sets, "remark = ?")
		args = append(args, role.Remark)
	}
	if role.UpdateBy != "" {
		sets = append(sets, "update_by = ?")
		args = append(args, role.UpdateBy)
	}
	if len(sets) == 0 {
		return 0, nil
	}
	sets = append(sets, "update_time = sysdate()")
	sql := "update sys_role set " + strings.Join(sets, ", ") + " where role_id = ?"
	args = append(args, role.RoleId)
	res := r.db.Exec(sql, args...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// DeleteRoleById 通过角色ID删除角色（对应 deleteRoleById，逻辑删除）
func (r *RoleRepo) DeleteRoleById(roleId int64) (int64, error) {
	res := r.db.Exec("update sys_role set del_flag = '2' where role_id = ?", roleId)
	return res.RowsAffected, res.Error
}

// DeleteRoleByIds 批量删除角色（对应 deleteRoleByIds，逻辑删除）
func (r *RoleRepo) DeleteRoleByIds(roleIds []int64) (int64, error) {
	if len(roleIds) == 0 {
		return 0, nil
	}
	res := r.db.Exec("update sys_role set del_flag = '2' where role_id in ("+placeholders(len(roleIds))+")", int64s(roleIds)...)
	return res.RowsAffected, res.Error
}

// ---------------- sys_role_menu 关联（对应 SysRoleMenuMapper.xml ----------------

// CheckMenuExistRole 查询菜单使用数量（对应 checkMenuExistRole，true 表示已分配角色）
func (r *RoleRepo) CheckMenuExistRole(menuId int64) bool {
	var count int
	r.db.Raw("select count(1) from sys_role_menu where menu_id = ?", menuId).Scan(&count)
	return count > 0
}

// DeleteRoleMenuByRoleId 通过角色ID删除角色菜单关联（对应 deleteRoleMenuByRoleId）
func (r *RoleRepo) DeleteRoleMenuByRoleId(roleId int64) error {
	return r.db.Exec("delete from sys_role_menu where role_id = ?", roleId).Error
}

// DeleteRoleMenu 批量删除角色菜单关联（对应 deleteRoleMenu）
func (r *RoleRepo) DeleteRoleMenu(roleIds []int64) error {
	if len(roleIds) == 0 {
		return nil
	}
	return r.db.Exec("delete from sys_role_menu where role_id in ("+placeholders(len(roleIds))+")", int64s(roleIds)...).Error
}

// BatchRoleMenu 批量新增角色菜单关联（对应 batchRoleMenu）
func (r *RoleRepo) BatchRoleMenu(roleId int64, menuIds []int64) (int64, error) {
	if len(menuIds) == 0 {
		return 0, nil
	}
	values := make([]string, 0, len(menuIds))
	args := make([]any, 0, len(menuIds)*2)
	for _, menuId := range menuIds {
		values = append(values, "(?, ?)")
		args = append(args, roleId, menuId)
	}
	res := r.db.Exec("insert into sys_role_menu(role_id, menu_id) values "+strings.Join(values, ", "), args...)
	return res.RowsAffected, res.Error
}

// ---------------- sys_role_dept 关联（对应 SysRoleDeptMapper.xml ----------------

// DeleteRoleDeptByRoleId 通过角色ID删除角色部门关联（对应 deleteRoleDeptByRoleId）
func (r *RoleRepo) DeleteRoleDeptByRoleId(roleId int64) error {
	return r.db.Exec("delete from sys_role_dept where role_id = ?", roleId).Error
}

// DeleteRoleDept 批量删除角色部门关联（对应 deleteRoleDept）
func (r *RoleRepo) DeleteRoleDept(roleIds []int64) error {
	if len(roleIds) == 0 {
		return nil
	}
	return r.db.Exec("delete from sys_role_dept where role_id in ("+placeholders(len(roleIds))+")", int64s(roleIds)...).Error
}

// BatchRoleDept 批量新增角色部门关联（对应 batchRoleDept）
func (r *RoleRepo) BatchRoleDept(roleId int64, deptIds []int64) (int64, error) {
	if len(deptIds) == 0 {
		return 0, nil
	}
	values := make([]string, 0, len(deptIds))
	args := make([]any, 0, len(deptIds)*2)
	for _, deptId := range deptIds {
		values = append(values, "(?, ?)")
		args = append(args, roleId, deptId)
	}
	res := r.db.Exec("insert into sys_role_dept(role_id, dept_id) values "+strings.Join(values, ", "), args...)
	return res.RowsAffected, res.Error
}
