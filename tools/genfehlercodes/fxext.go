package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Explanations of the rules of the ZUGFeRD profile EXTENDED (BR-FXEXT-…).
// They are templates, not sections in site/src/fehlercodes: the set of rules
// changes with the ZUGFeRD version (2.6 renames AF/AG to IG/IP), and a text
// for a rule that no longer exists must not break the build.

const fxTolerance = "Das Profil EXTENDED lässt dabei eine kleine Rundungsabweichung zu: 0,01 je Betrag, der in die Summe eingeht. Bei zehn Positionen und einem Nachlass sind das höchstens 0,11."

const fxSubtype = "Unterpositionen haben im Profil EXTENDED eine Art (BT-X-8): `DETAIL` ist eine normale Position, `GROUP` eine Zwischensumme, `INFORMATION` eine reine Information."

const fxSubtypeXML = "\n\n```xml\n<ram:AssociatedDocumentLineDocument>\n  <ram:LineID>1.1</ram:LineID>\n  <ram:ParentLineID>1</ram:ParentLineID>\n  <ram:LineStatusReasonCode>DETAIL</ram:LineStatusReasonCode>\n</ram:AssociatedDocumentLineDocument>\n```"

// fxRules: rules with a text of their own, by the code without "BR-FXEXT-".
var fxRules = map[string]content{
	"01": {"Bemerkung mit Betreffcode, aber ohne Text (BT-22)",
		"Eine Bemerkung zur Rechnung hat einen Betreffcode (BT-21), aber keinen Inhalt. Mit dem Betreffcode muss auch der Text (BT-22) oder der codierte Text (BT-X-5) angegeben werden. Sind beide vorhanden, müssen sie dasselbe bedeuten.",
		"- Den Text der Bemerkung in BT-22 ergänzen oder die leere Bemerkung samt Betreffcode weglassen.\n- Häufige Ursache: Die Software schreibt den Betreffcode, z. B. `AAI`, auch dann, wenn das Textfeld leer ist.\n\n```xml\n<ram:IncludedNote>\n  <ram:Content>Lieferung wie vereinbart</ram:Content>\n  <ram:SubjectCode>AAI</ram:SubjectCode>\n</ram:IncludedNote>\n```"},
	"02": {"Positionsbemerkung mit Betreffcode, aber ohne Text (BT-127)",
		"Eine Bemerkung in einer Rechnungsposition hat einen Betreffcode (BT-X-10), aber keinen Inhalt. Dazu gehört der Text (BT-127) oder der codierte Text (BT-X-9). Sind beide vorhanden, müssen sie dasselbe bedeuten.",
		"- Den Text in BT-127 ergänzen oder die leere Positionsbemerkung samt Betreffcode weglassen.\n- In CII steht sie in `ram:AssociatedDocumentLineDocument/ram:IncludedNote`: Text in `ram:Content`, Betreffcode in `ram:SubjectCode`."},
	"03": {"Steuernummer nicht erlaubt, nur die USt-ID",
		"Bei weiteren Beteiligten wie Lieferempfänger, Rechnungsempfänger, Zahlungsempfänger oder Vertreter darf nur die Umsatzsteuer-ID angegeben werden, keine Steuernummer. Eine Steuernummer (BT-32) ist beim Verkäufer erlaubt.",
		"- Bei diesen Beteiligten nur `schemeID=\"VA\"` mit der USt-ID verwenden, z. B. `<ram:ID schemeID=\"VA\">DE123456789</ram:ID>`.\n- Einträge mit `schemeID=\"FC\"` (Steuernummer) bei ihnen entfernen. Das Feld ist kein Pflichtfeld und darf ganz fehlen."},
	"04": {"Code der Artikeleigenschaft nicht in der Codeliste",
		"Der Code einer Artikeleigenschaft (BT-X-11) soll aus der Codeliste UNTDED 6313 mit der Erweiterung von Factur-X stammen. Nur dann kann der Empfänger die Eigenschaft ohne Absprache automatisch auswerten.",
		"- Einen Code aus der Liste verwenden.\n- Gibt es keinen passenden Code, nur den Namen der Eigenschaft (BT-160) und ihren Wert (BT-161) angeben und den Code weglassen."},
	"06": {"Unterposition ohne Art der Position (BT-X-8)",
		"Eine Position verweist mit BT-X-304 auf eine übergeordnete Position, sagt aber nicht, welche Art von Unterposition sie ist. Dann ist BT-X-8 Pflicht. " + fxSubtype,
		"- Bei jeder Position mit `ram:ParentLineID` auch `ram:LineStatusReasonCode` angeben." + fxSubtypeXML},
	"08": {"Zwischensumme stimmt nicht mit den Unterpositionen überein",
		"Eine Position der Art `GROUP` (BT-X-8) ist eine Zwischensumme. Hat sie einen Nettobetrag (BT-131), muss er der Summe der Nettobeträge der direkt darunter liegenden Positionen der Art `DETAIL` oder `GROUP` entsprechen.",
		"- Die Zwischensumme aus den gerundeten Beträgen der nächsten Ebene berechnen, nicht aus allen Ebenen zugleich: Sonst zählen tiefere Positionen doppelt.\n- Positionen der Art `INFORMATION` nicht mitrechnen.\n- Prüfen, ob `ram:ParentLineID` (BT-X-304) auf die richtige Position zeigt und ob jede Unterposition einen Nettobetrag hat.\n- Oder den Betrag bei der Zwischensumme weglassen."},
	"11": {"Übergeordnete Position (BT-X-304) existiert nicht",
		"Eine Unterposition nennt in BT-X-304 die Nummer ihrer übergeordneten Position. Eine Position mit dieser Nummer (BT-126) gibt es in der Rechnung nicht.",
		"- Die Nummer in `ram:ParentLineID` mit den Positionsnummern in `ram:LineID` vergleichen. Sie müssen zeichengenau gleich sein: `01` und `1` sind verschieden.\n- Häufige Ursache: Die Positionen wurden neu nummeriert oder die übergeordnete Position beim Export ausgelassen." + fxSubtypeXML},
	"12": {"Nettobetrag einer untergeordneten Zwischensumme fehlt",
		"Eine Zwischensumme (BT-X-8 = `GROUP`) hat einen Nettobetrag (BT-131). Dann müssen auch alle Zwischensummen darunter einen Nettobetrag haben, sonst lässt sich die Summe nicht nachrechnen.",
		"- Bei allen untergeordneten Positionen der Art `GROUP` den Nettobetrag (BT-131) ergänzen.\n- Oder die Beträge bei den Zwischensummen ganz weglassen; die Rechnungssumme ergibt sich aus den Positionen der Art `DETAIL`."},
	"13": {"Mehrere Bruttopreise ohne Preisart (BT-X-617)",
		"Eine Position darf mehrere Bruttopreise haben, aber nur einen ohne Angabe der Preisart (BT-X-617). Dieser ist der eigentliche Bruttopreis (BT-148).",
		"- Jedem weiteren `ram:GrossPriceProductTradePrice` eine Preisart in `ram:TypeCode` geben oder den doppelten Preis entfernen."},
	"14": {"Mehrere Nettopreise ohne Preisart (BT-X-618)",
		"Eine Position darf mehrere Nettopreise haben, aber nur einen ohne Angabe der Preisart (BT-X-618). Mit diesem Preis (BT-146) wird der Betrag der Position berechnet.",
		"- Jedem weiteren `ram:NetPriceProductTradePrice` eine Preisart in `ram:TypeCode` geben oder den doppelten Preis entfernen."},
	"27": {"Code der Artikeleigenschaft oder listID ungültig",
		"Der Code einer Artikeleigenschaft muss zur angegebenen Codeliste passen. Ohne `listID` sind Codes aus UNTDID 6313 oder der Factur-X-Erweiterung erlaubt; als `listID` sind `6313`, `6063`, `7143`, `7405` und `FACTUR-X` zulässig.",
		"- `listID` prüfen und den Code aus genau dieser Liste wählen.\n- Keine Leerzeichen im Code. Gibt es keinen passenden Code, nur Name (BT-160) und Wert (BT-161) angeben."},
	"BR-22": {"Menge (BT-129) fehlt in einer normalen Position",
		"Jede normale Position braucht eine Menge (BT-129). Normal ist eine Position, wenn die Art (BT-X-8) `DETAIL` ist oder fehlt. " + fxSubtype,
		"- Die Menge in `ram:SpecifiedLineTradeDelivery/ram:BilledQuantity` angeben, bei Pauschalen `1`.\n- Ist die Zeile nur eine Zwischensumme oder ein Hinweis, die Art auf `GROUP` oder `INFORMATION` setzen."},
	"BR-23": {"Mengeneinheit (BT-130) fehlt in einer normalen Position",
		"Zur Menge einer normalen Position (BT-X-8 = `DETAIL` oder nicht angegeben) gehört eine Einheit (BT-130) als Code.",
		"- Den Code im Attribut `unitCode` angeben, z. B. `H87` für Stück, `HUR` für Stunden, `C62` für eine Einheit ohne nähere Angabe:\n\n```xml\n<ram:BilledQuantity unitCode=\"H87\">10</ram:BilledQuantity>\n```"},
	"BR-24": {"Nettobetrag der Position (BT-131) fehlt",
		"Jede normale Position (BT-X-8 = `DETAIL` oder nicht angegeben) braucht einen Nettobetrag (BT-131).",
		"- Den Betrag in `ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount` angeben: Menge mal Nettopreis, minus Nachlässe, plus Zuschläge der Position.\n- Ist die Zeile nur eine Zwischensumme oder ein Hinweis, die Art auf `GROUP` oder `INFORMATION` setzen."},
	"BR-26": {"Nettopreis (BT-146) fehlt in einer normalen Position",
		"Jede normale Position (BT-X-8 = `DETAIL` oder nicht angegeben) braucht einen Nettopreis je Einheit (BT-146).",
		"- Den Preis in `ram:NetPriceProductTradePrice/ram:ChargeAmount` angeben, auch wenn er `0` ist.\n- Ist die Zeile nur eine Zwischensumme oder ein Hinweis, die Art auf `GROUP` oder `INFORMATION` setzen."},
	"BR-38": {"Grund für Zuschlag auf Dokumentebene fehlt",
		"Ein Zuschlag oder eine Abgabe auf Dokumentebene (BG-21) braucht eine Begründung: als Text (BT-104), als Code (BT-105) oder als Code einer Abgabe, die keine Umsatzsteuer ist (BT-177).",
		"- Einen Text angeben, z. B. `Verpackung` oder `Fracht`, in CII `ram:SpecifiedTradeAllowanceCharge/ram:Reason`, oder den Code in `ram:ReasonCode`."},
	"BR-44": {"Grund für Zuschlag in der Position fehlt",
		"Ein Zuschlag oder eine Abgabe in einer Position (BG-28) braucht eine Begründung: als Text (BT-144), als Code (BT-145) oder als Code einer Abgabe, die keine Umsatzsteuer ist (BT-193).",
		"- Einen Text in `ram:Reason` oder einen Code in `ram:ReasonCode` am `ram:SpecifiedTradeAllowanceCharge` der Position angeben."},
	"BR-54-1": {"Name der Artikeleigenschaft (BT-160) fehlt",
		"Eine Artikeleigenschaft (BG-32) braucht einen Namen (BT-160) oder einen Code (BT-X-11). Beides zusammen ist erlaubt.",
		"- Den Namen in `ram:ApplicableProductCharacteristic/ram:Description` angeben, z. B. `Farbe`.\n\n```xml\n<ram:ApplicableProductCharacteristic>\n  <ram:Description>Farbe</ram:Description>\n  <ram:Value>Blau</ram:Value>\n</ram:ApplicableProductCharacteristic>\n```"},
	"BR-54-2": {"Wert der Artikeleigenschaft fehlt oder ist doppelt",
		"Eine Artikeleigenschaft (BG-32) braucht genau einen Wert: entweder als Text (BT-161) oder als Zahl mit Einheit (BT-X-12). Beide zugleich sind nicht erlaubt.",
		"- Texte in `ram:Value` angeben, z. B. `Blau`.\n- Messwerte in `ram:ValueMeasure` mit Einheit angeben, z. B. `<ram:ValueMeasure unitCode=\"KGM\">2.5</ram:ValueMeasure>`, und `ram:Value` dann weglassen.\n- Eigenschaften ohne Wert ganz weglassen."},
	"CII-DT-097a": {"Zeitpunkt nicht im Format JJJJMMTTHHMMSS",
		"Ein Zeitpunkt mit `format=\"205\"` muss aus genau 14 Ziffern bestehen: Jahr, Monat, Tag, Stunde, Minute und Sekunde ohne Trennzeichen.",
		"- So schreiben: `<udt:DateTimeString format=\"205\">20270115143000</udt:DateTimeString>`.\n- Für ein Datum ohne Uhrzeit `format=\"102\"` mit acht Ziffern verwenden, z. B. `20270115`."},
	"CO-04": {"Steuerkategorie (BT-151) fehlt in einer normalen Position",
		"Jede normale Position (BT-X-8 = `DETAIL` oder nicht angegeben) braucht eine Umsatzsteuerkategorie (BT-151), z. B. `S` für den Normalsatz und den ermäßigten Satz.",
		"- In der Position Steuerart und Kategorie angeben:\n\n```xml\n<ram:ApplicableTradeTax>\n  <ram:TypeCode>VAT</ram:TypeCode>\n  <ram:CategoryCode>S</ram:CategoryCode>\n  <ram:RateApplicablePercent>19</ram:RateApplicablePercent>\n</ram:ApplicableTradeTax>\n```\n\n- Ist die Zeile nur eine Zwischensumme oder ein Hinweis, die Art auf `GROUP` oder `INFORMATION` setzen."},
	"CO-10": {"Summe der Positionen (BT-106) weicht zu stark ab",
		"Die Summe der Positionsbeträge (BT-106) muss der Summe der Nettobeträge aller Positionen (BT-131) entsprechen. " + fxTolerance,
		"- BT-106 aus den gerundeten Positionsbeträgen berechnen.\n- Zwischensummen (`GROUP`) und Hinweise (`INFORMATION`) nicht mitrechnen.\n- In XRechnung und im Profil EN 16931 gilt statt dieser Regel BR-CO-10, ohne Toleranz."},
	"CO-11": {"Summe der Nachlässe (BT-107) weicht zu stark ab",
		"Die Summe der Nachlässe auf Dokumentebene (BT-107) muss der Summe der einzelnen Nachlässe (BT-92) entsprechen. " + fxTolerance,
		"- BT-107 aus den gerundeten Einzelbeträgen berechnen.\n- Nachlässe einzelner Positionen gehören nicht hinein: Sie stecken schon im Positionsbetrag (BT-131)."},
	"CO-12": {"Summe der Zuschläge (BT-108) weicht zu stark ab",
		"Die Summe der Zuschläge auf Dokumentebene (BT-108) muss der Summe der einzelnen Zuschläge (BT-99) und der Versandkosten (BT-X-272) entsprechen. " + fxTolerance,
		"- Versandkosten aus `ram:SpecifiedLogisticsServiceCharge` mitrechnen. Sie werden leicht vergessen, weil es sie nur im Profil EXTENDED gibt.\n- Zuschläge einzelner Positionen nicht mitrechnen."},
	"CO-13": {"Gesamtbetrag ohne Umsatzsteuer (BT-109) weicht zu stark ab",
		"Der Gesamtbetrag ohne Umsatzsteuer (BT-109) muss der Summe der Positionen (BT-131) minus Nachlässe (BT-92) plus Zuschläge (BT-99) entsprechen. " + fxTolerance,
		"- BT-109 aus den gerundeten Beträgen berechnen: BT-106 minus BT-107 plus BT-108.\n- Zuerst BR-FXEXT-CO-10 bis BR-FXEXT-CO-12 beheben, falls sie auch gemeldet werden: Der Fehler pflanzt sich fort."},
	"CO-15": {"Bruttobetrag (BT-112) passt nicht zu Netto plus Steuer",
		"Der Gesamtbetrag mit Umsatzsteuer (BT-112) muss dem Nettobetrag (BT-109) plus dem Steuerbetrag (BT-110) in der Rechnungswährung entsprechen. " + fxTolerance + " Fehlt der Steuerbetrag, muss BT-112 genau gleich BT-109 sein.",
		"- BT-112 als BT-109 plus BT-110 berechnen.\n- Prüfen, ob der Steuerbetrag in der Rechnungswährung angegeben ist: `currencyID` an `ram:TaxTotalAmount` muss BT-5 entsprechen."},
	"CO-16": {"Fälliger Betrag (BT-115) stimmt nicht",
		"Der fällige Betrag (BT-115) muss so berechnet sein: Bruttobetrag (BT-112) minus bereits gezahlter Betrag (BT-113) plus Rundungsbetrag (BT-114) plus für Dritte eingezogene Beträge (BT-179).",
		"- Anzahlungen in BT-113 angeben und abziehen.\n- Den Rundungsbetrag mit Vorzeichen eintragen, z. B. `-0.02`.\n- Für Dritte eingezogene Beträge nur mitrechnen, wenn BT-179 in der Rechnung steht."},
	"CO-32": {"Positionsbetrag passt nicht zu Menge mal Preis",
		"Der Nettobetrag einer normalen Position (BT-131) soll sich nachrechnen lassen: Nettopreis (BT-146) geteilt durch die Preisbasismenge (BT-149) mal Menge (BT-129), plus Zuschläge (BT-141), minus Nachlässe (BT-136). Erlaubt ist eine Abweichung bis 0,02, bei Währungen ohne Nachkommastellen bis 2.",
		"- Preis mit genug Nachkommastellen angeben; Preise dürfen mehr als zwei haben.\n- Die Preisbasismenge beachten, z. B. Preis je 100 Stück.\n- Nachlässe und Zuschläge der Position einzeln angeben, statt sie nur im Betrag zu verrechnen."},
}

