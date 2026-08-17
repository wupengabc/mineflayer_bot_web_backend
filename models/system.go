package models

import (
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"runtime"
	"time"
)

func GetMemoryInfo() (int, int) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0
	}

	totalMB := int(v.Total / (1024 * 1024))
	freeMB := int(v.Free / (1024 * 1024))

	return totalMB, freeMB
}

func GetGolangVersion() string {
	return runtime.Version()
}

func GetSystemTime() string {
	nowTime := time.Now().Local()
	return nowTime.Format("2006/01/02 15:04:05")
}

func GetSystemCpuType() string {
	cpuType, err := cpu.Info()
	if err != nil {
		return "未知"
	} else {
		return cpuType[0].ModelName
	}
}

func GetSystemVersion() string {
	return runtime.GOOS
}
