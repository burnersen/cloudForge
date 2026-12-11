// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Der Ablauf für eine einzelne Datei, von der Cloud bis zurück in die Cloud.
//
// Die Reihenfolge ist bewusst so gewählt, dass das Original erst ganz zum
// Schluss angefasst wird — nach der vollständigen Prüfung und nachdem das
// Ergebnis nachweislich am Ziel angekommen ist.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Die fünf Schritte, die in der Anzeige erscheinen.
const (
	schritteGesamt = 5
	schrittHolen   = 1
	schrittMessen  = 2
	schrittWandeln = 3
	schrittPruefen = 4
	schrittAblegen = 5
)

// Ablauf führt eine Datei durch alle Schritte.
type Ablauf struct {
	Einstellungen Einstellungen
	Zustand       *Zustand
	Anzeige       *Anzeige

	// Naechste ist die Datei, die danach drankommt (leer bei der letzten).
	// Während umgewandelt wird, holt der Ablauf sie schon (vorab.go).
	Naechste string
	vorab    *VorabKopie

	// Platzbuch ist gesetzt, wenn mehrere Dateien gleichzeitig laufen
	// (seit 0.19.0): Dann merkt sich jede vor, wie viel Platz sie braucht.
	Platzbuch *Platzbuch
}

// platzSichern prüft, ob für diese Datei genug Platz frei ist — mit
// Platzbuch zusätzlich zu dem, was die gleichzeitig laufenden Dateien schon
// vorgemerkt haben; dann wird notfalls gewartet, bis eine davon fertig ist.
// freigeben gibt die Vormerkung zurück und darf mehrfach aufgerufen werden.
func (a *Ablauf) platzSichern(ctx context.Context, bedarf int64) (freigeben func(), err error) {
	e := a.Einstellungen
	if a.Platzbuch == nil {
		return func() {}, PlatzPruefen(e.ArbeitsOrdner, bedarf, e)
	}
	return a.Platzbuch.Vormerken(ctx, e.ArbeitsOrdner, bedarf, e, func() {
		a.Anzeige.Zeile("  Wartet auf Platz auf der Platte, bis eine der anderen Dateien fertig ist ...")
	})
}

// DateiErgebnis fasst zusammen, was bei einer Datei herauskam.
type DateiErgebnis struct {
	Eintrag      Eintrag
	Dauer        time.Duration
	ErgebnisPfad string // wo das Ergebnis jetzt liegt
	OriginalPfad string // wo das Original jetzt liegt, leer wenn gelöscht
}

// autoCQText fasst die Wahl von Auto-CQ für die Anzeige zusammen.
func autoCQText(a AutoCQErgebnis) string {
	if a.OhneMessung {
		return fmt.Sprintf("entfaellt (zu kurz zum Messen), fester CRF %d", a.CRF)
	}
	text := fmt.Sprintf("gewaehlt CRF %d, erwartet %s", a.CRF, vmafText(a.ErwarteterWert(), a.ErwarteterMittelwert()))
	if a.AnteilQuelle > 0 {
		text += fmt.Sprintf(", ~%.0f %% der Quelle", a.AnteilQuelle*100)
	}
	if a.Gedeckelt {
		text += ", gedeckelt"
	}
	return text
}

// vmafText nennt einen VMAF-Wert. Wurde am Perzentil gemessen, steht der
// Mittelwert dahinter — so bleibt er mit den Läufen bis 0.18.0 vergleichbar.
func vmafText(wert, mittel float64) string {
	if wert <= 0 {
		return "ohne VMAF-Messung" // zu kurzer Clip, fester CRF (seit 0.26.0)
	}
	text := "VMAF " + komma(wert, 1)
	if mittel > 0 && komma(mittel, 1) != komma(wert, 1) {
		text += " (Mittel " + komma(mittel, 1) + ")"
	}
	return text
}

// lohntNichtText erklärt, warum eine Datei nach der Qualitätsmessung nicht
// umgewandelt, sondern nur umgepackt wird.
func lohntNichtText(erwartetProzent, verlangtProzent float64) string {
	if erwartetProzent < 0 {
		return fmt.Sprintf("wuerde voraussichtlich %.0f%% GROESSER (Quelle schon stark komprimiert)",
			-erwartetProzent)
	}
	// Eine Nachkommastelle: Gerundet stand am 29.09.2026 "nur 15% kleiner,
	// verlangt sind 15%" da, obwohl es knapp darunter war.
	return fmt.Sprintf("voraussichtlich nur %s%% kleiner, verlangt sind %.0f%% (Quelle schon stark komprimiert)",
		komma(erwartetProzent, 1), verlangtProzent)
}

