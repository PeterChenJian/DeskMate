package main

import (
	"github.com/ebitengine/purego"
	e "github.com/hajimehoshi/ebiten/v2"
	"time"
)

var secondsSinceEvent func(int32, uint32) float64

func init() {
	cg := framework("Frameworks/CoreGraphics.framework/CoreGraphics")
	purego.RegisterLibFunc(&secondsSinceEvent, cg, "CGEventSourceSecondsSinceLastEventType")
}
func systemIdle() idleSample {
	elapsed := secondsSinceEvent(0, 0xffffffff)
	if elapsed < 0 || elapsed > 365*24*3600 {
		return idleSample{}
	}
	return idleSample{duration: time.Duration(elapsed * float64(time.Second)), ok: true}
}
func presentView(title string) { e.SetFullscreen(true) }
