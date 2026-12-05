// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Ton und Untertitel des Ergebnisses (seit 0.24.0, Nutzerwunsch 04.12.2026).
//
// Ton: Die erste Spur ist immer AAC, aus der ersten Tonspur der Quelle —
// AAC spielt in jedem Browser (vault-player), auf jedem Apple-Gerät und per
// AirPlay. Danach folgen alle Originalspuren unverändert. Seit 0.25.0 wird
// eine Datei MKV, wenn MP4 etwas nicht verlustfrei aufnimmt (container.go);
// tonPlan und untertitelPlan wandeln oder lassen dann nichts mehr weg. Ihre
// Regeln für MP4 (nicht Passendes wird AAC, Bild-Untertitel fallen weg)
// bleiben als Sicherheitsnetz.
// Die AAC-Einstellungen sind die aus NVENCForge (aformat, 48 kHz, höchstens
// 5.1).
//
// Untertitel: MP4 nimmt nur Text auf (mov_text). Ein OCR-Werkzeug, das
// Bild-Untertitel in Text verwandeln könnte, gibt es hier nicht.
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
)

// tonSpurPlan beschreibt eine Tonspur des Ergebnisses.
type tonSpurPlan struct {
	quelle  int  // Nummer der Tonspur in der Quelle (0:a:N)
	aac     bool // umwandeln statt kopieren
	kanaele int  // nur mit aac: Kanäle des Ergebnisses
	kbps    int  // nur mit aac
	titel   string
	sprache string
}

// passtInBehaelter: MKV nimmt jeden Ton auf, MP4 nur die Formate aus mp4Ton.
func passtInBehaelter(codec string, mp4 bool) bool {
	return !mp4 || mp4Ton[strings.ToLower(codec)]
}

// istBrauchbaresAAC: eine AAC-Spur, die so, wie sie ist, überall spielt.
func istBrauchbaresAAC(t Tonspur) bool {
	return strings.EqualFold(t.Codec, "aac") && t.Kanaele <= aacMaxKanaele
}

// aacWerte: Kanäle und Bitrate einer AAC-Spur aus einer Quelle mit kanaele.
// Stereo 192 kbit/s, 5.1 384 kbit/s (64 je Kanal).
func aacWerte(kanaele int) (int, int) {
	if kanaele <= 0 {
		kanaele = 2
	}
	kanaele = min(kanaele, aacMaxKanaele)
	switch kanaele {
	case 1:
		return 1, 128
	case 2:
		return 2, 192
	}
	return kanaele, max(256, 64*kanaele)
}

// tonPlan legt fest, welche Tonspuren das Ergebnis bekommt, in dieser
// Reihenfolge.
func tonPlan(spuren []Tonspur, mp4 bool) []tonSpurPlan {
	if len(spuren) == 0 {
		return nil
	}
	aacSpur := func(nummer int) tonSpurPlan {
		t := spuren[nummer]
		kanaele, kbps := aacWerte(t.Kanaele)
		return tonSpurPlan{quelle: nummer, aac: true, kanaele: kanaele, kbps: kbps,
			titel:   fmt.Sprintf("AAC %s (aus %s)", kanalText(kanaele), strings.ToUpper(t.Codec)),
			sprache: sprachCode(t.Sprache)}
	}

	var plan []tonSpurPlan
	ersteIstAAC := istBrauchbaresAAC(spuren[0])
	if !ersteIstAAC {
		plan = append(plan, aacSpur(0))
	}
	for nummer, t := range spuren {
		switch {
		case passtInBehaelter(t.Codec, mp4):
			plan = append(plan, tonSpurPlan{quelle: nummer, sprache: sprachCode(t.Sprache)})
		case nummer == 0:
			// Die erste Spur steht schon als AAC vorn, doppelt braucht es sie nicht.
		default:
			plan = append(plan, aacSpur(nummer))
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
				"-filter"+spur, aacFilter,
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
}

// untertitelPlan: In MKV kommt jede Spur mit — 1:1, nur das MP4-Textformat
// wird SRT (MKV kann es nicht aufnehmen). In MP4 nur Textuntertitel, als
// mov_text.
func untertitelPlan(codecs, sprachen []string, mp4 bool) []untertitelSpur {
	var plan []untertitelSpur
	for nummer, codec := range codecs {
		sprache := ""
		if nummer < len(sprachen) {
			sprache = sprachCode(sprachen[nummer])
		}
		behandlung := "copy"
		switch {
		case mp4 && !mp4Untertitel[codec]:
			continue // Bild-Untertitel: passt nicht in MP4 (spurenHinweise)
		case mp4 && codec != untertitelMP4Text:
			behandlung = untertitelMP4Text
		case !mp4 && codec == untertitelMP4Text:
			behandlung = untertitelSRT
		}
		plan = append(plan, untertitelSpur{quelle: nummer, behandlung: behandlung, sprache: sprache})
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
	}
	return args
}

// spurenHinweise sagt, was mit Ton und Untertiteln geschieht, wo es vom
// reinen Kopieren abweicht — für Fenster und Protokoll.
func spurenHinweise(info VideoInfo, mp4 bool) []string {
	var hinweise []string
	for _, p := range tonPlan(info.Tonspuren, mp4) {
		if p.aac {
			hinweise = append(hinweise, "Tonspur "+fmt.Sprint(p.quelle+1)+" ("+strings.ToUpper(info.Tonspuren[p.quelle].Codec)+") wird als "+p.titel+" angelegt")
		}
	}
	if !mp4 {
		return hinweise
	}
	for _, t := range info.Tonspuren {
		if !passtInBehaelter(t.Codec, true) {
			hinweise = append(hinweise, strings.ToUpper(t.Codec)+"-Ton passt nicht in MP4 und bleibt nur als AAC")
		}
	}
	var weg []string
	for _, codec := range info.UntertitelCodecs {
		if !mp4Untertitel[codec] {
			weg = append(weg, codec)
		}
	}
	if len(weg) > 0 {
		hinweise = append(hinweise, fmt.Sprintf("%d Bild-Untertitel (%s) passen nicht in MP4 und fallen weg (kein OCR-Werkzeug vorhanden)",
			len(weg), strings.Join(weg, ", ")))
	}
	if info.Anhaenge > 0 {
		hinweise = append(hinweise, fmt.Sprintf("%d Anhang/Anhaenge (etwa Schriften) passen nicht in MP4 und fallen weg", info.Anhaenge))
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