// umpackBytesProSek schätzt, wie schnell eine Datei durchläuft, die nur
// umgepackt wird: Das Holen aus der pCloud bestimmt das Tempo (gemessen am
// 25./26.09.2026: 19 bis 24 MB/s), das Umpacken selbst ist nur Kopieren.
const umpackBytesProSek = 20e6

// fehlerEintrag hält fest, woran eine Datei gescheitert ist. Ein Abbruch durch
// den Nutzer bekommt immer dieselbe Meldung, damit er erkannt wird (Abgebrochen).
func fehlerEintrag(quelleBytes int64, meldung string, err error) Eintrag {
	if errors.Is(err, ErrAbgebrochen) {
		meldung = ErrAbgebrochen.Error()
	} else if err != nil {
		meldung = meldung + ": " + err.Error()
	}
	return Eintrag{Status: StatusFehler, QuelleBytes: quelleBytes, Meldung: meldung}
}

// erfahrung liefert das bisher gemessene Tempo, ohne Zustand die Startwerte.
func (a *Ablauf) erfahrung() Erfahrung {
	if a.Zustand == nil {
		return startErfahrung
	}
	return a.Zustand.Erfahrung()
}

// Abgebrochen sagt, ob die Datei wegen eines Abbruchs durch den Nutzer
// nicht fertig wurde. So etwas wird nicht als Fehler vermerkt.
func (d DateiErgebnis) Abgebrochen() bool {
	return d.Eintrag.Status == StatusFehler && d.Eintrag.Meldung == ErrAbgebrochen.Error()
}

