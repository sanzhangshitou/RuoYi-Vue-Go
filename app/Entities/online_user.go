// Package entities 视图对象（对应 Java 版 domain/vo）。
// OnlineUser 当前在线会话（对应 com.ruoyi.system.domain.SysUserOnline）。
package entities

// OnlineUser 在线用户信息（对应 Java SysUserOnline）
type OnlineUser struct {
	TokenId       string `json:"tokenId"`       // 会话编号
	DeptName      string `json:"deptName"`      // 部门名称
	UserName      string `json:"userName"`      // 用户名称
	Ipaddr        string `json:"ipaddr"`        // 登录IP地址
	LoginLocation string `json:"loginLocation"` // 登录地址
	Browser       string `json:"browser"`       // 浏览器类型
	Os            string `json:"os"`            // 操作系统
	LoginTime     int64  `json:"loginTime"`     // 登录时间（毫秒时间戳）
}
