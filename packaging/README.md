# DeskMate

Run commands from the repository root with Go 1.25 or newer. The builder reads `VERSION` and uses a common timestamp for all requested platforms. To set the timestamp explicitly, export `DESKMATE_UPDATED` in RFC 3339 format.

- `go run ./packaging deb` builds an amd64 package with `dpkg-deb`. Install from `dist/stable` using `sudo apt install ./deskmate_2.1.1_amd64.deb`.
- `go run ./packaging dmg` builds Intel and Apple Silicon binaries and combines them into a universal app. On macOS, the builder uses codesign and hdiutil. On Linux, install hfsprogs and the hfsplus and dmg commands from [libdmg-hfsplus](https://github.com/planetbeing/libdmg-hfsplus).
- `go run ./packaging windows` cross-compiles the x64 desktop app with its icon and version metadata. Install NSIS 3 and put `makensis` on PATH. The unsigned per-user setup EXE, portable ZIP and checksums go into `dist/windows/`. Verify with `cd dist/windows && sha256sum -c SHA256SUMS`. Close DeskMate before updating or uninstalling it.
- `go run ./packaging` builds DEB and DMG. Run `cd dist/stable && sha256sum -c SHA256SUMS` to verify the most recent build.

Linux uses X11 or XWayland. The macOS image has no Developer ID signature or notarization. Test on a Mac before distributing it.

## Source fingerprint

Keep the original DeskMate `app.workId` in `version.properties` unchanged when updating VERSION or building for another platform. The work ID was assigned once and is independent of the source hash, user, device and signing identity.

From the project root, run `go run ./cmd/fingerprint > source-fingerprint.json` after changing application sources. To verify a checkout without overwriting the record, run `go run ./cmd/fingerprint | cmp - source-fingerprint.json`. The app and packager compute the same manifest from their inputs. Compare the full `sourceSha256` with `deskmate --fingerprint`.

The input set consists of non-test Go files directly in the root and `internal/work`, plus `go.mod`, `go.sum`, `languages.json`, `scene.kage`, `version.properties` and `VERSION`. Sort by slash-separated relative path, convert CRLF and CR to LF, and hash each file with SHA-256. Hash the compact UTF-8 JSON array of objects with fields `path` and `sha256` in that order, using lowercase hex and Go's json.Marshal encoding without a trailing newline. Assets, build tools and timestamps are excluded. Verify package checksums and signatures separately.
