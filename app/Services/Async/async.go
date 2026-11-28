// Package async 异步任务工厂（对应 Java 版 AsyncManager + AsyncFactory，goroutine 实现）。
package async

import (
	"sync"
	"time"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/netx"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

var (
	logininforRepoOnce sync.Once
	logininforRepo     *repos.LogininforRepo
)

func getLogininforRepo() *repos.LogininforRepo {
	logininforRepoOnce.Do(func() {
		logininforRepo = repos.NewLogininforRepo(dbpkg.DB())
	})
	return logininforRepo
}

// RecordLogininfor 记录登录信息（对应 AsyncFactory.recordLogininfor）
// username 用户名, status 登录状态（auth.LoginSuccess/LoginFail/Register），message 消息,
// ip/browser/os 为登录环境信息
func RecordLogininfor(username, status, message string, ip, browser, os string) {
	now := time.Now()
	info := &models.SysLogininfor{
		UserName:      username,
		Ipaddr:        ip,
		LoginLocation: netx.RealAddressByIP(ip),
		Browser:       browser,
		Os:            os,
		Status:        logininforStatus(status),
		Msg:           message,
		LoginTime:     &now,
	}
	go func() {
		if err := getLogininforRepo().InsertLogininfor(info); err != nil {
			// 异步失败不影响主流程（与 Java AsyncManager 一致）
			_ = err
		}
	}()
}

// LogoutRecord 记录退出日志（对应 LogoutSuccessHandlerImpl 中的 recordLogininfor）
func LogoutRecord(username, ipaddr, location, browser, osName string) {
	info := &models.SysLogininfor{
		UserName:      username,
		Ipaddr:        ipaddr,
		LoginLocation: location,
		Browser:       browser,
		Os:            osName,
		Status:        "0", // 成功
		Msg:           "退出成功",
		LoginTime:     ptrNow(),
	}
	go func() {
		_ = getLogininforRepo().InsertLogininfor(info)
	}()
}

// logininforStatus 登录状态转换（对应 AsyncFactory.recordLogininfor 中
// status.equals(LOGIN_FAIL) ? FAIL : SUCCESS，表字段 char(1)：0 成功 1 失败）
func logininforStatus(status string) string {
	if status == "Error" {
		return "1"
	}
	return "0"
}

func ptrNow() *time.Time {
	t := time.Now()
	return &t
}
