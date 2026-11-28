// Package services 监控模块业务层。
// SysOperLogService 操作日志业务（对应 SysOperLogServiceImpl）。
package services

import (
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/Monitor"
	sysrepos "ruoyi/app/Repositories/System"
)

// OperLogExportVo 操作日志导出视图（对应 Java SysOperLog 的 @Excel 列，
// 模型缺 excel 标签，按规范在自有文件定义视图结构体）
type OperLogExportVo struct {
	OperId        int64      `excel:"操作序号"`
	Title         string     `excel:"操作模块"`
	BusinessType  string     `excel:"业务类型"` // readConverterExp: 0=其它,1=新增,...（已转换）
	Method        string     `excel:"请求方法"`
	RequestMethod string     `excel:"请求方式"`
	OperatorType  string     `excel:"操作类别"` // readConverterExp: 0=其它,1=后台用户,2=手机端用户（已转换）
	OperName      string     `excel:"操作人员"`
	DeptName      string     `excel:"部门名称"`
	OperUrl       string     `excel:"请求地址"`
	OperIp        string     `excel:"操作地址"`
	OperLocation  string     `excel:"操作地点"`
	OperParam     string     `excel:"请求参数"`
	JsonResult    string     `excel:"返回参数"`
	Status        string     `excel:"状态"` // readConverterExp: 0=正常,1=异常（已转换）
	ErrorMsg      string     `excel:"错误消息"`
	OperTime      *time.Time `excel:"操作时间"`
	CostTime      string     `excel:"消耗时间"` // suffix: 毫秒（已拼接）
}

// SysOperLogService 操作日志业务（对应 SysOperLogServiceImpl）
type SysOperLogService struct {
	repo    *repos.OperLogRepo    // 分页/删除（新增方法）
	sysRepo *sysrepos.OperLogRepo // 详情/清空等既有方法（只读复用）
}

// NewSysOperLogService 构造
func NewSysOperLogService() *SysOperLogService {
	return &SysOperLogService{
		repo:    repos.NewOperLogRepo(dbpkg.DB()),
		sysRepo: sysrepos.NewOperLogRepo(dbpkg.DB()),
	}
}

// SelectOperLogList 查询系统操作日志集合（分页；pd 为 nil 时查询全部，用于导出）
func (s *SysOperLogService) SelectOperLogList(q *models.SysOperLog, params map[string]string, pd *page.Domain) ([]models.SysOperLog, int64, error) {
	return s.repo.SelectOperLogPage(q, params, pd)
}

// SelectOperLogById 查询操作日志详细（对应 selectOperLogById）
func (s *SysOperLogService) SelectOperLogById(operId int64) (*models.SysOperLog, error) {
	log, err := s.sysRepo.SelectOperLogById(operId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Java 版查询不到返回 null，控制器输出 data 为空的 success
			return nil, nil
		}
		return nil, err
	}
	return log, nil
}

// DeleteOperLogByIds 批量删除操作日志（返回受影响行数）
func (s *SysOperLogService) DeleteOperLogByIds(ids []int64) (int64, error) {
	return s.repo.DeleteOperLogByIds(ids)
}

// CleanOperLog 清空操作日志（对应 cleanOperLog）
func (s *SysOperLogService) CleanOperLog() error {
	return s.sysRepo.CleanOperLog()
}

// ToExportVo 转换为导出视图（对应 Java @Excel 的 readConverterExp 转换）
func (s *SysOperLogService) ToExportVo(list []models.SysOperLog) []OperLogExportVo {
	result := make([]OperLogExportVo, 0, len(list))
	for _, item := range list {
		result = append(result, OperLogExportVo{
			OperId:        item.OperId,
			Title:         item.Title,
			BusinessType:  operLogBusinessTypeText(item.BusinessType),
			Method:        item.Method,
			RequestMethod: item.RequestMethod,
			OperatorType:  operLogOperatorTypeText(item.OperatorType),
			OperName:      item.OperName,
			DeptName:      item.DeptName,
			OperUrl:       item.OperUrl,
			OperIp:        item.OperIp,
			OperLocation:  item.OperLocation,
			OperParam:     item.OperParam,
			JsonResult:    item.JsonResult,
			Status:        operLogStatusText(item.Status),
			ErrorMsg:      item.ErrorMsg,
			OperTime:      item.OperTime,
			CostTime:      formatCostTime(item.CostTime),
		})
	}
	return result
}

// operLogBusinessTypeText 业务类型转换（0=其它,1=新增,2=修改,3=删除,4=授权,5=导出,6=导入,7=强退,8=生成代码,9=清空数据）
func operLogBusinessTypeText(t int) string {
	labels := map[int]string{
		0: "其它", 1: "新增", 2: "修改", 3: "删除", 4: "授权",
		5: "导出", 6: "导入", 7: "强退", 8: "生成代码", 9: "清空数据",
	}
	if text, ok := labels[t]; ok {
		return text
	}
	return ""
}

// operLogOperatorTypeText 操作类别转换（0=其它,1=后台用户,2=手机端用户）
func operLogOperatorTypeText(t int) string {
	switch t {
	case 0:
		return "其它"
	case 1:
		return "后台用户"
	case 2:
		return "手机端用户"
	default:
		return ""
	}
}

// operLogStatusText 操作状态转换（0=正常,1=异常）
func operLogStatusText(status *int) string {
	if status == nil {
		return ""
	}
	switch *status {
	case 0:
		return "正常"
	case 1:
		return "异常"
	default:
		return ""
	}
}

// formatCostTime 消耗时间拼接毫秒后缀（对应 @Excel(suffix = "毫秒")）
func formatCostTime(costTime int64) string {
	if costTime <= 0 {
		return ""
	}
	return strconv.FormatInt(costTime, 10) + "毫秒"
}
