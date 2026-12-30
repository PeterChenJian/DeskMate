// DeskMate for macOS uses the system AppKit and CoreGraphics frameworks.
package main

import (
	"errors"
	"fmt"
	"github.com/ebitengine/purego"
	"strconv"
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
	if key == "power" || err != nil || e != nil || v < 1 || v > 100 || write == nil || write(uint32(id), float32(v)/100) != 0 {
		return errors.New("brightness unavailable")
	}
	return nil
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
		var level float32
		if read != nil && write != nil && read(uint32(id), &level) == 0 && level >= 0 && level <= 1 {
			result[key] = int(level*100 + .5)
		}
	}
	return result
}
