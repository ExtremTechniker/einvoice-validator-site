package main

import "strings"

// ublPlaces: where in the invoice a UBL element is, in German, and where the
// information belongs instead. The longest matching prefix of the path counts.
var ublPlaces = []struct{ prefix, name, instead string }{
	{"AccountingSupplierParty/Party/PostalAddress", "die Anschrift des Verkäufers (BG-5)", "Straße und Hausnummer in BT-35, weitere Adressangaben in BT-36 und BT-162"},
	{"AccountingSupplierParty/Party/PartyLegalEntity", "die rechtlichen Angaben des Verkäufers", "Firmenname in BT-27, Registernummer in BT-30, Rechtsform, Geschäftsführung und Ähnliches in BT-33 (`cbc:CompanyLegalForm`)"},
	{"AccountingSupplierParty/Party/PartyTaxScheme", "die Steuernummern des Verkäufers", "USt-ID in BT-31, Steuernummer in BT-32"},
	{"AccountingSupplierParty/Party/Contact", "den Ansprechpartner des Verkäufers (BG-6)", "Name in BT-41, Telefon in BT-42, E-Mail in BT-43"},
	{"AccountingSupplierParty", "den Verkäufer (BG-4)", "Kontaktdaten in BG-6, weitere rechtliche Angaben in BT-33"},
	{"AccountingCustomerParty/Party/PostalAddress", "die Anschrift des Käufers (BG-8)", "Straße und Hausnummer in BT-50, weitere Adressangaben in BT-51 und BT-163"},
	{"AccountingCustomerParty/Party/PartyLegalEntity", "die rechtlichen Angaben des Käufers", "Firmenname in BT-44, Registernummer in BT-47"},
	{"AccountingCustomerParty/Party/PartyTaxScheme", "die Steuernummer des Käufers", "USt-ID in BT-48"},
	{"AccountingCustomerParty/Party/Contact", "den Ansprechpartner des Käufers (BG-9)", "Name in BT-56, Telefon in BT-57, E-Mail in BT-58"},
	{"AccountingCustomerParty", "den Käufer (BG-7)", "Kontaktdaten in BG-9, eine Kundennummer in BT-46"},
	{"TaxRepresentativeParty/PostalAddress", "die Anschrift des Steuervertreters (BG-12)", "Straße und Hausnummer in BT-64, weitere Adressangaben in BT-65 und BT-164"},
	{"TaxRepresentativeParty", "den Steuervertreter des Verkäufers (BG-11)", "Name in BT-62, USt-ID in BT-63, Anschrift in BG-12"},
	{"PayeeParty", "den abweichenden Zahlungsempfänger (BG-10)", "Name in BT-59, Kennung in BT-60, Registernummer in BT-61; mehr sieht die Norm nicht vor"},
	{"Delivery/DeliveryLocation/Address", "die Lieferanschrift (BG-15)", "Straße und Hausnummer in BT-75, weitere Adressangaben in BT-76 und BT-165"},
	{"Delivery/DeliveryLocation", "den Lieferort", "Kennung des Lieferorts in BT-71, Anschrift in BG-15"},
	{"DeliveryParty", "den Lieferempfänger", "Name in BT-70, Kennung des Lieferorts in BT-71"},
	{"Delivery", "die Lieferung (BG-13)", "Lieferdatum in BT-72, Lieferempfänger in BT-70, Lieferanschrift in BG-15"},
	{"PaymentMeans/CardAccount", "die Zahlungskarte (BG-18)", "letzte Ziffern der Kartennummer in BT-87, Karteninhaber in BT-88"},
	{"PaymentMeans/PaymentMandate", "das Lastschriftmandat (BG-19)", "Mandatsreferenz in BT-89, IBAN des Käufers in BT-91"},
	{"PaymentMeans/PayeeFinancialAccount", "das Bankkonto für die Überweisung (BG-17)", "IBAN in BT-84, Kontoinhaber in BT-85, BIC in BT-86"},
	{"PaymentMeans", "die Zahlungsanweisungen (BG-16)", "Zahlungsart in BT-81 und BT-82, Verwendungszweck in BT-83, Fälligkeit in BT-9"},
	{"PaymentTerms", "die Zahlungsbedingungen", "alles als Text in BT-20 (`cac:PaymentTerms/cbc:Note`), auch Skonto; das Fälligkeitsdatum in BT-9"},
	{"BillingReference", "den Verweis auf eine frühere Rechnung (BG-3)", "Rechnungsnummer in BT-25, Rechnungsdatum in BT-26"},
	{"AdditionalDocumentReference", "ein Zusatzdokument (BG-24)", "Kennung in BT-122, Beschreibung in BT-123, Link in BT-124, Datei in BT-125"},
	{"DespatchDocumentReference", "den Verweis auf den Lieferschein", "nur die Nummer in BT-16"},
	{"ReceiptDocumentReference", "den Verweis auf den Wareneingang", "nur die Nummer in BT-15"},
	{"OriginatorDocumentReference", "den Verweis auf die Ausschreibung", "nur die Nummer in BT-17"},
	{"ContractDocumentReference", "den Verweis auf den Vertrag", "nur die Nummer in BT-12"},
	{"OrderReference", "den Verweis auf die Bestellung", "Bestellnummer in BT-13, Auftragsnummer in BT-14"},
	{"ProjectReference", "den Verweis auf das Projekt", "nur die Nummer in BT-11"},
	{"InvoicePeriod", "den Abrechnungszeitraum (BG-14)", "Beginn in BT-73, Ende in BT-74"},
	{"AllowanceCharge", "Nachlässe und Zuschläge auf Dokumentebene (BG-20, BG-21)", "Betrag, Grundbetrag, Prozentsatz, Steuerkategorie und Grund in BT-92 bis BT-105"},
	{"TaxTotal", "die Umsatzsteuer (BG-23)", "Bemessungsgrundlage in BT-116, Steuerbetrag in BT-117, Kategorie in BT-118, Steuersatz in BT-119, Befreiungsgrund in BT-120"},
	{"InvoiceLine/Item/Price", "den Preis der Position (BG-29)", "Nettopreis in BT-146, Preisnachlass in BT-147, Bruttopreis in BT-148"},
	{"InvoiceLine/Item/ClassifiedTaxCategory", "die Umsatzsteuer der Position (BG-30)", "Kategorie in BT-151, Steuersatz in BT-152"},
	{"InvoiceLine/Item/AdditionalItemProperty", "eine Artikeleigenschaft (BG-32)", "Name in BT-160, Wert in BT-161"},
	{"InvoiceLine/Item/CommodityClassification", "die Artikelklassifizierung", "Code in BT-158 mit `listID`"},
	{"InvoiceLine/Item/StandardItemIdentification", "die Standardkennung des Artikels, etwa die GTIN", "nur die Kennung in BT-157 mit `schemeID`, z. B. `0160` für GTIN"},
	{"InvoiceLine/Item/SellersItemIdentification", "die Artikelnummer des Verkäufers", "nur die Nummer in BT-155"},
	{"InvoiceLine/Item/BuyersItemIdentification", "die Artikelnummer des Käufers", "nur die Nummer in BT-156"},
	{"InvoiceLine/Item", "den Artikel (BG-31)", "Beschreibung in BT-154, weitere Merkmale wie Farbe, Größe oder Marke als Artikeleigenschaft in BG-32"},
	{"InvoiceLine/AllowanceCharge", "Nachlässe und Zuschläge der Position (BG-27, BG-28)", "Betrag, Grundbetrag, Prozentsatz und Grund in BT-136 bis BT-145"},
	{"InvoiceLine/InvoicePeriod", "den Zeitraum der Position (BG-26)", "Beginn in BT-134, Ende in BT-135"},
	{"InvoiceLine/DocumentReference", "die Objektkennung der Position", "nur die Kennung in BT-128"},
	{"InvoiceLine/OrderLineReference", "den Verweis auf die Bestellposition", "nur die Positionsnummer in BT-132"},
	{"InvoiceLine", "die Rechnungsposition (BG-25)", "Hinweise in BT-127, Merkmale des Artikels in BG-32"},
}

