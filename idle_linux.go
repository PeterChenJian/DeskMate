package main

import (
	"context"
	"os"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/screensaver"
	"github.com/jezek/xgb/xproto"
)

func systemIdle() idleSample {
	if c, err := dbus.SessionBus(); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
		defer cancel()
		var ms uint64
		obj := c.Object("org.gnome.Mutter.IdleMonitor", "/org/gnome/Mutter/IdleMonitor/Core")
		if obj.CallWithContext(ctx, "org.gnome.Mutter.IdleMonitor.GetIdletime", dbus.FlagNoAutoStart).Store(&ms) == nil {
			var locked bool
			c.Object("org.gnome.ScreenSaver", "/org/gnome/ScreenSaver").CallWithContext(ctx, "org.gnome.ScreenSaver.GetActive", dbus.FlagNoAutoStart).Store(&locked)
			return idleSample{time.Duration(ms) * time.Millisecond, true, locked}
		}
		// XWayland alone cannot see activity in native Wayland applications.
		if os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != "" {
			var idle uint32
			session := c.Object("org.freedesktop.ScreenSaver", "/org/freedesktop/ScreenSaver")
			if session.CallWithContext(ctx, "org.freedesktop.ScreenSaver.GetSessionIdleTime", dbus.FlagNoAutoStart).Store(&idle) == nil {
				var active bool
				session.CallWithContext(ctx, "org.freedesktop.ScreenSaver.GetActive", dbus.FlagNoAutoStart).Store(&active)
				return idleSample{time.Duration(idle) * time.Second, true, active}
			}
			return idleSample{}
		}
	}
	if os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != "" {
		return idleSample{}
	}
	c, err := xgb.NewConn()
	if err != nil {
		return idleSample{}
	}
	defer c.Close()
	if screensaver.Init(c) != nil {
		return idleSample{}
	}
	reply, err := screensaver.QueryInfo(c, xproto.Drawable(xproto.Setup(c).DefaultScreen(c).Root)).Reply()
	if err != nil || reply == nil {
		return idleSample{}
	}
	return idleSample{time.Duration(reply.MsSinceUserInput) * time.Millisecond, true, reply.State == screensaver.StateOn || reply.State == screensaver.StateCycle}
}

// Ask the window manager for borderless fullscreen. Exclusive GLFW fullscreen
// changes X11's screen-saver timeout, which must stay under system control.
func presentView(title string) { go fullscreenWindow(title) }

func fullscreenWindow(title string) {
	c, err := xgb.NewConn()
	if err != nil {
		return
	}
	defer c.Close()
	root := xproto.Setup(c).DefaultScreen(c).Root
	atom := func(name string) xproto.Atom {
		a, err := xproto.InternAtom(c, false, uint16(len(name)), name).Reply()
		if err != nil || a == nil {
			return 0
		}
		return a.Atom
	}
	state, full, name, clients := atom("_NET_WM_STATE"), atom("_NET_WM_STATE_FULLSCREEN"), atom("_NET_WM_NAME"), atom("_NET_CLIENT_LIST")
	for range 20 {
		time.Sleep(50 * time.Millisecond)
		list, err := xproto.GetProperty(c, false, root, clients, xproto.AtomWindow, 0, 4096).Reply()
		if err != nil || list == nil {
			continue
		}
		for b := list.Value; len(b) >= 4; b = b[4:] {
			win := xproto.Window(xgb.Get32(b))
			p, err := xproto.GetProperty(c, false, win, name, xproto.AtomAny, 0, 128).Reply()
			if err != nil || p == nil || string(p.Value) != title {
				continue
			}
			msg := xproto.ClientMessageEvent{Format: 32, Window: win, Type: state, Data: xproto.ClientMessageDataUnionData32New([]uint32{1, uint32(full), 0, 1, 0})}
			xproto.SendEventChecked(c, false, root, xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify, string(msg.Bytes())).Check()
			return
		}
	}
}
