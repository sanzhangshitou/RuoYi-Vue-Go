// Package page 分页数据（对应 Java 版 PageDomain / TableSupport / PageUtils / BaseController.startPage）。
package page

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Domain 分页数据（对应 Java 版 PageDomain）
type Domain struct {
	PageNum       int    // 当前记录起始索引
	PageSize      int    // 每页显示记录数
	OrderByColumn string // 排序列
	IsAsc         string // 排序的方向desc或者asc
}

// StartPage 从请求参数构建分页对象（对应 BaseController.startPage()）
func StartPage(c *gin.Context) *Domain {
	d := &Domain{PageSize: 10, IsAsc: "asc"}
	if v := queryInt(c, "pageNum"); v != nil {
		d.PageNum = *v
	}
	if v := queryInt(c, "pageSize"); v != nil {
		d.PageSize = *v
	}
	d.OrderByColumn = c.Query("orderByColumn")
	if isAsc := c.Query("isAsc"); isAsc != "" {
		// 兼容前端排序类型
		switch isAsc {
		case "ascending":
			d.IsAsc = "asc"
		case "descending":
			d.IsAsc = "desc"
		default:
			d.IsAsc = isAsc
		}
	}
	return d
}

// Offset GORM 偏移
func (d *Domain) Offset() int {
	if d.PageNum <= 0 {
		d.PageNum = 1
	}
	return (d.PageNum - 1) * d.PageSize
}

// Limit GORM 每页条数
func (d *Domain) Limit() int { return d.PageSize }

// OrderBy SQL 排序子句（空则返回空串）
func (d *Domain) OrderBy() string {
	if d.OrderByColumn == "" {
		return ""
	}
	// 转下划线（对应 StringUtils.toUnderScoreCase）
	col := toUnderScoreCase(d.OrderByColumn)
	// 防注入：仅允许字母数字下划线
	if !isSafeColumn(col) {
		return ""
	}
	return col + " " + d.IsAsc
}

func queryInt(c *gin.Context, key string) *int {
	v := c.Query(key)
	if v == "" {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil
	}
	return &n
}

func toUnderScoreCase(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isSafeColumn(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}
