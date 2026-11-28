// Package auth 认证与权限服务（对应 Java 版 com.ruoyi.framework.web.service）。
package auth

import (
	models "ruoyi/app/Models/System"
)

// LoginUser 登录用户身份权限（对应 common/core/domain/model/LoginUser）
type LoginUser struct {
	UserId        int64           `json:"userId"`
	DeptId        *int64          `json:"deptId"`
	Token         string          `json:"token"` // 用户唯一标识（缓存 key 的 uuid 部分）
	LoginTime     int64           `json:"loginTime"`
	ExpireTime    int64           `json:"expireTime"`
	Ipaddr        string          `json:"ipaddr"`
	LoginLocation string          `json:"loginLocation"`
	Browser       string          `json:"browser"`
	Os            string          `json:"os"`
	Permissions   []string        `json:"permissions"`
	User          *models.SysUser `json:"user"`
}

// HasPermission 判断权限集合是否包含
func (l *LoginUser) HasPermission(permission string) bool {
	for _, p := range l.Permissions {
		if p == "*:*:*" || p == permission {
			return true
		}
	}
	return false
}