// EineDatei arbeitet eine Quelldatei vollständig ab.
func (a *Ablauf) EineDatei(ctx context.Context, quellPfad string) DateiErgebnis {
	beginn := time.Now()
	e := a.Einstellungen
	anz := a.Anzeige

	fertig := func(eintrag Eintrag) DateiErgebnis {
		return DateiErgebnis{Eintrag: eintrag, Dauer: time.Since(beginn)}
	}

	// Liegt diese Datei schon vorab geholt bereit? Was immer aus der Kopie
	// wird — übernommen oder nicht —, ihr Ordner verschwindet am Ende.
	vorab := a.vorabFuer(quellPfad)
	defer vorab.Verwerfen()

	// Lohnt sich die Datei überhaupt? Was sich nicht umzuwandeln lohnt, aber
	// eine brauchbare Videospur hat, wird seit 0.11.0 umgepackt statt liegen
	// gelassen — wie in NVENCForge.
	kandidat := KandidatPruefen(quellPfad, e)
	if kandidat.Fehler != nil {
		return fertig(Eintrag{Status: StatusFehler, Meldung: kandidat.Fehler.Error()})
	}
	if !kandidat.Lohnt() && !kandidat.NurUmpacken() {
		return fertig(Eintrag{
			Status:      StatusUebersprungen,
			QuelleBytes: kandidat.Info.GroesseBytes,
			Meldung:     string(kandidat.Grund),
		})
	}
	info := kandidat.Info
	// Bild bleibt, und die Datei liegt schon richtig: nichts holen, nichts
	// rechnen (seit 0.25.0, entscheidung.go).
	if kandidat.NurUmpacken() && kandidat.LiegtRichtig {
		return fertig(liegenLassen(info, umpackGrund(kandidat, e)))
	}
	if kandidat.ImmerUmwandeln {
		// Weder Zielformat noch H.264: umwandeln, auch wenn es kaum kleiner
		// wird. Beim Wechsel AV1 <-> H.265 mit strengeren Zielen und dem
		// Deckel wechselMaxProzent (seit 0.26.0).
		e.immerUmwandeln = true
		if istWechsel(info, e) {
			e = wechselWerte(e)
		}
		if !e.av1NachHEVC {
			anz.Zeile("  %s.", immerUmwandelnText(info, e))
		}
	}
	if !kandidat.NurUmpacken() {
		// Bildrate, 10 Bit für HDR, HDR10-Angaben: gilt für Messproben und
		// den finalen Encode gleichermassen (seit 0.24.0, codec.go).
		e = einstellungenFuerDatei(e, info, HDRAngabenLesen(e.FFprobePfad, quellPfad, info))
		if info.DolbyVision {
			anz.Zeile("  Dolby Vision Profil %d: wird als %s umgewandelt, die Dolby-Vision-Zusatzdaten entfallen.",
				info.DolbyVisionProfil, hdrName(info))
		}
	}

	bilder := info.DauerSek * info.FPS
	erfahrung := a.erfahrung()
	geschaetzt := erfahrung.DauerFuerBilder(bilder)
	if geschaetzt <= 0 { // Bildrate unbekannt
		geschaetzt = erfahrung.DauerFuerBytes(info.GroesseBytes)
	}
	vorhaben := "dauert etwa " + uhrText(geschaetzt)
	maxAufloesung := e.MaxAufloesung
	if kandidat.NurUmpacken() {
		geschaetzt = time.Duration(float64(info.GroesseBytes) / umpackBytesProSek * float64(time.Second))
		vorhaben = "wird nur umgepackt" // den Grund nennt umpackenUndAblegen
		maxAufloesung = 0               // Umpacken lässt das Bild, wie es ist
	}
	anz.Zeile("  %s  |  %s mit %s Bildern/s  |  %s Film  |  %s",
		groesseText(info.GroesseBytes), aufloesungText(info, maxAufloesung), komma(info.FPS, 0),
		uhrText(time.Duration(info.DauerSek)*time.Second), vorhaben)
	anz.DateiInfo(info.GroesseBytes, geschaetzt)

	fehler := func(meldung string, err error) DateiErgebnis {
		return fertig(fehlerEintrag(info.GroesseBytes, meldung, err))
	}

	// Ist genug Platz da? Sonst gar nicht erst anfangen. Eine vorab geholte
	// Kopie liegt schon auf der Platte und zählt nicht noch einmal.
	bedarf := info.GroesseBytes * 2
	if vorab != nil {
		bedarf = info.GroesseBytes
	}
	platzFrei, err := a.platzSichern(ctx, bedarf)
	if err != nil {
		return fehler("Platz", err)
	}
	defer platzFrei() // erst nach dem Aufräumen des Arbeitsplatzes (defer: zuletzt)

	// Ein eigener Arbeitsplatz für diese Datei, der am Ende zuverlässig
	// wieder verschwindet — auch wenn unterwegs etwas schiefgeht.
	arbeitsplatz, err := os.MkdirTemp(e.ArbeitsOrdner, arbeitsVorsilbe)
	if err != nil {
		return fehler("Arbeitsordner nicht anlegbar", err)
	}
	defer os.RemoveAll(arbeitsplatz)

	// 1. Holen. Ab hier wird nur noch lokal gearbeitet.
	anz.Schritt(schrittHolen, schritteGesamt, "Datei holen")
	lokaleQuelle := filepath.Join(arbeitsplatz, filepath.Base(quellPfad))
	woher, err := a.holen(ctx, vorab, quellPfad, lokaleQuelle)
	if err != nil {
		return fehler("Datei holen fehlgeschlagen", err)
	}
	anz.SchrittFertig(groesseText(info.GroesseBytes) + woher)

	umpacken := umpackAuftrag{quellPfad: quellPfad, lokaleQuelle: lokaleQuelle,
		arbeitsplatz: arbeitsplatz, info: info, beginn: beginn}

	// 2. Auto-CQ: den passenden CRF für genau diese Datei suchen — entfällt,
	//    wenn schon vorher feststeht, dass nur umgepackt wird.
	anz.Schritt(schrittMessen, schritteGesamt, "Qualitaet messen")
	if kandidat.NurUmpacken() {
		anz.SchrittFertig("entfaellt")
		umpacken.grund = umpackGrund(kandidat, e)
		return a.umpackenUndAblegen(ctx, umpacken)
	}
	var autoCQ AutoCQErgebnis
	if kandidat.OhneMessung {
		autoCQ = festerCRF(e)
	} else if autoCQ, err = CRFFinden(ctx, lokaleQuelle, info, arbeitsplatz, e, anz.Messung); err != nil {
		return fehler("Qualitaetsmessung fehlgeschlagen", err)
	}
	anz.SchrittFertig(autoCQText(autoCQ))
	if autoCQ.Gedeckelt || !autoCQ.ZielErreichbar || autoCQ.DeckelNichtEinhaltbar {
		anz.Zeile("  Hinweis: %s", autoCQ.Hinweis)
	}
	if anschlag := crfAnschlagText(autoCQ, e); anschlag != "" {
		anz.Zeile("  %s", anschlag)
	}

	// Lohnt es sich? Aus den Messproben hochgerechnet — BEVOR eine halbe
	// Stunde gerechnet wird. Am 25.09.2026 lief eine dünne Quelle 20 Minuten,
	// bis die Anzeige zeigte, dass sie grösser wird. Dann nur umpacken. Knapp
	// an der Schwelle entscheidet seit 0.13.0 die genauere Grössenprobe.
	// Wird immer umgewandelt (AV1, MPEG-2 …), gilt keine Mindestersparnis;
	// die Grössenprobe spart dort nur Zeit ein (gemessen: 1 Minute je Datei).
	if !e.immerUmwandeln {
		erwartet, ok, err := ersparnisVorhersagen(ctx, anz, schrittMessen, schritteGesamt,
			lokaleQuelle, info, autoCQ, arbeitsplatz, e)
		if err != nil {
			return fehler("Groessenprobe", err)
		}
		if ok && erwartet < e.MindestErsparnisProzent {
			umpacken.grund = "lohnt nicht umzuwandeln: " + lohntNichtText(erwartet, e.MindestErsparnisProzent)
			return a.bildBehalten(ctx, umpacken)
		}
	}

	// 3. Die ganze Datei umwandeln. Die Notbremse verhindert, dass ein
	//    einzelnes Schwergewicht die Warteschlange tagelang blockiert. Laufen
	//    mehrere Dateien gleichzeitig, braucht jede entsprechend länger —
	//    die Notbremse wächst deshalb mit (seit 0.19.0).
	notbremse := time.Duration(e.MaxStundenProDatei*max(1, e.ParallelDateien)) * time.Hour
	encodeCtx, aufgeben := context.WithTimeout(ctx, notbremse)
	defer aufgeben()

	// Während umgewandelt wird, schon die nächste Datei holen — mit dem
	// Lauf-ctx, nicht mit encodeCtx: die Notbremse gilt nur dieser Datei.
	a.naechsteVorabHolen(ctx, info.GroesseBytes)

	endung := a.endungWaehlen(info, false)
	zielPfad := ZielPfadFuer(quellPfad, endung, e)
	if !istMP4(zielPfad) && e.Codec == CodecHEVC {
		anz.Zeile("  Hinweis: H.265 in MKV spielt das Apple TV nur mit Infuse, nicht per AirPlay oder im Browser.")
	}

	anz.Schritt(schrittWandeln, schritteGesamt, "Umwandeln")
	lokalesErgebnis := filepath.Join(arbeitsplatz, "ergebnis"+endung)
	auftrag := EncodeAuftrag{
		Quelle:              lokaleQuelle,
		Ziel:                lokalesErgebnis,
		CRF:                 autoCQ.CRF,
		UntertitelCodecs:    info.UntertitelCodecs,
		UntertitelSprachen:  info.UntertitelSprachen,
		UntertitelErzwungen: info.UntertitelErzwungen,
		Tonspuren:           info.Tonspuren,
		QuellBildCodec:      info.VideoCodec,
		Verkleinern:         verkleinernFilter(info, e),
		Farbangaben:         farbArgumente(info),
		MitFilmKorn:         true, // nur hier, nie in den Proben (filmKorn=0 = aus)
	}
	if err := Kodieren(encodeCtx, auftrag, e, info.DauerSek, anz.Stand); err != nil {
		return fehler("Umwandeln fehlgeschlagen", err)
	}
	ergebnisBytes := DateiGroesse(lokalesErgebnis)
	anz.SchrittFertig(fmt.Sprintf("%s statt %s", groesseText(ergebnisBytes), groesseText(info.GroesseBytes)))

	// Hat sich die Mühe gelohnt? Bei zu wenig Ersparnis wird das Umgewandelte
	// verworfen und stattdessen umgepackt — wie NVENCForge, wenn sein Ergebnis
	// nicht kleiner wurde. Die Quelle liegt ja noch hier, das geht schnell.
	// Das steht VOR der Prüfkette: die würde ein grösseres Ergebnis sonst als
	// Fehler werten, statt es durch das Umpacken zu ersetzen.
	gespartProzent := ProzentKleiner(info.GroesseBytes, ergebnisBytes)
	if gespartProzent < e.MindestErsparnisProzent && !e.immerUmwandeln {
		os.Remove(lokalesErgebnis)
		umpacken.grund = fmt.Sprintf("lohnt nicht umzuwandeln: umgewandelt nur %.1f%% kleiner, verlangt sind %.0f%%",
			gespartProzent, e.MindestErsparnisProzent)
		return a.bildBehalten(ctx, umpacken)
	}

	// 4. Prüfkette. Erst wenn sie vollständig besteht, geht es weiter.
	anz.Schritt(schrittPruefen, schritteGesamt, "Pruefen")
	pruefung := ErgebnisPruefen(ctx, info, lokaleQuelle, lokalesErgebnis, e, anz.Stand)
	if ctx.Err() != nil {
		return fehler("", ErrAbgebrochen)
	}
	// Fehlen im Umgewandelten Bilder, wird es verworfen und die Datei nur
	// verlustfrei umgepackt (seit 0.23.1, Nutzerwunsch 04.12.2026: lieber nicht
	// umwandeln als kaputt). So gilt sie danach als erledigt und wird nicht
	// bei jedem Lauf erneut stundenlang umgewandelt.
	// Beim Wechsel (AV1 <-> H.265) hilft das nicht: das Bild bliebe im
	// Format, das nicht gewollt ist. Dann ist es ein Fehler, und das Original
	// bleibt für den nächsten Lauf (seit 0.26.0).
	if !pruefung.Bestanden && pruefung.BilderFehlen && istWechsel(info, e) {
		return fehler("beim Umwandeln fehlten Bilder ("+pruefung.ErsterFehler()+
			") - das Original bleibt und wird beim naechsten Lauf erneut versucht", nil)
	}
	if !pruefung.Bestanden && pruefung.BilderFehlen {
		os.Remove(lokalesErgebnis)
		umpacken.grund = "beim Umwandeln wuerden Bilder fehlen (" + pruefung.ErsterFehler() + "), das Bild bleibt deshalb wie im Original"
		return a.bildBehalten(ctx, umpacken)
	}
	if !pruefung.Bestanden {
		return fehler("Pruefung nicht bestanden - "+pruefung.ErsterFehler(), nil)
	}
	anz.SchrittFertig("alles in Ordnung")

	// 5. Ablegen, danach erst das Original.
	meldung, originalPfad, err := a.ablegen(ctx, lokalesErgebnis, zielPfad, quellPfad, ergebnisBytes, lokaleQuelle, info, arbeitsplatz)
	if err != nil {
		return fehler("Ablegen fehlgeschlagen", err)
	}
	ergebnis := fertig(Eintrag{
		Status:        StatusErledigt,
		QuelleBytes:   info.GroesseBytes,
		ErgebnisBytes: ergebnisBytes,
		CRF:           autoCQ.CRF,
		VMAF:          autoCQ.ErwarteterWert(),
		VMAFMittel:    autoCQ.ErwarteterMittelwert(),
		Meldung:       meldung,
		Bilder:        int64(math.Round(bilder)),
		RechenSek:     time.Since(beginn).Seconds(),
	})
	ergebnis.ErgebnisPfad = zielPfad
	ergebnis.OriginalPfad = originalPfad
	return ergebnis
}

