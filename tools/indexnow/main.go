// Command indexnow meldet geänderte Seiten der Website an IndexNow (Bing u. a.).
//
//	indexnow -dist site/dist -base https://…            schreibt site/dist/indexnow.json
//	indexnow -dist site/dist -base https://… -old alt.json -payload meldung.json
//
// indexnow.json enthält je Adresse der Sitemaps (sitemap-*.xml) eine Prüfsumme
// des Inhalts und wird mit der Website veröffentlicht. Der nächste Build
// vergleicht seine Prüfsummen mit der veröffentlichten Datei; -payload schreibt
// die Meldung (JSON für https://api.indexnow.org/indexnow) mit neuen,
// geänderten und entfallenen Adressen, oder keine Datei, wenn es keine gibt.
//
// In die Prüfsumme gehen bei HTML nur Titel, Beschreibung, robots und der
// Hauptinhalt (<main>) ein, ohne die Versionsangaben (-ignore). Eine neue
// Fußzeile oder Version meldet also nicht alle Seiten neu.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// maxURLs is the limit of IndexNow for one request.
const maxURLs = 10000

func main() {
	dist := flag.String("dist", "site/dist", "gebaute Website")
	base := flag.String("base", "", "Basis-URL ohne abschließenden Schrägstrich")
	ignore := flag.String("ignore", "", "Texte, die in der Prüfsumme nicht zählen (Versionen), durch Leerraum getrennt")
	old := flag.String("old", "", "veröffentlichte indexnow.json (fehlt sie, sind alle Adressen neu)")
	payload := flag.String("payload", "", "Meldung in diese Datei schreiben (statt indexnow.json zu erzeugen)")
	flag.Parse()
	var err error
	if *payload == "" {
		err = writeManifest(*dist, *base, strings.Fields(*ignore))
	} else {
		err = writePayload(*dist, *base, *old, *payload)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "indexnow:", err)
		os.Exit(1)
	}
}

// Manifest maps the path of a page (/fehlercodes/BR-01.html) to its checksum.
type Manifest map[string]string

var locRE = regexp.MustCompile(`<loc>([^<]+)</loc>`)

func writeManifest(dist, base string, ignore []string) error {
	maps, _ := filepath.Glob(filepath.Join(dist, "sitemap-*.xml"))
	if len(maps) == 0 {
		return fmt.Errorf("keine sitemap-*.xml in %s", dist)
	}
	m := Manifest{}
	for _, f := range maps {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		for _, loc := range locRE.FindAllStringSubmatch(string(b), -1) {
			path, ok := strings.CutPrefix(loc[1], base)
			if !ok || !strings.HasPrefix(path, "/") {
				return fmt.Errorf("%s: %s liegt nicht unter %s", f, loc[1], base)
			}
			file := path
			if strings.HasSuffix(file, "/") {
				file += "index.html"
			}
			page, err := os.ReadFile(filepath.Join(dist, filepath.FromSlash(file)))
			if err != nil {
				return err
			}
			m[path] = Checksum(string(page), ignore)
		}
	}
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dist, "indexnow.json"), append(b, '\n'), 0o644)
}

var contentRE = regexp.MustCompile(`(?s)<title>.*?</title>|<meta name="(?:description|robots)"[^>]*>|<main[ >].*</main>`)

// Checksum is a checksum of the parts of a page that matter to a search engine.
func Checksum(page string, ignore []string) string {
	if parts := contentRE.FindAllString(page, -1); parts != nil {
		page = strings.Join(parts, "\n")
	}
	for _, s := range ignore {
		page = strings.ReplaceAll(page, s, "")
	}
	sum := sha256.Sum256([]byte(page))
	return hex.EncodeToString(sum[:8])
}

// Changed lists the paths that are new, changed or gone, sorted.
func Changed(old, cur Manifest) []string {
	var paths []string
	for p, sum := range cur {
		if old[p] != sum {
			paths = append(paths, p)
		}
	}
	for p := range old {
		if _, ok := cur[p]; !ok {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	return paths
}

func writePayload(dist, base, oldFile, dst string) error {
	cur, err := readManifest(filepath.Join(dist, "indexnow.json"))
	if err != nil {
		return err
	}
	old := Manifest{}
	if oldFile != "" {
		if old, err = readManifest(oldFile); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	paths := Changed(old, cur)
	fmt.Printf("indexnow: %d von %d Adressen zu melden\n", len(paths), len(cur))
	if len(paths) == 0 {
		return nil
	}
	if len(paths) > maxURLs {
		return fmt.Errorf("%d Adressen, IndexNow nimmt höchstens %d je Meldung", len(paths), maxURLs)
	}
	key, err := findKey(dist)
	if err != nil {
		return err
	}
	u, err := url.Parse(base)
	if err != nil {
		return err
	}
	urls := make([]string, len(paths))
	for i, p := range paths {
		urls[i] = base + p
	}
	b, err := json.Marshal(map[string]any{
		"host": u.Host, "key": key, "keyLocation": base + "/" + key + ".txt", "urlList": urls,
	})
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func readManifest(name string) (Manifest, error) {
	m := Manifest{}
	b, err := os.ReadFile(name)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("%s: %w", name, err)
	}
	return m, nil
}

var keyRE = regexp.MustCompile(`^[0-9a-f]{32}$`)

// findKey returns the IndexNow key: the file <key>.txt in the root of the
// website whose content is its own name. The key is public by design.
func findKey(dist string) (string, error) {
	files, _ := filepath.Glob(filepath.Join(dist, "*.txt"))
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".txt")
		if b, err := os.ReadFile(f); err == nil && keyRE.MatchString(name) && strings.TrimSpace(string(b)) == name {
			return name, nil
		}
	}
	return "", fmt.Errorf("keine Schlüsseldatei <schlüssel>.txt in %s", dist)
}
