package main

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func prepareSensorCommand(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// Only launch PowerShell when a hardware monitor is providing WMI sensors.
func sensorProvider() string {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err := windows.Process32First(h, &p); err == nil; err = windows.Process32Next(h, &p) {
		name := windows.UTF16ToString(p.ExeFile[:])
		for _, app := range []string{"LibreHardwareMonitor", "OpenHardwareMonitor"} {
			if strings.EqualFold(name, app+".exe") {
				return app
			}
		}
	}
	return ""
}
func readMetrics(ctx context.Context) metrics {
	var m metrics
	var mem struct {
		Length, Load     uint32
		Total, Available uint64
		Other            [5]uint64
	}
	mem.Length = uint32(unsafe.Sizeof(mem))
	if ok, _, _ := kernel32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&mem))); ok != 0 {
		m.used, m.total = mem.Total-mem.Available, mem.Total
	}
	if provider := sensorProvider(); provider != "" {
		dir, err := windows.GetSystemDirectory()
		if err == nil {
			script := `$s=Get-CimInstance -Namespace root/` + provider + ` -ClassName Sensor -Filter "SensorType='Temperature'"; ConvertTo-Json -Compress -InputObject @($s|Select-Object Identifier,Name,Value)`
			cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script)
			prepareSensorCommand(cmd)
			out, err := cmd.Output()
			var rows []struct {
				Identifier, Name string
				Value            float64
			}
			if err == nil && json.Unmarshal(out, &rows) == nil {
				for _, row := range rows {
					id := strings.ToLower(row.Identifier)
					if strings.Contains(id, "cpu") {
						m.cpu = max(m.cpu, temperature(row.Value))
					}
					if strings.Contains(id, "gpu") && strings.Contains(strings.ToLower(row.Name), "core") {
						m.gpu = max(m.gpu, temperature(row.Value))
					}
				}
			}
		}
	}
	if m.gpu == 0 {
		m.gpu = nvidiaTemperature(ctx)
	}
	return m
}
