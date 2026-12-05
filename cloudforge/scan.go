// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Dateisuche und Vorauswahl. Hier wird entschieden, welche Datei überhaupt
// angefasst wird — bevor irgendetwas heruntergeladen oder gerechnet wird.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// videoEndungen sind die Formate, die das Programm annimmt. Der Nutzer zieht
// Ordner "aller Art" hinein, deshalb bewusst breit gefasst.
var videoEndungen = map[string]bool{
	".mp4": true, ".mkv": true, ".avi": true, ".mov": true, ".m4v": true,
	".ts": true, ".m2ts": true, ".mts": true, ".wmv": true, ".flv": true,
	".webm": true, ".mpg": true, ".mpeg": true, ".vob": true, ".divx": true,
	".ogv": true, ".rmvb": true, ".asf": true, ".3gp": true, ".mxf": true,
}

// zielSuffixFuer hängt vor der Endung, damit ein Ergebnis auf den ersten
// Blick erkennbar ist: "film.mkv" wird zu "film.h265.mp4" (seit 0.24.0) oder
// mit codec=av1 zu "film.av1.mp4" (Behälter siehe container.go).
func zielSuffixFuer(e Einstellungen) string {
	if e.Codec == CodecHEVC {
		return ".h265"
	}
	return ".av1"
}

// ergebnisSuffixe kennzeichnen alles, was CloudForge selbst erzeugt
// (seit 0.11.0, wie NVENCForge). Bis 0.24.0 wurde eine Datei mit einer dieser
// Kennungen nie wieder angefasst; seit 0.25.0 entscheidet der Inhalt
// (entscheidung.go) — die Kennungen dienen nur noch dem Namen des Ergebnisses
// und ".h264" als Zeichen "schon geprüft".
var ergebnisSuffixe = []string{".av1", ".h264", ".h265", ".remux"}

// umpackSuffix benennt ein umgepacktes Ergebnis nach dem Codec, den es
// unverändert behält — genau wie NVENCForge (remuxSuffix).
func umpackSuffix(videoCodec string) string {
	switch strings.ToLower(strings.TrimSpace(videoCodec)) {
	case "hevc", "h265":
		return ".h265"
	case "h264", "avc":
		return ".h264"
	case "av1":
		return ".av1"
	default:
		return ".remux"
	}
}

// Grund, warum eine Datei nicht angefasst wird.
type Uebersprungen string

const (
	NichtUebersprungen Uebersprungen = ""
	SchonZielBild      Uebersprungen = "Bild ist schon im Zielformat"
	SchonGeprueft      Uebersprungen = "ist H.264 und traegt .h264 im Namen: schon geprueft, Umwandeln lohnt nicht"
	SchonSchlank       Uebersprungen = "Bitrate schon zu niedrig, nichts zu holen"
	KleineAufloesung   Uebersprungen = "Aufloesung unter 720p"
	ErgebnisDa         Uebersprungen = "Ergebnis liegt bereits im Ausgabeordner"
	KeineVideospur     Uebersprungen = "keine brauchbare Videospur"
	ZuKurz             Uebersprungen = "zu kurz zum Messen (unter 30 Sekunden)"
	NichtMehrDa        Uebersprungen = "Datei ist nicht mehr da"
	ImOriginalOrdner   Uebersprungen = "liegt im Ordner fuer Originale, wurde schon umgewandelt"
	DolbyVision        Uebersprungen = "Dolby Vision ohne HDR10-Grundschicht (Profil 5) - wird nicht angefasst, Original bleibt"
	Halbbilder         Uebersprungen = "Halbbilder (interlaced) - umgewandelt bliebe das Bild verkaemmt"
	KeinAV1            Uebersprungen = "ist kein AV1 (av1nachhevc nimmt nur AV1)"
)

