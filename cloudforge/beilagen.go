// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Beilagen (seit 0.27.0, Nutzerwunsch 11.12.2026): Bild-Untertitel von
// Blu-ray (PGS) und DVD (VobSub) passen nicht in eine MP4. Statt die Datei
// deswegen MKV zu lassen, kommen sie unverändert als eigene Datei neben das
// Ergebnis: "Film.ger.sup", erzwungene als "Film.ger.forced.sup". Infuse und
// VLC laden solche Dateien von selbst. PGS wird .sup, alles andere (VobSub,
// DVB) eine Matroska-Untertiteldatei .mks. Texterkennung (OCR) gibt es
// bewusst nicht (Nutzerentscheidung 11.12.2026): fehleranfällig, und die
// Datei daneben verliert nichts.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// beilage ist eine Bild-Untertitelspur, die als Datei neben das Ergebnis kommt.
type beilage struct {
	quelle int    // Nummer der Untertitelspur in der Quelle (0:s:N)
	zusatz string // hinter den Namen des Ergebnisses: ".ger.forced.sup"
	lokal  string // im Arbeitsplatz, gesetzt von beilagenSchreiben
}

// bildUntertitel: die Nummern der Untertitelspuren, die nicht in MP4 passen.
func bildUntertitel(info VideoInfo) []int {
	var nummern []int
	for nummer, codec := range info.UntertitelCodecs {
		if !mp4Untertitel[codec] {
			nummern = append(nummern, nummer)
		}
	}
	return nummern
}

// beilagenPlan: was neben ein MP4-Ergebnis kommt. Gleiche Namen werden
// durchgezählt (".ger.sup", ".ger.2.sup").
func beilagenPlan(info VideoInfo) []beilage {
	var plan []beilage
	vergeben := map[string]int{}
	for _, nummer := range bildUntertitel(info) {
		var teile []string
		if nummer < len(info.UntertitelSprachen) {
			if sprache := sprachCode(info.UntertitelSprachen[nummer]); sprache != "" {
				teile = append(teile, sprache)
			}
		}
		if nummer < len(info.UntertitelErzwungen) && info.UntertitelErzwungen[nummer] {
			teile = append(teile, "forced")
		}
		schluessel := strings.Join(teile, ".")
		vergeben[schluessel]++
		if n := vergeben[schluessel]; n > 1 {
			teile = append(teile, fmt.Sprint(n))
		}
		endung := ".mks"
		if info.UntertitelCodecs[nummer] == "hdmv_pgs_subtitle" {
			endung = ".sup"
		}
		zusatz := endung
		if len(teile) > 0 {
			zusatz = "." + strings.Join(teile, ".") + endung
		}
		plan = append(plan, beilage{quelle: nummer, zusatz: zusatz})
	}
	return plan
}

// beilagenSchreiben zieht die Spuren in einem einzigen ffmpeg-Lauf aus der
// lokalen Quelle, unverändert. Ohne Beilagen geschieht nichts.
func beilagenSchreiben(ctx context.Context, quelle, arbeitsplatz string, plan []beilage, e Einstellungen) ([]beilage, error) {
	if len(plan) == 0 {
		return nil, nil
	}
	args := []string{"-nostdin", "-y", "-i", quelle}
	for i := range plan {
		plan[i].lokal = filepath.Join(arbeitsplatz, fmt.Sprintf("beilage%d%s", i+1, filepath.Ext(plan[i].zusatz)))
		args = append(args, "-map", fmt.Sprintf("0:s:%d", plan[i].quelle), "-c", "copy")
		if strings.HasSuffix(plan[i].zusatz, ".mks") {
			args = append(args, "-f", "matroska")
		}
		args = append(args, plan[i].lokal)
	}
	if _, err := ffmpegLaufen(ctx, e.FFmpegPfad, args, 0, nil); err != nil {
		return nil, fmt.Errorf("Bild-Untertitel nicht herauslösbar: %w", err)
	}
	for _, b := range plan {
		if DateiGroesse(b.lokal) == 0 {
			return nil, fmt.Errorf("Bild-Untertitel %d ist leer herausgekommen", b.quelle+1)
		}
	}
	return plan, nil
}

// beilagenAblegen kopiert die Beilagen neben zielPfad, vor dem Ergebnis
// selbst: Liegt das Ergebnis da, ist die Datei erledigt.
func beilagenAblegen(ctx context.Context, plan []beilage, zielPfad string) error {
	basis := strings.TrimSuffix(zielPfad, filepath.Ext(zielPfad))
	for _, b := range plan {
		ziel := basis + b.zusatz
		if err := Kopieren(ctx, b.lokal, ziel, nil); err != nil {
			return fmt.Errorf("Untertitel-Datei %s: %w", filepath.Base(ziel), err)
		}
		if DateiGroesse(ziel) != DateiGroesse(b.lokal) {
			os.Remove(ziel)
			return fmt.Errorf("Untertitel-Datei %s kam unvollstaendig an", filepath.Base(ziel))
		}
	}
	return nil
}
