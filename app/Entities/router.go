// Package entities 视图对象（对应 Java 版 domain/vo）。
package entities

import "strings"

// RouterVo 路由配置信息（对应 system/domain/vo/RouterVo）
type RouterVo struct {
	Name       string      `json:"name"`
	Path       string      `json:"path"`
	Hidden     bool        `json:"hidden"`
	Redirect   string      `json:"redirect,omitempty"`
	Component  string      `json:"component"`
	Query      string      `json:"query,omitempty"`
	AlwaysShow bool        `json:"alwaysShow,omitempty"`
	Meta       *MetaVo     `json:"meta,omitempty"`
	Children   []*RouterVo `json:"children,omitempty"`
}

// MetaVo 路由显示信息（对应 system/domain/vo/MetaVo）
type MetaVo struct {
	Title   string `json:"title"`
	Icon    string `json:"icon"`
	NoCache bool   `json:"noCache"`
	Link    string `json:"link,omitempty"`
}

// TreeSelect 下拉树结构（对应 common/core/domain/TreeSelect）
type TreeSelect struct {
	Id       int64        `json:"id"`
	Label    string       `json:"label"`
	Children []TreeSelect `json:"children,omitempty"`
}

// UserConstants 路由构建相关常量（对应 UserConstants）
const (
	TypeDir    = "M"
	TypeMenu   = "C"
	TypeButton = "F"
	YesFrame   = "0"
	NoFrame    = "1"
	Layout     = "Layout"
	ParentView = "ParentView"
	InnerLink  = "InnerLink"
)

// Capitalize 首字母大写（对应 StringUtils.capitalize）
func Capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
