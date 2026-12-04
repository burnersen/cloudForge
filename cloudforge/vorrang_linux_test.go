// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

import (
	"os"
	"testing"
)

func TestAutogroupNice(t *testing.T) {
	faelle := map[string]struct {
		wert int
		ok   bool
	}{
		"/autogroup-7 nice 0\n":  {0, true},
		"/autogroup-12 nice 19":  {19, true},
		"/autogroup-3 nice -5\n": {-5, true},
		"":                       {0, false},
		"/autogroup-7 nett 0":    {0, false},
	}
	for inhalt, f := range faelle {
		if wert, ok := autogroupNice(inhalt); wert != f.wert || ok != f.ok {
			t.Errorf("%q: %d/%v erwartet, bekommen %d/%v", inhalt, f.wert, f.ok, wert, ok)
		}
	}
}

// Zurückstellen und Zurückholen am echten Kernel, wenn er Autogroups hat.
func TestSitzungZurueckstellen(t *testing.T) {
	inhalt, err := os.ReadFile(autogroupDatei)
	if err != nil {
		t.Skip("keine Autogroups")
	}
	vorher, ok := autogroupNice(string(inhalt))
	if !ok || vorher >= niedrigsterVorrang {
		t.Skip("Sitzung steht schon ganz hinten")
	}
	zurueck := sitzungZurueckstellen()
	inhalt, _ = os.ReadFile(autogroupDatei)
	if wert, _ := autogroupNice(string(inhalt)); wert != niedrigsterVorrang {
		t.Errorf("nach dem Zurueckstellen nice %d, erwartet %d", wert, niedrigsterVorrang)
	}
	zurueck()
	inhalt, _ = os.ReadFile(autogroupDatei)
	if wert, _ := autogroupNice(string(inhalt)); wert == vorher {
		return
	}
	t.Errorf("vorheriger Wert %d nicht wiederhergestellt: %s", vorher, inhalt)
}
