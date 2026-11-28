// Package services 业务逻辑层（对应 Java 版 com.ruoyi.system.service.impl）。
package services

import (
	"strconv"
	"strings"

	"gorm.io/gorm"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/text"

	entities "ruoyi/app/Entities"
	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// MenuService 菜单业务（对应 SysMenuServiceImpl 的树/路由部分）
type MenuService struct {
	repo     *repos.MenuRepo
	permRepo *repos.MenuPermRepo
	roleRepo *repos.RoleRepo
}

// 菜单根ID
const menuRootId int64 = 0

// NewMenuService 构造
func NewMenuService() *MenuService {
	db := dbpkg.DB()
	return &MenuService{repo: repos.NewMenuRepo(db), permRepo: repos.NewMenuPermRepo(db), roleRepo: repos.NewRoleRepo(db)}
}

// SelectMenuListByUserId 根据用户ID查询菜单列表（对应 selectMenuList(Long userId) 重载）
func (s *MenuService) SelectMenuListByUserId(userId int64) ([]models.SysMenu, error) {
	return s.SelectMenuList(&models.SysMenu{}, userId)
}

// SelectMenuList 查询系统菜单列表（对应 selectMenuList(SysMenu, userId)）
// 管理员显示所有菜单信息，非管理员仅显示其权限范围内的菜单
func (s *MenuService) SelectMenuList(menu *models.SysMenu, userId int64) ([]models.SysMenu, error) {
	return s.repo.SelectMenuList(menu, userId)
}

// SelectMenuListByRoleId 根据角色ID查询菜单树信息（对应 selectMenuListByRoleId）
func (s *MenuService) SelectMenuListByRoleId(roleId int64) ([]int64, error) {
	role, err := s.roleRepo.SelectRoleById(roleId)
	if err != nil {
		return nil, err
	}
	menuCheckStrictly := role != nil && role.MenuCheckStrictly
	return s.repo.SelectMenuListByRoleId(roleId, menuCheckStrictly)
}

// SelectMenuById 根据菜单ID查询信息（对应 selectMenuById）
func (s *MenuService) SelectMenuById(menuId int64) (*models.SysMenu, error) {
	return s.repo.SelectMenuById(menuId)
}

// BuildMenuTree 构建前端所需要树结构（对应 buildMenuTree）
func (s *MenuService) BuildMenuTree(menus []models.SysMenu) []models.SysMenu {
	var returnList []models.SysMenu
	// 临时容器：已存在的菜单ID集合
	tempMap := map[int64]bool{}
	for _, menu := range menus {
		tempMap[menu.MenuId] = true
	}
	for i := range menus {
		// 如果是顶级节点, 遍历该父节点的所有子节点
		if !tempMap[menus[i].ParentId] {
			s.recursionFn(menus, &menus[i])
			returnList = append(returnList, menus[i])
		}
	}
	if len(returnList) == 0 {
		returnList = menus
	}
	return returnList
}

// BuildMenuTreeSelect 构建前端所需要下拉树结构（对应 buildMenuTreeSelect）
func (s *MenuService) BuildMenuTreeSelect(menus []models.SysMenu) []entities.TreeSelect {
	menuTrees := s.BuildMenuTree(menus)
	return s.menusToTreeSelect(menuTrees)
}

// menusToTreeSelect 菜单列表转下拉树结构（对应 TreeSelect(SysMenu) 构造）
func (s *MenuService) menusToTreeSelect(menus []models.SysMenu) []entities.TreeSelect {
	if len(menus) == 0 {
		return nil
	}
	trees := make([]entities.TreeSelect, 0, len(menus))
	for _, menu := range menus {
		trees = append(trees, entities.TreeSelect{
			Id:       menu.MenuId,
			Label:    menu.MenuName,
			Children: s.menusToTreeSelect(menu.Children),
		})
	}
	return trees
}

// HasChildByMenuId 是否存在菜单子节点（对应 hasChildByMenuId）
func (s *MenuService) HasChildByMenuId(menuId int64) bool {
	count, _ := s.repo.HasChildByMenuId(menuId)
	return count > 0
}

// CheckMenuExistRole 查询菜单使用数量（对应 checkMenuExistRole，true 表示已分配角色）
func (s *MenuService) CheckMenuExistRole(menuId int64) bool {
	return s.roleRepo.CheckMenuExistRole(menuId)
}

// InsertMenu 新增保存菜单信息（对应 insertMenu）
func (s *MenuService) InsertMenu(menu *models.SysMenu) (int64, error) {
	return s.repo.InsertMenu(menu)
}

// UpdateMenu 修改保存菜单信息（对应 updateMenu）
func (s *MenuService) UpdateMenu(menu *models.SysMenu) (int64, error) {
	return s.repo.UpdateMenu(menu)
}

// UpdateMenuSort 保存菜单排序（对应 updateMenuSort，事务）
func (s *MenuService) UpdateMenuSort(menuIds, orderNums []string) error {
	return newDB().Transaction(func(tx *gorm.DB) error {
		menuRepo := repos.NewMenuRepo(tx)
		for i := range menuIds {
			menuId, err := strconv.ParseInt(menuIds[i], 10, 64)
			if err != nil {
				panic(exception.NewBizError("保存排序异常，请联系管理员"))
			}
			orderNum, err := strconv.Atoi(orderNums[i])
			if err != nil {
				panic(exception.NewBizError("保存排序异常，请联系管理员"))
			}
			if err := menuRepo.UpdateMenuSort(menuId, orderNum); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteMenuById 删除菜单管理信息（对应 deleteMenuById）
func (s *MenuService) DeleteMenuById(menuId int64) (int64, error) {
	return s.repo.DeleteMenuById(menuId)
}

// CheckMenuNameUnique 校验菜单名称是否唯一（对应 checkMenuNameUnique）
func (s *MenuService) CheckMenuNameUnique(menu *models.SysMenu) bool {
	menuId := menu.MenuId
	if menuId == 0 {
		menuId = -1
	}
	info := s.repo.CheckMenuNameUnique(menu.MenuName, menu.ParentId)
	if info != nil && info.MenuId != menuId {
		return false
	}
	return true
}

// CheckRouteConfigUnique 校验路由名称是否唯一（对应 checkRouteConfigUnique）
func (s *MenuService) CheckRouteConfigUnique(menu *models.SysMenu) bool {
	menuId := menu.MenuId
	parentId := menu.ParentId
	path := menu.Path
	routeName := path
	if text.IsNotEmpty(menu.RouteName) {
		routeName = menu.RouteName
	}
	sysMenuList, err := s.repo.SelectMenusByPathOrRouteName(path, routeName)
	if err != nil {
		return false
	}
	for _, sysMenu := range sysMenuList {
		if sysMenu.MenuId != menuId {
			dbParentId := sysMenu.ParentId
			dbPath := sysMenu.Path
			dbRouteName := dbPath
			if text.IsNotEmpty(sysMenu.RouteName) {
				dbRouteName = sysMenu.RouteName
			}
			if strings.EqualFold(path, dbPath) && parentId == dbParentId {
				// 同级下已存在相同路由路径
				return false
			} else if strings.EqualFold(path, dbPath) && parentId == menuRootId {
				// 根目录下路由必须唯一
				return false
			} else if strings.EqualFold(routeName, dbRouteName) {
				// 路由名称需全局唯一
				return false
			}
		}
	}
	return true
}

// CheckParentCycle 校验上级菜单是否为自己或自己的子菜单（对应 checkParentCycle）
func (s *MenuService) CheckParentCycle(menu *models.SysMenu) bool {
	menuId := menu.MenuId
	parentId := menu.ParentId
	allMenus, err := s.repo.SelectMenuList(&models.SysMenu{}, 1)
	if err != nil {
		return false
	}
	parentMap := map[int64]int64{}
	for _, m := range allMenus {
		parentMap[m.MenuId] = m.ParentId
	}
	visited := map[int64]bool{}
	currentId := parentId
	for currentId != 0 && !visited[currentId] {
		visited[currentId] = true
		if menuId == currentId {
			return true
		}
		if _, ok := parentMap[currentId]; !ok {
			break
		}
		currentId = parentMap[currentId]
	}
	return false
}

// ValidateMenu 菜单字段校验（对应 SysMenu 上的 Bean Validation 注解）
func (s *MenuService) ValidateMenu(menu *models.SysMenu) {
	if menu.MenuName == "" {
		panic(exception.NewBizError("菜单名称不能为空"))
	}
	if utf8Len(menu.MenuName) > 50 {
		panic(exception.NewBizError("菜单名称长度不能超过50个字符"))
	}
	if utf8Len(menu.Path) > 200 {
		panic(exception.NewBizError("路由地址不能超过200个字符"))
	}
	if utf8Len(menu.Component) > 200 {
		panic(exception.NewBizError("组件路径不能超过255个字符"))
	}
	if menu.MenuType == "" {
		panic(exception.NewBizError("菜单类型不能为空"))
	}
	if utf8Len(menu.Perms) > 100 {
		panic(exception.NewBizError("权限标识长度不能超过100个字符"))
	}
}

// isHTTPPath 地址是否以 http(s):// 开头（对应 StringUtils.ishttp）
func isHTTPPath(path string) bool {
	return strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://")
}

// SelectRolePermissionByUserId 根据用户ID查询角色权限（对应 SysRoleServiceImpl.selectRolePermissionByUserId）
func (s *MenuService) SelectRolePermissionByUserId(userId int64) []string {
	return s.permRepo.SelectRolePermissionByUserId(userId)
}

// SelectMenuPermsByUserId 根据用户ID查询权限（对应 selectMenuPermsByUserId，逗号拆分）
func (s *MenuService) SelectMenuPermsByUserId(userId int64) []string {
	perms := s.permRepo.SelectMenuPermsByUserId(userId)
	return splitPerms(perms)
}

// SelectMenuPermsByRoleId 根据角色ID查询权限（对应 selectMenuPermsByRoleId，逗号拆分）
func (s *MenuService) SelectMenuPermsByRoleId(roleId int64) []string {
	return splitPerms(s.permRepo.SelectMenuPermsByRoleId(roleId))
}

func splitPerms(perms []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, perm := range perms {
		perm = strings.TrimSpace(perm)
		if perm == "" {
			continue
		}
		for _, p := range strings.Split(perm, ",") {
			if p != "" && !seen[p] {
				seen[p] = true
				result = append(result, p)
			}
		}
	}
	return result
}

// SelectMenuTreeByUserId 根据用户ID查询菜单树（对应 selectMenuTreeByUserId）
func (s *MenuService) SelectMenuTreeByUserId(userId int64) ([]models.SysMenu, error) {
	var menus []models.SysMenu
	var err error
	if userId == 1 { // SecurityUtils.isAdmin
		menus, err = s.repo.SelectMenuTreeAll()
	} else {
		menus, err = s.repo.SelectMenuTreeByUserId(userId)
	}
	if err != nil {
		return nil, err
	}
	return s.getChildPerms(menus, menuRootId), nil
}

// BuildMenus 构建前端路由所需要的菜单（对应 buildMenus）
func (s *MenuService) BuildMenus(menus []models.SysMenu) []*entities.RouterVo {
	routers := make([]*entities.RouterVo, 0)
	for i := range menus {
		menu := &menus[i]
		router := &entities.RouterVo{
			Hidden:    menu.Visible == "1",
			Name:      s.getRouteName(menu),
			Path:      s.getRouterPath(menu),
			Component: s.getComponent(menu),
			Query:     menu.Query,
			Meta:      newMetaVo(menu.MenuName, menu.Icon, menu.IsCache == "1", menu.Path),
		}
		cMenus := menu.Children
		if len(cMenus) > 0 && menu.MenuType == entities.TypeDir {
			router.AlwaysShow = true
			router.Redirect = "noRedirect"
			router.Children = s.BuildMenus(cMenus)
		} else if s.isMenuFrame(menu) {
			// 非外链并且是一级菜单
			router.Meta = nil
			children := &entities.RouterVo{
				Path:      menu.Path,
				Component: menu.Component,
				Name:      s.getRouteName2(menu.RouteName, menu.Path),
				Meta:      newMetaVo(menu.MenuName, menu.Icon, menu.IsCache == "1", menu.Path),
				Query:     menu.Query,
			}
			router.Children = []*entities.RouterVo{children}
		} else if menu.ParentId == menuRootId && s.isInnerLink(menu) {
			// 一级内链菜单
			router.Meta = &entities.MetaVo{Title: menu.MenuName, Icon: menu.Icon}
			router.Path = "/"
			routerPath := s.innerLinkReplaceEach(menu.Path)
			children := &entities.RouterVo{
				Path:      routerPath,
				Component: entities.InnerLink,
				Name:      s.getRouteName2(menu.RouteName, routerPath),
				Meta:      &entities.MetaVo{Title: menu.MenuName, Icon: menu.Icon, Link: menu.Path},
			}
			router.Children = []*entities.RouterVo{children}
		}
		routers = append(routers, router)
	}
	return routers
}

// newMetaVo 构建路由显示信息（对应 MetaVo(title, icon, noCache, link)）
// Java 版仅在 link 为 http(s) 地址时才赋值，否则为 null；
// 若把普通菜单地址写入 link，前端 AppMain 会判定为内链而不渲染组件（一直转圈）。
func newMetaVo(title, icon string, noCache bool, link string) *entities.MetaVo {
	meta := &entities.MetaVo{Title: title, Icon: icon, NoCache: noCache}
	if isHTTP(link) {
		meta.Link = link
	}
	return meta
}

// getRouteName 获取路由名称（对应 getRouteName(menu)）
func (s *MenuService) getRouteName(menu *models.SysMenu) string {
	if s.isMenuFrame(menu) {
		return ""
	}
	return s.getRouteName2(menu.RouteName, menu.Path)
}

// getRouteName2 获取路由名称，如没有配置路由名称则取路由地址（对应 getRouteName(name, path)）
func (s *MenuService) getRouteName2(name, path string) string {
	routerName := text.Nvl(name, path)
	return entities.Capitalize(routerName)
}

// getRouterPath 获取路由地址（对应 getRouterPath）
func (s *MenuService) getRouterPath(menu *models.SysMenu) string {
	routerPath := menu.Path
	// 内链打开外网方式
	if menu.ParentId != menuRootId && s.isInnerLink(menu) {
		routerPath = s.innerLinkReplaceEach(routerPath)
	}
	// 非外链并且是一级目录（类型为目录）
	if menu.ParentId == menuRootId && menu.MenuType == entities.TypeDir && menu.IsFrame == entities.NoFrame {
		routerPath = "/" + menu.Path
	} else if s.isMenuFrame(menu) {
		// 非外链并且是一级目录（类型为菜单）
		routerPath = "/"
	}
	return routerPath
}

// getComponent 获取组件信息（对应 getComponent）
func (s *MenuService) getComponent(menu *models.SysMenu) string {
	component := entities.Layout
	if text.IsNotEmpty(menu.Component) && !s.isMenuFrame(menu) {
		component = menu.Component
	} else if text.IsEmpty(menu.Component) && menu.ParentId != menuRootId && s.isInnerLink(menu) {
		component = entities.InnerLink
	} else if text.IsEmpty(menu.Component) && s.isParentView(menu) {
		component = entities.ParentView
	}
	return component
}

// isMenuFrame 是否为菜单内部跳转（对应 isMenuFrame）
func (s *MenuService) isMenuFrame(menu *models.SysMenu) bool {
	return menu.ParentId == menuRootId && menu.MenuType == entities.TypeMenu && menu.IsFrame == entities.NoFrame
}

// isParentView 是否为parent_view组件（对应 isParentView）
func (s *MenuService) isParentView(menu *models.SysMenu) bool {
	return menu.ParentId != menuRootId && menu.MenuType == entities.TypeDir
}

// isInnerLink 是否为内链组件（对应 isInnerLink）
func (s *MenuService) isInnerLink(menu *models.SysMenu) bool {
	return menu.IsFrame == entities.NoFrame && isHTTP(menu.Path)
}

func isHTTP(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// getChildPerms 根据父节点的ID获取所有子节点（对应 getChildPerms）
func (s *MenuService) getChildPerms(list []models.SysMenu, parentId int64) []models.SysMenu {
	var returnList []models.SysMenu
	for i := range list {
		if list[i].ParentId == parentId {
			t := list[i]
			s.recursionFn(list, &t)
			returnList = append(returnList, t)
		}
	}
	return returnList
}

// recursionFn 递归列表（对应 recursionFn）
func (s *MenuService) recursionFn(list []models.SysMenu, t *models.SysMenu) {
	childList := s.getChildList(list, t)
	t.Children = childList
	for i := range childList {
		if s.hasChild(list, &childList[i]) {
			s.recursionFn(list, &childList[i])
		}
	}
}

func (s *MenuService) getChildList(list []models.SysMenu, t *models.SysMenu) []models.SysMenu {
	var tlist []models.SysMenu
	for i := range list {
		if list[i].ParentId == t.MenuId {
			tlist = append(tlist, list[i])
		}
	}
	return tlist
}

func (s *MenuService) hasChild(list []models.SysMenu, t *models.SysMenu) bool {
	return len(s.getChildList(list, t)) > 0
}

// innerLinkReplaceEach 内链域名特殊字符替换（对应 innerLinkReplaceEach）
func (s *MenuService) innerLinkReplaceEach(path string) string {
	replacer := strings.NewReplacer("http://", "", "https://", "", "www.", "", ".", "/", ":", "/")
	return replacer.Replace(path)
}