var fxVatRe = regexp.MustCompile(`^(S|Z|E|AE|IC|G|O|AF|AG|IG|IP)-?(01|08|09)(b|ini|rev)?$`)

// fxextContent explains the rules BR-FXEXT-….
func fxextContent(code string) (content, bool) {
	key, ok := strings.CutPrefix(code, "BR-FXEXT-")
	if !ok {
		return content{}, false
	}
	if c, ok := fxRules[key]; ok {
		return c, true
	}
	m := fxVatRe.FindStringSubmatch(key)
	if m == nil {
		return content{}, false
	}
	cat, part := vatCategory[m[1]], m[3]
	c := cat.Code
	if m[2] == "01" {
		return content{
			Title:   fmt.Sprintf("Steueraufschlüsselung fehlt (Kategorie %s, %s)", c, cat.Name),
			Explain: fmt.Sprintf("Eine normale Position (BT-151), ein Nachlass (BT-95), ein Zuschlag (BT-102) oder Versandkosten (BT-X-273) verwenden die Umsatzsteuerkategorie `%s`. Dann muss die Steueraufschlüsselung (BG-23) mindestens einen Eintrag mit der Kategorie `%s` (BT-118) enthalten.\n\n%s Zwischensummen (`GROUP`) und Hinweise (`INFORMATION`) zählen im Profil EXTENDED nicht als normale Position.", c, c, cat.Note),
			Fix:     fmt.Sprintf("- Den Eintrag in der Steueraufschlüsselung ergänzen:\n\n```xml\n<ram:ApplicableTradeTax>\n  <ram:CalculatedAmount>…</ram:CalculatedAmount>\n  <ram:TypeCode>VAT</ram:TypeCode>\n  <ram:BasisAmount>…</ram:BasisAmount>\n  <ram:CategoryCode>%s</ram:CategoryCode>\n  <ram:RateApplicablePercent>…</ram:RateApplicablePercent>\n</ram:ApplicableTradeTax>\n```\n\n- Auch die Versandkosten (`ram:SpecifiedLogisticsServiceCharge`) prüfen: Ihre Steuerkategorie wird leicht vergessen.", c),
		}, true
	}
	label := fmt.Sprintf("Kategorie %s, %s", c, cat.Name)
	var r content
	if m[2] == "08" {
		r.Title = fmt.Sprintf("Bemessungsgrundlage weicht zu stark ab (%s)", label)
		r.Explain = fmt.Sprintf("Die Bemessungsgrundlage (BT-116) in der Steueraufschlüsselung mit Kategorie `%s` muss der Summe der zugehörigen Beträge entsprechen: Positionen (BT-131) minus Nachlässe (BT-92) plus Zuschläge (BT-99) plus Versandkosten (BT-X-272). %s", c, fxTolerance)
		r.Fix = "- Versandkosten (`ram:SpecifiedLogisticsServiceCharge`) mitrechnen und ihnen die richtige Kategorie geben.\n- Nur Positionen der Art `DETAIL` oder ohne Art zählen, keine Zwischensummen (`GROUP`) und Hinweise (`INFORMATION`).\n- Kategorie und Steuersatz von Positionen, Nachlässen und Zuschlägen mit dem Eintrag in der Aufschlüsselung vergleichen."
	} else {
		r.Title = fmt.Sprintf("Steuerbetrag weicht zu stark ab (%s)", label)
		r.Explain = fmt.Sprintf("Der Steuerbetrag (BT-117) in der Steueraufschlüsselung mit Kategorie `%s` muss der Bemessungsgrundlage (BT-116) mal dem Steuersatz (BT-119) entsprechen. %s", c, fxTolerance)
		r.Fix = "- Den Steuerbetrag je Steuersatz aus der Bemessungsgrundlage berechnen: BT-116 mal BT-119 geteilt durch 100, auf zwei Nachkommastellen gerundet.\n- Steuerbeträge einzelner Positionen nicht aufsummieren, wenn dadurch mehr als die erlaubte Abweichung entsteht.\n- Für jeden Steuersatz einen eigenen Eintrag anlegen."
	}
	num := m[2]
	sib := "BR-FXEXT-" + m[1] + "-" + num
	switch part {
	case "ini":
		r.Title += ": nur nach Kategorie"
		r.Explain += fmt.Sprintf("\n\nDiese Teilprüfung ordnet die Beträge nur nach Kategorie und Steuersatz zu, ohne den Befreiungsgrund. Ihr Gegenstück %srev berücksichtigt ihn. Entscheidend ist %sb: Dafür genügt es, dass eine der beiden Rechnungen aufgeht.", sib, sib)
		r.Fix += fmt.Sprintf("\n- Gibt es mehrere Einträge mit Kategorie `%s` und verschiedenen Befreiungsgründen, kann diese Meldung auch bei einer richtigen Rechnung erscheinen. Geht %srev auf, ist nichts zu tun.", c, sib)
	case "rev":
		r.Title += ": mit Befreiungsgrund"
		r.Explain += fmt.Sprintf("\n\nDiese Teilprüfung zählt nur Beträge, deren Befreiungsgrund (Text und Code) mit dem des Eintrags (BT-120, BT-121) übereinstimmt. Ihr Gegenstück %sini lässt den Befreiungsgrund außer Acht. Entscheidend ist %sb: Dafür genügt es, dass eine der beiden Rechnungen aufgeht.", sib, sib)
		r.Fix += "\n- Steht der Befreiungsgrund nur in der Aufschlüsselung und nicht in den Positionen, erscheint diese Meldung auch bei einer sonst richtigen Rechnung. Wer sie vermeiden will, gibt an beiden Stellen denselben Text und Code an."
	case "b":
		r.Explain += fmt.Sprintf("\n\nGeprüft wird auf zwei Arten: nur nach Kategorie und Steuersatz, und zusätzlich nach Befreiungsgrund (BT-120, BT-121). Eine von beiden muss aufgehen. %s", cat.Note)
		r.Fix += "\n- Die Meldungen mit den Endungen `ini` und `rev` zeigen, welche der beiden Rechnungen nicht aufgeht."
	}
	return r, true
}
