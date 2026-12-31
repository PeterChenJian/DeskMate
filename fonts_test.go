package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	txt "github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestMacChineseGlyphs(t *testing.T) {
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(translations), &dict); err != nil {
		t.Fatal(err)
	}
	for locale, region := range map[string]string{"zh-CN": "SC", "zh-TW": "TC"} {
		t.Run(locale, func(t *testing.T) {
			raw, err := os.ReadFile("fonts/NotoSansCJK-Regular.ttc")
			if err != nil {
				t.Fatal(err)
			}
			var r renderer
			if !r.addFont(raw, cjkFace(locale)) {
				t.Fatal("cannot load bundled font")
			}
			source := r.fonts[0]
			if name := source.Metadata().Family; !strings.HasSuffix(name, region) {
				t.Fatalf("wrong regional face %q", name)
			}
			face := &txt.GoTextFace{Source: source, Size: 30}
			for key, s := range dict[locale] {
				for _, glyph := range txt.AppendLazyGlyphs(nil, s, face, nil) {
					if glyph.GID == 0 {
						t.Errorf("%s missing glyph %q", key, s[glyph.StartIndexInBytes:glyph.EndIndexInBytes])
					}
				}
			}
		})
	}
}
