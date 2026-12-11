// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Behälter (Container) des Ergebnisses: MKV wie bisher oder MP4 (seit 0.21.0,
// Nutzerwunsch 12.10.2026). iPhone und andere Apple-Geräte öffnen ohne
// Zusatz-App nur MP4.
//
// MP4 nimmt weniger auf als MKV. Seit 0.27.0 wird trotzdem alles MP4
// (Nutzerentscheidung 11.12.2026, vorher blieb solches MKV): Ton wie DTS oder
// TrueHD wird AAC (ton.go), Bild-Untertitel kommen als Datei daneben
// (beilagen.go), Schriften entfallen. Nur mkv2mp4, das die Originale löscht,
// bleibt streng verlustfrei (mp4Hindernis mit streng). MKV bleibt es nur,
// wenn beim reinen Umpacken das Bildformat nicht in MP4 spielt.

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Werte des INI-Schlüssels container.
const (
	ContainerMKV = "mkv"
	ContainerMP4 = "mp4"
)

// containerUmschalten ist der Wunsch des Desktop-Symbols: "das andere".
const containerUmschalten = "umschalten"

const (
	endungMKV = ".mkv"
	endungMP4 = ".mp4"
)

// ergebnisEndungen: Unter diesen Endungen legt CloudForge Ergebnisse ab.
// Erkannt werden immer beide, egal was gerade eingestellt ist — sonst würde
// nach dem Umschalten ein früheres Ergebnis ein zweites Mal umgewandelt.
var ergebnisEndungen = []string{endungMKV, endungMP4}

// mp4Ton: Tonformate, die in MP4 auf iPhone und Mac ohne Zusatz-App spielen.
// Opus und FLAC kann ffmpeg zwar in MP4 schreiben, ob Apple sie dort
// abspielt, ist aber nicht geprüft — sie bleiben vorsichtshalber in MKV.
var mp4Ton = map[string]bool{
	"aac": true, "mp3": true, "ac3": true, "eac3": true, "alac": true,
}

// mp4Untertitel: Textuntertitel, die ffmpeg ins MP4-Textformat (mov_text)
// überträgt. Text und Zeiten bleiben, Gestaltung wie Schrift und Farbe fällt
// weg. Bild-Untertitel (Blu-ray, DVD) lassen sich nicht in Text verwandeln
// (getestet 12.10.2026: ffmpeg bricht ab).
var mp4Untertitel = map[string]bool{
	"mov_text": true, "subrip": true, "srt": true, "ass": true, "ssa": true,
	"webvtt": true, "text": true,
}

// mp4Bild: Bildformate, die beim Umpacken (Bild bleibt, wie es ist) in MP4
// auf dem iPhone spielen. Beim Umwandeln ist das Bild ohnehin H.265 oder AV1.
var mp4Bild = map[string]bool{"h264": true, "hevc": true, "av1": true}

// hevcAppleKennung: Ohne diese Kennung schreibt ffmpeg H.265 als "hev1" in
// die MP4, und das iPhone spielt es nicht ab (geprüft 12.10.2026: mit
// -tag:v hvc1 bleibt das Bild Bit für Bit gleich).
const hevcAppleKennung = "hvc1"

// ergebnisEndung entscheidet, in welchem Behälter DIESE Datei abgelegt wird.
// mkvGrund nennt, warum sie trotz container=mp4 MKV wird; sonst ist er leer.
func ergebnisEndung(info VideoInfo, e Einstellungen, umpacken bool) (endung, mkvGrund string) {
	if e.Container != ContainerMP4 {
		return endungMKV, ""
	}
	if grund := mp4Hindernis(info, umpacken, false); grund != "" {
		return endungMKV, grund
	}
	return endungMP4, ""
}

// mp4Hindernis nennt, was nicht in eine MP4 passt, oder "". streng: auch
// alles, was nur mit Verlust hineinkäme (Ton, Bild-Untertitel, Schriften).
func mp4Hindernis(info VideoInfo, umpacken, streng bool) string {
	var gruende []string
	if umpacken && !mp4Bild[info.VideoCodec] {
		gruende = append(gruende, "Bildformat "+info.VideoCodec)
	}
	if !streng {
		return strings.Join(gruende, ", ")
	}
	gesehen := map[string]bool{}
	for _, t := range info.Tonspuren {
		codec := strings.ToLower(t.Codec)
		if !mp4Ton[codec] && !gesehen[codec] {
			gesehen[codec] = true
			gruende = append(gruende, "Ton "+strings.ToUpper(codec))
		}
	}
	for _, codec := range info.UntertitelCodecs {
		if !mp4Untertitel[codec] && !gesehen[codec] {
			gesehen[codec] = true
			gruende = append(gruende, "Bild-Untertitel ("+codec+")")
		}
	}
	if info.Anhaenge > 0 {
		gruende = append(gruende, fmt.Sprintf("%d Anhaenge (etwa Schriften)", info.Anhaenge))
	}
	return strings.Join(gruende, ", ")
}

