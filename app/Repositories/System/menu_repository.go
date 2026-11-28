package repositories

import (
	"strings"

	"gorm.io/gorm"

	models "ruoyi/app/Models/System"
)

// MenuRepo 菜单仓储（对应 SysMenuMapper）
type MenuRepo struct {
	db *gorm.DB
}

// NewMenuRepo 构造
func NewMenuRepo(db *gorm.DB) *MenuRepo { return &MenuRepo{db: db} }

const selectMenuVo = `select menu_id, menu_name, parent_id, order_num, path, component, query, route_name, is_frame, is_cache, menu_type, visible, status, perms, icon, create_by, create_time, update_by, update_time, remark from sys_menu`

// SelectMenuTreeAll 查询所有菜单（对应 selectMenuTreeAll）
func (r *MenuRepo) SelectMenuTreeAll() ([]models.SysMenu, error) {
	var menus []models.SysMenu
	err := r.db.Raw(selectMenuVo + ` where menu_type in ('M', 'C') and status = 0 order by parent_id, order_num`).Scan(&menus).Error
	return menus, err
}

// SelectMenuTreeByUserId 根据用户ID查询菜单（对应 selectMenuTreeByUserId）
func (r *MenuRepo) SelectMenuTreeByUserId(userId int64) ([]models.SysMenu, error) {
	var menus []models.SysMenu
	err := r.db.Raw(`select distinct m.menu_id, m.menu_name, m.parent_id, m.order_num, m.path, m.component, m.query, m.route_name, m.is_frame, m.is_cache, m.menu_type, m.visible, m.status, m.perms, m.icon
		from sys_menu m
		left join sys_role_menu rm on m.menu_id = rm.menu_id
		left join sys_user_role ur on rm.role_id = ur.role_id
		left join sys_role ro on ur.role_id = ro.role_id
		left join sys_user u on ur.user_id = u.user_id
		where u.user_id = ? and m.menu_type in ('M', 'C') and m.status = 0 and ro.status = 0
		order by m.parent_id, m.order_num`, userId).Scan(&menus).Error
	return menus, err
}

// SelectMenuPermsByUserId / SelectMenuPermsByRoleId 见 menu_perm_repository.go

// SelectMenuList 菜单列表（对应 selectMenuList / selectMenuListByUserId）
// userId 为 1（管理员）时查询全部菜单，否则仅查询该用户权限范围内的菜单
func (r *MenuRepo) SelectMenuList(q *models.SysMenu, userId int64) ([]models.SysMenu, error) {
	sql := selectMenuVo + " where 1=1"
	args := []any{}
	if q.MenuName != "" {
		sql += " and menu_name like concat('%', ?, '%')"
		args = append(args, "%"+q.MenuName+"%")
	}
	if q.Visible != "" {
		sql += " and visible = ?"
		args = append(args, q.Visible)
	}
	if q.Status != "" {
		sql += " and status = ?"
		args = append(args, q.Status)
	}
	if userId != 1 {
		// 数据权限：仅查询用户有权限的菜单（与 Java 一致）
		sql += " and menu_id in (select rm.menu_id from sys_role_menu rm left join sys_user_role ur on ur.role_id = rm.role_id left join sys_role ro on ur.role_id = ro.role_id where ur.user_id = ? and ro.status = 0)"
		args = append(args, userId)
	}
	var menus []models.SysMenu
	sql += " order by parent_id, order_num"
	err := r.db.Raw(sql, args...).Scan(&menus).Error
	return menus, err
}

// SelectMenuById 主键查询
func (r *MenuRepo) SelectMenuById(menuId int64) (*models.SysMenu, error) {
	var m models.SysMenu
	err := r.db.Raw(selectMenuVo+" where menu_id = ?", menuId).Scan(&m).Error
	return &m, err
}

// SelectMenuListByRoleId 根据角色ID查询菜单（对应 selectMenuListByRoleId）
// menuCheckStrictly 为 true 时排除父节点（对应菜单树勾选关联展示）
func (r *MenuRepo) SelectMenuListByRoleId(roleId int64, menuCheckStrictly bool) ([]int64, error) {
	sql := `select m.menu_id
		from sys_menu m
		left join sys_role_menu rm on m.menu_id = rm.menu_id
		where rm.role_id = ?`
	args := []any{roleId}
	if menuCheckStrictly {
		sql += " and m.menu_id not in (select m.parent_id from sys_menu m inner join sys_role_menu rm on m.menu_id = rm.menu_id and rm.role_id = ?)"
		args = append(args, roleId)
	}
	sql += " order by m.parent_id, m.order_num"
	var menuIds []int64
	err := r.db.Raw(sql, args...).Scan(&menuIds).Error
	return menuIds, err
}

// HasChildByMenuId 是否存在菜单子节点（对应 hasChildByMenuId）
func (r *MenuRepo) HasChildByMenuId(menuId int64) (int, error) {
	var count int
	err := r.db.Raw("select count(1) from sys_menu where parent_id = ?", menuId).Scan(&count).Error
	return count, err
}

// CheckMenuNameUnique 校验菜单名称是否唯一（对应 checkMenuNameUnique）
func (r *MenuRepo) CheckMenuNameUnique(menuName string, parentId int64) *models.SysMenu {
	var m models.SysMenu
	r.db.Raw(selectMenuVo+" where menu_name = ? and parent_id = ? limit 1", menuName, parentId).Scan(&m)
	if m.MenuId == 0 {
		return nil
	}
	return &m
}

