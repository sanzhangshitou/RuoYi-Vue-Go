// Package services 监控模块业务层。
// SysUserOnlineService 在线用户业务（对应 SysUserOnlineServiceImpl）。
package services

import (
	"ruoyi/app/Entities"
	auth "ruoyi/app/Services/Auth"
)

// SysUserOnlineService 在线用户服务（对应 SysUserOnlineServiceImpl）
type SysUserOnlineService struct{}

// NewSysUserOnlineService 构造
func NewSysUserOnlineService() *SysUserOnlineService { return &SysUserOnlineService{} }

// SelectOnlineByIpaddr 通过登录地址查询信息（对应 selectOnlineByIpaddr）
func (s *SysUserOnlineService) SelectOnlineByIpaddr(ipaddr string, user *auth.LoginUser) *entities.OnlineUser {
	if ipaddr == user.Ipaddr {
		return s.LoginUserToUserOnline(user)
	}
	return nil
}

// SelectOnlineByUserName 通过用户名称查询信息（对应 selectOnlineByUserName）
func (s *SysUserOnlineService) SelectOnlineByUserName(userName string, user *auth.LoginUser) *entities.OnlineUser {
	if user.User != nil && userName == user.User.UserName {
		return s.LoginUserToUserOnline(user)
	}
	return nil
}

// SelectOnlineByInfo 通过登录地址/用户名称查询信息（对应 selectOnlineByInfo）
func (s *SysUserOnlineService) SelectOnlineByInfo(ipaddr, userName string, user *auth.LoginUser) *entities.OnlineUser {
	if user.User != nil && ipaddr == user.Ipaddr && userName == user.User.UserName {
		return s.LoginUserToUserOnline(user)
	}
	return nil
}

// LoginUserToUserOnline 设置在线用户信息（对应 loginUserToUserOnline）
func (s *SysUserOnlineService) LoginUserToUserOnline(user *auth.LoginUser) *entities.OnlineUser {
	if user == nil || user.User == nil {
		return nil
	}
	online := &entities.OnlineUser{
		TokenId:       user.Token,
		UserName:      user.User.UserName,
		Ipaddr:        user.Ipaddr,
		LoginLocation: user.LoginLocation,
		Browser:       user.Browser,
		Os:            user.Os,
		LoginTime:     user.LoginTime,
	}
	if user.User.Dept != nil {
		online.DeptName = user.User.Dept.DeptName
	}
	return online
}
