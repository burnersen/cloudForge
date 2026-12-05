// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Bildformat des Ergebnisses: H.265 (HEVC) oder AV1 (seit 0.24.0,
// Nutzerwunsch 04.12.2026). Anlass: Das Apple TV 4K spielt kein AV1, per
// AirPlay kam nur der Ton. H.265 spielt dort, auf iPhone, Mac, in Infuse und
// im Browser (Safari).
//
// Auf der CPU kodiert libx265, mit NVIDIA-Grafikkarte hevc_nvenc
// (hevcEncoderWaehlen). Auto-CQ, Prüfkette und Ablauf sind für beide Codecs
// dieselben, nur die Encoder-Argumente und die CRF-Skala unterscheiden sich.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Werte des INI-Schlüssels codec.
const (
	CodecHEVC = "hevc"
	CodecAV1  = "av1"
)

// Werte des INI-Schlüssels hevcEncoder.
const (
	hevcEncoderAuto  = "auto"
	hevcEncoderX265  = "x265"
	hevcEncoderNVENC = "nvenc"
)

// Die ffmpeg-Namen der Encoder.
const (
	encoderX265  = "libx265"
	encoderNVENC = "hevc_nvenc"
)

// hevcPresets: die Presets von x265, vom schnellsten zum gründlichsten.
var hevcPresets = []string{"ultrafast", "superfast", "veryfast", "faster", "fast",
	"medium", "slow", "slower", "veryslow", "placebo"}

// hevcPresetText erklärt hevcPreset in der INI. Die Zahlen sind am
// 04.12.2026 auf 4 Kernen (Xeon 2,3 GHz) gemessen, 1080p mit 30 Bildern/s,
// 10 Bit, 4 x 9 s Messausschnitte, jeweils beim CRF für VMAF etwa 96,9.
// SVT-AV1 preset 9 schaffte dort 2,15-fache Echtzeit bei 11,5 MB.
const hevcPresetText = "x265-Preset fuer hevc: schneller = groesser bei gleicher Qualitaet.\n" +
	"# Gemessen 04.12.2026 auf 4 Kernen, 1080p30, 10 Bit, bei gleichem VMAF:\n" +
	"#   medium    0,65x Echtzeit, Datei 100 %\n" +
	"#   faster    1,0x  Echtzeit, Datei 107 %\n" +
	"#   superfast 1,3x  Echtzeit, Datei 107 % (ab Werk; mit bittiefe=8: 1,5x, 114 %)\n" +
	"#   ultrafast 1,7x  Echtzeit, Datei 140 %\n" +
	"# Zum Vergleich AV1 (preset 9): 2,15x Echtzeit, Datei 97 %.\n" +
	"# x265 ist auf der CPU langsamer als SVT-AV1; die Qualitaet haelt Auto-CQ.\n" +
	"# Erlaubt: ultrafast, superfast, veryfast, faster, fast, medium, slow,\n" +
	"# slower, veryslow, placebo."

func codecLesen(e *Einstellungen, wert string) error {
	switch strings.ToLower(wert) {
	case CodecHEVC, "h265", "h.265", "x265":
		e.Codec = CodecHEVC
	case CodecAV1:
		e.Codec = CodecAV1
	default:
		return fmt.Errorf("unbekannter Wert %q (erlaubt: %s oder %s)", wert, CodecHEVC, CodecAV1)
	}
	return nil
}

func hevcPresetLesen(e *Einstellungen, wert string) error {
	wert = strings.ToLower(wert)
	for _, p := range hevcPresets {
		if p == wert {
			e.HEVCPreset = wert
			return nil
		}
	}
	return fmt.Errorf("unbekannter Wert %q (erlaubt: %s)", wert, strings.Join(hevcPresets, ", "))
}

func hevcEncoderLesen(e *Einstellungen, wert string) error {
	switch strings.ToLower(wert) {
	case hevcEncoderAuto, hevcEncoderX265, hevcEncoderNVENC:
		e.HEVCEncoder = strings.ToLower(wert)
		return nil
	}
	return fmt.Errorf("unbekannter Wert %q (erlaubt: %s, %s oder %s)",
		wert, hevcEncoderAuto, hevcEncoderX265, hevcEncoderNVENC)
}

