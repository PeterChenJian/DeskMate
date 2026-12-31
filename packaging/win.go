package main

import (
	"archive/zip"
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/tc-hib/winres"
	ver "github.com/tc-hib/winres/version"
)

func windowsResources(tmp string) {
	img, err := png.Decode(bytes.NewReader(read("icon.png")))
	check(err)
	icon, err := winres.NewIconFromResizedImage(img, nil)
	check(err)
	var rs winres.ResourceSet
	check(rs.SetIcon(winres.ID(1), icon))
	var data bytes.Buffer
	check(icon.SaveICO(&data))
	write(tmp+"/app.ico", data.Bytes(), 0644)
	var info ver.Info
	check(info.Set(0x409, "ProductName", "DeskMate"))
	check(info.Set(0x409, "FileDescription", "DeskMate desktop companion"))
	check(info.Set(0x409, "OriginalFilename", "DeskMate.exe"))
	info.SetProductVersion(version)
	info.SetFileVersion(version)
	rs.SetVersionInfo(info)
	rs.SetManifest(winres.AppManifest{Description: "DeskMate", DPIAwareness: winres.DPIPerMonitorV2})
	data.Reset()
	check(rs.WriteObject(&data, winres.ArchAMD64))
	obj, err := os.CreateTemp(".", "deskmate_*_windows_amd64.syso")
	check(err)
	defer os.Remove(obj.Name())
	_, err = obj.Write(data.Bytes())
	check(obj.Close())
	check(err)
	build("windows", "amd64", tmp+"/app/DeskMate.exe")
}

func windowsPackages(tmp string) {
	dir := tmp + "/app"
	windowsResources(tmp)
	licenses(dir)
	base := "DeskMate-" + version + "-windows-x64"
	portable := base + "-portable.zip"
	f, err := os.Create(output + portable)
	check(err)
	z := zip.NewWriter(f)
	check(z.AddFS(os.DirFS(dir)))
	check(z.Close())
	check(f.Close())
	setup := base + "-setup.exe"
	path, err := filepath.Abs(output + setup)
	check(err)
	run("makensis", "-V2", "-DROOT="+tmp, "-DOUT="+path, "-DVERSION="+version, "-DNUMERIC_VERSION="+strings.Split(version, "-")[0], "packaging/setup.nsi")
	artifacts = append(artifacts, portable, setup)
}