// Kandidat ist eine gefundene Datei samt Urteil. Wohin das Ergebnis kommt,
// steht erst beim Verarbeiten fest: ob MKV oder MP4, hängt seit 0.21.0 auch
// davon ab, ob umgewandelt oder nur umgepackt wird (container.go).
type Kandidat struct {
	Info             VideoInfo
	Grund            Uebersprungen
	Fehler           error
	SparSchaetzungMB float64

	// ImmerUmwandeln: umwandeln ohne Mindestersparnis (entscheidung.go).
	ImmerUmwandeln bool
	// OhneMessung: nur mit ImmerUmwandeln — zu kurz zum Messen, umgewandelt
	// wird mit festem CRF (seit 0.26.0, festerCRF).
	OhneMessung bool
	// LiegtRichtig: nur mit NurUmpacken — Behälter, Apple-Kennung und
	// AAC-Spur passen schon, es gibt nichts zu tun (behaelterPasst).
	LiegtRichtig bool
}

// Lohnt sagt, ob die Datei umgewandelt wird.
func (k Kandidat) Lohnt() bool { return k.Grund == NichtUebersprungen && k.Fehler == nil }

// NurUmpacken sagt, ob das Bild bleibt, wie es ist (seit 0.11.0, wie
// NVENCForge): Es ist schon im Zielformat, seine Bitrate liegt so tief, dass
// ein Umwandeln nichts mehr herausholt, es ist kleiner als 720p (seit
// 0.12.0), besteht aus Halbbildern (seit 0.23.0, siehe VideoInfo.Halbbilder),
// ist zu kurz zum Messen oder schon geprüft (seit 0.25.0). Dann wird nur
// umgepackt — oder gar nichts getan, wenn es schon richtig liegt
// (LiegtRichtig).
func (k Kandidat) NurUmpacken() bool {
	if k.Fehler != nil {
		return false
	}
	switch k.Grund {
	case SchonZielBild, SchonGeprueft, SchonSchlank, KleineAufloesung, Halbbilder, ZuKurz:
		return true
	}
	return false
}

// Unter 720p wird nie umgewandelt, nur verlustfrei umgepackt (seit 0.12.0,
// Nutzerwahl 27.09.2026): Solche Videos werden im Vollbild stark vergrössert,
// jeder Kodierfehler mit, und an Platz ist bei ihnen wenig zu holen. Verglichen
// werden die kurze und die lange Kante, damit Breitbild (1280x536) und
// Hochkant (720x1280) als 720p zählen.
const (
	kurzeKante720p = 720
	langeKante720p = 1280
)

// unter720p sagt, ob beide Kanten eines Videos unter denen von 720p liegen.
// Unbekannte Masse zählen nicht als klein — sonst würde bei einem Lesefehler
// womöglich alles nur umgepackt.
func unter720p(breite, hoehe int) bool {
	if breite <= 0 || hoehe <= 0 {
		return false
	}
	lang, kurz := breite, hoehe
	if kurz > lang {
		lang, kurz = kurz, lang
	}
	return kurz < kurzeKante720p && lang < langeKante720p
}

// mindestDauerSek: kürzere Dateien lassen sich nicht sinnvoll in Fenstern
// messen, für die lohnt der Aufwand ohnehin nicht.
const mindestDauerSek = 30

// VideoDateienSuchen geht die übergebenen Pfade durch. Ein Pfad darf eine
// einzelne Datei oder ein Ordner sein; Ordner werden vollständig mit allen
// Unterordnern durchsucht — so wie der Nutzer sie hineinzieht.
//
// Ausgabe- und Original-Ordner werden dabei übersprungen, sonst würde das
// Programm seine eigenen Ergebnisse erneut verarbeiten. Dateinamen zählen
// seit 0.25.0 nicht mehr (Nutzerwunsch 05.12.2026): Auch "film.h265.mp4"
// wird angeschaut, was drin ist, entscheidet KandidatPruefen — bei einem
// fertigen Ergebnis dauert das Sekunden.
func VideoDateienSuchen(pfade []string, e Einstellungen) ([]string, error) {
	gesehen := make(map[string]bool)
	var gefunden []string

	for _, pfad := range pfade {
		zustand, err := os.Stat(pfad)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pfad, err)
		}

		if !zustand.IsDir() {
			if istVideodatei(pfad) {
				if voll, err := filepath.Abs(pfad); err == nil && !gesehen[voll] {
					gesehen[voll] = true
					gefunden = append(gefunden, voll)
				}
			}
			continue
		}

		err = filepath.WalkDir(pfad, func(p string, eintrag fs.DirEntry, err error) error {
			if err != nil {
				// Ein unlesbarer Unterordner darf den ganzen Lauf nicht kippen.
				return nil
			}
			if eintrag.IsDir() {
				// Den hineingezogenen Ordner selbst nie überspringen: Wer
				// "output" gezielt hineinzieht, meint dessen Inhalt (seit
				// 0.26.0, ausgabeOrdnerFuer).
				if p != pfad && eigenerOrdner(eintrag.Name(), e) {
					return filepath.SkipDir
				}
				return nil
			}
			if !istVideodatei(p) {
				return nil
			}
			voll, err := filepath.Abs(p)
			if err != nil || gesehen[voll] {
				return nil
			}
			gesehen[voll] = true
			gefunden = append(gefunden, voll)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pfad, err)
		}
	}

	sort.Strings(gefunden)
	return gefunden, nil
}

