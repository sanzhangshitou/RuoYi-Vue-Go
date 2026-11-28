//go:build !windows && !linux

// Package services 监控模块业务层。
// 其它平台（darwin/bsd 等）系统信息采集兜底：优先尝试 /proc（存在则可用），否则返回零值。
package services

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// sysCpuLoad 采集 CPU 信息（优先 /proc/stat，采样间隔1秒）
func sysCpuLoad() (cpuNum int, user, sys, idle, wait, total uint64) {
	cpuNum = runtime.NumCPU()
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuNum, 0, 0, 0, 0, 0
	}
	prev := parseCpuTicks(string(data))
	if prev == nil {
		return cpuNum, 0, 0, 0, 0, 0
	}
	time.Sleep(time.Second)
	data, err = os.ReadFile("/proc/stat")
	if err != nil {
		return cpuNum, 0, 0, 0, 0, 0
	}
	next := parseCpuTicks(string(data))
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
	total = user + nice + sys + idle + wait + irq + softirq + steal
	return cpuNum, user, sys, idle, wait, total
}

func parseCpuTicks(data string) []uint64 {
	for _, line := range strings.Split(data, "\n") {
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

// sysMemory 采集物理内存（优先 /proc/meminfo）
func sysMemory() (total, free uint64, err error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, nil
	}
	var memTotal, memAvail uint64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			memTotal, _ = strconv.ParseUint(fields[1], 10, 64)
		case "MemAvailable:", "MemFree:":
			memAvail, _ = strconv.ParseUint(fields[1], 10, 64)
		}
	}
	return memTotal * 1024, memAvail * 1024, nil
}

// sysFileStores 采集磁盘分区列表（无 /proc/self/mounts 时返回空）
func sysFileStores() []sysFileStore {
	data, err := os.ReadFile("/proc/self/mounts")
	if err != nil {
		return nil
	}
	var stores []sysFileStore
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		stores = append(stores, sysFileStore{
			dirName:     fields[1],
			sysTypeName: fields[2],
			typeName:    fields[0],
		})
	}
	return stores
}
