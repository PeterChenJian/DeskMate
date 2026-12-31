package work

import (
	"testing"
	"testing/fstest"
)

func TestIdentityAndLineEndings(t *testing.T) {
	src := fstest.MapFS{}
	for _, name := range []string{"go.mod", "go.sum", "languages.json", "scene.kage", "main.go", "internal/work/manifest.go", "VERSION"} {
		src[name] = &fstest.MapFile{Data: []byte("a\nb\n")}
	}
	src["version.properties"] = &fstest.MapFile{Data: []byte("app.workId=123456-ABCDEF-123456\n")}
	compute := func() Manifest {
		t.Helper()
		m, err := Compute(src)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	a := compute()
	src["main.go"].Data = []byte("a\r\nb\r\n")
	src["main_test.go"] = &fstest.MapFile{}
	b := compute()
	if a.SourceSHA256 != b.SourceSHA256 {
		t.Fatal("line endings or test files changed the fingerprint")
	}
	src["VERSION"].Data = []byte("3.0.0\n")
	c := compute()
	if c.SourceSHA256 == a.SourceSHA256 || c.WorkID != a.WorkID {
		t.Fatal("version changes must update only the fingerprint")
	}
	src["version.properties"].Data = []byte("app.workId=123456-abcdef-123456")
	if _, err := Compute(src); err == nil {
		t.Fatal("accepted invalid work ID")
	}
	delete(src, "version.properties")
	if _, err := Compute(src); err == nil {
		t.Fatal("missing work ID")
	}
}