func istVideodatei(pfad string) bool {
	return videoEndungen[strings.ToLower(filepath.Ext(pfad))]
}

// eigenerOrdner erkennt die vom Programm selbst angelegten Ordner.
func eigenerOrdner(name string, e Einstellungen) bool {
	return strings.EqualFold(name, e.AusgabeOrdnerName) ||
		strings.EqualFold(name, e.OriginalOrdnerName)
}

// rohName ist der Dateiname der Quelle ohne Endung, so wie er ist.
func rohName(quellPfad string) string {
	name := filepath.Base(quellPfad)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// ergebnisName ist der Name des Ergebnisses ohne Kennung und Endung: seit
// 0.14.0 der bereinigte Name der Quelle (namen.go), der alte nur dann, wenn
// vom bereinigten nichts übrig bliebe.
//
// Kennungen am Namensende (".av1", ".h265", ".h264", ".remux") fallen weg,
// auch mehrere hintereinander (seit 0.24.0, Nutzerwunsch 05.12.2026): Der
// Name soll zeigen, was JETZT drin ist, nicht den Verlauf. Aus
// "film.av1.mp4" wird so "film.h265.mp4", nie "film.av1.h265.mp4".
func ergebnisName(quellPfad string) string {
	roh := kennungenEntfernen(rohName(quellPfad))
	if bereinigt := kennungenEntfernen(namenBereinigen(roh)); bereinigt != "" {
		return bereinigt
	}
	if roh != "" {
		return roh
	}
	return rohName(quellPfad)
}

// kennungenEntfernen nimmt alle Kennungen aus ergebnisSuffixe vom Ende eines
// Namens, gross oder klein geschrieben ("Film.AV1.h265" -> "Film").
func kennungenEntfernen(name string) string {
	for {
		gekuerzt := false
		for _, suffix := range ergebnisSuffixe {
			if len(name) > len(suffix) && strings.HasSuffix(strings.ToLower(name), suffix) {
				name = name[:len(name)-len(suffix)]
				gekuerzt = true
			}
		}
		if !gekuerzt {
			return name
		}
	}
}

// ZielPfadFuer liefert den Ort des Ergebnisses: ein Unterordner neben der
// Quelldatei, so wie beim Windows-Pendant. endung ist ".mkv" oder ".mp4"
// (ergebnisEndung).
func ZielPfadFuer(quellPfad, endung string, e Einstellungen) string {
	return filepath.Join(ausgabeOrdnerFuer(quellPfad, e), ergebnisName(quellPfad)+zielSuffixFuer(e)+endung)
}

// ausgabeOrdnerFuer: wohin das Ergebnis einer Quelle kommt. Liegt die Quelle
// schon im output-Ordner (etwa ein AV1 von früher), bleibt das Ergebnis dort
// statt in "output/output" (seit 0.26.0); das Original wandert wie sonst in
// den originals-Ordner daneben.
func ausgabeOrdnerFuer(quellPfad string, e Einstellungen) string {
	ordner := filepath.Dir(quellPfad)
	if strings.EqualFold(filepath.Base(ordner), e.AusgabeOrdnerName) {
		return ordner
	}
	return filepath.Join(ordner, e.AusgabeOrdnerName)
}

// UmpackPfadFuer liefert den Ort eines umgepackten Ergebnisses:
// "film.mp4" mit H.264 wird zu "output/film.h264.mkv" (oder ".mp4").
func UmpackPfadFuer(quellPfad, videoCodec, endung string, e Einstellungen) string {
	return filepath.Join(ausgabeOrdnerFuer(quellPfad, e), ergebnisName(quellPfad)+umpackSuffix(videoCodec)+endung)
}

// VorhandenesErgebnis liefert den Pfad eines Ergebnisses, das für diese
// Quelle schon im output-Ordner liegt — umgewandelt oder umgepackt, egal mit
// welcher Kennung, als MKV oder MP4. Leer, wenn es keines gibt.
//
// Das ist seit 0.11.0 die EINZIGE Erinnerung daran, dass eine Datei erledigt
// ist (Nutzerwunsch 26.09.2026: kein "Logbuch", die Ordner entscheiden — wie
// in NVENCForge). Wer eine Datei nochmal umwandeln will, benennt ihr Ergebnis
// um oder löscht es.
//
// Gesucht wird unter dem bereinigten Namen und — für Ergebnisse von vor
// 0.14.0 — unter dem alten. Ergeben zwei Quellen denselben bereinigten
// Namen, gilt die zweite deshalb als erledigt und bleibt unangetastet liegen
// (Nutzerentscheidung 27.09.2026): lieber das, als ein Ergebnis überschreiben.
func VorhandenesErgebnis(quellPfad string, e Einstellungen) string {
	namen := []string{ergebnisName(quellPfad)}
	if roh := rohName(quellPfad); roh != namen[0] {
		namen = append(namen, roh)
	}
	ausgabe := ausgabeOrdnerFuer(quellPfad, e)
	for _, name := range namen {
		for _, suffix := range ergebnisSuffixe {
			for _, endung := range ergebnisEndungen {
				kandidat := filepath.Join(ausgabe, name+suffix+endung)
				if gleicherPfad(kandidat, quellPfad) {
					continue // av1nachhevc: die Quelle selbst ist kein fertiges Ergebnis
				}
				if _, err := os.Stat(kandidat); err == nil {
					return kandidat
				}
			}
		}
	}
	return ""
}

func gleicherPfad(a, b string) bool {
	voll1, err1 := filepath.Abs(a)
	voll2, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && voll1 == voll2
}

// OriginalPfadFuer liefert den Ort, an den das Original wandert.
func OriginalPfadFuer(quellPfad string, e Einstellungen) string {
	return filepath.Join(filepath.Dir(quellPfad), e.OriginalOrdnerName, filepath.Base(quellPfad))
}

// KandidatPruefen liest die Kopfdaten und fällt das Urteil, ob sich die Datei
// lohnt. Es wird nichts heruntergeladen und nichts verändert.
func KandidatPruefen(pfad string, e Einstellungen) Kandidat {
	k := Kandidat{Info: VideoInfo{Pfad: pfad}}

	// Zwischen Hineinziehen und Drankommen kann Zeit vergehen — etwa wenn ein
	// anderes Fenster vorher dran war und die Datei schon verschoben hat.
	if _, err := os.Stat(pfad); os.IsNotExist(err) {
		k.Grund = NichtMehrDa
		return k
	}
	// Eine Datei aus dem originals-Ordner ist schon verarbeitet worden.
	// Direkt hineingezogen würde sie sonst ein zweites Mal umgewandelt.
	if strings.EqualFold(filepath.Base(filepath.Dir(pfad)), e.OriginalOrdnerName) {
		k.Grund = ImOriginalOrdner
		return k
	}

	info, err := KopfdatenLesen(e.FFprobePfad, pfad)
	if err != nil {
		k.Info = VideoInfo{Pfad: pfad}
		k.Fehler = err
		k.Grund = KeineVideospur
		return k
	}
	k.Info = info

	if VorhandenesErgebnis(pfad, e) != "" {
		k.Grund = ErgebnisDa
		return k
	}
	// Dolby Vision vor allem anderen (Nutzerwunsch 04.12.2026): Profil 7 und
	// 8 werden seit 0.24.0 zu HDR10 umgewandelt (dolbyVisionUmwandelbar), alle
	// anderen bleiben, wie sie sind.
	if info.DolbyVision && !dolbyVisionUmwandelbar(info.DolbyVisionProfil) {
		k.Grund = DolbyVision
		return k
	}
	if e.av1NachHEVC {
		// av1nachhevc: nur AV1, und auch kleine oder schlanke Dateien — sie
		// sollen ja auf dem Apple TV spielen, nicht kleiner werden.
		if !strings.EqualFold(info.VideoCodec, "av1") {
			k.Grund = KeinAV1
			return k
		}
		k.ImmerUmwandeln = true
		k.OhneMessung = info.DauerSek < mindestDauerSek
		return k
	}

	// Was mit dem Bild geschieht, entscheidet allein sein Inhalt
	// (entscheidung.go). Ein fertiges Ergebnis kostet so nur das ffprobe.
	switch bildWeg(info, e) {
	case bildBleibt:
		k.Grund = SchonZielBild
		k.LiegtRichtig = behaelterPasst(info, e)
		return k
	case bildImmerUmwandeln:
		// Halbbilder lassen sich nicht sauber umwandeln: dann bleibt das
		// Bild — ausser beim Wechsel AV1 <-> H.265, da wird trotzdem
		// umgewandelt (seit 0.26.0). Zu kurze Clips ohne Messfenster werden
		// seit 0.26.0 mit festem CRF umgewandelt.
		if info.Halbbilder && !istWechsel(info, e) {
			k.Grund = Halbbilder
			k.LiegtRichtig = behaelterPasst(info, e)
			return k
		}
		k.ImmerUmwandeln = true
		k.OhneMessung = info.DauerSek < mindestDauerSek
		_, zielHoehe, _ := ergebnisMasseFuer(info, e)
		k.SparSchaetzungMB = sparSchaetzungMB(info, BitratenBodenKbps(zielHoehe, info.FPS))
		return k
	}

	// bildPruefen: H.264 (mit codec=av1 auch H.265) wird nur umgewandelt,
	// wenn es sich lohnt. "film.h264.mp4" mit H.264 darin hat CloudForge
	// schon geprüft — nicht noch einmal messen (Nutzerwunsch 05.12.2026).
	if traegtKennung(info.Pfad, ".h264") && istH264(info.VideoCodec) {
		k.Grund = SchonGeprueft
		k.LiegtRichtig = behaelterPasst(info, e)
		return k
	}
	k.Grund = lohntNichtVorab(info, e)
	if k.Grund != NichtUebersprungen {
		k.LiegtRichtig = behaelterPasst(info, e)
		return k
	}
	_, zielHoehe, _ := ergebnisMasseFuer(info, e)
	k.SparSchaetzungMB = sparSchaetzungMB(info, bitratenBoden(info, zielHoehe, e))
	return k
}

// lohntNichtVorab nennt den Grund, aus dem sich das Umwandeln schon nach den
// Kopfdaten nicht lohnt, oder NichtUebersprungen.
func lohntNichtVorab(info VideoInfo, e Einstellungen) Uebersprungen {
	// Vor der Mindestdauer: Umpacken braucht keine Messfenster, auch ein
	// kurzes kleines Video wird also umgepackt statt liegengelassen.
	if unter720p(info.Breite, info.Hoehe) {
		return KleineAufloesung
	}
	if info.Halbbilder {
		return Halbbilder
	}
	if info.DauerSek < mindestDauerSek {
		return ZuKurz
	}
	// Die Untergrenze richtet sich nach der Grösse des ERGEBNISSES (seit
	// 0.17.0, wie NVENCForge): Ein 4K-Film mit 4 Mbit/s ist für 4K schon
	// schlank, auf 1080p verkleinert aber gut zu verkleinern.
	_, zielHoehe, _ := ergebnisMasseFuer(info, e)
	if info.VideoBitrateKbps <= bitratenBoden(info, zielHoehe, e) {
		return SchonSchlank
	}
	return NichtUebersprungen
}

// bitratenBoden: H.265 braucht für dieselbe Qualität etwas mehr als AV1.
func bitratenBoden(info VideoInfo, zielHoehe int, e Einstellungen) int {
	boden := BitratenBodenKbps(zielHoehe, info.FPS)
	if e.Codec == CodecHEVC {
		boden = boden * hevcBodenFaktor / 100
	}
	return boden
}

// BitratenBodenKbps ist die Bitrate, unterhalb derer sich das Umwandeln nicht
// mehr lohnt: AV1 bräuchte für dieselbe Qualität selbst etwa so viel.
//
// Die Werte sind aus der Messreihe vom 21.09.2026 abgeleitet (1080p50 mit
// 12 Mbit/s landete bei VMAF 94 auf rund 2,4 Mbit/s) und für die anderen
// Auflösungen nach Bildfläche fortgeschrieben — also GESCHÄTZT, nicht je
// Auflösung gemessen. Lieber zu vorsichtig: eine übersprungene Datei kostet
// nur etwas Ersparnis, eine unnötig umgewandelte kostet Stunden Rechenzeit.
//
// ⚠️ Nur ein grober Vorfilter, geschätzt für Ziel 94. Bei Ziel 98 liess er am
// 25.09.2026 eine 2,6-Mbit/s-Quelle durch, die grösser geworden wäre. Die
// eigentliche Entscheidung fällt seit 0.8.0 nach der Qualitätsmessung aus den
// Messproben (Kosten-Deckel + mindestErsparnisProzent, deckel.go).
func BitratenBodenKbps(hoehe int, fps float64) int {
	var boden int
	switch {
	case hoehe <= 480:
		boden = 400
	case hoehe <= 576:
		boden = 550
	case hoehe <= 720:
		boden = 800
	case hoehe <= 1080:
		boden = 1500
	case hoehe <= 1440:
		boden = 2800
	default:
		boden = 5000
	}

	// Hohe Bildraten brauchen mehr Bits für dasselbe Bild.
	if fps > 40 {
		boden = boden * 3 / 2
	}
	return boden
}

// hevcBodenFaktor: H.265 braucht für dieselbe Qualität grob 20 bis 40 %
// mehr Bits als AV1 (gemessen 04.12.2026: superfast 7 %, an körnigem
// Filmmaterial erfahrungsgemäss mehr). Der Boden steigt deshalb um 30 %.
const hevcBodenFaktor = 130

// sparSchaetzungMB schätzt grob, wie viel Platz die Datei bringen könnte.
// Dient nur dazu, die Warteschlange nach Ertrag zu sortieren — es ist
// ausdrücklich keine Zusage.
func sparSchaetzungMB(info VideoInfo, bodenKbps int) float64 {
	zielKbps := float64(info.VideoBitrateKbps) * erwarteteRestgroesse(info.VideoBitrateKbps, bodenKbps)
	if zielKbps < float64(bodenKbps) {
		zielKbps = float64(bodenKbps)
	}

	gespartKbit := (float64(info.VideoBitrateKbps) - zielKbps) * info.DauerSek
	gespartMB := gespartKbit * 1000 / 8 / 1024 / 1024
	if gespartMB < 0 {
		return 0
	}
	return gespartMB
}

// erwarteteRestgroesse liefert, welcher Anteil der Quellbitrate nach der
// Umwandlung voraussichtlich übrig bleibt. Fette Quellen schrumpfen stärker
// als schlanke — belegt am 21.09.2026 für den fetten Fall (12 Mbit/s auf
// rund 20 %), der schlanke Fall ist eine vorsichtige Annahme.
func erwarteteRestgroesse(quelleKbps, bodenKbps int) float64 {
	verhaeltnis := float64(quelleKbps) / float64(bodenKbps)
	switch {
	case verhaeltnis >= 6: // sehr fett, z. B. 12 Mbit/s bei 1080p
		return 0.20
	case verhaeltnis >= 3:
		return 0.35
	case verhaeltnis >= 2:
		return 0.50
	default: // schon nah am Boden
		return 0.70
	}
}
