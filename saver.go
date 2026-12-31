package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"time"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type saverSettings struct {
	Enabled bool
	Minutes int
	Scene   string
	Target  string
	Drift   bool
}

var delays = []int{1, 3, 5, 10, 15, 30}
var scenes = []string{"follow", "clock", "weather", "tank"}
var targets = []string{"main", "pad", "all"}

func (s *saverSettings) normalize() {
	if !slices.Contains(delays, s.Minutes) {
		s.Minutes = 5
	}
	if !slices.Contains(scenes, s.Scene) {
		s.Scene = "follow"
	}
	if !slices.Contains(targets, s.Target) {
		s.Target = "main"
	}
}

func (s saverSettings) screens(count int) []int {
	if count < 1 {
		return nil
	}
	switch s.Target {
	case "pad":
		if count < 2 {
			return nil
		}
		return []int{1}
	case "all":
		ids := make([]int, count)
		for i := range ids {
			ids[i] = i
		}
		return ids
	default:
		return []int{0}
	}
}

type idleSample struct {
	duration   time.Duration
	ok, locked bool
}
type saverState struct {
	scale                         float64
	child                         bool
	parentGone                    chan struct{}
	cursorReady                   bool
	cursorX, cursorY              int
	samples                       chan idleSample
	polling, unavailable, blocked bool
	lastCheck                     time.Time
	cancel                        context.CancelFunc
	finished                      chan error
	launched                      time.Time
	previous                      idleSample
	failureUntil                  time.Time
}

func (s saverSettings) due(sample idleSample) bool {
	return s.Enabled && sample.ok && !sample.locked && sample.duration >= time.Duration(s.Minutes)*time.Minute
}

// Each monitor uses its own Ebitengine window. Keeping the original process
// alive preserves its window geometry, selected tab and display settings.
func (g *widget) launchSaver() {
	state := &g.saver
	if state.cancel != nil {
		return
	}
	ids := g.Saver.screens(len(e.AppendMonitors(nil)))
	if len(ids) == 0 {
		state.failureUntil = time.Now().Add(4 * time.Second)
		return
	}
	g.menu = ""
	g.input.Blur()
	config := g.prefs
	if config.Saver.Scene != "follow" {
		config.Page = config.Saver.Scene
	}
	ctx, cancel := context.WithCancel(context.Background())
	state.cancel = cancel
	state.launched = time.Now()
	state.previous = idleSample{}
	state.finished = make(chan error, 1)
	finished := state.finished
	go func() {
		err := runViews(ctx, ids, config)
		finished <- err
		e.ScheduleFrame()
	}()
}

func runViews(ctx context.Context, ids []int, p prefs) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exited := make(chan error, len(ids))
	var pipes []io.WriteCloser
	defer func() {
		for _, pipe := range pipes {
			pipe.Close()
		}
	}()
	for _, id := range ids {
		cmd := exec.Command(exe, "--saver-view", fmt.Sprint(id))
		cmd.Stderr = os.Stderr
		pipe, err := cmd.StdinPipe()
		if err != nil {
			return err
		}
		pipes = append(pipes, pipe)
		if ctx.Err() != nil {
			return nil
		}
		if err := cmd.Start(); err != nil {
			return err
		}
		go func() { exited <- cmd.Wait() }()
		if err := json.NewEncoder(pipe).Encode(p); err != nil {
			return err
		}
	}
	select {
	case <-ctx.Done():
		return nil
	case err := <-exited:
		return err
	}
}

func (g *widget) pollSaver(now time.Time) bool {
	s := &g.saver
	if s.cancel != nil {
		select {
		case err := <-s.finished:
			s.cancel()
			s.cancel = nil
			if err != nil {
				g.menu = "saver"
				fmt.Fprintln(os.Stderr, err)
				s.failureUntil = now.Add(4 * time.Second)
			}
			s.blocked = true
			return true
		default:
		}
	}
	if !g.Saver.Enabled && s.cancel == nil && g.menu != "saver" {
		return false
	}
	if s.samples == nil {
		s.samples = make(chan idleSample, 1)
	}
	select {
	case sample := <-s.samples:
		s.polling = false
		s.unavailable = !sample.ok
		if sample.ok && sample.duration < time.Duration(g.Saver.Minutes)*time.Minute {
			s.blocked = false
		}
		if s.cancel != nil {
			// A decrease in system idle time also catches input on another monitor.
			grace := 450 * time.Millisecond
			// Windows can reset its last-input tick when the fullscreen
			// window gains focus. The view still handles direct input.
			if runtime.GOOS == "windows" {
				grace = 2 * time.Second
			}
			if sample.locked || (sample.ok && s.previous.ok && sample.duration < s.previous.duration && now.Sub(s.launched) > grace) {
				s.cancel()
			}
		} else if !s.blocked && g.Saver.due(sample) && g.drag == "" && !g.busy {
			s.blocked = true
			g.launchSaver()
		}
		s.previous = sample
	default:
	}
	period := time.Second
	if s.cancel != nil {
		period = 250 * time.Millisecond
	}
	if !s.polling && now.Sub(s.lastCheck) >= period {
		s.polling = true
		s.lastCheck = now
		samples := s.samples
		go func() { samples <- systemIdle(); e.ScheduleFrame() }()
	}
	return s.cancel != nil
}

func (g *widget) viewInput(now time.Time) error {
	s := &g.saver
	select {
	case <-s.parentGone:
		return e.Termination
	default:
	}
	if !s.cursorReady {
		s.cursorX, s.cursorY = e.CursorPosition()
		if now.Sub(g.started) > 350*time.Millisecond {
			s.cursorReady = true
		}
	} else {
		x, y := e.CursorPosition()
		if x != s.cursorX || y != s.cursorY {
			return e.Termination
		}
	}
	wx, wy := e.Wheel()
	if wx != 0 || wy != 0 || len(inpututil.AppendJustPressedKeys(nil)) > 0 || len(e.AppendTouchIDs(nil)) > 0 {
		return e.Termination
	}
	for b := e.MouseButtonLeft; b <= e.MouseButtonMax; b++ {
		if inpututil.IsMouseButtonJustPressed(b) {
			return e.Termination
		}
	}
	return nil
}

func (g *widget) setupView(index int) error {
	monitors := e.AppendMonitors(nil)
	if index < 0 || index >= len(monitors) {
		return fmt.Errorf("screen %d disconnected", index)
	}
	s := &g.saver
	s.child = true

	s.parentGone = make(chan struct{})
	if err := json.NewDecoder(os.Stdin).Decode(&g.prefs); err != nil {
		return err
	}
	go func() {
		// EOF also closes the view if the widget is killed or crashes.
		io.Copy(io.Discard, os.Stdin)
		close(s.parentGone)
		e.ScheduleFrame()
	}()
	m := monitors[index]
	e.SetMonitor(m)
	s.scale = m.DeviceScaleFactor()
	w, h := m.Size()
	e.SetWindowSize(w, h)
	e.SetWindowPosition(0, 0)
	e.SetCursorMode(e.CursorModeHidden)
	e.SetWindowFloating(true)
	return nil
}
