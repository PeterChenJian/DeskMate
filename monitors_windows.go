package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	enumMonitors    = user32.NewProc("EnumDisplayMonitors")
	monitorInfo     = user32.NewProc("GetMonitorInfoW")
	enumDevices     = user32.NewProc("EnumDisplayDevicesW")
	dxva            = windows.NewLazySystemDLL("dxva2.dll")
	countPhysical   = dxva.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	getPhysical     = dxva.NewProc("GetPhysicalMonitorsFromHMONITOR")
	destroyPhysical = dxva.NewProc("DestroyPhysicalMonitor")
	getVCP          = dxva.NewProc("GetVCPFeatureAndVCPFeatureReply")
	setVCP          = dxva.NewProc("SetVCPFeature")
	unavailable     = errors.New("display control unavailable")
)

// EnumDisplayMonitors runs the callback synchronously. Reuse one callback
// thunk for the lifetime of the app, since Windows callbacks cannot be freed.
var enumeration struct {
	sync.Mutex
	items []winScreen
}

type winScreen struct {
	display
	monitor uintptr
	primary bool
}

var collectScreen = windows.NewCallback(func(h, _, _, _ uintptr) uintptr {
	var m struct {
		size         uint32
		bounds, work [4]int32
		flags        uint32
		device       [32]uint16
	}
	m.size = uint32(unsafe.Sizeof(m))
	if ok, _, _ := monitorInfo.Call(h, uintptr(unsafe.Pointer(&m))); ok == 0 {
		return 1
	}
	name := windows.UTF16ToString(m.device[:])
	d := display{ID: name, Name: strings.TrimPrefix(name, `\\.\`)}
	var dev struct {
		size        uint32
		name        [32]uint16
		description [128]uint16
		flags       uint32
		id, key     [128]uint16
	}
	dev.size = uint32(unsafe.Sizeof(dev))
	if ok, _, _ := enumDevices.Call(uintptr(unsafe.Pointer(&m.device[0])), 0, uintptr(unsafe.Pointer(&dev)), 1); ok != 0 {
		if id := windows.UTF16ToString(dev.id[:]); id != "" {
			d.ID = id
		}
		if desc := windows.UTF16ToString(dev.description[:]); desc != "" {
			d.Name += " · " + desc
		}
	}
	enumeration.items = append(enumeration.items, winScreen{d, h, m.flags&1 != 0})
	return 1
})

func winScreens() []winScreen {
	enumeration.Lock()
	defer enumeration.Unlock()
	enumeration.items = nil
	if ok, _, _ := enumMonitors.Call(0, 0, collectScreen, 0); ok == 0 {
		return nil
	}
	return enumeration.items
}
func monitors(selected string) screens {
	var s screens
	for _, m := range winScreens() {
		if m.primary {
			s.main = m.display
			continue
		}
		s.choices = append(s.choices, m.display)
		if m.ID == selected || (selected == "" && s.pad.ID == "") {
			s.pad = m.display
		}
	}
	return s
}

// Never guess which physical monitor to change in a cloned display group.
func (m winScreen) physical() uintptr {
	var count uint32
	var p struct {
		handle      uintptr
		description [128]uint16
	}
	if countPhysical.Find() != nil || getPhysical.Find() != nil || destroyPhysical.Find() != nil || getVCP.Find() != nil || setVCP.Find() != nil {
		return 0
	}
	if ok, _, _ := countPhysical.Call(m.monitor, uintptr(unsafe.Pointer(&count))); ok == 0 || count != 1 {
		return 0
	}
	if ok, _, _ := getPhysical.Call(m.monitor, 1, uintptr(unsafe.Pointer(&p))); ok == 0 {
		return 0
	}
	return p.handle
}
func vcp(h, code uintptr) (uint32, uint32, bool) {
	var value, limit uint32
	ok, _, _ := getVCP.Call(h, code, 0, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&limit)))
	return value, limit, ok != 0
}

// WMI identifies laptop panels by PnP instance, with an extra output suffix.
// Only invoke the method for an exact, unique match.
func (d display) panel(percent string) (int, error) {
	parts := strings.Split(d.ID, "#")
	if len(parts) != 4 || !strings.EqualFold(parts[0], `\\?\DISPLAY`) {
		return 0, unavailable
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return 0, err
	}
	const script = `$ErrorActionPreference='Stop'
 $class='WmiMonitorBrightness'
 if ($env:DM_LEVEL) { $class+='Methods' }
 $panels=@(Get-CimInstance -Namespace root/WMI -ClassName $class | Where-Object { $_.Active -and ($_.InstanceName -replace '_[0-9]+$','') -eq $env:DM_PANEL })
 if ($panels.Count -ne 1) { exit 1 }
 if ($env:DM_LEVEL) {
 $r=Invoke-CimMethod -InputObject $panels[0] -MethodName WmiSetBrightness -Arguments @{Timeout=[uint32]0;Brightness=[byte]$env:DM_LEVEL}
 if ($r.ReturnValue -ne 0) { exit 1 }
 $env:DM_LEVEL
 } else { $panels[0].CurrentBrightness }`
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), `DM_PANEL=DISPLAY\`+parts[1]+`\`+parts[2], "DM_LEVEL="+percent)
	out, err := cmd.Output()
	if err != nil {
		return 0, unavailable
	}
	return strconv.Atoi(strings.TrimSpace(string(out)))
}

func (d display) change(key, arg string) error {
	for _, m := range winScreens() {
		if m.ID != d.ID || m.primary != (key == "main") {
			continue
		}
		h := m.physical()
		if h != 0 {
			defer destroyPhysical.Call(h)
		}
		if key == "power" {
			if h == 0 || (arg != "0" && arg != "4") {
				return unavailable
			}
			if _, _, ok := vcp(h, 0xd6); !ok {
				return unavailable
			}
			level := uintptr(1)
			if arg == "4" {
				level = 4
			}
			if ok, _, _ := setVCP.Call(h, 0xd6, level); ok == 0 {
				return unavailable
			}
			return nil
		}
		n, err := strconv.Atoi(arg)
		if (key != "main" && key != "pad") || err != nil || n < 1 || n > 100 {
			return unavailable
		}
		if h != 0 {
			if _, limit, ok := vcp(h, 0x10); ok && limit > 0 && limit <= 65535 {
				if ok, _, _ := setVCP.Call(h, 0x10, uintptr(max(1, (n*int(limit)+50)/100))); ok == 0 {
					return unavailable
				}
				return nil
			}
		}
		_, err = d.panel(fmt.Sprint(n))
		return err
	}
	return unavailable
}
func (s screens) snapshot() map[string]any {
	result := map[string]any{"choices": s.choices}
	for _, m := range winScreens() {
		key := "main"
		if !m.primary {
			key = "pad"
			if m.ID != s.pad.ID {
				continue
			}
		} else if m.ID != s.main.ID {
			continue
		}
		result[key+"_name"] = m.Name
		result[key+"_id"] = m.ID
		h := m.physical()
		if h != 0 {
			defer destroyPhysical.Call(h)
			if !m.primary {
				if state, _, ok := vcp(h, 0xd6); ok && state >= 1 && state <= 5 {
					result["power"] = state == 1
				}
			}
			if n, limit, ok := vcp(h, 0x10); ok && limit > 0 && limit <= 65535 && n <= limit {
				result[key] = int((n*100 + limit/2) / limit)
				continue
			}
		}
		if n, err := m.panel(""); err == nil && n >= 0 && n <= 100 {
			result[key] = n
		}
	}
	return result
}
