// Package services 监控模块业务层。
// ServerService 服务器监控（对应 com.ruoyi.framework.web.domain.Server 及其 copyTo 采集逻辑）。
//
// 说明：任务要求使用 gopsutil/v3，但该依赖实际未写入 go.mod（且其传递依赖不在本地缓存），
// 按约定禁止修改 go.mod/go.sum，故以标准库 + 构建标签等价实现（Windows: kernel32 API；
// Linux: /proc 与 syscall.Statfs），输出 JSON 字段与 Java 版完全一致。
// Jvm 部分以 Go runtime.MemStats + runtime.Version() 等价填充。
package services

import (
	"fmt"
	"math"
	"net"
	"os"
	"runtime"
	"strings"
	"time"

	"ruoyi/app/Entities"
)

// processStartTime 进程启动时间（对应 DateUtils.getServerStartDate，包初始化时记录）
var processStartTime = time.Now()

// goVmName 运行时名称（对应 Jvm.getName → getVmName，Go 版展示为 Go Runtime）
const goVmName = "Go Runtime"

// sysFileStore 磁盘分区原始信息（对应 oshi OSFileStore）
type sysFileStore struct {
	dirName     string // 盘符路径（挂载点，对应 fs.getMount）
	sysTypeName string // 盘符类型/文件系统（对应 fs.getType）
	typeName    string // 文件类型/卷标（对应 fs.getName）
	total       uint64 // 总大小
	free        uint64 // 可用大小（对应 fs.getUsableSpace）
}

// ServerService 服务器信息服务（对应 Server.copyTo）
type ServerService struct{}

// NewServerService 构造
func NewServerService() *ServerService { return &ServerService{} }

// GetServerInfo 采集服务器信息（对应 Server.copyTo）
func (s *ServerService) GetServerInfo() *entities.Server {
	server := &entities.Server{
		Cpu:      s.buildCpu(),
		Mem:      s.buildMem(),
		Jvm:      s.buildJvm(),
		Sys:      s.buildSys(),
		SysFiles: s.buildSysFiles(),
	}
	return server
}

// buildCpu 设置CPU信息（对应 setCpuInfo，采样间隔1秒）
func (s *ServerService) buildCpu() entities.ServerCpu {
	cpuNum, user, sys, idle, wait, total := sysCpuLoad()
	// CPU总使用率 = 1 - 空闲占比（对应 Java Cpu.getTotal：Arith.round(Arith.mul(totalCpu, 100), 2)）
	totalUsage := 0.0
	if total > 0 {
		totalUsage = sysRound((1-float64(idle)/float64(total))*100, 2)
	}
	return entities.ServerCpu{
		CpuNum: cpuNum,
		Total:  totalUsage,
		Sys:    sysTickPercent(sys, total),
		Used:   sysTickPercent(user, total),
		Wait:   sysTickPercent(wait, total),
		Free:   sysTickPercent(idle, total),
	}
}

// sysTickPercent tick 占比转百分比（对应 Arith.round(Arith.mul(x / total, 100), 2)）
func sysTickPercent(part, total uint64) float64 {
	if total == 0 {
		return 0
	}
	return sysRound(float64(part)/float64(total)*100, 2)
}

// buildMem 设置内存信息（对应 setMemInfo；GB 保留2位小数）
func (s *ServerService) buildMem() entities.ServerMem {
	total, free, err := sysMemory()
	if err != nil {
		return entities.ServerMem{}
	}
	used := total - free
	return entities.ServerMem{
		Total: sysDivScale(float64(total), 1<<30, 2),
		Used:  sysDivScale(float64(used), 1<<30, 2),
		Free:  sysDivScale(float64(free), 1<<30, 2),
		Usage: sysRound(sysDivScale(float64(used), float64(total), 4)*100, 2),
	}
}

// buildJvm 设置虚拟机信息（对应 setJvmInfo；Go 版用 runtime.MemStats 等价填充，单位 M）
func (s *ServerService) buildJvm() entities.ServerJvm {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	// HeapSys 已向系统申请的堆内存 ≈ JVM totalMemory；Sys 运行时向系统申请的总内存 ≈ maxMemory
	total := float64(ms.HeapSys)
	free := total - float64(ms.HeapAlloc)
	return entities.ServerJvm{
		Total:     sysDivScale(total, 1<<20, 2),
		Max:       sysDivScale(float64(ms.Sys), 1<<20, 2),
		Free:      sysDivScale(free, 1<<20, 2),
		Used:      sysDivScale(total-free, 1<<20, 2),
		Usage:     sysRound(sysDivScale(total-free, total, 4)*100, 2),
		Version:   runtime.Version(),
		Home:      runtime.GOROOT(),
		Name:      goVmName,
		StartTime: processStartTime.Format("2006-01-02 15:04:05"),
		RunTime:   sysTimeDistance(time.Now(), processStartTime),
		InputArgs: "[" + strings.Join(os.Args, ", ") + "]",
	}
}

