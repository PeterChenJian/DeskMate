package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var codes = []string{"auto", "en", "zh-CN", "zh-TW", "ja", "ko", "es", "fr", "de", "pt-BR", "ru"}

type prefs struct {
	Page, City, Language string
	Saver                saverSettings
}
type result struct {
	data  map[string]any
	err   error
	query string
}
type widget struct {
	saver saverState
	zone  *time.Location
	prefs
	path, locale, menu, drag                                 string
	dict                                                     map[string]map[string]string
	t                                                        map[string]string
	input                                                    textinput.Field
	devices, weather                                         map[string]any
	selected                                                 string
	hardware, network                                        chan result
	busy, loading, failed, focused                           bool
	lastPoll, lastQuery, started, lastTick, flip, errorUntil time.Time
	prev, digits                                             string
	x, y, dx, dy, value                                      int
	fish                                                     []fish
	food                                                     []pellet
	renderer
}

func localeFor(tag string) string {
	tag = strings.ReplaceAll(strings.ToLower(strings.Split(tag, ".")[0]), "_", "-")
	base := strings.Split(tag, "-")[0]
	switch base {
	case "zh":
		for _, v := range strings.Split(tag, "-") {
			if v == "hant" || v == "tw" || v == "hk" || v == "mo" {
				return "zh-TW"
			}
		}
		return "zh-CN"
	case "pt":
		return "pt-BR"
	}
	for _, code := range codes[1:] {
		if code == base {
			return code
		}
	}
	return "en"
}
func (g *widget) language(code string) {
	g.Language = code
	if code == "auto" || g.dict[code] == nil {
		code := "en"
		if runtime.GOOS == "darwin" {
			if out, err := exec.Command("defaults", "read", "-g", "AppleLocale").Output(); err == nil {
				code = strings.TrimSpace(string(out))
			}
		}
		for _, key := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
			if env := os.Getenv(key); env != "" && env != "C" && env != "UTF-8" {
				code = strings.Split(env, ":")[0]
				break
			}
		}
		g.locale = localeFor(code)
	} else {
		g.locale = code
	}
	g.t = g.dict[g.locale]
	e.SetWindowTitle(g.t["app"] + " · v2")
}
func (g *widget) save() {
	if g.path == "" {
		return
	}
	data, _ := json.Marshal(g.prefs)
	if err := os.MkdirAll(filepath.Dir(g.path), 0700); err == nil {
		if err = os.WriteFile(g.path+".tmp", data, 0600); err == nil {
			os.Rename(g.path+".tmp", g.path)
		}
	}
}
func runWidget(view int) error {

	g := &widget{prefs: prefs{Page: "clock", City: "Shanghai", Language: "auto", Saver: saverSettings{Drift: true}}, started: time.Now(), fish: school()}
	g.hardware = make(chan result, 1)
	g.network = make(chan result, 1)
	if err := json.Unmarshal([]byte(translations), &g.dict); err != nil {
		return err
	}
	e.SetWindowDecorated(false)
	if view >= 0 {
		if err := g.setupView(view); err != nil {
			return err
		}
	} else if dir, err := os.UserConfigDir(); err == nil {
		g.path = filepath.Join(dir, "deskmate", "widget-v2.json")
		data, err := os.ReadFile(g.path)
		if os.IsNotExist(err) {
			data, _ = os.ReadFile(filepath.Join(dir, "deskmate", "widget.json"))
		}
		json.Unmarshal(data, &g.prefs)
	}
	if g.Page != "tank" && g.Page != "weather" {
		g.Page = "clock"
	}
	g.Saver.normalize()
	g.language(g.Language)
	g.input.SetTextAndSelection(g.City, len(g.City), len(g.City))
	if err := g.initGraphics(); err != nil {
		return err
	}
	class := "local.DeskMate.Preview"
	if g.saver.child {
		class = "local.DeskMate.ScreenSaver"
		title := fmt.Sprintf("DeskMate Saver %d", os.Getpid())
		e.SetWindowTitle(title)
		presentView(title)
	} else {
		e.SetWindowSize(1110, 419)
	}
	defer func() {
		if g.saver.cancel != nil {
			g.saver.cancel()
		}
	}()
	e.SetRunnableOnUnfocused(true)
	e.SetFPSMode(e.FPSModeVsyncOffMinimum)
	g.wake = make(chan time.Duration, 1)
	done := make(chan struct{})
	defer close(done)
	go schedule(g.wake, done)
	return e.RunGameWithOptions(g, &e.RunGameOptions{ScreenTransparent: !g.saver.child, X11ClassName: class, X11InstanceName: "deskmate-v2"})
}
func (g *widget) Layout(w, h int) (int, int) {
	if g.saver.child {
		s := max(1, g.saver.scale)
		return max(1, int(float64(w)*s+.5)), max(1, int(float64(h)*s+.5))
	}
	return 1110, 419
}
func (g *widget) request(key, arg string) {
	if g.busy {
		return
	}
	g.busy = true
	selected := g.selected
	idKey := key
	if key == "power" {
		idKey = "pad"
	}
	expected, _ := g.devices[idKey+"_id"].(string)
	go func() {
		s := monitors(selected)
		var err error
		if key != "" {
			d := s.pad
			if key == "main" {
				d = s.main
			}
			if d.ID == "" || d.ID != expected {
				err = fmt.Errorf("display changed")
			} else {
				err = d.change(key, arg)
			}
		}
		g.hardware <- result{data: s.snapshot(), err: err}
		e.ScheduleFrame()
	}()
}
func (g *widget) search(city string) {
	city = strings.TrimSpace(city)
	if g.loading || city == "" {
		return
	}
	g.loading = true
	g.failed = false
	lang := strings.Split(g.locale, "-")[0]
	go func() { d, err := forecast(city, lang); g.network <- result{d, err, city}; e.ScheduleFrame() }()
}
func (g *widget) inside(x, y, w, h int) bool { return g.x >= x && g.y >= y && g.x < x+w && g.y < y+h }
func (g *widget) choices() []display         { d, _ := g.devices["choices"].([]display); return d }
func (g *widget) click() error {
	hit := g.inside
	if g.menu == "saver" {
		g.saverClick()
		return nil
	}
	if g.menu != "" {
		if g.menu == "language" && hit(792, 106, 288, 286) {
			code := codes[(g.y-106)/26]
			g.language(code)
			g.save()
			g.lastQuery = time.Time{}
		} else if g.menu == "device" && hit(729, 151, 350, 28*len(g.choices())) {
			g.selected = g.choices()[(g.y-151)/28].ID
			g.request("", "")
		}
		g.menu = ""
		return nil
	}
	if g.Page == "weather" && hit(44, 88, 215, 38) {
		g.input.Focus()
		g.input.SetSelection(0, len(g.input.Text()))
		return nil
	}
	g.input.Blur()
	switch {
	case hit(1055, 12, 44, 48):
		return e.Termination
	case hit(930, 12, 125, 48):
		g.menu = "language"
	case hit(21, 16, 672, 40):
		g.Page = []string{"clock", "weather", "tank"}[(g.x-21)/224]
		g.save()
	case hit(852, 12, 76, 48):
		g.menu = "saver"
		g.saver.lastCheck = time.Time{}
	case hit(710, 12, 142, 48):
		if runtime.GOOS == "darwin" && hit(789, 16, 63, 40) {
			go exec.Command("open", "x-apple.systempreferences:com.apple.Displays-Settings.extension").Run()
			break
		}
		g.drag = "window"
		g.dx, g.dy = g.x, g.y
	case g.Page == "weather" && hit(264, 88, 145, 38):
		g.search(g.input.Text())
	case g.Page == "tank" && hit(21, 68, 672, 331):
		if hit(32, 78, 115, 34) {
			g.feed(336, 18)
		} else {
			g.feed(float64(g.x-21), float64(g.y-68))
		}
	case !g.busy && hit(1020, 255, 60, 44):
		if power, ok := g.devices["power"].(bool); ok {
			if power {
				g.request("power", "4")
			} else {
				g.request("power", "0")
			}
		}
	case !g.busy && hit(775, 245, 155, 60) && (len(g.choices()) > 1 || (len(g.choices()) > 0 && g.devices["pad_id"] == nil)):
		g.menu = "device"
	case !g.busy:
		for i, key := range []string{"main", "pad"} {
			if _, ok := g.devices[key].(int); ok && hit(764, 164+172*i, 277, 44) && (i == 0 || g.devices["power"] != false) {
				g.drag = key
			}
		}
	}
	return nil
}
func (g *widget) edit() {
	f := &g.input
	handled, err := f.HandleInput(50, 121)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		f.Blur()
		return
	}
	if !handled && f.UncommittedTextLengthInBytes() == 0 {
		a, b := f.Selection()
		s := f.Text()
		switch {
		case inpututil.IsKeyJustPressed(e.KeyEnter):
			f.Blur()
			g.search(s)
		case inpututil.IsKeyJustPressed(e.KeyEscape):
			f.Blur()
		case inpututil.IsKeyJustPressed(e.KeyA) && (e.IsKeyPressed(e.KeyControl) || e.IsKeyPressed(e.KeyMeta)):
			f.SetSelection(0, len(s))
		case inpututil.IsKeyJustPressed(e.KeyBackspace):
			if a == b {
				_, n := utf8.DecodeLastRuneInString(s[:a])
				a -= n
			}
			f.SetTextAndSelection(s[:a]+s[b:], a, a)
		case inpututil.IsKeyJustPressed(e.KeyArrowLeft):
			_, n := utf8.DecodeLastRuneInString(s[:a])
			f.SetSelection(a-n, a-n)
		case inpututil.IsKeyJustPressed(e.KeyArrowRight):
			_, n := utf8.DecodeRuneInString(s[b:])
			f.SetSelection(b+n, b+n)
		}
	}
	if r := []rune(f.Text()); len(r) > 32 {
		s := string(r[:32])
		f.SetTextAndSelection(s, len(s), len(s))
	}
}
func (g *widget) Update() error {
	now := time.Now()
	select {
	case res := <-g.hardware:
		g.devices = res.data
		g.revision++
		g.busy = false
		g.lastPoll = now
		if res.err != nil {
			fmt.Fprintln(os.Stderr, res.err)
			g.errorUntil = now.Add(6 * time.Second)
		}
	default:
	}
	select {
	case res := <-g.network:
		g.lastQuery = now
		g.loading = false
		g.failed = res.err != nil
		if !g.failed {
			g.weather = res.data
			zone, _ := res.data["timezone"].(string)
			g.zone, _ = time.LoadLocation(zone)
			g.City = res.query
			g.save()
		}
	default:
	}
	if g.saver.child {
		if err := g.viewInput(now); err != nil {
			return err
		}
	} else if !g.pollSaver(now) {
		g.x, g.y = e.CursorPosition()
		if inpututil.IsMouseButtonJustPressed(e.MouseButtonLeft) {
			if err := g.click(); err != nil {
				return err
			}
		}
		if g.drag != "" {
			down := e.IsMouseButtonPressed(e.MouseButtonLeft)
			if g.drag == "window" {
				if down {
					x, y := e.WindowPosition()
					e.SetWindowPosition(x+g.x-g.dx, y+g.y-g.dy)
				}
			} else {
				g.value = max(1, min(100, 1+((g.x-774)*99+130)/260))
				if !down {
					g.devices[g.drag] = g.value
					g.request(g.drag, fmt.Sprint(g.value))
				}
			}
			if !down {
				g.drag = ""
			}
		}
		if g.input.IsFocused() {
			g.edit()
		} else if inpututil.IsKeyJustPressed(e.KeyEscape) {
			g.menu = ""
		}
		if g.drag == "" && g.menu == "" && (now.Sub(g.lastPoll) > 20*time.Second || (!g.focused && e.IsFocused())) {
			g.request("", "")
		}
		g.focused = e.IsFocused()
	}
	delay := time.Second
	switch g.Page {
	case "weather":
		if now.Sub(g.lastQuery) > 15*time.Minute {
			g.search(g.City)
		}
		delay = time.Second / 30
	case "tank":
		g.swim(now.Sub(g.started).Seconds(), min(.08, now.Sub(g.lastTick).Seconds()))
		delay = time.Second / 40
	case "clock":
		if digits := now.Format("1504"); digits != g.digits {
			g.prev, g.digits = g.digits, digits
			g.flip = now
		}
		if g.prev != "" && now.Sub(g.flip) < 430*time.Millisecond {
			delay = time.Second / 60
		}
	}
	g.lastTick = now
	if g.saver.cancel != nil {
		delay = 100 * time.Millisecond
	} else if g.saver.child {
		if g.Page == "clock" {
			delay = min(delay, 200*time.Millisecond)
		} else {
			delay = time.Second / 60
		}
	}
	if g.interval != delay {
		g.interval = delay
		select {
		case <-g.wake:
		default:
		}
		g.wake <- delay
	}
	return nil
}

// Keep scheduling while a long frame is being drawn. A one-shot wakeup can
// otherwise be lost while the driver compiles the first shader.
func schedule(ch <-chan time.Duration, done <-chan struct{}) {
	interval := time.Second
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-done:
			return
		case interval = <-ch:
		case <-timer.C:
			e.ScheduleFrame()
		}
		delay := interval
		if interval == time.Second {
			delay = time.Second - time.Duration(time.Now().Nanosecond())
		}
		timer.Reset(delay)
	}
}
