// Package services 监控模块业务层（对应 Java 版 com.ruoyi.system.service.impl 监控相关实现）。
package services

import (
	"time"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/Monitor"
	sysrepos "ruoyi/app/Repositories/System"
	auth "ruoyi/app/Services/Auth"
)

// LogininforExportVo 登录日志导出视图（对应 Java SysLogininfor 的 @Excel 列，
// 模型缺 excel 标签，按规范在自有文件定义视图结构体）
type LogininforExportVo struct {
	InfoId        int64      `excel:"序号"`
	UserName      string     `excel:"用户账号"`
	Status        string     `excel:"登录状态"` // readConverterExp: 0=成功,1=失败（已转换）
	Ipaddr        string     `excel:"登录地址"`
	LoginLocation string     `excel:"登录地点"`
	Browser       string     `excel:"浏览器"`
	Os            string     `excel:"操作系统"`
	Msg           string     `excel:"提示消息"`
	LoginTime     *time.Time `excel:"访问时间"`
}

// SysLogininforService 系统访问记录业务（对应 SysLogininforServiceImpl）
type SysLogininforService struct {
	repo    *repos.LogininforRepo    // 分页/删除（新增方法）
	sysRepo *sysrepos.LogininforRepo // 新增/清空等既有方法（只读复用）
}

// NewSysLogininforService 构造
func NewSysLogininforService() *SysLogininforService {
	return &SysLogininforService{
		repo:    repos.NewLogininforRepo(dbpkg.DB()),
		sysRepo: sysrepos.NewLogininforRepo(dbpkg.DB()),
	}
}

// SelectLogininforList 查询系统登录日志集合（分页；pd 为 nil 时查询全部，用于导出）
// 返回 列表、总数、错误
func (s *SysLogininforService) SelectLogininforList(q *models.SysLogininfor, params map[string]string, pd *page.Domain) ([]models.SysLogininfor, int64, error) {
	return s.repo.SelectLogininforPage(q, params, pd)
}

// DeleteLogininforByIds 批量删除系统登录日志（返回受影响行数）
func (s *SysLogininforService) DeleteLogininforByIds(ids []int64) (int64, error) {
	return s.repo.DeleteLogininforByIds(ids)
}

// CleanLogininfor 清空系统登录日志（对应 cleanLogininfor）
func (s *SysLogininforService) CleanLogininfor() error {
	return s.sysRepo.EmptyLogininfor()
}

// UnlockLogininfor 账户解锁（对应 SysLogininforController.unlock → SysPasswordService.clearLoginRecordCache：
// 清除登录账户密码错误次数缓存 pwd_err_cnt:{userName}）
func (s *SysLogininforService) UnlockLogininfor(userName string) {
	key := auth.PwdErrCntKey + userName
	if redisx.HasKey(key) {
		redisx.DeleteObject(key)
	}
}

// ToExportVo 转换为导出视图（对应 Java @Excel 的 readConverterExp 转换）
func (s *SysLogininforService) ToExportVo(list []models.SysLogininfor) []LogininforExportVo {
	result := make([]LogininforExportVo, 0, len(list))
	for _, item := range list {
		result = append(result, LogininforExportVo{
			InfoId:        item.InfoId,
			UserName:      item.UserName,
			Status:        logininforStatusText(item.Status),
			Ipaddr:        item.Ipaddr,
			LoginLocation: item.LoginLocation,
			Browser:       item.Browser,
			Os:            item.Os,
			Msg:           item.Msg,
			LoginTime:     item.LoginTime,
		})
	}
	return result
}

// logininforStatusText 登录状态转换（0成功 1失败）
func logininforStatusText(status string) string {
	switch status {
	case "0":
		return "成功"
	case "1":
		return "失败"
	default:
		return status
	}
}