// buildSys 设置服务器信息（对应 setSysInfo）
func (s *ServerService) buildSys() entities.ServerSys {
	userDir, _ := os.Getwd()
	return entities.ServerSys{
		ComputerName: serverHostName(),
		ComputerIp:   serverHostIp(),
		UserDir:      userDir,
		OsName:       runtime.GOOS,
		OsArch:       runtime.GOARCH,
	}
}

// buildSysFiles 设置磁盘信息（对应 setSysFiles）
func (s *ServerService) buildSysFiles() []entities.ServerSysFile {
	stores := sysFileStores()
	files := make([]entities.ServerSysFile, 0, len(stores))
	for _, st := range stores {
		used := st.total - st.free
		files = append(files, entities.ServerSysFile{
			DirName:     st.dirName,
			SysTypeName: st.sysTypeName,
			TypeName:    st.typeName,
			Total:       sysConvertFileSize(st.total),
			Free:        sysConvertFileSize(st.free),
			Used:        sysConvertFileSize(used),
			Usage:       sysRound(sysDivScale(float64(used), float64(st.total), 4)*100, 2),
		})
	}
	return files
}

// ---------------- 跨平台采集函数 ----------------
// sysCpuLoad 采集 CPU 信息（采样间隔1秒），返回 逻辑核心数、用户/系统/空闲/等待/总 tick 差值
// sysMemory 采集物理内存，返回 总量、可用、错误
// sysFileStores 采集磁盘分区列表
// 实现见 sysinfo_windows.go / sysinfo_linux.go / sysinfo_other.go（构建标签区分）

// ---------------- 通用工具（对应 Arith / DateUtils） ----------------

// sysRound 四舍五入保留 scale 位小数（对应 Arith.round）
func sysRound(v float64, scale int) float64 {
	pow := math.Pow(10, float64(scale))
	return math.Round(v*pow) / pow
}

// sysDivScale 除法保留 scale 位小数（对应 Arith.div，除数为0返回0）
func sysDivScale(v1, v2 float64, scale int) float64 {
	if v2 == 0 {
		return 0
	}
	return sysRound(v1/v2, scale)
}

// sysConvertFileSize 字节转换（对应 Server.convertFileSize）
func sysConvertFileSize(size uint64) string {
	const kb = 1024.0
	const mb = kb * 1024
	const gb = mb * 1024
	f := float64(size)
	switch {
	case f >= gb:
		return fmt.Sprintf("%.1f GB", f/gb)
	case f >= mb:
		if f/mb > 100 {
			return fmt.Sprintf("%.0f MB", f/mb)
		}
		return fmt.Sprintf("%.1f MB", f/mb)
	case f >= kb:
		if f/kb > 100 {
			return fmt.Sprintf("%.0f KB", f/kb)
		}
		return fmt.Sprintf("%.1f KB", f/kb)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

// sysTimeDistance 计算时间差（对应 DateUtils.timeDistance：X天X小时X分钟）
func sysTimeDistance(endDate, startTime time.Time) string {
	diff := endDate.Sub(startTime)
	if diff < 0 {
		diff = 0
	}
	day := int64(diff.Hours()) / 24
	hour := int64(diff.Hours()) % 24
	min := int64(diff.Minutes()) % 60
	return fmt.Sprintf("%d天%d小时%d分钟", day, hour, min)
}

// serverHostName 获取服务器名称（对应 IpUtils.getHostName）
func serverHostName() string {
	name, err := os.Hostname()
	if err != nil {
		return ""
	}
	return name
}

// serverHostIp 获取服务器IP（对应 IpUtils.getHostIp）
func serverHostIp() string {
	// 通过 UDP 连接探测出口 IP（不实际发包）
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			return addr.IP.String()
		}
	}
	// 兜底：取第一个非回环 IPv4
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
					return ipnet.IP.String()
				}
			}
		}
	}
	return "127.0.0.1"
}
