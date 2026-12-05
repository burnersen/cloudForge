// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestUmpackSuffix(t *testing.T) {
	faelle := map[string]string{
		"h264": ".h264", "avc": ".h264", "hevc": ".h265", "H265": ".h265",
		"av1": ".av1", "mpeg2video": ".remux", "": ".remux",
	}
	for codec, erwartet := range faelle {
		if bekommen := umpackSuffix(codec); bekommen != erwartet {
			t.Errorf("%q: %s erwartet, bekommen %s", codec, erwartet, bekommen)
		}
	}
	e := standardWerte()
	if p := UmpackPfadFuer(filepath.Join("Daten", "film.mp4"), "h264", endungMKV, e); p != filepath.Join("Daten", "output", "film.h264.mkv") {
		t.Errorf("falscher Umpack-Pfad: %s", p)
	}
}

// legeAn erzeugt leere Dateien (samt Ordnern) unter wurzel.
func legeAn(t *testing.T, wurzel string, namen ...string) {
	t.Helper()
	for _, name := range namen {
		pfad := filepath.Join(wurzel, name)
		if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pfad, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Die Suche übergeht output und originals. Dateinamen zählen seit 0.25.0
// nicht: Was in "verschoben.av1.mkv" steckt, entscheidet KandidatPruefen.
func TestSucheUebergehtErgebnisse(t *testing.T) {
	wurzel := t.TempDir()
	legeAn(t, wurzel,
		"neu.mp4",
		"verschoben.av1.mkv",         // Ergebnis, das der Nutzer woandershin gelegt hat
		"altbestand.h264.mkv",        // umgepackt
		"output/neu.av1.mkv",         // im output-Ordner
		"originals/frueher.mp4",      // Original
		"unterordner/noch-einer.mkv", // echte Quelle im Unterordner
	)
	gefunden, err := VideoDateienSuchen([]string{wurzel}, standardWerte())
	if err != nil {
		t.Fatal(err)
	}
	var namen []string
	for _, pfad := range gefunden {
		namen = append(namen, filepath.Base(pfad))
	}
	slices.Sort(namen)
	if !slices.Equal(namen, []string{"altbestand.h264.mkv", "neu.mp4", "noch-einer.mkv", "verschoben.av1.mkv"}) {
		t.Errorf("gefunden: %v", namen)
	}
}

// Wer den output-Ordner selbst hineinzieht, meint seinen Inhalt (seit
// 0.26.0). Dessen Ergebnisse bleiben dort, die Originale wandern nach
// output/originals.
func TestOutputOrdnerGezielt(t *testing.T) {
	wurzel := t.TempDir()
	legeAn(t, wurzel, "output/alt.av1.mp4", "output/originals/frueher.mp4", "output/output/doppelt.mp4")
	e := standardWerte()
	gefunden, err := VideoDateienSuchen([]string{filepath.Join(wurzel, "output")}, e)
	if err != nil {
		t.Fatal(err)
	}
	if len(gefunden) != 1 || filepath.Base(gefunden[0]) != "alt.av1.mp4" {
		t.Errorf("gefunden: %v", gefunden)
	}
	quelle := filepath.Join(wurzel, "output", "alt.av1.mp4")
	if ziel := ZielPfadFuer(quelle, ".mp4", e); ziel != filepath.Join(wurzel, "output", "alt.h265.mp4") {
		t.Errorf("Ziel %s", ziel)
	}
	if ziel := UmpackPfadFuer(quelle, "h264", ".mp4", e); ziel != filepath.Join(wurzel, "output", "alt.h264.mp4") {
		t.Errorf("Umpackziel %s", ziel)
	}
	if original := OriginalPfadFuer(quelle, e); original != filepath.Join(wurzel, "output", "originals", "alt.av1.mp4") {
		t.Errorf("Original %s", original)
	}
	// Liegt das Ergebnis schon daneben, ist die Datei erledigt.
	legeAn(t, wurzel, "output/alt.h265.mp4")
	if VorhandenesErgebnis(quelle, e) == "" {
		t.Error("das fertige Ergebnis daneben wurde nicht erkannt")
	}
	// Ausserhalb von output bleibt alles wie bisher.
	if ziel := ZielPfadFuer(filepath.Join(wurzel, "film.mkv"), ".mp4", e); ziel != filepath.Join(wurzel, "output", "film.h265.mp4") {
		t.Errorf("Ziel ausserhalb %s", ziel)
	}
}

// Erledigt ist, wofür ein Ergebnis im output-Ordner liegt — umgewandelt oder
// umgepackt. Ein umbenanntes Ergebnis zählt NICHT: so lässt sich eine Datei
// nochmal umwandeln (Nutzerwunsch 26.09.2026).
func TestErledigtNachOrdnern(t *testing.T) {
	wurzel := t.TempDir()
	legeAn(t, wurzel,
		"umgewandelt.mp4", "output/umgewandelt.av1.mkv",
		"umgepackt.mp4", "output/umgepackt.h264.mkv",
		"nochmal.mp4", "output/nochmal_OHNE-schalter.av1.mkv",
		"neu.mp4",
	)
	e := standardWerte()
	pfade := func(namen ...string) []string {
		var p []string
		for _, n := range namen {
			p = append(p, filepath.Join(wurzel, n))
		}
		return p
	}

	offen, erledigt := nachOrdnernAufteilen(pfade("neu.mp4", "nochmal.mp4", "umgepackt.mp4", "umgewandelt.mp4"), e)
	if !slices.Equal(offen, pfade("neu.mp4", "nochmal.mp4")) {
		t.Errorf("offen: %v", offen)
	}
	if !slices.Equal(erledigt, pfade("umgepackt.mp4", "umgewandelt.mp4")) {
		t.Errorf("erledigt: %v", erledigt)
	}
	if got := VorhandenesErgebnis(filepath.Join(wurzel, "umgepackt.mp4"), e); filepath.Base(got) != "umgepackt.h264.mkv" {
		t.Errorf("Ergebnis nicht gefunden: %q", got)
	}
}

func TestUmpackenKopiertDasBild(t *testing.T) {
	e := standardWerte()
	e.VarianceBoost, e.Tune0 = true, true // dürfen beim Umpacken keine Rolle spielen
	auftrag := EncodeAuftrag{Quelle: "q.mp4", Ziel: "z.mkv", Umpacken: true,
		UntertitelCodecs: []string{"subrip"}}
	args := EncodeArgumente(auftrag, e)

	stelle := slices.Index(args, "-c:v")
	if stelle < 0 || args[stelle+1] != "copy" {
		t.Errorf("-c:v copy erwartet: %v", args)
	}
	for _, darfNicht := range []string{"-crf", "-svtav1-params", "-preset", videoCodec} {
		if slices.Contains(args, darfNicht) {
			t.Errorf("%s gehört nicht zum Umpacken: %v", darfNicht, args)
		}
	}
	for _, muss := range []string{"0:a?", "0:s:0", "0:t?", "-map_chapters", "-c:s:0"} {
		if !slices.Contains(args, muss) {
			t.Errorf("%s fehlt — Ton, Untertitel und Kapitel müssen mit: %v", muss, args)
		}
	}
}

func TestLaufBilanzZaehlt(t *testing.T) {
	var lauf laufBilanz
	lauf.dazu("a.mp4", DateiErgebnis{Eintrag: Eintrag{Status: StatusErledigt, QuelleBytes: 6e9, ErgebnisBytes: 2e9}, Dauer: 40 * time.Minute})
	lauf.dazu("b.mp4", DateiErgebnis{Eintrag: Eintrag{Status: StatusUmgepackt, QuelleBytes: 1e9, ErgebnisBytes: 0.99e9}, Dauer: 2 * time.Minute})
	lauf.dazu("c.mp4", DateiErgebnis{Eintrag: Eintrag{Status: StatusUebersprungen}, Dauer: time.Second})
	lauf.dazu("d.mp4", DateiErgebnis{Eintrag: Eintrag{Status: StatusFehler, Meldung: "pCloud-Lesefehler"}, Dauer: time.Minute})

	if lauf.umgewandelt != 1 || lauf.umgepackt != 1 || lauf.uebersprungen != 1 || lauf.fehler != 1 {
		t.Errorf("Zählung falsch: %+v", lauf)
	}
	if lauf.gespartBytes != 4e9+0.01e9 {
		t.Errorf("gespart %d erwartet, bekommen %d", int64(4e9+0.01e9), lauf.gespartBytes)
	}
	if lauf.rechenzeit != 43*time.Minute+time.Second {
		t.Errorf("Rechenzeit %v", lauf.rechenzeit)
	}
	if len(lauf.fehlerListe) != 1 || lauf.fehlerListe[0] != "d.mp4 — pCloud-Lesefehler" {
		t.Errorf("Fehlerliste: %v", lauf.fehlerListe)
	}
}

func TestNurUmpackenGruende(t *testing.T) {
	faelle := map[Uebersprungen]bool{
		SchonZielBild: true, SchonGeprueft: true, SchonSchlank: true, KleineAufloesung: true, Halbbilder: true,
		ZuKurz: true, DolbyVision: false, ErgebnisDa: false, ImOriginalOrdner: false, NichtMehrDa: false,
		NichtUebersprungen: false,
	}
	for grund, erwartet := range faelle {
		if bekommen := (Kandidat{Grund: grund}).NurUmpacken(); bekommen != erwartet {
			t.Errorf("%q: NurUmpacken %v erwartet", grund, erwartet)
		}
	}
	if (Kandidat{Grund: SchonSchlank, Fehler: os.ErrNotExist}).NurUmpacken() {
		t.Error("mit Lesefehler wird nichts umgepackt")
	}
}

// Unter 720p heisst: BEIDE Kanten liegen unter denen von 1280x720. Breitbild
// mit voller 720p-Breite und Hochkant-720p zählen nicht als klein.
func TestUnter720p(t *testing.T) {
	faelle := []struct {
		breite, hoehe int
		klein         bool
	}{
		{720, 404, true}, {720, 540, true}, {960, 540, true}, {720, 576, true},
		{404, 720, true}, // Hochkant, kleiner als 720p
		{1280, 720, false}, {1280, 536, false}, {720, 1280, false},
		{1920, 1080, false}, {3840, 2160, false},
		{0, 0, false}, {720, 0, false}, // Masse unbekannt: nicht als klein werten
	}
	for _, f := range faelle {
		if bekommen := unter720p(f.breite, f.hoehe); bekommen != f.klein {
			t.Errorf("%dx%d: unter720p = %v, erwartet %v", f.breite, f.hoehe, bekommen, f.klein)
		}
	}
}

func TestVorlaufInFlags(t *testing.T) {
	faelle := map[string]bool{
		"K__\n___\n___\n":      false, // normal: Schlüsselbild, dann gewöhnliche Bilder
		"KD_\n_D_\n_D_\nK__\n": true,  // versteckter Vorlauf (gemessen 26.09.2026)
		"":                     false,
		"K_C\n___\n":           false, // beschädigt ist nicht verworfen
	}
	for ausgabe, erwartet := range faelle {
		if bekommen := vorlaufInFlags(ausgabe); bekommen != erwartet {
			t.Errorf("%q: %v erwartet, bekommen %v", ausgabe, erwartet, bekommen)
		}
	}
}
