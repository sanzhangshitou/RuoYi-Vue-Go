package middleware

import (
	"bytes"
	"io"
	"time"

	"github.com/gin-gonic/gin"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/netx"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// BusinessType 业务操作类型（对应 Java 版 enums/BusinessType）
const (
	BizOther       = 0 // 其它
	BizInsert      = 1 // 新增
	BizUpdate      = 2 // 修改
	BizDelete      = 3 // 删除
	BizGrant       = 4 // 授权
	BizExport      = 5 // 导出
	BizImport      = 6 // 导入
	BizForceLogout = 7 // 强退
	BizClean       = 8 // 清空
)

// operLogMeta 每路由的操作日志元信息（对应 @Log(title, businessType)）
type operLogMeta struct {
	title        string
	businessType int
}

// Log 操作日志中间件（对应 AOP @Log + LogAspect）
// title 模块名; businessType 业务类型（Biz* 常量）
func Log(title string, businessType int) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		meta := operLogMeta{title: title, businessType: businessType}
		// 先行读取请求参数（对应 RepeatableFilter 可重复读 body）
		operParam := ""
		if c.Request.Method != "GET" && c.Request.ContentLength > 0 && c.Request.ContentLength < 2000 {
			if body, err := c.GetRawData(); err == nil {
				operParam = string(body)
				c.Request.Body = io.NopCloser(bytes.NewReader(body))
			}
		} else if c.Request.Method == "GET" {
			operParam = c.Request.URL.RawQuery
		}

		c.Next()

		// 同步构建日志快照后异步保存（对应 AsyncManager + AsyncFactory.recordOper；
		// 避免在 goroutine 中读取 gin.Context）
		oper := buildOperLog(c, meta, start, operParam)
		go func() {
			repo := repos.NewOperLogRepo(dbpkg.DB())
			_ = repo.InsertOperlog(oper)
		}()
	}
}

func buildOperLog(c *gin.Context, meta operLogMeta, start time.Time, operParam string) *models.SysOperLog {
	loginUser := GetLoginUser(c)
	oper := &models.SysOperLog{
		Title:         meta.title,
		BusinessType:  meta.businessType,
		Method:        c.FullPath(),
		RequestMethod: c.Request.Method,
		OperatorType:  1, // 后台用户
		OperUrl:       c.Request.RequestURI,
		OperIp:        netx.IpAddr(c),
		OperLocation:  netx.RealAddressByIP(netx.IpAddr(c)),
		CostTime:      time.Since(start).Milliseconds(),
		OperParam:     operParam,
	}
	if loginUser != nil {
		oper.OperName = loginUser.User.UserName
		if loginUser.User.Dept != nil {
			oper.DeptName = loginUser.User.Dept.DeptName
		}
	}
	// 操作状态：响应 code==200 视为成功
	status := 0
	if c.Writer.Status() != 200 {
		status = 1
	}
	oper.Status = &status
	oper.OperTime = ptrNowTime()
	return oper
}

func ptrNowTime() *time.Time {
	t := time.Now()
	return &t
}
