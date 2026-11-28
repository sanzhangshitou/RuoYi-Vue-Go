// Package response 响应封装（对应 Java 版 AjaxResult / TableDataInfo）。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 状态码（对应 Java 版 com.ruoyi.common.constant.HttpStatus）
const (
	CodeSuccess = 200 // 操作成功
	Created     = 201 // 对象创建成功
	CodeWarn    = 601 // 系统警告消息
	CodeError   = 500 // 系统内部错误
	Forbidden   = 403 // 访问受限，授权过期
)

// 响应字段常量
const (
	CodeTag = "code"
	MsgTag  = "msg"
	DataTag = "data"
)

// Ajax 对应 Java 版 AjaxResult（map 结构，支持附加字段）
type Ajax map[string]any

// Success 成功消息（无数据）
func Success() Ajax { return successMsg("操作成功") }

// SuccessData 成功数据
func SuccessData(data any) Ajax { return successData("操作成功", data) }

// SuccessMsg 成功消息
func SuccessMsg(msg string) Ajax { return successMsg(msg) }

// SuccessMsgData 成功消息+数据
func SuccessMsgData(msg string, data any) Ajax { return successData(msg, data) }

// WarnMsg 警告消息
func WarnMsg(msg string) Ajax { return WarnMsgData(msg, nil) }

// WarnMsgData 警告消息+数据
func WarnMsgData(msg string, data any) Ajax {
	return Ajax{CodeTag: CodeWarn, MsgTag: msg, DataTag: data}
}

// ErrorMsg 错误消息
func ErrorMsg(msg string) Ajax { return ErrorMsgData(msg, nil) }

// ErrorMsgData 错误消息+数据
func ErrorMsgData(msg string, data any) Ajax {
	return Ajax{CodeTag: CodeError, MsgTag: msg, DataTag: data}
}

// ErrorCodeMsg 指定状态码的错误消息
func ErrorCodeMsg(code int, msg string) Ajax {
	return Ajax{CodeTag: code, MsgTag: msg}
}

// With 附加字段（对应 AjaxResult.put）
func (a Ajax) With(key string, value any) Ajax {
	a[key] = value
	return a
}

func successMsg(msg string) Ajax { return successData(msg, nil) }

func successData(msg string, data any) Ajax {
	a := Ajax{CodeTag: CodeSuccess, MsgTag: msg}
	if data != nil {
		a[DataTag] = data
	}
	return a
}

// WriteJson 输出 JSON 响应
func (a Ajax) WriteJson(c *gin.Context) {
	c.JSON(http.StatusOK, a)
}

// TableData 表格分页数据（对应 Java 版 TableDataInfo）
type TableData struct {
	Total int64  `json:"total"`
	Rows  any    `json:"rows"`
	Code  int    `json:"code"`
	Msg   string `json:"msg"`
}

// Table 构建表格数据
func Table(rows any, total int64) *TableData {
	return &TableData{Total: total, Rows: rows, Code: CodeSuccess, Msg: "查询成功"}
}

// WriteTableJson 输出表格 JSON 响应
func (t *TableData) WriteJson(c *gin.Context) {
	c.JSON(http.StatusOK, t)
}