// endungWaehlen entscheidet, ob das Ergebnis MKV oder MP4 wird
// (ergebnisEndung). Wird es trotz container=mp4 MKV, steht der Grund im
// Fenster und im Protokoll — sonst wundert sich der Nutzer über die MKV.
func (a *Ablauf) endungWaehlen(info VideoInfo, umpacken bool) string {
	endung, mkvGrund := ergebnisEndung(info, a.Einstellungen, umpacken)
	if mkvGrund != "" {
		a.Anzeige.Zeile("  Wird MKV statt MP4 - Grund: %s.", mkvGrund)
	}
	// Was mit Ton und Untertiteln geschieht, wo es vom Kopieren abweicht
	// (seit 0.24.0, ton.go) — Fenster und Protokoll.
	for _, hinweis := range spurenHinweise(info, endung == endungMP4, a.Einstellungen.TonSprache) {
		a.Anzeige.Zeile("  %s.", hinweis)
	}
	return endung
}

// ablegen bringt ein fertiges Ergebnis in den output-Ordner — unter
// Tarnnamen, erst am Ende umbenannt — und räumt danach das Original weg.
// Scheitert nur das Wegräumen, ist die Datei trotzdem fertig: das Ergebnis
// liegt dann schon sicher am Ziel, meldung sagt es. Bei einer MP4 kommen
// Bild-Untertitel der Quelle vorher als Dateien daneben (beilagen.go).
func (a *Ablauf) ablegen(ctx context.Context, lokalesErgebnis, zielPfad, quellPfad string, ergebnisBytes int64,
	lokaleQuelle string, info VideoInfo, arbeitsplatz string) (meldung, originalPfad string, err error) {
	anz := a.Anzeige
	anz.Schritt(schrittAblegen, schritteGesamt, "Ergebnis ablegen")
	if istMP4(zielPfad) {
		beilagen, err := beilagenSchreiben(ctx, lokaleQuelle, arbeitsplatz, beilagenPlan(info), a.Einstellungen)
		if err == nil {
			err = beilagenAblegen(ctx, beilagen, zielPfad)
		}
		if err != nil {
			return "", "", err
		}
	}
	if err := Kopieren(ctx, lokalesErgebnis, zielPfad, anz.Stand); err != nil {
		return "", "", err
	}
	if angekommen := DateiGroesse(zielPfad); angekommen != ergebnisBytes {
		os.Remove(zielPfad)
		return "", "", fmt.Errorf("am Ziel kamen %d statt %d Bytes an - Ergebnis verworfen", angekommen, ergebnisBytes)
	}

	was, neuerOrt, err := OriginalWegraeumen(quellPfad, a.Einstellungen)
	if err != nil {
		meldung, neuerOrt = "fertig, aber das Original blieb liegen: "+err.Error(), quellPfad
	} else {
		meldung = was
	}
	anz.SchrittFertig(meldung)
	return meldung, neuerOrt, nil
}

