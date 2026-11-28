package services

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/exception"

	models "ruoyi/app/Models/System"
)

// newDB 获取数据库连接（服务内部使用）
func newDB() *gorm.DB { return dbpkg.DB() }

// ptrTime 返回当前时间指针（实体时间字段赋值用）
func ptrTime() *time.Time {
	t := time.Now()
	return &t
}

// EncryptPassword 密码加密（对应 SecurityUtils.encryptPassword，BCrypt）
// 服务层不能引用 app/Services/Auth（会造成循环导入），此处直接使用 bcrypt，
// 与 auth.EncryptPassword 同算法，生成的密文可互相校验
func EncryptPassword(raw string) string { return encryptPassword(raw) }

// encryptPassword 密码加密（内部实现）
func encryptPassword(raw string) string {
	b, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		panic(exception.NewBizError("密码加密失败: " + err.Error()))
	}
	return string(b)
}

// 数据权限范围（对应 Java 版 com.ruoyi.common.constant.Constants.Dept）
const (
	DataScopeAll          = "1" // 所有数据权限
	DataScopeCustom       = "2" // 自定义数据权限
	DataScopeDept         = "3" // 本部门数据权限
	DataScopeDeptAndChild = "4" // 本部门及以下数据权限
	DataScopeSelf         = "5" // 仅本人数据权限
)

// 角色状态（对应 UserConstants.ROLE_NORMAL / ROLE_DISABLE）
const (
	RoleStatusNormal  = "0"
	RoleStatusDisable = "1"
)

// DataScopeFilter 数据范围过滤（完整翻译 DataScopeAspect.dataScopeFilter）。
// 依据登录用户角色的 dataScope 拼 SQL 片段；管理员由调用方前置跳过（返回空串）。
// userAlias/deptAlias 为查询表的别名（对应 @DataScope 注解）；userField/deptField 对应其默认值 user_id/dept_id。
// 返回形如 " AND (d.dept_id = 100 OR ...)" 的片段，空串表示不过滤。
func DataScopeFilter(user *models.SysUser, userAlias, deptAlias, userField, deptField string) string {
	if user == nil {
		return ""
	}
	var sqlString strings.Builder
	conditions := map[string]bool{}
	var scopeCustomIds []string
	// 收集自定义数据权限角色（对应 scopeCustomIds 收集循环；permission 为空时全部收集）
	for _, role := range user.Roles {
		if role.DataScope == DataScopeCustom && role.Status == RoleStatusNormal {
			scopeCustomIds = append(scopeCustomIds, strconv.FormatInt(role.RoleId, 10))
		}
	}

	breakAll := false
	for _, role := range user.Roles {
		dataScope := role.DataScope
		if conditions[dataScope] || role.Status == RoleStatusDisable {
			continue
		}
		switch dataScope {
		case DataScopeAll:
			// 所有数据权限：清空已拼接条件并跳出
			sqlString.Reset()
			conditions[DataScopeAll] = true
			breakAll = true
		case DataScopeCustom:
			if len(scopeCustomIds) > 1 {
				// 多个自定数据权限使用 in 查询，避免多次拼接
				fmt.Fprintf(&sqlString, " OR %s.%s IN ( SELECT dept_id FROM sys_role_dept WHERE role_id in (%s) ) ",
					deptAlias, deptField, strings.Join(scopeCustomIds, ","))
			} else {
				fmt.Fprintf(&sqlString, " OR %s.%s IN ( SELECT dept_id FROM sys_role_dept WHERE role_id = %d ) ",
					deptAlias, deptField, role.RoleId)
			}
		case DataScopeDept:
			fmt.Fprintf(&sqlString, " OR %s.%s = %d ", deptAlias, deptField, derefInt64(user.DeptId))
		case DataScopeDeptAndChild:
			fmt.Fprintf(&sqlString, " OR %s.%s IN ( SELECT dept_id FROM sys_dept WHERE dept_id = %d or find_in_set( %d , ancestors ) )",
				deptAlias, deptField, derefInt64(user.DeptId), derefInt64(user.DeptId))
		case DataScopeSelf:
			if userAlias != "" {
				fmt.Fprintf(&sqlString, " OR %s.%s = %d ", userAlias, userField, user.UserId)
			} else {
				// 数据权限为仅本人且没有 userAlias 别名不查询任何数据
				fmt.Fprintf(&sqlString, " OR %s.%s = 0 ", deptAlias, deptField)
			}
		}
		if breakAll {
			break
		}
		conditions[dataScope] = true
	}

	// 角色都不包含传递过来的权限字符，这个时候 sqlString 也会为空，所以要限制一下，不查询任何数据
	if len(conditions) == 0 {
		fmt.Fprintf(&sqlString, " OR %s.%s = 0 ", deptAlias, deptField)
	}

	s := sqlString.String()
	if s != "" {
		// 去掉前导 " OR " 并包成 AND (...)（对应 baseEntity.getParams().put(DATA_SCOPE, ...)）
		return " AND (" + s[4:] + ")"
	}
	return ""
}

// buildDataScope 构建数据权限 SQL 片段（对应 DataScopeAspect.handleDataScope）。
// loginUser 为当前登录用户的 SysUser（含角色集合）；超级管理员直接跳过（返回空串）。
// deptAlias/userAlias 对应 @DataScope 注解的别名配置。
func buildDataScope(loginUser *models.SysUser, deptAlias, userAlias string) string {
	if loginUser == nil || loginUser.IsAdmin() {
		// 如果是超级管理员，则不过滤数据
		return ""
	}
	return DataScopeFilter(loginUser, userAlias, deptAlias, "user_id", "dept_id")
}

func derefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}
