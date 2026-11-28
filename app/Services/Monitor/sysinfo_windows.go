//go:build windows

// Package services 监控模块业务层。
// Windows 平台系统信息采集（等价替代 oshi/gopsutil：kernel32 API，仅使用标准库）。
package services

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// kernel32 相关 API（对应 Java 版 oshi 在 Windows 下的数据来源）
var (
	kernel32DLL               = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemTimes        = kernel32DLL.NewProc("GetSystemTimes")
	procGlobalMemoryStatusEx  = kernel32DLL.NewProc("GlobalMemoryStatusEx")
	procGetLogicalDrives      = kernel32DLL.NewProc("GetLogicalDrives")
	procGetDiskFreeSpaceExW   = kernel32DLL.NewProc("GetDiskFreeSpaceExW")
	procGetVolumeInformationW = kernel32DLL.NewProc("GetVolumeInformationW")
)

// memoryStatusEx 对应 Windows MEMORYSTATUSEX 结构
type memoryStatusEx struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

// sysCpuLoad 采集 CPU 信息：GetSystemTimes 两次采样（间隔1秒，对应 OSHI_WAIT_SECOND），
// FILETIME 为 100ns 单位，kernelTime 含 idleTime，故 sys = kernel - idle
func sysCpuLoad() (cpuNum int, user, sys, idle, wait, total uint64) {
	cpuNum = runtime.NumCPU()
	var idle1, kern1, user1 syscall.Filetime
	if r, _, _ := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle1)),
		uintptr(unsafe.Pointer(&kern1)),
		uintptr(unsafe.Pointer(&user1))); r == 0 {
		return cpuNum, 0, 0, 0, 0, 0
	}
	time.Sleep(time.Second)
	var idle2, kern2, user2 syscall.Filetime
	if r, _, _ := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle2)),
		uintptr(unsafe.Pointer(&kern2)),
		uintptr(unsafe.Pointer(&user2))); r == 0 {
		return cpuNum, 0, 0, 0, 0, 0
	}
	ft := func(f syscall.Filetime) uint64 {
		return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime)
	}
	idle = ft(idle2) - ft(idle1)
	kern := ft(kern2) - ft(kern1)
	user = ft(user2) - ft(user1)
	sys = kern - idle
	// Windows 无 iowait
	wait = 0
	total = user + sys + idle
	return cpuNum, user, sys, idle, wait, total
}

// sysMemory 采集物理内存：GlobalMemoryStatusEx
func sysMemory() (total, free uint64, err error) {
	var ms memoryStatusEx
	ms.dwLength = uint32(unsafe.Sizeof(ms))
	if r, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms))); r == 0 {
		return 0, 0, err
	}
	return ms.ullTotalPhys, ms.ullAvailPhys, nil
}

// sysFileStores 采集磁盘分区列表：GetLogicalDrives 位掩码遍历盘符，
// GetDiskFreeSpaceEx 取容量，GetVolumeInformationW 取卷标与文件系统类型
func sysFileStores() []sysFileStore {
	mask, _, _ := procGetLogicalDrives.Call()
	if mask == 0 {
		return nil
	}
	stores := make([]sysFileStore, 0, 4)
	for i := 0; i < 26; i++ {
		if mask&(1<<uintptr(i)) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		var freeAvail, totalBytes, totalFree uint64
		rootPtr, err := syscall.UTF16PtrFromString(root)
		if err != nil {
			continue
		}
		r, _, _ := procGetDiskFreeSpaceExW.Call(
			uintptr(unsafe.Pointer(rootPtr)),
			uintptr(unsafe.Pointer(&freeAvail)),
			uintptr(unsafe.Pointer(&totalBytes)),
			uintptr(unsafe.Pointer(&totalFree)))
		if r == 0 || totalBytes == 0 {
			// 无介质的驱动器（如空光驱）跳过
			continue
		}
		volName, fsName := volumeInformation(rootPtr)
		stores = append(stores, sysFileStore{
			dirName:     root,
			sysTypeName: fsName,
			typeName:    volName,
			total:       totalBytes,
			free:        totalFree,
		})
	}
	return stores
}

// volumeInformation 获取卷标与文件系统类型（对应 oshi OSFileStore 的 name/type）
func volumeInformation(rootPtr *uint16) (volName, fsName string) {
	volBuf := make([]uint16, 261)
	fsBuf := make([]uint16, 32)
	r, _, _ := procGetVolumeInformationW.Call(
		uintptr(unsafe.Pointer(rootPtr)),
		uintptr(unsafe.Pointer(&volBuf[0])),
		uintptr(len(volBuf)),
		0, 0, 0,
		uintptr(unsafe.Pointer(&fsBuf[0])),
		uintptr(len(fsBuf)))
	if r == 0 {
		return "", ""
	}
	return syscall.UTF16ToString(volBuf), syscall.UTF16ToString(fsBuf)
}
