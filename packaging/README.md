# DeskMate Preview

Run commands from the repository root with Go 1.25 or newer. The builder reads `VERSION` and uses a common timestamp for both platforms. To set the timestamp explicitly, export `DESKMATE_UPDATED` in RFC 3339 format.

- `go run ./packaging deb` builds an amd64 package with `dpkg-deb`. Install from `dist/preview` using `sudo apt install ./deskmate-preview_2.0.0.beta.3_amd64.deb`.
- `go run ./packaging dmg` builds Intel and Apple Silicon binaries and combines them into a universal app. On macOS, the builder uses codesign and hdiutil. On Linux, install hfsprogs and the hfsplus and dmg commands from [libdmg-hfsplus](https://github.com/planetbeing/libdmg-hfsplus).
- `go run ./packaging` builds both. Run `cd dist/preview && sha256sum -c SHA256SUMS` to verify the most recent build.

Linux uses X11 or XWayland. The preview has its own application ID, executable and settings. The macOS image has no Developer ID signature or notarization. Test on a Mac before distributing it.
