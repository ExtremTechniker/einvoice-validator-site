package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const testKey = "0123456789abcdef0123456789abcdef"

func TestChecksum(t *testing.T) {
	page := func(title, body, footer string) string {
		return "<head><title>" + title + "</title></head><main class=\"x\">" + body + "</main><footer>" + footer + "</footer>"
	}
	a := Checksum(page("T", "Text v1", "alt"), []string{"v1"})
	if b := Checksum(page("T", "Text v2", "neu"), []string{"v2"}); a != b {
		t.Error("Fußzeile oder Version ändert die Prüfsumme")
	}
	if b := Checksum(page("T", "Anderer Text v1", "alt"), []string{"v1"}); a == b {
		t.Error("geänderter Inhalt ändert die Prüfsumme nicht")
	}
	if b := Checksum(page("U", "Text v1", "alt"), []string{"v1"}); a == b {
		t.Error("geänderter Titel ändert die Prüfsumme nicht")
	}
	if Checksum("llms 1", nil) == Checksum("llms 2", nil) {
		t.Error("geänderte Textdatei ändert die Prüfsumme nicht")
	}
}

func TestPayload(t *testing.T) {
	dir := t.TempDir()
	put := func(name, s string) string {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return f
	}
	const base = "https://example.org"
	put("sitemap-seiten.xml", "<loc>"+base+"/</loc><loc>"+base+"/a.html</loc><loc>"+base+"/b.html</loc>")
	put("index.html", "<main>Start</main>")
	put("a.html", "<main>A</main>")
	put("b.html", "<main>B</main>")
	put(testKey+".txt", testKey)
	if err := writeManifest(dir, base, nil); err != nil {
		t.Fatal(err)
	}
	cur, err := readManifest(filepath.Join(dir, "indexnow.json"))
	if err != nil {
		t.Fatal(err)
	}
	urls := func(old string) []string {
		dst := filepath.Join(dir, "payload")
		os.Remove(dst)
		if err := writePayload(dir, base, old, dst); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(dst)
		if os.IsNotExist(err) {
			return nil
		}
		var p struct {
			Host, Key, KeyLocation string
			URLList                []string
		}
		if err := json.Unmarshal(b, &p); err != nil {
			t.Fatal(err)
		}
		if p.Host != "example.org" || p.Key != testKey || p.KeyLocation != base+"/"+testKey+".txt" {
			t.Errorf("Meldung: %+v", p)
		}
		return p.URLList
	}
	if got := urls(filepath.Join(dir, "fehlt.json")); len(got) != 3 {
		t.Errorf("ohne alte Datei: %v, erwartet alle 3", got)
	}
	if got := urls(filepath.Join(dir, "indexnow.json")); got != nil {
		t.Errorf("ohne Änderung: %v", got)
	}
	cur["/a.html"], cur["/weg.html"] = "alt", "alt"
	b, _ := json.Marshal(cur)
	want := []string{base + "/a.html", base + "/weg.html"}
	if got := urls(put("alt.json", string(b))); !slices.Equal(got, want) {
		t.Errorf("geändert: %v, erwartet %v", got, want)
	}
}
