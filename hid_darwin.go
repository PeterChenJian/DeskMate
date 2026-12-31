package main

import (
	"sync"

	"github.com/ebitengine/purego"
)

// IOHID temperature events are optional. Resolve all symbols before making
// any calls so a missing private API leaves the macmon fallback available.
type hidAPI struct {
	create       func(uintptr) uintptr
	match        func(uintptr, uintptr)
	services     func(uintptr) uintptr
	property     func(uintptr, uintptr) uintptr
	event        func(uintptr, int64, int32, int64) uintptr
	value        func(uintptr, int64) float64
	release      func(uintptr)
	makeString   func(uintptr, string, uint32) uintptr
	getString    func(uintptr, *byte, int64, uint32) uint8
	stringType   func() uintptr
	typeID       func(uintptr) uintptr
	number       func(uintptr, int64, *int32) uintptr
	dictionary   func(uintptr, *uintptr, *uintptr, int64, uintptr, uintptr) uintptr
	count        func(uintptr) int64
	at           func(uintptr, int64) uintptr
	keys, values uintptr
}

var hid = sync.OnceValue(func() *hidAPI {
	var h hidAPI
	for name, bindings := range map[string]map[string]any{
		"IOKit": {
			"IOHIDEventSystemClientCreate":       &h.create,
			"IOHIDEventSystemClientSetMatching":  &h.match,
			"IOHIDEventSystemClientCopyServices": &h.services,
			"IOHIDServiceClientCopyProperty":     &h.property,
			"IOHIDServiceClientCopyEvent":        &h.event,
			"IOHIDEventGetFloatValue":            &h.value,
		},
		"CoreFoundation": {
			"CFRelease":                       &h.release,
			"CFStringCreateWithCString":       &h.makeString,
			"CFStringGetCString":              &h.getString,
			"CFStringGetTypeID":               &h.stringType,
			"CFGetTypeID":                     &h.typeID,
			"CFNumberCreate":                  &h.number,
			"CFDictionaryCreate":              &h.dictionary,
			"CFArrayGetCount":                 &h.count,
			"CFArrayGetValueAtIndex":          &h.at,
			"kCFTypeDictionaryKeyCallBacks":   &h.keys,
			"kCFTypeDictionaryValueCallBacks": &h.values,
		},
	} {
		lib, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			return nil
		}
		for symbol, dst := range bindings {
			addr, err := purego.Dlsym(lib, symbol)
			if err != nil || addr == 0 {
				return nil
			}
			if ptr, ok := dst.(*uintptr); ok {
				*ptr = addr
			} else {
				purego.RegisterFunc(dst, addr)
			}
		}
	}
	return &h
})

const utf8Encoding = 0x08000100

func hidGPU() int {
	h := hid()
	if h == nil {
		return 0
	}
	var keys, values [2]uintptr
	usage := [2]int32{0xff00, 5} // Apple vendor temperature sensor
	for i, key := range []string{"PrimaryUsagePage", "PrimaryUsage"} {
		keys[i] = h.makeString(0, key, utf8Encoding)
		if keys[i] == 0 {
			return 0
		}
		defer h.release(keys[i])
		values[i] = h.number(0, 3, &usage[i]) // kCFNumberSInt32Type
		if values[i] == 0 {
			return 0
		}
		defer h.release(values[i])
	}
	filter := h.dictionary(0, &keys[0], &values[0], 2, h.keys, h.values)
	if filter == 0 {
		return 0
	}
	defer h.release(filter)
	product := h.makeString(0, "Product", utf8Encoding)
	if product == 0 {
		return 0
	}
	defer h.release(product)
	client := h.create(0)
	if client == 0 {
		return 0
	}
	defer h.release(client)
	h.match(client, filter)
	list := h.services(client)
	if list == 0 {
		return 0
	}
	defer h.release(list)
	var samples gpuSamples
	for i, n := int64(0), h.count(list); i < n; i++ {
		service := h.at(list, i)
		if service == 0 {
			continue
		}
		label := h.property(service, product)
		if label == 0 {
			continue
		}
		var buf [128]byte
		valid := h.typeID(label) == h.stringType() && h.getString(label, &buf[0], int64(len(buf)), utf8Encoding) != 0
		h.release(label)
		if !valid || !gpuSensor(string(buf[:])) {
			continue
		}
		const temperatureEvent = 15
		event := h.event(service, temperatureEvent, 0, 0)
		if event == 0 {
			continue
		}
		samples.add(h.value(event, temperatureEvent<<16))
		h.release(event)
	}
	return samples.average()
}
