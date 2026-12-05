// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// av1nachhevc (seit 0.24.0, Nutzerwunsch 04.12.2026): wandelt alle
// AV1-Videos im aktuellen Ordner nach H.265 um (MP4, oder MKV, wenn MP4
// etwas verlieren würde) — auch frühere
// Ergebnisse wie "film.av1.mp4", die sonst nie wieder angefasst werden. Das
// Apple TV 4K spielt kein AV1.
//
// Es läuft der ganz normale Ablauf (Auto-CQ, Prüfkette, Sperre, Ablegen
// erst unter Tarnnamen), mit drei Abweichungen:
//   - Das Ergebnis "film.h265.mp4" kommt in DENSELBEN Ordner, nicht nach
//     output: Es ersetzt das AV1.
//   - Es darf grösser werden als die Quelle (H.265 braucht mehr Bits als
//     AV1), aber höchstens wechselMaxProzent (ab Werk 140 %). Bis dahin
//     hält Auto-CQ die strengeren Wechsel-Ziele (wechselZielVMAF 96,
//     wechselZielVMAFPerzentil 93), gemessen am AV1; darüber greift der
//     Kosten-Deckel (deckel.go). Nutzerwunsch 05.12.2026: lieber etwas
//     grösser, aber sicher gut und auf jeden Fall H.265. Seit 0.26.0 läuft
//     ein AV1 beim normalen Reinziehen genauso (entscheidung.go, Wechsel).
//   - Wo nur umgepackt würde, bleibt das Original liegen: Das Bild bliebe
//     sonst AV1.
// Das Original wird erst nach bestandener Prüfung weggeräumt, wie in der INI
// eingestellt (originalBehandlung: originals-Ordner, Papierkorb, behalten).

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// av1NachHEVCEinstellungen stellt die Einstellungen auf diesen Befehl um.
func av1NachHEVCEinstellungen(e Einstellungen) Einstellungen {
	e.Codec = CodecHEVC
	codecWerteAnwenden(&e)
	e.Container = ContainerMP4
	e.AusgabeOrdnerName = "" // das Ergebnis liegt neben dem Original
	e.av1NachHEVC = true
	return wechselWerte(e)
}

// av1NachHEVCStarten nimmt den aktuellen Ordner, wie mkv2mp4.
func av1NachHEVCStarten(ctx context.Context, argumente []string, e Einstellungen) error {
	if len(argumente) > 0 {
		return Hinweis("av1nachhevc arbeitet immer im aktuellen Ordner - erst mit cd dorthin wechseln, " +
			"dann av1nachhevc ohne weitere Angaben aufrufen")
	}
	ordner, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("aktueller Ordner nicht ermittelbar: %w", err)
	}
	dateien, err := av1DateienSuchen(ordner, e)
	if err != nil {
		return err
	}
	if len(dateien) == 0 {
		return Hinweis(fmt.Sprintf("im Ordner %s liegen keine AV1-Videos", ordner))
	}
	if !eingabeVomTerminal() {
		return Hinweis("av1nachhevc fragt vor dem Start nach - bitte in einem Terminal aufrufen")
	}
	fmt.Print(av1NachHEVCAnkuendigung(dateien, e))
	if !mkv2mp4Zugestimmt(os.Stdin) {
		fmt.Println("Nichts veraendert.")
		return nil
	}
	return verarbeitenStarten(ctx, dateien, e, false)
}

// av1DateienSuchen liefert die AV1-Videos direkt im Ordner (ohne
// Unterordner), nach Namen geordnet. Gelesen werden nur die Kopfdaten.
func av1DateienSuchen(ordner string, e Einstellungen) ([]string, error) {
	eintraege, err := os.ReadDir(ordner)
	if err != nil {
		return nil, fmt.Errorf("Ordner nicht lesbar: %w", err)
	}
	var dateien []string
	for _, eintrag := range eintraege {
		pfad := filepath.Join(ordner, eintrag.Name())
		if !eintrag.Type().IsRegular() || !istVideodatei(pfad) {
			continue
		}
		info, err := KopfdatenLesen(e.FFprobePfad, pfad)
		if err == nil && strings.EqualFold(info.VideoCodec, "av1") {
			dateien = append(dateien, pfad)
		}
	}
	sort.Strings(dateien)
	return dateien, nil
}

// av1NachHEVCAnkuendigung sagt vor dem Start, was passieren wird.
func av1NachHEVCAnkuendigung(dateien []string, e Einstellungen) string {
	var text strings.Builder
	var summe int64
	for nummer, pfad := range dateien {
		groesse := DateiGroesse(pfad)
		summe += groesse
		if nummer < mkv2mp4ListeHoechstens {
			fmt.Fprintf(&text, "  %s  (%s)\n", filepath.Base(pfad), groesseText(groesse))
		}
	}
	if rest := len(dateien) - mkv2mp4ListeHoechstens; rest > 0 {
		fmt.Fprintf(&text, "  ... und %d weitere\n", rest)
	}
	original := map[string]string{
		OriginalVerschieben: "in den Unterordner " + e.OriginalOrdnerName + " verschoben",
		OriginalLoeschen:    "GELOESCHT (Papierkorb der Cloud)",
		OriginalBehalten:    "liegen gelassen",
	}[e.OriginalBehandlung]
	return fmt.Sprintf("\nav1nachhevc: %d AV1-Datei(en), zusammen %s:\n%s\n"+
		"Sie werden nach H.265 umgewandelt und als NAME.h265.mp4 in denselben Ordner\n"+
		"gelegt (MKV, wenn MP4 etwas verlieren wuerde, etwa DTS-Ton oder\n"+
		"Bild-Untertitel). Das Bild wird dabei hoechstens %.0f %% so gross wie das AV1\n"+
		"(wechselMaxProzent in der INI), die Qualitaet so gut wie in dieser\n"+
		"Grenze moeglich (Ziel VMAF %s, Mittel %s). Dazu kommt eine AAC-Tonspur, falls noch keine vorn steht.\n"+
		"Jedes Original wird danach %s - erst, wenn sein\n"+
		"Ergebnis geprueft am Ziel liegt.\n\n"+
		"Starten? j = ja, alles andere = nein: ",
		len(dateien), groesseText(summe), text.String(), e.WechselMaxProzent,
		komma(e.WechselZielVMAFPerzentil, 1), komma(e.WechselZielVMAF, 1), original)
}