// bildBehalten: Umwandeln lohnt nicht, das Bild bleibt. Liegt die Datei
// schon im richtigen Behälter, bleibt sie, wo sie ist (seit 0.25.0) — sonst
// wird umgepackt. Bei Dolby Vision und av1nachhevc lehnt umpackenUndAblegen
// ab und nennt den Grund.
func (a *Ablauf) bildBehalten(ctx context.Context, u umpackAuftrag) DateiErgebnis {
	if !u.info.DolbyVision && !a.Einstellungen.av1NachHEVC && behaelterPasst(u.info, a.Einstellungen) {
		return DateiErgebnis{Eintrag: liegenLassen(u.info, u.grund), Dauer: time.Since(u.beginn)}
	}
	return a.umpackenUndAblegen(ctx, u)
}

// grossAnfang schreibt den ersten Buchstaben gross ("lohnt nicht" -> "Lohnt nicht").
func grossAnfang(text string) string {
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// umpackAuftrag beschreibt eine schon geholte Datei, die nur umgepackt wird.
type umpackAuftrag struct {
	quellPfad    string // in der Cloud
	lokaleQuelle string // die geholte Kopie im Arbeitsplatz
	arbeitsplatz string
	info         VideoInfo
	grund        string // warum das Bild bleibt ("lohnt nicht umzuwandeln: ...")
	beginn       time.Time
}

// umpackenUndAblegen packt die geholte Datei verlustfrei um (MKV oder MP4), prüft
// das Ergebnis, legt es in den output-Ordner und räumt das Original weg — wie
// NVENCForge, wenn sich das Umwandeln nicht lohnt (Nutzerwunsch 26.09.2026).
// Das Bild bleibt Bit für Bit gleich, nur der Behälter wechselt. Danach gilt
// die Datei über ihr Ergebnis als erledigt und wird nie wieder gemessen.
func (a *Ablauf) umpackenUndAblegen(ctx context.Context, u umpackAuftrag) DateiErgebnis {
	e, anz := a.Einstellungen, a.Anzeige
	fertig := func(eintrag Eintrag) DateiErgebnis {
		return DateiErgebnis{Eintrag: eintrag, Dauer: time.Since(u.beginn)}
	}
	fehler := func(meldung string, err error) DateiErgebnis {
		return fertig(fehlerEintrag(u.info.GroesseBytes, meldung, err))
	}

	// Nur umpacken behielte das Bild, wie es ist. Bei Dolby Vision und bei
	// av1nachhevc ist genau das nicht gewollt: dann bleibt das Original.
	if u.info.DolbyVision || e.av1NachHEVC {
		warum := "Dolby Vision bliebe erhalten"
		if e.av1NachHEVC {
			warum = "das Bild bliebe AV1"
		}
		return fertig(Eintrag{
			Status:      StatusUebersprungen,
			QuelleBytes: u.info.GroesseBytes,
			Meldung:     u.grund + " - und nur umpacken hilft nicht (" + warum + ") - Original bleibt",
		})
	}

	// Versteckter Vorlauf (ohne Neukodieren geschnittene MP4) lässt sich nicht
	// verlustfrei nach MKV bringen — dann bleibt das Original, wie vor 0.11.0.
	// Für MP4 als Ziel gilt dasselbe: ob ffmpeg das Ausblenden dort sauber
	// mitnimmt, ist nicht geprüft.
	versteckt, err := VorlaufVersteckt(e.FFprobePfad, u.lokaleQuelle)
	if err != nil {
		return fehler("Vor dem Umpacken", err)
	}
	if versteckt {
		return fertig(Eintrag{
			Status:      StatusUebersprungen,
			QuelleBytes: u.info.GroesseBytes,
			Meldung: u.grund + " - und verlustfrei umpacken geht nicht: " +
				"die Datei beginnt mit verstecktem Vorlauf (ohne Neukodieren geschnitten) - Original bleibt",
		})
	}
	endung := a.endungWaehlen(u.info, true)
	anz.Zeile("  %s - das Bild bleibt, wird verlustfrei nach %s umgepackt.", grossAnfang(u.grund), containerName(endung))

	// Auch hier schon die nächste Datei holen; läuft das schon, bleibt es dabei.
	a.naechsteVorabHolen(ctx, u.info.GroesseBytes)

	// 3. Umpacken: Bild unverändert, Ton und Untertitel wie beim Umwandeln.
	anz.Schritt(schrittWandeln, schritteGesamt, "Umpacken")
	lokalesErgebnis := filepath.Join(u.arbeitsplatz, "umgepackt"+endung)
	auftrag := EncodeAuftrag{Quelle: u.lokaleQuelle, Ziel: lokalesErgebnis,
		UntertitelCodecs: u.info.UntertitelCodecs, UntertitelSprachen: u.info.UntertitelSprachen,
		UntertitelErzwungen: u.info.UntertitelErzwungen,
		Tonspuren:           u.info.Tonspuren, QuellBildCodec: u.info.VideoCodec, Umpacken: true}
	if err := Kodieren(ctx, auftrag, e, u.info.DauerSek, anz.Stand); err != nil {
		return fehler("Umpacken fehlgeschlagen", err)
	}
	ergebnisBytes := DateiGroesse(lokalesErgebnis)
	anz.SchrittFertig(fmt.Sprintf("%s statt %s", groesseText(ergebnisBytes), groesseText(u.info.GroesseBytes)))

	// 4. Dieselbe Prüfkette wie beim Umwandeln, nur ohne "kleiner geworden".
	anz.Schritt(schrittPruefen, schritteGesamt, "Pruefen")
	pruefung := UmpackErgebnisPruefen(ctx, u.info, lokalesErgebnis, e, anz.Stand)
	if ctx.Err() != nil {
		return fehler("", ErrAbgebrochen)
	}
	if !pruefung.Bestanden {
		return fehler("Pruefung nicht bestanden - "+pruefung.ErsterFehler(), nil)
	}
	anz.SchrittFertig("alles in Ordnung")

	// 5. Ablegen, danach erst das Original.
	zielPfad := UmpackPfadFuer(u.quellPfad, u.info.VideoCodec, endung, e)
	meldung, originalPfad, err := a.ablegen(ctx, lokalesErgebnis, zielPfad, u.quellPfad, ergebnisBytes, u.lokaleQuelle, u.info, u.arbeitsplatz)
	if err != nil {
		return fehler("Ablegen fehlgeschlagen", err)
	}
	ergebnis := fertig(Eintrag{
		Status:        StatusUmgepackt,
		QuelleBytes:   u.info.GroesseBytes,
		ErgebnisBytes: ergebnisBytes,
		Meldung:       meldung,
		RechenSek:     time.Since(u.beginn).Seconds(),
	})
	ergebnis.ErgebnisPfad = zielPfad
	ergebnis.OriginalPfad = originalPfad
	return ergebnis
}
