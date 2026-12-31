package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

//go:embed languages.json
var translations string

//go:embed assets/*.jpg assets/*.png assets/hd
var photos embed.FS

//go:embed VERSION
var version string

// Packaged builds use the release timestamp. Local builds use the binary mtime.
var updated string

func main() {
	version = strings.TrimSpace(version)
	if updated == "" {
		if path, err := os.Executable(); err == nil {
			if stat, err := os.Stat(path); err == nil {
				updated = stat.ModTime().Format(time.RFC3339)
			}
		}
	}
	if len(os.Args) == 2 && os.Args[1] == "--fingerprint" {
		fmt.Println(identity.SourceSHA256)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("DeskMate %s  更新时间 %s\n", version, updated)
		return
	}
	if (len(os.Args) == 3 || len(os.Args) == 4) && os.Args[1] == "weather" {
		lang := "en"
		if len(os.Args) == 4 {
			lang = os.Args[3]
		}
		data, err := forecast(os.Args[2], lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		json.NewEncoder(os.Stdout).Encode(data)
		return
	}
	view := -1
	if len(os.Args) == 3 && os.Args[1] == "--saver-view" {
		index, err := strconv.Atoi(os.Args[2])
		if err != nil || index < 0 {
			os.Exit(2)
		}
		view = index
	} else if len(os.Args) > 1 {
		var err error
		selected := os.Getenv("DESKMATE_PAD")
		screens := monitors(selected)
		switch {
		case len(os.Args) == 4 && os.Args[1] == "set":
			key := os.Args[2]
			target := screens.pad
			if key == "main" {
				target = screens.main
			}
			if key != "main" && key != "pad" && key != "power" {
				err = errors.New("未知屏幕")
			} else if expected := os.Getenv("DESKMATE_TARGET"); expected != "" && expected != target.ID {
				err = errors.New("显示器已变更，请重新选择")
			} else {
				err = target.change(key, os.Args[3])
			}
		case len(os.Args) == 2 && os.Args[1] == "status":
		default:
			os.Exit(2)
		}
		state := screens.snapshot()
		if err != nil {
			state["error"] = err.Error()
		}
		json.NewEncoder(os.Stdout).Encode(state)
		if err != nil {
			os.Exit(1)
		}
		return
	}
	if err := runWidget(view); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
