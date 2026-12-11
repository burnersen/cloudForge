// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Ton und Untertitel des Ergebnisses (seit 0.24.0, Nutzerwunsch 04.12.2026;
// seit 0.27.0 neu geordnet, Nutzerwunsch 11.12.2026).
//
// Ton, in dieser Reihenfolge:
//  1. AAC Stereo, die Standardspur (Mono bleibt Mono). Sie spielt in jedem
//     Browser, auf jedem Apple-Gerät, per AirPlay und auf jedem Fernseher.
//  2. AAC 5.1, wenn die Quelle Surround hat.
//  3. Alle Originalspuren, unverändert. Was MP4 nicht aufnimmt (DTS, TrueHD,
//     Opus, FLAC ...), wird dort AAC (seit 0.27.0 wird alles MP4).
// Beide AAC-Spuren entstehen aus der Spur in der Sprache tonSprache (ab Werk
// ger), gibt es keine, aus der ersten. Schon passendes AAC wird nur kopiert.
//
// Untertitel: MP4 nimmt nur Text auf (mov_text). Bild-Untertitel (Blu-ray,
// DVD) legt CloudForge seit 0.27.0 als eigene Datei neben das Ergebnis
// (beilagen.go). Keine Spur schaltet sich von selbst ein, ausser
// "erzwungene" (nur für fremdsprachige Stellen).
// Jede Spur bekommt einen dreistelligen Sprachcode (ger, eng), den Apple
// erwartet.

import (
	"fmt"
	"strings"
)

// Höchstens 5.1: AAC mit mehr Kanälen spielt kaum ein Browser.
const (
	aacMaxKanaele = 6
	aacFilter     = "aformat=sample_rates=48000:channel_layouts=mono|stereo|5.1"

	// aacStereoMix mischt Surround nach Stereo, ohne dass die Sprache
	// absäuft. ffmpeg normalisiert die Mischung sonst je nach Sampleformat
	// der Quelle: gemessen 11.12.2026 kam der Center (Dialog) 10,6 dB leiser
	// an. Mit rematrix_maxval=0 bleibt der Center bei -3 dB (wie ein
	// AV-Receiver mischt), der Tiefbass entfällt, und alimiter fängt Spitzen
	// ab, damit nichts übersteuert (gemessen: 7.1-Rauschen, Spitze -0,2 dB).
	aacStereoMix = "aresample=48000:out_chlayout=stereo:lfe_mix_level=0:rematrix_maxval=0," +
		"alimiter=limit=0.98:level=0"
)

// tonSpurPlan beschreibt eine Tonspur des Ergebnisses.
type tonSpurPlan struct {
	quelle  int  // Nummer der Tonspur in der Quelle (0:a:N)
	aac     bool // umwandeln statt kopieren
	kanaele int  // nur mit aac: Kanäle des Ergebnisses
	kbps    int  // nur mit aac
	filter  string
	titel   string
	sprache string
}

// passtInBehaelter: MKV nimmt jeden Ton auf, MP4 nur die Formate aus mp4Ton.
func passtInBehaelter(codec string, mp4 bool) bool {
	return !mp4 || mp4Ton[strings.ToLower(codec)]
}

func istAAC(t Tonspur) bool { return strings.EqualFold(t.Codec, "aac") }

// istStereoAAC: eine AAC-Spur mit höchstens zwei Kanälen, die so, wie sie
// ist, als Standardspur taugt.
func istStereoAAC(t Tonspur) bool { return istAAC(t) && t.Kanaele <= 2 }

// aacWerte: Kanäle und Bitrate einer AAC-Spur aus einer Quelle mit kanaele.
// Mono 128, Stereo 192, 5.1 448 kbit/s (seit 0.27.0, vorher 384: oft ist
// sie in MP4 der einzige Surround-Ton).
func aacWerte(kanaele int) (int, int) {
	switch {
	case kanaele <= 0:
		return 2, 192
	case kanaele == 1:
		return 1, 128
	case kanaele == 2:
		return 2, 192
	}
	return aacMaxKanaele, 448
}

// tonQuelle: die Spur, aus der die AAC-Spuren vorn entstehen, die erste in
// der Sprache sprache, sonst die erste überhaupt.
func tonQuelle(spuren []Tonspur, sprache string) int {
	if ziel := sprachCode(sprache); ziel != "" {
		for nummer, t := range spuren {
			if sprachCode(t.Sprache) == ziel || bibliographisch(sprachCode(t.Sprache)) == bibliographisch(ziel) {
				return nummer
			}
		}
	}
	return 0
}

