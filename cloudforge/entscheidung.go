// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Was mit einer Datei geschieht, entscheidet seit 0.25.0 ihr Inhalt, nicht
// ihr Name (Nutzerwunsch 05.12.2026: "Dateien reinziehen und keine Gedanken
// mehr machen"). Ein kurzes ffprobe genügt, bevor irgendetwas geholt oder
// gerechnet wird. Mit codec=hevc und container=mp4:
//
//	H.265 in MP4 (hvc1, AAC vorn)  nichts zu tun, bleibt liegen
//	H.265 sonst                    nur umpacken (Behälter, Kennung, AAC-Spur)
//	H.264                          messen, ob Umwandeln lohnt; sonst bleibt das
//	                               Bild, nur der Behälter wird gerichtet
//	alles andere (AV1, MPEG-2 …)   immer umwandeln, auch ohne Ersparnis
//
// Mit codec=av1 gilt dasselbe mit AV1 als Ziel. MP4 wird es nur, wenn dabei
// das Bild dort spielt (container.go, mp4Hindernis) — sonst MKV.
//
// Wechsel (seit 0.26.0, Nutzerwunsch 05.12.2026): Ist die Quelle das andere
// moderne Format (AV1 bei codec=hevc, H.265 bei codec=av1), wird sie IMMER
// umgewandelt — der Umschalter codec ist genau dafür da, etwa weil ein Gerät
// AV1 nicht abspielt. Ohne Lücke: auch kurze Clips (fester CRF statt
// Messung) und Halbbilder; fehlen danach Bilder, ist das ein Fehler, und das
// Original bleibt für den nächsten Lauf. Dafür gelten strengere Ziele
// (wechselZielVMAF, wechselZielVMAFPerzentil) und ein grosszügigerer Deckel
// (wechselMaxProzent), denn jedes erneute Umwandeln kostet Qualität.
//
// Eine H.264-Datei, die liegen bleibt, bekommt ".h264" in den Namen
// (Nutzerentscheidung 05.12.2026). Das ist die Erinnerung, dass sie schon
// geprüft ist: beim nächsten Mal wird nicht wieder gemessen. Ob wirklich
// H.264 drin ist, wird trotzdem jedes Mal nachgesehen.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// bildEntscheidung: was mit dem Bild einer Datei geschieht.
type bildEntscheidung int

const (
	bildPruefen        bildEntscheidung = iota // umwandeln, wenn es sich lohnt
	bildBleibt                                 // schon im Zielformat
	bildImmerUmwandeln                         // weder Zielformat noch H.264
)

// bildWeg entscheidet nach dem Bildformat der Quelle.
func bildWeg(info VideoInfo, e Einstellungen) bildEntscheidung {
	quelle := strings.ToLower(strings.TrimSpace(info.VideoCodec))
	_, _, verkleinern := ergebnisMasseFuer(info, e)
	switch {
	case quelle == e.Codec && !verkleinern && !info.DolbyVision:
		return bildBleibt
	case quelle == e.Codec:
		// Soll verkleinert werden (maxAufloesung) oder Dolby Vision zu
		// HDR10 werden, muss neu gerechnet werden — wenn es sich lohnt.
		return bildPruefen
	case istH264(quelle):
		return bildPruefen
	}
	return bildImmerUmwandeln
}

// istWechsel sagt, ob die Quelle das andere moderne Format ist: AV1 bei
// codec=hevc oder H.265 bei codec=av1.
func istWechsel(info VideoInfo, e Einstellungen) bool {
	quelle := strings.ToLower(strings.TrimSpace(info.VideoCodec))
	return (quelle == CodecAV1 && e.Codec == CodecHEVC) || (quelle == CodecHEVC && e.Codec == CodecAV1)
}

// wechselWerte stellt die Ziele und den Deckel für einen Wechsel ein.
func wechselWerte(e Einstellungen) Einstellungen {
	e.ZielVMAF = e.WechselZielVMAF
	e.ZielVMAFPerzentil = e.WechselZielVMAFPerzentil
	e.KostenDeckelProzent = e.WechselMaxProzent
	return e
}

// festerCRF: Für Clips unter mindestDauerSek gibt es keine sinnvollen
// Messfenster. Wird so ein Clip trotzdem umgewandelt, dann mit dem besseren
// Anker — bei hevc CRF 18, etwa VMAF 97,5 (gemessen 04.12.2026). Bei
// Sekunden Film kostet das kaum Platz.
func festerCRF(e Einstellungen) AutoCQErgebnis {
	return AutoCQErgebnis{
		CRF:            e.AnkerNiedrig,
		ZielErreichbar: true,
		OhneMessung:    true,
		Hinweis:        "zu kurz zum Messen, fester CRF " + fmt.Sprint(e.AnkerNiedrig),
	}
}

