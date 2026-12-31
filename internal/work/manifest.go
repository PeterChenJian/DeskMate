// Package work computes the platform-independent DeskMate source manifest.
package work

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
)

type Entry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	WorkID       string  `json:"workId"`
	Version      string  `json:"version"`
	SourceSHA256 string  `json:"sourceSha256"`
	Files        []Entry `json:"files"`
}

var property = regexp.MustCompile(`^app\.workId=([A-F0-9]{6}-[A-F0-9]{6}-[A-F0-9]{6})$`)

func Compute(src fs.FS) (Manifest, error) {
	var m Manifest
	paths := []string{"VERSION", "version.properties", "go.mod", "go.sum", "languages.json", "scene.kage"}
	for _, pattern := range []string{"*.go", "internal/work/*.go"} {
		files, err := fs.Glob(src, pattern)
		if err != nil {
			return m, err
		}
		for _, name := range files {
			if !strings.HasSuffix(name, "_test.go") {
				paths = append(paths, name)
			}
		}
	}
	sort.Strings(paths)
	for _, name := range paths {
		data, err := fs.ReadFile(src, name)
		if err != nil {
			return m, err
		}
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		data = bytes.ReplaceAll(data, []byte("\r"), []byte("\n"))
		switch name {
		case "version.properties":
			match := property.FindStringSubmatch(strings.TrimSpace(string(data)))
			if match == nil {
				return m, fmt.Errorf("version.properties: expected app.workId=XXXXXX-XXXXXX-XXXXXX in uppercase hexadecimal")
			}
			m.WorkID = match[1]
		case "VERSION":
			m.Version = strings.TrimSpace(string(data))
		}
		m.Files = append(m.Files, Entry{name, fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	table, err := json.Marshal(m.Files)
	if err != nil {
		return m, err
	}
	m.SourceSHA256 = fmt.Sprintf("%x", sha256.Sum256(table))
	return m, nil
}

func JSON(src fs.FS) ([]byte, error) {
	m, err := Compute(src)
	if err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(m, "", "  ")
	return append(b, '\n'), err
}
