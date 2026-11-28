//go:build linux

// Package services 监控模块业务层。
// Linux 平台系统信息采集（等价替代 oshi/gopsutil：/proc 与 syscall，仅使用标准库）。
package services

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// procStatFields 读取 /proc/stat 首行 CPU 累计值
// 字段顺序：user nice system idle iowait irq softirq steal guest guest_nice
func procStatFields() []uint64 {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		values := make([]uint64, 0, len(fields))
		for _, f := range fields {
			if v, err := strconv.ParseUint(f, 10, 64); err == nil {
				values = append(values, v)
			} else {
				values = append(values, 0)
			}
		}
		return values
	}
	return nil
}

// sysCpuLoad 采集 CPU 信息：/proc/stat 两次采样（间隔1秒，对应 OSHI_WAIT_SECOND）
// tick 差值含义与 Java 版 oshi 一致：user/nice/system/idle/iowait/irq/softirq/steal
func sysCpuLoad() (cpuNum int, user, sys, idle, wait, total uint64) {
	cpuNum = runtime.NumCPU()
	prev := procStatFields()
	if prev == nil {
		return cpuNum, 0, 0, 0, 0, 0
	}
	time.Sleep(time.Second)
	next := procStatFields()
	if next == nil || len(next) < 8 || len(prev) < 8 {
		return cpuNum, 0, 0, 0, 0, 0
	}
	delta := func(i int) uint64 {
		if next[i] > prev[i] {
			return next[i] - prev[i]
		}
		return 0
	}
	user = delta(0)
	nice := delta(1)
	sys = delta(2)
	idle = delta(3)
	wait = delta(4)
	irq := delta(5)
	softirq := delta(6)
	steal := delta(7)
	// 对应 Java totalCpu = user + nice + cSys + idle + iowait + irq + softirq + steal
	total = user + nice + sys + idle + wait + irq + softirq + steal
	return cpuNum, user, sys, idle, wait, total
}

// sysMemory 采集物理内存：/proc/meminfo 的 MemTotal / MemAvailable
func sysMemory() (total, free uint64, err error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, err
	}
	var memTotal, memAvail uint64
	haveAvail := false
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			memTotal, _ = strconv.ParseUint(fields[1], 10, 64)
		case "MemAvailable:":
			memAvail, _ = strconv.ParseUint(fields[1], 10, 64)
			haveAvail = true
		}
	}
	if memTotal == 0 {
		return 0, 0, nil
	}
	if !haveAvail {
		// 兜底使用 MemFree
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "MemFree:" {
				memAvail, _ = strconv.ParseUint(fields[1], 10, 64)
			}
		}
	}
	// /proc/meminfo 单位为 kB
	return memTotal * 1024, memAvail * 1024, nil
}

// linuxDiskFsTypes 允许展示的本地磁盘文件系统类型（对应 oshi FileSystem.getFileStores 的过滤范围）
var linuxDiskFsTypes = map[string]bool{
	"ext2": true, "ext3": true, "ext4": true, "xfs": true, "btrfs": true,
	"zfs": true, "nfs": true, "nfs4": true, "ntfs": true, "ntfs3": true,
	"exfat": true, "vfat": true, "f2fs": true, "jfs": true, "fuseblk": true,
}

// sysFileStores 采集磁盘分区列表：/proc/self/mounts + syscall.Statfs
func sysFileStores() []sysFileStore {
	data, err := os.ReadFile("/proc/self/mounts")
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	stores := make([]sysFileStore, 0, 4)
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		device, mount, fsType := fields[0], fields[1], fields[2]
		if !linuxDiskFsTypes[fsType] || seen[mount] {
			continue
		}
		seen[mount] = true
		var st syscall.Statfs_t
		if err := syscall.Statfs(mount, &st); err != nil {
			continue
		}
		blockSize := uint64(st.Bsize)
		total := uint64(st.Blocks) * blockSize
		free := uint64(st.Bavail) * blockSize // 可用大小（对应 oshi usable space）
		if total == 0 {
			continue
		}
		stores = append(stores, sysFileStore{
			dirName:     mount,
			sysTypeName: fsType,
			typeName:    device,
			total:       total,
			free:        free,
		})
	}
	return stores
}
