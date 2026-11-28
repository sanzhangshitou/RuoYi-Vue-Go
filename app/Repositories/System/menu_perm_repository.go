package repositories

import (
	"strings"

	"gorm.io/gorm"
)

// MenuPermRepo 菜单权限仓储（登录权限相关查询，对应 SysMenuMapper/SysRoleMapper 权限部分）
type MenuPermRepo struct {
	db *gorm.DB
}

// NewMenuPermRepo 构造
func NewMenuPermRepo(db *gorm.DB) *MenuPermRepo { return &MenuPermRepo{db: db} }

// SelectMenuPermsByUserId 根据用户ID查询权限（对应 selectMenuPermsByUserId）
func (r *MenuPermRepo) SelectMenuPermsByUserId(userId int64) []string {
	var perms []string
	r.db.Raw(`select distinct m.perms
		from sys_menu m
		left join sys_role_menu rm on m.menu_id = rm.menu_id
		left join sys_user_role ur on rm.role_id = ur.role_id
		left join sys_role r on r.role_id = ur.role_id
		where m.status = '0' and r.status = '0' and ur.user_id = ?`, userId).Scan(&perms)
	return perms
}

// SelectMenuPermsByRoleId 根据角色ID查询权限（对应 selectMenuPermsByRoleId）
func (r *MenuPermRepo) SelectMenuPermsByRoleId(roleId int64) []string {
	var perms []string
	r.db.Raw(`select distinct m.perms
		from sys_menu m
		left join sys_role_menu rm on m.menu_id = rm.menu_id
		where m.status = '0' and rm.role_id = ?`, roleId).Scan(&perms)
	return perms
}

// SelectRolePermissionByUserId 根据用户ID查询角色 key（对应 selectRolePermissionByUserId，逗号拆分）
func (r *MenuPermRepo) SelectRolePermissionByUserId(userId int64) []string {
	var roleKeys []string
	r.db.Raw(`select distinct r.role_key
		from sys_role r
		left join sys_user_role ur on ur.role_id = r.role_id
		left join sys_user u on u.user_id = ur.user_id
		left join sys_dept d on u.dept_id = d.dept_id
		WHERE r.del_flag = '0' and ur.user_id = ?`, userId).Scan(&roleKeys)
	// role_key 可能逗号分隔多个
	var result []string
	for _, keys := range roleKeys {
		for _, k := range strings.Split(keys, ",") {
			if k = strings.TrimSpace(k); k != "" {
				result = append(result, k)
			}
		}
	}
	return result
}