// bibliographisch: ISO 639-2 kennt für einige Sprachen zwei Schreibweisen
// (deu/ger, fra/fre ...). Verglichen wird in der Schreibweise der MKV-Dateien.
func bibliographisch(code string) string {
	if b, ok := terminologischZuB[code]; ok {
		return b
	}
	return code
}

var terminologischZuB = map[string]string{
	"deu": "ger", "fra": "fre", "nld": "dut", "ces": "cze", "zho": "chi", "ell": "gre",
}

// tonPlan legt fest, welche Tonspuren das Ergebnis bekommt, in dieser
// Reihenfolge. sprache ist tonSprache aus der INI.
func tonPlan(spuren []Tonspur, mp4 bool, sprache string) []tonSpurPlan {
	if len(spuren) == 0 {
		return nil
	}
	aacSpur := func(nummer, kanaele int) tonSpurPlan {
		t := spuren[nummer]
		kanaele, kbps := aacWerte(kanaele)
		filter := aacFilter
		if kanaele == 2 && t.Kanaele > 2 {
			filter = aacStereoMix
		}
		return tonSpurPlan{quelle: nummer, aac: true, kanaele: kanaele, kbps: kbps, filter: filter,
			titel:   fmt.Sprintf("AAC %s (aus %s)", kanalText(kanaele), strings.ToUpper(t.Codec)),
			sprache: sprachCode(t.Sprache)}
	}
	kopie := func(nummer int) tonSpurPlan {
		return tonSpurPlan{quelle: nummer, sprache: sprachCode(spuren[nummer].Sprache)}
	}

	q := tonQuelle(spuren, sprache)
	quelle := spuren[q]
	var plan []tonSpurPlan
	schonDa := false // die Quellspur steht schon unverändert vorn

	// 1. Stereo (Mono bleibt Mono).
	if istStereoAAC(quelle) {
		plan, schonDa = append(plan, kopie(q)), true
	} else {
		plan = append(plan, aacSpur(q, min(max(quelle.Kanaele, 0), 2)))
	}
	// 2. AAC 5.1 bei Surround.
	surroundFertig := false
	if quelle.Kanaele > 2 {
		if istAAC(quelle) && quelle.Kanaele <= aacMaxKanaele {
			plan, schonDa = append(plan, kopie(q)), true
		} else {
			plan = append(plan, aacSpur(q, aacMaxKanaele))
			surroundFertig = true
		}
	}
	// 3. Die Originale.
	for nummer, t := range spuren {
		switch {
		case nummer == q && schonDa:
		case passtInBehaelter(t.Codec, mp4):
			plan = append(plan, kopie(nummer))
		case nummer == q && (surroundFertig || quelle.Kanaele <= 2):
			// Passt nicht in MP4 und steht schon als AAC vorn.
		default:
			plan = append(plan, aacSpur(nummer, t.Kanaele))
		}
	}
	return plan
}

func kanalText(kanaele int) string {
	switch kanaele {
	case 1:
		return "Mono"
	case 2:
		return "Stereo"
	case 6:
		return "5.1"
	}
	return fmt.Sprintf("%d Kanaele", kanaele)
}

// tonArgumente baut die ffmpeg-Angaben für den Ton: erst alle -map, dann je
// Spur Codec, Sprache und Kennzeichnung. Die erste Spur ist die Standardspur.
func tonArgumente(plan []tonSpurPlan) []string {
	var args []string
	for _, p := range plan {
		args = append(args, "-map", fmt.Sprintf("0:a:%d", p.quelle))
	}
	for nummer, p := range plan {
		spur := fmt.Sprintf(":a:%d", nummer)
		if p.aac {
			args = append(args,
				"-c"+spur, "aac",
				"-b"+spur, fmt.Sprintf("%dk", p.kbps),
				"-filter"+spur, p.filter,
				"-metadata:s"+spur, "title="+p.titel)
		} else {
			args = append(args, "-c"+spur, "copy")
		}
		if p.sprache != "" {
			args = append(args, "-metadata:s"+spur, "language="+p.sprache)
		}
		kennung := "0"
		if nummer == 0 {
			kennung = "default"
		}
		args = append(args, "-disposition"+spur, kennung)
	}
	return args
}

// untertitelSpur: eine Untertitelspur des Ergebnisses.
type untertitelSpur struct {
	quelle     int    // Nummer in der Quelle (0:s:N)
	behandlung string // copy, mov_text oder srt
	sprache    string
	erzwungen  bool
}

