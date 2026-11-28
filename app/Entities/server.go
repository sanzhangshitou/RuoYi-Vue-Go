// Package entities 视图对象（对应 Java 版 domain/vo）。
// 服务器监控相关对象（对应 com.ruoyi.framework.web.domain.Server 及 server 子包）。
package entities

// Server 服务器相关信息（对应 Java Server，JSON 字段名与前端服务器监控页保持一致）
type Server struct {
	Cpu      ServerCpu       `json:"cpu"`      // CPU相关信息（对应 server/Cpu）
	Mem      ServerMem       `json:"mem"`      // 內存相关信息（对应 server/Mem）
	Jvm      ServerJvm       `json:"jvm"`      // 虚拟机相关信息（对应 server/Jvm，Go 版以 runtime 等价填充）
	Sys      ServerSys       `json:"sys"`      // 服务器相关信息（对应 server/Sys）
	SysFiles []ServerSysFile `json:"sysFiles"` // 磁盘相关信息（对应 server/SysFile 列表）
}

// ServerCpu CPU相关信息（对应 Java Cpu；字段为已换算好的使用率）
type ServerCpu struct {
	CpuNum int     `json:"cpuNum"` // 核心数
	Total  float64 `json:"total"`  // CPU总的使用率（对应 Cpu.getTotal：totalCpu * 100）
	Sys    float64 `json:"sys"`    // CPU系统使用率
	Used   float64 `json:"used"`   // CPU用户使用率
	Wait   float64 `json:"wait"`   // CPU当前等待率
	Free   float64 `json:"free"`   // CPU当前空闲率
}

// ServerMem 內存相关信息（对应 Java Mem；单位 GB，保留2位小数）
type ServerMem struct {
	Total float64 `json:"total"` // 内存总量
	Used  float64 `json:"used"`  // 已用内存
	Free  float64 `json:"free"`  // 剩余内存
	Usage float64 `json:"usage"` // 使用率
}

// ServerJvm 虚拟机相关信息（对应 Java Jvm；Go 版以 runtime.MemStats 等价填充，单位 M）
type ServerJvm struct {
	Total     float64 `json:"total"`     // 当前运行时占用的内存总数(M)
	Max       float64 `json:"max"`       // 运行时最大可用内存总数(M)
	Free      float64 `json:"free"`      // 运行时空闲内存(M)
	Used      float64 `json:"used"`      // 已用内存(M)
	Usage     float64 `json:"usage"`     // 使用率
	Version   string  `json:"version"`   // 运行时版本（对应 java.version → runtime.Version）
	Home      string  `json:"home"`      // 运行时路径（对应 java.home → runtime.GOROOT）
	Name      string  `json:"name"`      // 虚拟机名称（对应 getVmName）
	StartTime string  `json:"startTime"` // 启动时间
	RunTime   string  `json:"runTime"`   // 运行时长（X天X小时X分钟）
	InputArgs string  `json:"inputArgs"` // 运行参数
}

// ServerSys 服务器相关信息（对应 Java Sys）
type ServerSys struct {
	ComputerName string `json:"computerName"` // 服务器名称
	ComputerIp   string `json:"computerIp"`   // 服务器IP
	UserDir      string `json:"userDir"`      // 项目路径
	OsName       string `json:"osName"`       // 操作系统
	OsArch       string `json:"osArch"`       // 系统架构
}

// ServerSysFile 系统文件（磁盘）相关信息（对应 Java SysFile）
type ServerSysFile struct {
	DirName     string  `json:"dirName"`     // 盘符路径
	SysTypeName string  `json:"sysTypeName"` // 盘符类型（文件系统）
	TypeName    string  `json:"typeName"`    // 文件类型（卷标/设备名）
	Total       string  `json:"total"`       // 总大小（人类可读）
	Free        string  `json:"free"`        // 剩余大小
	Used        string  `json:"used"`        // 已经使用量
	Usage       float64 `json:"usage"`       // 资源的使用率
}
