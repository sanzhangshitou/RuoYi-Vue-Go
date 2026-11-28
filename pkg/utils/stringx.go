// Package utils 通用工具（对应 Java 版 com.ruoyi.common.utils 各工具类）。
package utils

import (
	"regexp"
	"strings"
)

// IsEmpty 字符串是否为空（对应 StringUtils.isEmpty）
func IsEmpty(s string) bool { return strings.TrimSpace(s) == "" }

// IsNotEmpty 字符串是否非空
func IsNotEmpty(s string) bool { return !IsEmpty(s) }

// Trim 去除首尾空白
func Trim(s string) string { return strings.TrimSpace(s) }

// Nvl 空串兜底（对应 StringUtils.nvl）
func Nvl(s, def string) string {
	if IsEmpty(s) {
		return def
	}
	return s
}

// ContainsContains 分隔符判断包含（忽略前后空白）
func ContainsAny(list []string, s string) bool {
	for _, v := range list {
		if strings.TrimSpace(v) == s {
			return true
		}
	}
	return false
}

// UserConstants（对应 Java 版 com.ruoyi.common.constant.UserConstants）
const (
	// 用户名长度限制
	UsernameMinLength = 2
	UsernameMaxLength = 20
	// 密码长度限制
	PasswordMinLength = 5
	PasswordMaxLength = 20

	Username = "username"
	Password = "password"

	SysUser = "sys_user:"
	// 用户账号是否唯一（0存在 1不存在）
	NotUnique = "1"
	Unique    = "0"

	Yes = "Y" // 是
	No  = "N" // 否

	// 部门状态
	DeptNormal  = "0"
	DeptDisable = "1"

	// 角色状态
	RoleDisable = "1"

	// 岗位状态
	PostDisable = "1"

	// 字典系统标识
	DictType = "sys_dict:" // 保留与 Java 常量一致
)

var usernameRegexp = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{1,19}$`)
var phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)
var emailRegexp = regexp.MustCompile(`^[\w.-]+@[\w-]+(\.[\w-]+)+$`)

// UsernameValid 用户名规则校验（对应 UserConstants.USERNAME_PATTERN）
func UsernameValid(s string) bool { return usernameRegexp.MatchString(s) }

// PhoneValid 手机号校验
func PhoneValid(s string) bool { return phoneRegexp.MatchString(s) }

// EmailValid 邮箱校验
func EmailValid(s string) bool { return emailRegexp.MatchString(s) }