// codecWerteAnwenden: Auto-CQ, Anzeige und Protokoll rechnen mit
// AnkerNiedrig, AnkerHoch, CRFMin und CRFMax. Mit codec=hevc gelten dort die
// HEVC-Werte. Nur im Speicher: die AV1-Werte bleiben in av1Werte, und die
// INI schreibt sie von dort (av1Anker). Ein zweiter Aufruf ändert nichts.
func codecWerteAnwenden(e *Einstellungen) {
	if e.Codec != CodecHEVC || e.av1Werte != nil {
		return
	}
	e.av1Werte = &[4]int{e.AnkerNiedrig, e.AnkerHoch, e.CRFMin, e.CRFMax}
	e.AnkerNiedrig, e.AnkerHoch = e.HEVCAnkerNiedrig, e.HEVCAnkerHoch
	e.CRFMin, e.CRFMax = e.HEVCCRFMin, e.HEVCCRFMax
}

// av1Anker: AnkerNiedrig, AnkerHoch, CRFMin und CRFMax für AV1, auch wenn
// gerade die HEVC-Werte gelten. Die INI schreibt immer diese.
func (e Einstellungen) av1Anker() [4]int {
	if e.av1Werte != nil {
		return *e.av1Werte
	}
	return [4]int{e.AnkerNiedrig, e.AnkerHoch, e.CRFMin, e.CRFMax}
}

// codecName ist das Bildformat für Meldungen.
func codecName(codec string) string {
	if codec == CodecHEVC {
		return "H.265"
	}
	return "AV1"
}

// hevcEncoderName nennt den Encoder für Anzeige und Protokoll.
func hevcEncoderName(e Einstellungen) string {
	if e.hevcEncoderAktiv == encoderNVENC {
		return "NVENC (Grafikkarte)"
	}
	return "x265 (CPU)"
}

// hevcEncoderWaehlen entscheidet einmal je Lauf, womit H.265 kodiert wird.
// NVENC nur, wenn ffmpeg es kennt UND ein Probebild klappt: Die Builds von
// BtbN listen hevc_nvenc auch auf Rechnern ganz ohne Grafikkarte.
func hevcEncoderWaehlen(e Einstellungen) string {
	switch e.HEVCEncoder {
	case hevcEncoderX265:
		return encoderX265
	case hevcEncoderNVENC:
		return encoderNVENC
	}
	ctx, aufhoeren := context.WithTimeout(context.Background(), 20*time.Second)
	defer aufhoeren()
	liste, err := exec.CommandContext(ctx, e.FFmpegPfad, "-hide_banner", "-encoders").Output()
	if err != nil || !strings.Contains(string(liste), encoderNVENC) {
		return encoderX265
	}
	probe := exec.CommandContext(ctx, e.FFmpegPfad, "-nostdin", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=black:s=256x256:r=25:d=0.2",
		"-frames:v", "1", "-c:v", encoderNVENC, "-f", "null", "-")
	if probe.Run() != nil {
		return encoderX265
	}
	return encoderNVENC
}

// keyframeAbstand: so viele Bilder höchstens zwischen zwei Schlüsselbildern.
// 0 = unbekannte Bildrate, dann entscheidet der Encoder.
func keyframeAbstand(bildRate float64, sekunden int) int {
	if bildRate <= 0 || sekunden <= 0 {
		return 0
	}
	return max(1, int(math.Round(bildRate*float64(sekunden))))
}

// hevcArgumente sind die Encoder-Einstellungen für H.265 (siehe
// videoArgumente). 10 Bit wird Main10, 8 Bit Main. Geschlossene
// Bildgruppen (no-open-gop): Jedes Schlüsselbild ist ein echter
// Einstiegspunkt, verlustfreies Schneiden dort lässt keine Bilder kaputt.
func hevcArgumente(crf int, e Einstellungen) []string {
	zehnBit := e.Bittiefe == 10
	profil := "main"
	if zehnBit {
		profil = "main10"
	}
	var args []string
	if e.hevcEncoderAktiv == encoderNVENC {
		pixel := "yuv420p"
		if zehnBit {
			pixel = "p010le"
		}
		args = []string{
			"-c:v", encoderNVENC,
			"-preset", "p5", "-tune", "hq",
			"-rc", "vbr", "-cq", strconv.Itoa(crf), "-b:v", "0",
			"-pix_fmt", pixel,
			"-profile:v", profil,
		}
	} else {
		args = []string{
			"-c:v", encoderX265,
			"-preset", e.HEVCPreset,
			"-crf", strconv.Itoa(crf),
			"-pix_fmt", zielPixelFormat(e),
			"-profile:v", profil,
			"-x265-params", x265Parameter(e),
		}
	}
	if g := keyframeAbstand(e.bildRate, e.KeyframeSek); g > 0 {
		args = append(args, "-g", strconv.Itoa(g))
	}
	// Dolby Vision wird nicht weitergeschrieben: Das Ergebnis ist HDR10
	// (Nutzerentscheidung 04.12.2026, nur Profil 7 und 8, siehe scan.go).
	if e.hevcEncoderAktiv != encoderNVENC {
		args = append(args, "-dolbyvision", "0")
	}
	return args
}

