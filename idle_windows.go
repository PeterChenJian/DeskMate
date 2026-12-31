package main

import (
	"strings"
	"time"
	"unsafe"

	e "github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/sys/windows"
)

var (
	user32       = windows.NewLazySystemDLL("user32.dll")
	kernel32     = windows.NewLazySystemDLL("kernel32.dll")
	lastInput    = user32.NewProc("GetLastInputInfo")
	tickCount    = kernel32.NewProc("GetTickCount")
	inputDesktop = user32.NewProc("OpenInputDesktop")
	closeDesktop = user32.NewProc("CloseDesktop")
	desktopInfo  = user32.NewProc("GetUserObjectInformationW")
)

func init() {
	var name [85]uint16
	if n, _, _ := kernel32.NewProc("GetUserDefaultLocaleName").Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name))); n > 0 {
		defaultLocale = windows.UTF16ToString(name[:])
	}
}

func systemIdle() idleSample {
	var info struct{ size, tick uint32 }
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := lastInput.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return idleSample{}
	}
	now, _, _ := tickCount.Call()
	// Both tick counts wrap at 2^32 milliseconds.
	sample := idleSample{duration: time.Duration(uint32(now)-info.tick) * time.Millisecond, ok: true, locked: true}
	desk, _, _ := inputDesktop.Call(0, 0, 1) // DESKTOP_READOBJECTS
	if desk != 0 {
		defer closeDesktop.Call(desk)
		var name [256]uint16
		var needed uint32
		ok, _, _ := desktopInfo.Call(desk, 2, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&needed)))
		sample.locked = ok == 0 || !strings.EqualFold(windows.UTF16ToString(name[:]), "Default")
	}
	return sample
}
func presentView(string) { e.SetFullscreen(true) }
