// Run from the repository root with go run ./packaging [deb|dmg|windows].
package main

import (
	"crypto/sha256"
	"deskmate/internal/work"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const id = "local.DeskMate"

var output = "dist/stable/"

var stamp, version string
var artifacts []string

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func read(path string) []byte { b, err := os.ReadFile(path); check(err); return b }
func write(path string, b []byte, mode os.FileMode) {
	check(os.MkdirAll(filepath.Dir(path), 0755))
	check(os.WriteFile(path, b, mode))
}
func run(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	if name != "dmg" {
		cmd.Stdout = os.Stdout
	}
	check(cmd.Run())
}
func build(platform, arch, path string) {
	check(os.MkdirAll(filepath.Dir(path), 0755))
	ldflags := "-s -w -X main.updated=" + stamp
	if platform == "windows" {
		ldflags += " -H=windowsgui"
	}
	cmd := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags", ldflags, "-o", path, ".")
	cmd.Env = append(os.Environ(), "GOOS="+platform, "GOARCH="+arch, "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	check(cmd.Run())
}
func licenses(dir string) {
	manifest, err := work.JSON(os.DirFS("."))
	check(err)
	write(dir+"/source-fingerprint.json", manifest, 0644)
	write(dir+"/LICENSE", read("LICENSE"), 0644)
	write(dir+"/assets.md", read("assets/README.md"), 0644)
	modules, err := exec.Command("go", "list", "-m", "-f", "{{if not .Main}}{{.Dir}}{{end}}", "all").Output()
	check(err)
	var notices []byte
	for _, path := range strings.Split(strings.TrimSpace(string(modules)), "\n") {
		if path == "" {
			continue
		}
		entries, err := os.ReadDir(path)
		check(err)
		for _, f := range entries {
			if !f.IsDir() && strings.HasPrefix(strings.ToLower(f.Name()), "license") {
				notices = append(notices, []byte("\n"+filepath.Base(path)+"\n")...)
				notices = append(notices, read(filepath.Join(path, f.Name()))...)
			}
		}
	}
	write(dir+"/third-party.txt", notices, 0644)
}
func deb(tmp string) {
	dir := tmp + "/deb"
	build("linux", "amd64", dir+"/usr/bin/deskmate")
	desktop := strings.Replace(string(read(id+".desktop")), "Exec=deskmate", "Exec=/usr/bin/deskmate", 1)
	write(dir+"/usr/share/applications/"+id+".desktop", []byte(desktop), 0644)
	write(dir+"/usr/share/icons/hicolor/scalable/apps/"+id+".svg", read("deskmate.svg"), 0644)
	licenses(dir + "/usr/share/doc/deskmate")
	v := strings.Replace(version, "-", "~", 1)
	control := fmt.Sprintf(`Package: deskmate
Version: %s
Architecture: amd64
Conflicts: deskmate-preview
Replaces: deskmate-preview
Section: utils
Priority: optional
Maintainer: DeskMate <deskmate@localhost>
Depends: libx11-6, libxcursor1, libxi6, libxrandr2, libxinerama1, libxxf86vm1, libgl1, libegl1, ca-certificates, fonts-dejavu-core
Recommends: systemd, pkexec, ddcutil, fonts-noto-cjk, xwayland
Description: DeskMate desktop companion
 Flip clock, live weather, interactive aquarium and dual-display controls.
`, v)
	write(dir+"/DEBIAN/control", []byte(control), 0644)
	// GitHub normalizes the Debian version separator (~) to a dot in asset names.
	name := "deskmate_" + strings.ReplaceAll(v, "~", ".") + "_amd64.deb"
	run("dpkg-deb", "--root-owner-group", "-Zxz", "--build", dir, output+name)
	artifacts = append(artifacts, name)
}
func put(b []byte, v int) { binary.BigEndian.PutUint32(b, uint32(v)) }
func universal(tmp string) []byte {
	data := make([]byte, 48)
	put(data, 0xcafebabe)
	put(data[4:], 2)
	for i, arch := range []string{"amd64", "arm64"} {
		path := tmp + "/" + arch
		build("darwin", arch, path)
		raw := read(path)
		if binary.LittleEndian.Uint32(raw) != 0xfeedfacf {
			panic("invalid Mach-O")
		}
		data = append(data, make([]byte, (-len(data))&16383)...)
		header := data[8+20*i:]
		put(header, int(binary.LittleEndian.Uint32(raw[4:])))
		put(header[4:], int(binary.LittleEndian.Uint32(raw[8:])))
		put(header[8:], len(data))
		put(header[12:], len(raw))
		put(header[16:], 14)
		data = append(data, raw...)
	}
	return data
}
func dmg(tmp string) {
	folder := tmp + "/image"
	app := folder + "/DeskMate.app"
	contents := app + "/Contents"
	res := contents + "/Resources"
	write(contents+"/MacOS/DeskMate", universal(tmp), 0755)
	licenses(res)
	helper := read("packaging/macmon/macmon")
	if fmt.Sprintf("%x", sha256.Sum256(helper)) != "512b8105370914a528ce7d9493ac0c617a0c6097754bfb0b8759e84a2cde0bbf" {
		panic("unexpected macmon v0.13.0 binary")
	}
	write(contents+"/Helpers/macmon", helper, 0755)
	write(res+"/macmon-LICENSE.txt", read("packaging/macmon/LICENSE"), 0644)
	write(res+"/Noto-OFL.txt", read("fonts/OFL.txt"), 0644)
	data := read("icon.png")
	icon := make([]byte, 16)
	copy(icon, "icns")
	put(icon[4:], 16+len(data))
	copy(icon[8:], "ic09")
	put(icon[12:], 8+len(data))
	write(res+"/DeskMate.icns", append(icon, data...), 0644)
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleName</key><string>DeskMate</string>
<key>CFBundleIdentifier</key><string>%s</string>
<key>CFBundleExecutable</key><string>DeskMate</string>
<key>CFBundleIconFile</key><string>DeskMate.icns</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>%s</string>
<key>CFBundleShortVersionString</key><string>%s</string>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>`, id, strings.Split(version, "-")[0], strings.Split(version, "-")[0])
	write(contents+"/Info.plist", []byte(plist), 0644)
	name := "DeskMate-" + version + "-universal.dmg"
	if runtime.GOOS == "darwin" {
		run("codesign", "--force", "--sign", "-", app)
		check(os.Symlink("/Applications", folder+"/Applications"))
		run("hdiutil", "create", "-ov", "-format", "UDZO", "-volname", "DeskMate", "-srcfolder", folder, output+name)
	} else {
		disk := tmp + "/desk.hfs"
		write(disk, nil, 0644)
		check(os.Truncate(disk, 200<<20))
		run("mkfs.hfsplus", "-v", "DeskMate", disk)
		run("hfsplus", disk, "addall", folder)
		run("hfsplus", disk, "chmod", "755", "/DeskMate.app/Contents/MacOS/DeskMate")
		run("hfsplus", disk, "chmod", "755", "/DeskMate.app/Contents/Helpers/macmon")
		run("hfsplus", disk, "symlink", "/Applications", "/Applications")
		run("fsck.hfsplus", "-fn", disk)
		run("dmg", "build", disk, output+name)
	}
	artifacts = append(artifacts, name)
}
func main() {
	version = strings.TrimSpace(string(read("VERSION")))
	stamp = os.Getenv("DESKMATE_UPDATED")
	if stamp == "" {
		stamp = time.Now().Format(time.RFC3339)
	}
	if len(os.Args) == 2 && os.Args[1] == "windows" {
		output = "dist/windows/"
	}
	check(os.MkdirAll(output, 0755))
	tmp, err := os.MkdirTemp("", "deskmate")
	check(err)
	defer os.RemoveAll(tmp)
	targets := os.Args[1:]
	if len(targets) == 0 {
		targets = []string{"deb", "dmg"}
	}
	for _, target := range targets {
		switch target {
		case "deb":
			deb(tmp)
		case "dmg":
			dmg(tmp)
		case "windows":
			windowsPackages(tmp)
		default:
			panic("use deb, dmg or windows")
		}
	}
	var sums string
	for _, name := range artifacts {
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(read(output+name)), name)
	}
	write(output+"SHA256SUMS", []byte(sums), 0644)
	fmt.Println(version, stamp)
}