// x265Parameter: Meldungen nur bei Fehlern, geschlossene Bildgruppen, bei
// HDR10 die Kennzeichnung samt Mastering-Display und MaxCLL der Quelle.
func x265Parameter(e Einstellungen) string {
	teile := []string{"log-level=error", "no-open-gop=1"}
	if e.hdr.hdr10 {
		teile = append(teile, "hdr10=1", "repeat-headers=1")
		if e.hdr.masterDisplay != "" {
			teile = append(teile, "master-display="+e.hdr.masterDisplay)
		}
		if e.hdr.maxCLL != "" {
			teile = append(teile, "max-cll="+e.hdr.maxCLL)
		}
	}
	return strings.Join(teile, ":")
}

// hdrAngaben sind die HDR10-Beschreibungen der Quelle (nur zur Laufzeit).
type hdrAngaben struct {
	hdr10         bool   // Übertragungskurve PQ (smpte2084)
	masterDisplay string // x265-Schreibweise G(x,y)B(x,y)R(x,y)WP(x,y)L(max,min)
	maxCLL        string // "MaxCLL,MaxFALL"
}

// istHDR: PQ (HDR10) oder HLG. Solche Quellen werden immer mit 10 Bit
// kodiert, auch bei bittiefe=8 — 8 Bit HDR bekäme sichtbare Streifen.
func istHDR(info VideoInfo) bool {
	switch strings.ToLower(info.FarbKurve) {
	case "smpte2084", "arib-std-b67":
		return true
	}
	return false
}

// einstellungenFuerDatei passt die Einstellungen an eine Datei an: Bildrate
// für den Schlüsselbild-Abstand, 10 Bit für HDR, HDR10-Angaben für x265.
func einstellungenFuerDatei(e Einstellungen, info VideoInfo, hdr hdrAngaben) Einstellungen {
	e.bildRate = info.FPS
	if istHDR(info) {
		e.Bittiefe = 10
	}
	e.hdr = hdr
	return e
}

// HDRAngabenLesen holt Mastering-Display und Lichtstärke (MaxCLL) aus dem
// ersten Bild einer HDR10-Quelle. Fehlen sie, bleibt das Ergebnis trotzdem
// als HDR10 gekennzeichnet, nur ohne diese Angaben.
func HDRAngabenLesen(ffprobePfad, pfad string, info VideoInfo) hdrAngaben {
	if !strings.EqualFold(info.FarbKurve, "smpte2084") {
		return hdrAngaben{}
	}
	angaben := hdrAngaben{hdr10: true}
	ctx, aufhoeren := context.WithTimeout(context.Background(), kopfdatenZeitlimit)
	defer aufhoeren()
	ausgabe, err := exec.CommandContext(ctx, ffprobePfad, "-v", "error",
		"-select_streams", ersteFilmspurAuswahl, "-read_intervals", "%+#1",
		"-show_frames", "-show_entries", "frame=side_data_list",
		"-print_format", "json", pfad).Output()
	if err != nil {
		return angaben
	}
	angaben.masterDisplay, angaben.maxCLL = hdrAusBildDaten(ausgabe)
	return angaben
}

