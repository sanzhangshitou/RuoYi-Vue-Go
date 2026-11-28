package auth

import (
	"sync"

	"golang.org/x/crypto/bcrypt"

	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/i18n"
	"ruoyi/config"

	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/System"
)

// PasswordService 登录密码校验（对应 Java 版 SysPasswordService）
type PasswordService struct{}

// PasswordSvc 单例
var PasswordSvc = &PasswordService{}

// Matches 密码比对（对应 SecurityUtils.matchesPassword，BCrypt）
func Matches(rawPassword, encoded string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(encoded), []byte(rawPassword))
	return err == nil
}

// EncryptPassword 加密密码（对应 SecurityUtils.encryptPassword）
func EncryptPassword(raw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	return string(b), err
}

// Validate 校验密码错误次数并比对密码（对应 SysPasswordService.validate）
func (p *PasswordService) Validate(user *models.SysUser, username, password string) error {
	c := config.AppConfig().User.Password
	key := PwdErrCntKey + username

	retryCount, _ := redisx.GetCacheObject[int](key)
	if retryCount >= c.MaxRetryCount {
		return exception.NewBizError(i18n.Message("user.password.retry.limit.exceed", c.MaxRetryCount, c.LockTime))
	}
	if !Matches(password, user.Password) {
		redisx.SetCacheObjectExpire(key, retryCount+1, c.LockTime)
		return exception.NewBizError(i18n.Message("user.password.not.match"))
	}
	redisx.DeleteObject(key)
	return nil
}

// 菜单权限服务（懒加载，bootstrap 完成后首次使用时构造）
var (
	menuServiceOnce sync.Once
	menuService     *services.MenuService
)

func getMenuService() *services.MenuService {
	menuServiceOnce.Do(func() {
		menuService = services.NewMenuService()
	})
	return menuService
}

// PermissionService 用户权限处理（对应 Java 版 SysPermissionService）
type PermissionService struct{}

// PermissionSvc 单例
var PermissionSvc = &PermissionService{}

// GetRolePermission 获取角色数据权限（对应 getRolePermission）
func (s *PermissionService) GetRolePermission(user *models.SysUser) []string {
	roles := make([]string, 0)
	if user.IsAdmin() {
		roles = append(roles, SuperAdminRole)
	} else {
		roles = append(roles, getMenuService().SelectRolePermissionByUserId(user.UserId)...)
	}
	return roles
}

// GetMenuPermission 获取菜单数据权限（对应 getMenuPermission）
func (s *PermissionService) GetMenuPermission(user *models.SysUser) []string {
	perms := make([]string, 0)
	if user.IsAdmin() {
		perms = append(perms, AllPermission)
	} else {
		if len(user.Roles) > 0 {
			// 多角色设置 permissions 属性
			for i, role := range user.Roles {
				if role.Status == "0" && !role.IsAdmin() {
					rolePerms := getMenuService().SelectMenuPermsByRoleId(role.RoleId)
					user.Roles[i].Permissions = rolePerms
					perms = append(perms, rolePerms...)
				}
			}
		} else {
			perms = append(perms, getMenuService().SelectMenuPermsByUserId(user.UserId)...)
		}
	}
	return perms
}