// SelectMenusByPathOrRouteName 根据路由地址或路由名称查询菜单（对应 selectMenusByPathOrRouteName）
func (r *MenuRepo) SelectMenusByPathOrRouteName(path, routeName string) ([]models.SysMenu, error) {
	var menus []models.SysMenu
	err := r.db.Raw(selectMenuVo+" where menu_type in ('M', 'C') and (path = ? or path = ? or route_name = ? or route_name = ?)",
		path, routeName, path, routeName).Scan(&menus).Error
	return menus, err
}

// InsertMenu 新增菜单（对应 insertMenu，动态列插入）
func (r *MenuRepo) InsertMenu(menu *models.SysMenu) (int64, error) {
	cols := []string{}
	vals := []any{}
	if menu.MenuId != 0 {
		cols = append(cols, "menu_id")
		vals = append(vals, menu.MenuId)
	}
	if menu.ParentId != 0 {
		cols = append(cols, "parent_id")
		vals = append(vals, menu.ParentId)
	}
	if menu.MenuName != "" {
		cols = append(cols, "menu_name")
		vals = append(vals, menu.MenuName)
	}
	cols = append(cols, "order_num")
	vals = append(vals, menu.OrderNum)
	if menu.Path != "" {
		cols = append(cols, "path")
		vals = append(vals, menu.Path)
	}
	if menu.Component != "" {
		cols = append(cols, "component")
		vals = append(vals, menu.Component)
	}
	if menu.Query != "" {
		cols = append(cols, "`query`")
		vals = append(vals, menu.Query)
	}
	if menu.RouteName != "" {
		cols = append(cols, "route_name")
		vals = append(vals, menu.RouteName)
	}
	if menu.IsFrame != "" {
		cols = append(cols, "is_frame")
		vals = append(vals, menu.IsFrame)
	}
	if menu.IsCache != "" {
		cols = append(cols, "is_cache")
		vals = append(vals, menu.IsCache)
	}
	if menu.MenuType != "" {
		cols = append(cols, "menu_type")
		vals = append(vals, menu.MenuType)
	}
	cols = append(cols, "visible")
	vals = append(vals, menu.Visible)
	cols = append(cols, "status")
	vals = append(vals, menu.Status)
	if menu.Perms != "" {
		cols = append(cols, "perms")
		vals = append(vals, menu.Perms)
	}
	if menu.Icon != "" {
		cols = append(cols, "icon")
		vals = append(vals, menu.Icon)
	}
	if menu.Remark != "" {
		cols = append(cols, "remark")
		vals = append(vals, menu.Remark)
	}
	if menu.CreateBy != "" {
		cols = append(cols, "create_by")
		vals = append(vals, menu.CreateBy)
	}
	cols = append(cols, "create_time")

	placeholders := strings.Repeat("?, ", len(vals))
	if placeholders != "" {
		placeholders = placeholders[:len(placeholders)-2]
	}
	sql := "insert into sys_menu(" + strings.Join(cols, ", ") + ") values (" + placeholders + ", sysdate())"
	res := r.db.Exec(sql, vals...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// UpdateMenu 修改菜单（对应 updateMenu，动态 set）
func (r *MenuRepo) UpdateMenu(menu *models.SysMenu) (int64, error) {
	sets := []string{}
	args := []any{}
	if menu.MenuName != "" {
		sets = append(sets, "menu_name = ?")
		args = append(args, menu.MenuName)
	}
	sets = append(sets, "parent_id = ?")
	args = append(args, menu.ParentId)
	sets = append(sets, "order_num = ?")
	args = append(args, menu.OrderNum)
	if menu.Path != "" {
		sets = append(sets, "path = ?")
		args = append(args, menu.Path)
	}
	sets = append(sets, "component = ?")
	args = append(args, menu.Component)
	sets = append(sets, "`query` = ?")
	args = append(args, menu.Query)
	sets = append(sets, "route_name = ?")
	args = append(args, menu.RouteName)
	if menu.IsFrame != "" {
		sets = append(sets, "is_frame = ?")
		args = append(args, menu.IsFrame)
	}
	if menu.IsCache != "" {
		sets = append(sets, "is_cache = ?")
		args = append(args, menu.IsCache)
	}
	if menu.MenuType != "" {
		sets = append(sets, "menu_type = ?")
		args = append(args, menu.MenuType)
	}
	sets = append(sets, "visible = ?")
	args = append(args, menu.Visible)
	sets = append(sets, "status = ?")
	args = append(args, menu.Status)
	sets = append(sets, "perms = ?")
	args = append(args, menu.Perms)
	if menu.Icon != "" {
		sets = append(sets, "icon = ?")
		args = append(args, menu.Icon)
	}
	if menu.Remark != "" {
		sets = append(sets, "remark = ?")
		args = append(args, menu.Remark)
	}
	if menu.UpdateBy != "" {
		sets = append(sets, "update_by = ?")
		args = append(args, menu.UpdateBy)
	}
	if len(sets) == 0 {
		return 0, nil
	}
	sets = append(sets, "update_time = sysdate()")
	sql := "update sys_menu set " + strings.Join(sets, ", ") + " where menu_id = ?"
	args = append(args, menu.MenuId)
	res := r.db.Exec(sql, args...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// UpdateMenuSort 保存菜单排序（对应 updateMenuSort）
func (r *MenuRepo) UpdateMenuSort(menuId int64, orderNum int) error {
	return r.db.Exec("update sys_menu set order_num = ? where menu_id = ?", orderNum, menuId).Error
}

// DeleteMenuById 删除菜单（对应 deleteMenuById，物理删除）
func (r *MenuRepo) DeleteMenuById(menuId int64) (int64, error) {
	res := r.db.Exec("delete from sys_menu where menu_id = ?", menuId)
	return res.RowsAffected, res.Error
}
