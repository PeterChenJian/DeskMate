// DeskMate for macOS uses the system AppKit and CoreGraphics frameworks.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ebitengine/purego"
)

func framework(path string) uintptr {
	h, err := purego.Dlopen("/System/Library/"+path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	return h
}

var list func(uint32, *uint32, *uint32) int32
var mainID func() uint32
var read func(uint32, *float32) int32
var write func(uint32, float32) int32
var builtin func(uint32) uint32
var coreSet func(uint32, float64)
var coreGet func(uint32) float64

func panelLevel(id uint32) (float64, bool) {
	var v float32
	if read != nil && read(id, &v) == 0 && v >= 0 && v <= 1 {
		return float64(v), true
	}
	if builtin(id) != 0 && coreGet != nil {
		n := coreGet(id)
		if n >= 0 && n <= 1 {
			return n, true
		}
	}
	return 0, false
}

func screenIDs() []uint32 {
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
func init() {

	cg := framework("Frameworks/CoreGraphics.framework/CoreGraphics")
	purego.RegisterLibFunc(&list, cg, "CGGetActiveDisplayList")
	purego.RegisterLibFunc(&mainID, cg, "CGMainDisplayID")
	purego.RegisterLibFunc(&builtin, cg, "CGDisplayIsBuiltin")
	if h, err := purego.Dlopen("/System/Library/Frameworks/CoreDisplay.framework/CoreDisplay", purego.RTLD_LAZY); err == nil {
		if fn, e := purego.Dlsym(h, "CoreDisplay_Display_SetUserBrightness"); e == nil {
			purego.RegisterFunc(&coreSet, fn)
		}
		if fn, e := purego.Dlsym(h, "CoreDisplay_Display_GetUserBrightness"); e == nil {
			purego.RegisterFunc(&coreGet, fn)
		}
	}
	previewPanel = func(raw string, v int) {
		id, err := strconv.ParseUint(raw, 10, 32)
		if err == nil && v >= 1 && v <= 100 && write != nil && builtin(uint32(id)) != 0 && slices.Contains(screenIDs(), uint32(id)) {
			write(uint32(id), float32(v)/100)
		}
	}
	// This optional interface is absent on some macOS releases and external panels.
	if h, err := purego.Dlopen("/System/Library/PrivateFrameworks/DisplayServices.framework/DisplayServices", purego.RTLD_LAZY); err == nil {
		if fn, e := purego.Dlsym(h, "DisplayServicesGetBrightness"); e == nil {
			purego.RegisterFunc(&read, fn)
		}
		if fn, e := purego.Dlsym(h, "DisplayServicesSetBrightness"); e == nil {
			purego.RegisterFunc(&write, fn)
		}
	}

}
func monitors(selected string) screens {
	var s screens
	for i, id := range screenIDs() {
		d := display{ID: fmt.Sprint(id), Name: fmt.Sprintf("#%d", i+1)}
		if i == 0 {
			s.main = d
			continue
		}
		s.choices = append(s.choices, d)
		if d.ID == selected || (i == 1 && selected == "") {
			s.pad = d
		}
	}
	return s
}
func (d display) change(key, arg string) error {
	id, err := strconv.ParseUint(d.ID, 10, 32)
	v, e := strconv.Atoi(arg)
	if (key != "main" && key != "pad") || err != nil || e != nil || v < 1 || v > 100 {
		return errors.New("invalid display or brightness")
	}
	target := uint32(id)
	if !slices.Contains(screenIDs(), target) {
		return errors.New("display disconnected")
	}
	set := func() int32 {
		if write == nil {
			return -1
		}
		return write(target, float32(v)/100)
	}
	if builtin(target) == 0 {
		if set() != 0 {
			return errors.New("brightness unavailable")
		}
		return nil
	}
	var fallback func()
	if coreSet != nil {
		fallback = func() {
			if builtin(target) != 0 && slices.Contains(screenIDs(), target) {
				coreSet(target, float64(v)/100)
			}
		}
	}
	return applyPanelBrightness(v, func() (float64, bool) { return panelLevel(target) }, set, fallback, time.Sleep)
}
func (s screens) snapshot() map[string]any {
	result := map[string]any{"choices": s.choices}
	for key, d := range map[string]display{"main": s.main, "pad": s.pad} {
		if d.ID == "" {
			continue
		}
		result[key+"_name"] = d.Name
		result[key+"_id"] = d.ID
		id, _ := strconv.ParseUint(d.ID, 10, 32)
		target := uint32(id)
		if level, ok := panelLevel(target); ok && (write != nil || (builtin(target) != 0 && coreSet != nil)) {
			result[key] = int(level*100 + .5)
		}
	}
	return result
}
