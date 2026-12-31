# DeskMate

Run commands from the repository root with Go 1.25 or newer. The builder reads `VERSION` and uses a common timestamp for all requested platforms. To set the timestamp explicitly, export `DESKMATE_UPDATED` in RFC 3339 format.

- `go run ./packaging deb` builds an amd64 package with `dpkg-deb`. Install from `dist/stable` using `sudo apt install ./deskmate_2.1.0_amd64.deb`.
- `go run ./packaging dmg` builds Intel and Apple Silicon binaries and combines them into a universal app. On macOS, the builder uses codesign and hdiutil. On Linux, install hfsprogs and the hfsplus and dmg commands from [libdmg-hfsplus](https://github.com/planetbeing/libdmg-hfsplus).
- `go run ./packaging windows` cross-compiles the x64 desktop app with its icon and version metadata. Install NSIS 3 and put `makensis` on PATH. The unsigned per-user setup EXE, portable ZIP and checksums go into `dist/windows/`. Verify with `cd dist/windows && sha256sum -c SHA256SUMS`. Close DeskMate before updating or uninstalling it.
- `go run ./packaging` builds DEB and DMG. Run `cd dist/stable && sha256sum -c SHA256SUMS` to verify the most recent build.

Linux uses X11 or XWayland. The macOS image has no Developer ID signature or notarization. Test on a Mac before distributing it.
