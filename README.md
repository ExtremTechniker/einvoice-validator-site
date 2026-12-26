# einvoice-validator-site

Repository der Website https://rechnungsprüfer.eu. Der Validator selbst (Engine,
Regelwerke, WebAssembly-Einstieg `cmd/wasm`) ist Open Source und liegt im öffentlichen Repository
[einvoice-validator](https://github.com/ExtremTechniker/einvoice-validator), hier eingebunden als
Git-Submodul `validator/` (`rules` ist ein Symlink auf `validator/rules`).

```sh
git clone --recurse-submodules git@github.com:ExtremTechniker/einvoice-validator-site.git
```

**Neue Validator-Version auf die Website bringen:** Das Submodul steht immer auf einem Release-Tag
(`vX.Y.Z`), nie auf `main`; sonst bricht der Build ab. Der Workflow *Validator update* prüft täglich,
ob es ein neues Release gibt, setzt das Submodul auf dessen Tag und startet Test, Build und
Veröffentlichung. Sofort geht es unter Actions → *Validator update* → *Run workflow*, oder von Hand:

```sh
git -C validator fetch --tags
git -C validator checkout vX.Y.Z
git commit -m "Validator vX.Y.Z" validator && git push
```

Die Versionsauswahl über den Beispielen („Einbindung“ auf der Startseite) entsteht beim Build aus den
Git-Tags im Submodul (`gensite -tags`). Eine neue Vorabversion allein löst keinen Build aus; sie
erscheint mit dem nächsten.

Beispielrechnungen und Lizenztexte der Website kommen ebenfalls aus dem Submodul. Die angezeigte
Version ist `<Version des Validators>-site.<Commit dieses Repositorys>`.

## Aufbau

`site/` ist die Website https://rechnungsprüfer.eu (GitHub Pages): statische Seiten auf Deutsch
und Englisch, Tailwind CSS
(lokal gebaut, keine CDNs) und der Validator als WebAssembly (`validator/cmd/wasm`), der die Rechnung im
Browser prüft. Sie ist als App installierbar (PWA: startet `app.html` mit nur dem Validator, offline nutzbar, „Öffnen mit“ für PDF/XML; der
Service Worker wird nur in der installierten App registriert). Gebaut und veröffentlicht wird sie
von `.github/workflows/pages.yml`.

Lokal (braucht Go, Node und Python 3):

```sh
git submodule update --init   # einmal: Validator holen
cd site
npm ci              # einmal: Tailwind CLI installieren
npm run dev         # bauen und Dev-Server starten: http://localhost:8000
```

| Befehl (in `site/`) | |
|---|---|
| `npm run dev` | `build.sh` und danach `npm run serve` |
| `npm run build` | nur bauen (`./build.sh` → `site/dist`) |
| `npm run serve` | nur `site/dist` ausliefern; anderer Port: `PORT=9000 npm run serve` |

Der Server läuft weiter, wenn man in einem zweiten Terminal neu baut (`npm run build`): `build.sh`
leert `dist/`, statt es zu ersetzen. Danach die Seite neu laden. Der Service Worker (Cache) ist nur in
der installierten App aktiv; im Browser-Tab kommt nach dem Neuladen immer der neue Stand.

Unter `/fehlercodes/` hat jeder Fehlercode der eingebauten Regelwerke eine eigene Seite (Bedeutung,
Lösung, betroffene Felder, Stufe je Szenario, Schematron-Test) und eine eigene Sitemap
(`sitemap-fehlercodes.xml`; `sitemap.xml` ist ein Index auf sie und `sitemap-seiten.xml`). `build.sh` erzeugt sie mit
`go run ./tools/genfehlercodes` aus `validator/rules/` und den Texten in `site/src/fehlercodes/`: dort
stehen die Seitenvorlagen (`templates.html`) und die handgeschriebenen Erklärungen (`*.md`, ein
Abschnitt `# CODE` je Regel: Titel, Erklärung, `---`, Lösung). Regeln ohne eigenen Text bekommen
ihn aus Vorlagen in `tools/genfehlercodes/families.go`. Ein Text für einen Code, den es in den
Regelwerken nicht gibt, bricht den Build ab.

`xrechnung-viewer.html` zeigt eine Rechnung lesbar an: Die WebAssembly liefert neben dem
Prüfergebnis die Rechnungsdaten (`invoice.Read`, UBL und CII), `assets/viewer.js` stellt sie dar.

`og.png` entsteht aus `site/src/og.html` (Befehl steht in der Datei).

Nach jedem Deploy meldet `pages.yml` die geänderten Seiten an [IndexNow](https://www.indexnow.org/)
(Bing und andere). `build.sh` schreibt dafür mit `tools/indexnow` Prüfsummen der Seiteninhalte nach
`indexnow.json`; verglichen wird mit der veröffentlichten Datei. Der Schlüssel ist die Datei
`site/static/<schlüssel>.txt`; er ist öffentlich, kein Geheimnis.

### Sprachen und Texte (i18n)

Die Seiten gibt es in mehreren Sprachen: Deutsch ist die Standardsprache unter `/`, jede
weitere Sprache liegt in einem Unterverzeichnis (`/en/`, `/en/impressum.html` …). `build.sh`
erzeugt sie mit `tools/gensite` aus Vorlagen und Übersetzungsdateien:

| Pfad | Inhalt |
| --- | --- |
| `site/i18n/config.json` | Sprachen (Code, Name, `bcp47`, `og_locale`, `published`), Seiten, Basis-URL |
| `site/i18n/<sprache>.json` | Texte als `"schlüssel": "Text"`; HTML ist erlaubt, Links mit ``{{url `/impressum.html`}}`` |
| `site/i18n/<sprache>/NAME.html` | lange Texte (Schlüssel `NAME`), z. B. `impressum.body.html` |
| `site/pages/*` | Vorlagen (Go `text/template`), `_partials.html` mit Kopfzeile, Fußzeile, Sprachumschalter, Prüfoberfläche |
| `site/static/` | Dateien ohne Text, unverändert kopiert (Skripte, Bilder, `llms.txt`, `robots.txt`) |

In den Vorlagen: `{{t "schlüssel"}}` (Text der Seitensprache, HTML ungeprüft), `{{attr "schlüssel"}}`
(derselbe Text maskiert, für Attributwerte wie `content="…"`, `aria-label="…"`), `{{url "/pfad"}}` (Pfad in der
Seitensprache), `{{abs "/"}}` (absolute Adresse), `{{hreflang}}` (Alternativ-Links),
`{{robots "index, follow"}}`, `{{.BaseURL}}{{.Canonical}}` (canonical), `{{json …}}` (für JSON-LD, Manifest und Skripte), `{{langOf "schlüssel"}}`
(` lang="de-DE"`, wenn der Text fehlt und Deutsch einspringt). Texte für JavaScript haben den
Präfix `js.`; der Build schreibt sie nach `assets/i18n/<sprache>.js`, die Skripte holen sie mit
`I18N.t("schlüssel", { name: … })` und Pfade mit `I18N.url("/pfad")`.

- **Text ergänzen oder ändern:** Schlüssel in `site/i18n/de.json` anlegen (Deutsch muss jeden
  Schlüssel haben, sonst bricht der Build ab), in der Vorlage bzw. im Skript verwenden und in den
  anderen Sprachdateien übersetzen. Fehlt eine Übersetzung, steht dort der deutsche Text; der
  Build meldet, wie viele fehlen (`go run ./tools/gensite -v` listet sie, `-strict` macht daraus
  einen Fehler).
- **Sprache ergänzen:** Eintrag in `languages` in `config.json` mit `"published": false`, dazu
  `site/i18n/<code>.json` (anfangs `{}`). Die Seiten werden dann unter `/<code>/` gebaut, sind
  aber `noindex` und weder im Sprachumschalter noch in hreflang oder der Sitemap. Ist die
  Übersetzung fertig, `"published": true` setzen. Vorbereitet sind `es`, `it` und `fr`.
- **Seite ergänzen:** Vorlage in `site/pages/`, Eintrag in `pages` in `config.json`
  (`sitemap: true` für die Sitemap, `languages` um sie auf einzelne Sprachen zu beschränken, wie
  bei `404.html` und `sw.js`; `main` mit dem Schlüssel des Hauptinhalts: fehlt er in einer
  Sprache, gilt die Seite dort als nicht übersetzt – `noindex`, canonical auf die deutsche
  Fassung, nicht in hreflang und Sitemap; `offline: true` hält sie in der installierten App
  offline vor; `error: true` für die 404-Seite, deren Sprachumschalter auf die Startseiten führt).

Die Sitemap `sitemap.xml` ist ein Index aller `sitemap-*.xml` in `dist/` (am Ende von `build.sh`
mit `gensite -sitemap-index` geschrieben); `gensite` schreibt
`sitemap-seiten.xml` mit hreflang-Angaben. Weitere Generatoren (etwa für die Fehlercode-Seiten)
legen ihre eigene `sitemap-*.xml` ab und erscheinen damit automatisch im Index.

Noch nicht übersetzt sind der Prüfbericht selbst (HTML aus `validator/internal/report`, immer Deutsch) und
die statischen Seiten in `site/static/` (XRechnung-Viewer, Leitweg-ID, KoSIT-Vergleich). Die
Rechnungsansicht (`assets/invoice-view.js`) holt ihre Texte aus `js.iv.*`; ohne `I18N` (im
deutschen Viewer) nimmt sie die deutschen Texte aus dem Skript.
