// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

// Vorrang für den Menschen am Rechner (seit 0.23.2, Nutzerwunsch 04.12.2026:
// "ich als User habe immer Vorrang, ausser ich mache nix").
//
// nice allein reicht dafür nicht: Linux teilt die Rechenzeit zuerst zwischen
// den Sitzungen auf (Autogroup), und erst innerhalb einer Sitzung zählt nice.
// Das CloudForge-Fenster ist eine eigene Sitzung, die RDP- oder SSH-Sitzung
// des Nutzers eine andere. Gemessen 04.12.2026 mit zwei Rechenprozessen auf
// einem Kern: in derselben Sitzung 97 % zu 1 % (nice 19 wirkt), in getrennten
// Sitzungen 50 % zu 50 % (nice 19 wirkt nicht). Mit der Sitzung auf nice 19
// gestellt: 99 % zu 0 %. Das geht ohne root, solange der Wert nur erhöht wird.

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const autogroupDatei = "/proc/self/autogroup"

// sitzungZurueckstellen stellt die eigene Sitzung (Autogroup) auf niedrigste
// Priorität. zurueck stellt den vorherigen Wert wieder her — wichtig, wenn
// CloudForge in einer SSH-Sitzung von Hand gestartet wurde: Die soll danach
// nicht dauerhaft gebremst bleiben. Gibt es keine Autogroups (Kernel ohne
// sie, abgeschaltet), passiert nichts.
func sitzungZurueckstellen() (zurueck func()) {
	inhalt, err := os.ReadFile(autogroupDatei)
	if err != nil {
		return func() {}
	}
	vorher, ok := autogroupNice(string(inhalt))
	if !ok || vorher >= niedrigsterVorrang {
		return func() {}
	}
	if err := os.WriteFile(autogroupDatei, []byte(strconv.Itoa(niedrigsterVorrang)), 0); err != nil {
		return func() {}
	}
	return func() {
		// Ohne root nimmt der Kernel höchstens alle 100 ms eine Änderung an
		// (EAGAIN). Endet CloudForge schneller, etwa bei -bericht, wird
		// deshalb kurz gewartet und neu versucht.
		for versuch := 0; versuch < 10; versuch++ {
			if os.WriteFile(autogroupDatei, []byte(strconv.Itoa(vorher)), 0) == nil {
				return
			}
			time.Sleep(autogroupSperrzeit)
		}
	}
}

// autogroupSperrzeit: etwas länger als die 100 ms, die der Kernel zwischen
// zwei Änderungen verlangt.
const autogroupSperrzeit = 150 * time.Millisecond

// autogroupNice liest "/autogroup-7 nice 0".
func autogroupNice(inhalt string) (int, bool) {
	felder := strings.Fields(inhalt)
	if len(felder) != 3 || felder[1] != "nice" {
		return 0, false
	}
	wert, err := strconv.Atoi(felder[2])
	if err != nil {
		return 0, false
	}
	return wert, true
}