// istMP4 sagt, ob ein Pfad auf eine MP4 zeigt. Die Endung des Ziels ist die
// einzige Quelle dafür: ffmpeg wählt den Behälter ebenfalls nach ihr.
func istMP4(pfad string) bool {
	return strings.HasSuffix(strings.ToLower(pfad), endungMP4)
}

// containerName ist die Endung für Meldungen: ".mp4" -> "MP4".
func containerName(endung string) string {
	return strings.ToUpper(strings.TrimPrefix(endung, "."))
}

// containerZiel ermittelt aus dem aktuellen Wert und dem Wunsch ("mkv",
// "mp4" oder "umschalten") den neuen Wert.
func containerZiel(aktuell, wunsch string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(wunsch)) {
	case ContainerMKV:
		return ContainerMKV, nil
	case ContainerMP4:
		return ContainerMP4, nil
	case containerUmschalten:
		if aktuell == ContainerMP4 {
			return ContainerMKV, nil
		}
		return ContainerMP4, nil
	}
	return "", Hinweis(fmt.Sprintf("-container kennt nur %q, %q oder %q, nicht %q",
		ContainerMKV, ContainerMP4, containerUmschalten, wunsch))
}

// ContainerSchalten legt den Behälter in der INI fest und sagt im Fenster,
// was ab jetzt gilt (cloudforge -container).
func ContainerSchalten(iniPfad string, e Einstellungen, wunsch string) error {
	neu, err := containerZiel(e.Container, wunsch)
	if err != nil {
		return err
	}
	if err := IniWertSetzen(iniPfad, "container", neu); err != nil {
		return err
	}
	fmt.Println()
	fmt.Println(containerSchaltText(e.Container, neu))
	return nil
}

// containerSchaltText erklärt die neue Einstellung in Worten.
func containerSchaltText(alt, neu string) string {
	return ausgabeText("", neu)
}

// ausgabeText erklärt, wie Ergebnisse ab jetzt aussehen. codec leer = nur
// der Behälter wurde geändert.
func ausgabeText(codec, container string) string {
	var text strings.Builder
	if codec != "" {
		fmt.Fprintf(&text, "Bildformat ab jetzt: %s.\n", codecName(codec))
	}
	fmt.Fprintf(&text, "Behaelter ab jetzt: %s.\n", strings.ToUpper(container))
	text.WriteString("Ton: 1. AAC Stereo (Standard), 2. AAC 5.1 bei Surround, danach die Originalspuren.\n")
	if container == ContainerMP4 {
		text.WriteString("In MP4 wird Ton, den MP4 nicht aufnimmt (etwa DTS), zu AAC; Bild-Untertitel\n" +
			"kommen als Datei daneben (.sup), Schriften entfallen - das steht dann im Protokoll.\n")
	}
	text.WriteString("Gilt ab dem naechsten Start. Ein Lauf, der gerade arbeitet, bleibt bei\n" +
		"seiner Einstellung. Schon fertige Ergebnisse bleiben, wie sie sind.")
	return text.String()
}

// AusgabeFestlegen fragt Bildformat und Behälter ab und schreibt beides in
// die INI (Desktop-Symbol "CloudForge: Ausgabe festlegen", seit 0.24.0).
// Eingabetaste allein behält den bisherigen Wert.
func AusgabeFestlegen(iniPfad string, e Einstellungen, eingabe io.Reader) error {
	leser := bufio.NewReader(eingabe)
	codec := auswahlFragen(leser, "Bildformat der Ergebnisse", e.Codec, []auswahl{
		{CodecHEVC, "H.265 (HEVC) - spielt auf Apple TV, iPhone, per AirPlay und im Browser"},
		{CodecAV1, "AV1 - etwas kleiner und auf der CPU schneller, spielt nicht auf dem Apple TV"},
	})
	container := auswahlFragen(leser, "Behaelter der Ergebnisse", e.Container, []auswahl{
		{ContainerMP4, "MP4 - spielt ueberall auf Apple-Geraeten und im Browser"},
		{ContainerMKV, "MKV - nimmt alles unveraendert auf (DTS-Ton, Bild-Untertitel, Schriften)"},
	})
	if err := IniWertSetzen(iniPfad, "codec", codec); err != nil {
		return err
	}
	if err := IniWertSetzen(iniPfad, "container", container); err != nil {
		return err
	}
	fmt.Println()
	fmt.Println(ausgabeText(codec, container))
	return nil
}

type auswahl struct{ wert, text string }

// auswahlFragen zeigt die Möglichkeiten nummeriert und liest die Wahl. Leer
// oder Unsinn behält den aktuellen Wert.
func auswahlFragen(leser *bufio.Reader, frage, aktuell string, moeglich []auswahl) string {
	fmt.Printf("\n%s (jetzt: %s)\n", frage, strings.ToUpper(aktuell))
	for i, m := range moeglich {
		fmt.Printf("  %d = %s\n", i+1, m.text)
	}
	fmt.Print("Nummer eingeben, Eingabetaste allein laesst es, wie es ist: ")
	zeile, _ := leser.ReadString('\n')
	if n, err := strconv.Atoi(strings.TrimSpace(zeile)); err == nil && n >= 1 && n <= len(moeglich) {
		return moeglich[n-1].wert
	}
	return aktuell
}