// ublPlace returns the entry of ublPlaces for the path of a UBL element.
func ublPlace(path string) (name, instead string) {
	best := -1
	for i, p := range ublPlaces {
		if (path == p.prefix || strings.HasPrefix(path, p.prefix+"/")) && (best < 0 || len(p.prefix) > len(ublPlaces[best].prefix)) {
			best = i
		}
	}
	if best < 0 {
		return "", ""
	}
	return ublPlaces[best].name, ublPlaces[best].instead
}

// ublNames: German names of the fields in the rules UBL-SR-… ("X shall occur
// maximum once").
var ublNames = map[string]string{
	"Contract identifier":                       "Vertragsnummer (BT-12)",
	"Receive advice identifier":                 "Wareneingangsnummer (BT-15)",
	"Despatch advice identifier":                "Lieferscheinnummer (BT-16)",
	"Invoice object identifier":                 "Objektkennung (BT-18)",
	"Payment terms":                             "Zahlungsbedingungen (BT-20)",
	"Preceding invoice reference":               "Nummer der früheren Rechnung (BT-25)",
	"Invoice period":                            "Abrechnungszeitraum (BG-14)",
	"Seller name":                               "Name des Verkäufers (BT-27)",
	"Seller trader name":                        "Handelsname des Verkäufers (BT-28)",
	"Seller legal registration identifier":      "Registernummer des Verkäufers (BT-30)",
	"Seller VAT identifier":                     "USt-ID des Verkäufers (BT-31)",
	"Seller tax registration":                   "Steuernummer des Verkäufers (BT-32)",
	"Seller additional legal information":       "Rechtliche Angaben des Verkäufers (BT-33)",
	"Buyer name":                                "Name des Käufers (BT-44)",
	"Buyer trade name":                          "Handelsname des Käufers (BT-45)",
	"Buyer identifier":                          "Kennung des Käufers (BT-46)",
	"Buyer legal registration identifier":       "Registernummer des Käufers (BT-47)",
	"Buyer VAT identifier":                      "USt-ID des Käufers (BT-48)",
	"Payee name":                                "Name des Zahlungsempfängers (BT-59)",
	"Payee identifier":                          "Kennung des Zahlungsempfängers (BT-60)",
	"Payee legal registration identifier":       "Registernummer des Zahlungsempfängers (BT-61)",
	"Seller tax representative name":            "Name des Steuervertreters (BT-62)",
	"Seller tax representative VAT identifier":  "USt-ID des Steuervertreters (BT-63)",
	"Deliver to information":                    "Lieferung (BG-13)",
	"Deliver to party name":                     "Name des Lieferempfängers (BT-70)",
	"Payment reference":                         "Verwendungszweck (BT-83)",
	"Payment means text":                        "Zahlungsart als Text (BT-82)",
	"Mandate reference identifier":              "Mandatsreferenz (BT-89)",
	"Bank creditor reference":                   "Gläubiger-ID (BT-90)",
	"Document level allowance reason":           "Grund des Nachlasses (BT-97)",
	"Document level charge reason":              "Grund des Zuschlags (BT-104)",
	"VAT exemption reason text":                 "Befreiungsgrund (BT-120)",
	"Supporting document description":           "Beschreibung des Zusatzdokuments (BT-123)",
	"Invoice line note":                         "Bemerkung der Position (BT-127)",
	"Referenced purchase order line identifier": "Nummer der Bestellposition (BT-132)",
	"Invoice line period":                       "Zeitraum der Position (BG-26)",
	"Item price discount":                       "Preisnachlass (BT-147)",
	"Project reference":                         "Projektnummer (BT-11)",
	"Due Date":                                  "Fälligkeitsdatum (BT-9)",
	"Value tax point date":                      "Datum der Steuerfälligkeit (BT-7)",
	"Item description":                          "Artikelbeschreibung (BT-154)",
}