// hdrAusBildDaten wertet die ffprobe-Ausgabe aus — eigene Funktion, damit
// sie ohne ffprobe geprüft werden kann. x265 erwartet die Farbpunkte in
// Schritten von 0,00002 und die Helligkeit in Schritten von 0,0001 cd/m².
func hdrAusBildDaten(ausgabe []byte) (masterDisplay, maxCLL string) {
	var roh struct {
		Frames []struct {
			SideData []map[string]any `json:"side_data_list"`
		} `json:"frames"`
	}
	if json.Unmarshal(ausgabe, &roh) != nil || len(roh.Frames) == 0 {
		return "", ""
	}
	for _, d := range roh.Frames[0].SideData {
		typ, _ := d["side_data_type"].(string)
		switch {
		case strings.Contains(typ, "Mastering display"):
			f := func(name string, skala float64) (int, bool) {
				wert, ok := bruchWert(d[name])
				return int(math.Round(wert * skala)), ok
			}
			var werte []int
			alle := true
			for _, name := range []string{"green_x", "green_y", "blue_x", "blue_y", "red_x", "red_y", "white_point_x", "white_point_y"} {
				w, ok := f(name, 50000)
				alle = alle && ok
				werte = append(werte, w)
			}
			hell, ok1 := f("max_luminance", 10000)
			dunkel, ok2 := f("min_luminance", 10000)
			if alle && ok1 && ok2 {
				masterDisplay = fmt.Sprintf("G(%d,%d)B(%d,%d)R(%d,%d)WP(%d,%d)L(%d,%d)",
					werte[0], werte[1], werte[2], werte[3], werte[4], werte[5], werte[6], werte[7], hell, dunkel)
			}
		case strings.Contains(typ, "Content light level"):
			cll, ok1 := bruchWert(d["max_content"])
			fall, ok2 := bruchWert(d["max_average"])
			if ok1 && ok2 {
				maxCLL = fmt.Sprintf("%d,%d", int(cll), int(fall))
			}
		}
	}
	return masterDisplay, maxCLL
}

// bruchWert liest "34000/50000" oder eine Zahl.
func bruchWert(roh any) (float64, bool) {
	switch v := roh.(type) {
	case float64:
		return v, true
	case string:
		if zaehler, nenner, ok := strings.Cut(v, "/"); ok {
			z, err1 := strconv.ParseFloat(zaehler, 64)
			n, err2 := strconv.ParseFloat(nenner, 64)
			if err1 != nil || err2 != nil || n == 0 {
				return 0, false
			}
			return z / n, true
		}
		f, err := strconv.ParseFloat(v, 64)
		return f, err == nil
	}
	return 0, false
}

// hdrName: wie das Ergebnis gekennzeichnet ist.
func hdrName(info VideoInfo) string {
	switch strings.ToLower(info.FarbKurve) {
	case "smpte2084":
		return "HDR10"
	case "arib-std-b67":
		return "HLG"
	}
	return "SDR"
}

// dolbyVisionUmwandelbar: Profil 7 und 8 tragen eine HDR10- (8.1) oder
// HLG-Basis (8.4), die ohne die Dolby-Vision-Zusatzdaten richtig aussieht.
// Profil 5 hat keine solche Basis — ohne die Zusatzdaten wären die Farben
// falsch (lila, grün); solche Dateien bleiben unangetastet
// (Nutzerentscheidung 04.12.2026).
func dolbyVisionUmwandelbar(profil int) bool {
	return profil == 7 || profil == 8
}

// codecZiel ermittelt aus dem aktuellen Wert und dem Wunsch ("hevc", "av1"
// oder "umschalten") den neuen Wert.
func codecZiel(aktuell, wunsch string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(wunsch)) {
	case CodecHEVC, "h265", "h.265":
		return CodecHEVC, nil
	case CodecAV1:
		return CodecAV1, nil
	case containerUmschalten:
		if aktuell == CodecHEVC {
			return CodecAV1, nil
		}
		return CodecHEVC, nil
	}
	return "", Hinweis(fmt.Sprintf("-codec kennt nur %q, %q oder %q, nicht %q",
		CodecHEVC, CodecAV1, containerUmschalten, wunsch))
}

// CodecSchalten legt das Bildformat in der INI fest.
func CodecSchalten(iniPfad string, e Einstellungen, wunsch string) error {
	neu, err := codecZiel(e.Codec, wunsch)
	if err != nil {
		return err
	}
	if err := IniWertSetzen(iniPfad, "codec", neu); err != nil {
		return err
	}
	fmt.Println()
	fmt.Println(ausgabeText(neu, e.Container))
	return nil
}
