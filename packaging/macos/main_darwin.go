// DeskMate for macOS uses the system AppKit and WebKit frameworks.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func init() { runtime.LockOSThread() }

var sel = objc.RegisterName

func cls(name string) objc.ID { return objc.ID(objc.GetClass(name)) }
func str(s string) objc.ID    { return cls("NSString").Send(sel("stringWithUTF8String:"), s) }
func url(path string) objc.ID { return cls("NSURL").Send(sel("fileURLWithPath:"), str(path)) }
func framework(path string) uintptr {
	h, err := purego.Dlopen("/System/Library/"+path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	return h
}

type rect struct{ X, Y, W, H float64 }

var app, web objc.ID
var list func(uint32, *uint32, *uint32) int32
var mainID func() uint32
var read func(uint32, *float32) int32
var write func(uint32, float32) int32

func screens() []uint32 {
	var ids [32]uint32
	var count uint32
	if list(32, &ids[0], &count) != 0 {
		return nil
	}
	result := []uint32{mainID()}
	for _, id := range ids[:count] {
		if id != result[0] {
			result = append(result, id)
		}
	}
	return result
}
func report() {
	type display struct {
		ID         uint32
		Brightness int
	}
	result := []display{}
	for _, id := range screens() {
		var level float32
		percent := -1
		if read != nil && write != nil && read(id, &level) == 0 && level >= 0 && level <= 1 {
			percent = int(level*100 + .5)
		}
		result = append(result, display{id, percent})
	}
	data, _ := json.Marshal(result)
	web.Send(sel("evaluateJavaScript:completionHandler:"), str("window.updateScreens("+string(data)+")"), objc.ID(0))
}
func message(_ objc.ID, _ objc.SEL, _ objc.ID, msg objc.ID) {
	body := msg.Send(sel("body"))
	if body.Send(sel("isKindOfClass:"), cls("NSString")) == 0 {
		return
	}
	action := objc.Send[string](body, sel("UTF8String"))
	if action == "settings" {
		u := cls("NSURL").Send(sel("URLWithString:"), str("x-apple.systempreferences:com.apple.Displays-Settings.extension"))
		cls("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("openURL:"), u)
		return
	}
	parts := strings.Fields(action)
	if len(parts) == 3 && parts[0] == "set" && write != nil {
		target, e1 := strconv.ParseUint(parts[1], 10, 32)
		level, e2 := strconv.Atoi(parts[2])
		if e1 == nil && e2 == nil && level >= 1 && level <= 100 {
			for _, id := range screens() {
				if id == uint32(target) {
					write(id, float32(level)/100)
					break
				}
			}
		}
	}
	report()
}
func main() {
	framework("Frameworks/Cocoa.framework/Cocoa")
	framework("Frameworks/WebKit.framework/WebKit")
	cg := framework("Frameworks/CoreGraphics.framework/CoreGraphics")
	purego.RegisterLibFunc(&list, cg, "CGGetActiveDisplayList")
	purego.RegisterLibFunc(&mainID, cg, "CGMainDisplayID")
	// This optional interface is absent on some macOS releases and external panels.
	if h, err := purego.Dlopen("/System/Library/PrivateFrameworks/DisplayServices.framework/DisplayServices", purego.RTLD_LAZY); err == nil {
		if fn, e := purego.Dlsym(h, "DisplayServicesGetBrightness"); e == nil {
			purego.RegisterFunc(&read, fn)
		}
		if fn, e := purego.Dlsym(h, "DisplayServicesSetBrightness"); e == nil {
			purego.RegisterFunc(&write, fn)
		}
	}
	pool := cls("NSAutoreleasePool").Send(sel("new"))
	app = cls("NSApplication").Send(sel("sharedApplication"))
	app.Send(sel("setActivationPolicy:"), 0)
	delegate, err := objc.RegisterClass("DeskMateDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: message},
		{Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"), Fn: func(objc.ID, objc.SEL, objc.ID) bool { return true }},
	})
	if err != nil {
		panic(err)
	}
	handler := objc.ID(delegate).Send(sel("new"))
	app.Send(sel("setDelegate:"), handler)
	menu := cls("NSMenu").Send(sel("new"))
	bar := cls("NSMenuItem").Send(sel("new"))
	menu.Send(sel("addItem:"), bar)
	sub := cls("NSMenu").Send(sel("new"))
	sub.Send(sel("addItemWithTitle:action:keyEquivalent:"), str("Quit DeskMate"), sel("terminate:"), str("q"))
	bar.Send(sel("setSubmenu:"), sub)
	app.Send(sel("setMainMenu:"), menu)
	frame := rect{0, 0, 1110, 419}
	window := cls("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), frame, 7, 2, false)
	window.Send(sel("setTitle:"), str("DeskMate"))
	config := cls("WKWebViewConfiguration").Send(sel("new"))
	config.Send(sel("userContentController")).Send(sel("addScriptMessageHandler:name:"), handler, str("desk"))
	web = cls("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"), frame, config)
	window.Send(sel("setContentView:"), web)
	path, err := os.Executable()
	if err != nil {
		panic(err)
	}
	resources := filepath.Join(filepath.Dir(path), "..", "Resources")
	web.Send(sel("loadFileURL:allowingReadAccessToURL:"), url(filepath.Join(resources, "index.html")), url(resources))
	window.Send(sel("center"))
	window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	app.Send(sel("activateIgnoringOtherApps:"), true)
	app.Send(sel("run"))
	pool.Send(sel("drain"))
}