func istH264(codec string) bool {
	return strings.EqualFold(strings.TrimSpace(codec), "h264")
}

// behaelterPasst sagt, ob eine Datei, deren Bild bleibt, schon richtig
// liegt: im Behälter, den CloudForge für sie wählen würde, H.265 in MP4 mit
// der Apple-Kennung hvc1, und vorn AAC Stereo aus der richtigen Sprache
// (oder gar kein Ton). Seit 0.27.0 gilt AAC 5.1 vorn nicht mehr.
// Sonst wird umgepackt — das dauert Minuten, nicht Stunden.
func behaelterPasst(info VideoInfo, e Einstellungen) bool {
	endung, _ := ergebnisEndung(info, e, true)
	if !strings.EqualFold(filepath.Ext(info.Pfad), endung) {
		return false
	}
	if endung == endungMP4 && strings.EqualFold(info.VideoCodec, CodecHEVC) &&
		!strings.EqualFold(info.VideoKennung, hevcAppleKennung) {
		return false
	}
	return len(info.Tonspuren) == 0 ||
		(istStereoAAC(info.Tonspuren[0]) && tonQuelle(info.Tonspuren, e.TonSprache) == 0)
}

// traegtKennung sagt, ob der Name vor der Endung auf kennung (".h264")
// endet, gross oder klein geschrieben.
func traegtKennung(pfad, kennung string) bool {
	return strings.HasSuffix(strings.ToLower(rohName(pfad)), kennung)
}

// h264KennungSetzen benennt eine H.264-Datei, die liegen bleibt, in
// "NAME.h264.ENDUNG" um. Andere Kennungen fallen dabei weg: Eine
// "film.av1.mp4" mit H.264 darin heisst danach "film.h264.mp4". Liegt dort
// schon eine Datei, bleibt der Name, wie er ist.
func h264KennungSetzen(pfad string) (string, error) {
	if traegtKennung(pfad, ".h264") {
		return pfad, nil
	}
	name := kennungenEntfernen(rohName(pfad))
	neu := filepath.Join(filepath.Dir(pfad), name+".h264"+filepath.Ext(pfad))
	if _, err := os.Lstat(neu); err == nil {
		return pfad, fmt.Errorf("%s gibt es schon", filepath.Base(neu))
	}
	if err := os.Rename(pfad, neu); err != nil {
		return pfad, err
	}
	return neu, nil
}

// liegenLassen: Das Bild bleibt, und die Datei liegt schon richtig. Es gibt
// nichts zu tun — ausser bei H.264 die Kennung in den Namen zu setzen.
func liegenLassen(info VideoInfo, grund string) Eintrag {
	meldung := grund + " - liegt schon richtig, nichts zu tun"
	if istH264(info.VideoCodec) {
		switch neu, err := h264KennungSetzen(info.Pfad); {
		case err != nil:
			meldung += " (Umbenennen ging nicht: " + err.Error() + ")"
		case neu != info.Pfad:
			meldung += ", umbenannt in " + filepath.Base(neu)
		}
	}
	return Eintrag{Status: StatusUebersprungen, QuelleBytes: info.GroesseBytes, Meldung: meldung}
}

// umpackGrund beschreibt für Fenster und Protokoll, warum das Bild bleibt.
func umpackGrund(k Kandidat, e Einstellungen) string {
	if k.Grund == SchonZielBild {
		return "ist schon " + codecName(e.Codec)
	}
	return "lohnt nicht umzuwandeln: " + string(k.Grund)
}

// immerUmwandelnText erklärt, warum eine Datei ohne Mindestersparnis
// umgewandelt wird.
func immerUmwandelnText(info VideoInfo, e Einstellungen) string {
	text := fmt.Sprintf("Bild ist %s, wird immer nach %s umgewandelt", strings.ToUpper(info.VideoCodec), codecName(e.Codec))
	if istWechsel(info, e) {
		ziel := "VMAF " + komma(e.ZielVMAF, 1)
		if e.VMAFPerzentil > 0 {
			ziel = fmt.Sprintf("VMAF %s (Mittel %s)", komma(e.ZielVMAFPerzentil, 1), komma(e.ZielVMAF, 1))
		}
		text += ", strengeres Ziel " + ziel
	}
	if e.KostenDeckelProzent > 0 {
		text += fmt.Sprintf(", hoechstens %.0f %% des alten Bildes", e.KostenDeckelProzent)
	}
	return text
}