// untertitelPlan: In MKV kommt jede Spur mit — 1:1, nur das MP4-Textformat
// wird SRT (MKV kann es nicht aufnehmen). In MP4 nur Textuntertitel, als
// mov_text; Bild-Untertitel kommen als Datei daneben (beilagen.go).
// erzwungen sagt je Spur, ob sie als "erzwungen" markiert ist.
func untertitelPlan(codecs, sprachen []string, erzwungen []bool, mp4 bool) []untertitelSpur {
	var plan []untertitelSpur
	for nummer, codec := range codecs {
		sprache := ""
		if nummer < len(sprachen) {
			sprache = sprachCode(sprachen[nummer])
		}
		zwang := nummer < len(erzwungen) && erzwungen[nummer]
		behandlung := "copy"
		switch {
		case mp4 && !mp4Untertitel[codec]:
			continue // Bild-Untertitel: Datei daneben (beilagen.go)
		case mp4 && codec != untertitelMP4Text:
			behandlung = untertitelMP4Text
		case !mp4 && codec == untertitelMP4Text:
			behandlung = untertitelSRT
		}
		plan = append(plan, untertitelSpur{quelle: nummer, behandlung: behandlung, sprache: sprache, erzwungen: zwang})
	}
	return plan
}

func untertitelArgumente(plan []untertitelSpur) []string {
	var args []string
	for _, p := range plan {
		args = append(args, "-map", fmt.Sprintf("0:s:%d", p.quelle))
	}
	for nummer, p := range plan {
		spur := fmt.Sprintf(":s:%d", nummer)
		args = append(args, "-c"+spur, p.behandlung)
		if p.sprache != "" {
			args = append(args, "-metadata:s"+spur, "language="+p.sprache)
		}
		// Nie von selbst an, ausser erzwungene (seit 0.27.0).
		kennung := "0"
		if p.erzwungen {
			kennung = "forced"
		}
		args = append(args, "-disposition"+spur, kennung)
	}
	return args
}

// spurenHinweise sagt, was mit Ton und Untertiteln geschieht, wo es vom
// reinen Kopieren abweicht — für Fenster und Protokoll.
func spurenHinweise(info VideoInfo, mp4 bool, sprache string) []string {
	var hinweise []string
	for _, p := range tonPlan(info.Tonspuren, mp4, sprache) {
		if p.aac {
			hinweise = append(hinweise, "Tonspur "+fmt.Sprint(p.quelle+1)+" ("+strings.ToUpper(info.Tonspuren[p.quelle].Codec)+") wird als "+p.titel+" angelegt")
		}
	}
	if !mp4 {
		return hinweise
	}
	gesehen := map[string]bool{}
	for _, t := range info.Tonspuren {
		codec := strings.ToLower(t.Codec)
		if !passtInBehaelter(codec, true) && !gesehen[codec] {
			gesehen[codec] = true
			hinweise = append(hinweise, strings.ToUpper(codec)+"-Ton passt nicht in MP4 und ist im Ergebnis nur als AAC da "+
				"(die Originaldatei bleibt mit originalBehandlung=verschieben erhalten)")
		}
	}
	if n := len(bildUntertitel(info)); n > 0 {
		hinweise = append(hinweise, fmt.Sprintf("%d Bild-Untertitel kommen als Datei neben das Ergebnis (.sup/.mks, Infuse und VLC laden sie)", n))
	}
	if info.Anhaenge > 0 {
		hinweise = append(hinweise, fmt.Sprintf("%d Anhang/Anhaenge (etwa Schriften) entfallen, MP4-Untertitel haben keine eigene Schrift", info.Anhaenge))
	}
	return hinweise
}

// zweiZuDrei: die häufigsten Sprachen von ISO 639-1 nach ISO 639-2/B, der
// Schreibweise, die MKV-Dateien meist tragen.
var zweiZuDrei = map[string]string{
	"de": "ger", "en": "eng", "fr": "fre", "es": "spa", "it": "ita", "nl": "dut",
	"pt": "por", "ru": "rus", "pl": "pol", "tr": "tur", "ja": "jpn", "zh": "chi",
	"ko": "kor", "sv": "swe", "da": "dan", "no": "nor", "fi": "fin", "cs": "cze",
	"hu": "hun", "el": "gre", "ar": "ara", "he": "heb", "hi": "hin", "uk": "ukr",
}

// sprachCode bringt eine Sprachangabe auf drei Buchstaben. Unbekanntes oder
// "und" bleibt leer — dann wird nichts erfunden.
func sprachCode(roh string) string {
	code := strings.ToLower(strings.TrimSpace(roh))
	if i := strings.IndexAny(code, "-_"); i > 0 { // "de-DE"
		code = code[:i]
	}
	switch {
	case len(code) == 3 && code != "und":
		return code
	case len(code) == 2:
		return zweiZuDrei[code]
	}
	return ""
}
