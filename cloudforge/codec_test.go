// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Seit 0.27.0: AAC Stereo vorn (Standard), AAC 5.1 bei Surround, danach die
// Originale; aus der Spur in tonSprache, sonst aus der ersten. Was MP4 nicht
// aufnimmt, wird AAC, die Quellspur aber nicht doppelt.
func TestTonPlan(t *testing.T) {
	kurz := func(plan []tonSpurPlan) string {
		var teile []string
		for _, p := range plan {
			was := "copy"
			if p.aac {
				was = fmt.Sprintf("aac%dk", p.kanaele)
			}
			teile = append(teile, was+string(rune('0'+p.quelle)))
		}
		return strings.Join(teile, " ")
	}
	faelle := []struct {
		name    string
		spuren  []Tonspur
		mp4     bool
		sprache string
		plan    string
	}{
		{"ohne Ton", nil, true, "ger", ""},
		{"AAC Stereo vorn bleibt", []Tonspur{{Codec: "aac", Kanaele: 2}, {Codec: "ac3", Kanaele: 6}}, true, "", "copy0 copy1"},
		{"AC-3 5.1 bekommt Stereo und 5.1 davor", []Tonspur{{Codec: "ac3", Kanaele: 6}}, true, "", "aac2k0 aac6k0 copy0"},
		{"AAC 5.1 vorn: Stereo davor, 5.1 kopiert", []Tonspur{{Codec: "aac", Kanaele: 6}, {Codec: "ac3", Kanaele: 2}}, true, "", "aac2k0 copy0 copy1"},
		{"Mono bleibt Mono", []Tonspur{{Codec: "mp3", Kanaele: 1}}, true, "", "aac1k0 copy0"},
		{"DTS vorn in MP4", []Tonspur{{Codec: "dts", Kanaele: 6}, {Codec: "eac3", Kanaele: 6}}, true, "", "aac2k0 aac6k0 copy1"},
		{"DTS dahinter in MP4", []Tonspur{{Codec: "aac", Kanaele: 2}, {Codec: "dts", Kanaele: 6}}, true, "", "copy0 aac6k1"},
		{"FLAC Stereo vorn in MP4", []Tonspur{{Codec: "flac", Kanaele: 2}}, true, "", "aac2k0"},
		{"DTS in MKV bleibt", []Tonspur{{Codec: "dts", Kanaele: 6}}, false, "", "aac2k0 aac6k0 copy0"},
		{"AAC 7.1", []Tonspur{{Codec: "aac", Kanaele: 8}}, true, "", "aac2k0 aac6k0 copy0"},
		{"Deutsch an zweiter Stelle", []Tonspur{{Codec: "ac3", Kanaele: 6, Sprache: "eng"}, {Codec: "ac3", Kanaele: 6, Sprache: "deu"}}, true, "ger", "aac2k1 aac6k1 copy0 copy1"},
		{"keine deutsche Spur", []Tonspur{{Codec: "aac", Kanaele: 2, Sprache: "eng"}}, true, "ger", "copy0"},
	}
	for _, f := range faelle {
		if got := kurz(tonPlan(f.spuren, f.mp4, f.sprache)); got != f.plan {
			t.Errorf("%s: %q, erwartet %q", f.name, got, f.plan)
		}
	}

	args := tonArgumente(tonPlan([]Tonspur{{Codec: "dts", Kanaele: 8, Sprache: "de"}, {Codec: "ac3", Kanaele: 2}}, true, ""))
	for angabe, wert := range map[string]string{
		"-c:a:0": "aac", "-b:a:0": "192k", "-filter:a:0": aacStereoMix, "-disposition:a:0": "default",
		"-c:a:1": "aac", "-b:a:1": "448k", "-filter:a:1": aacFilter, "-disposition:a:1": "0",
		"-c:a:2": "copy", "-disposition:a:2": "0",
	} {
		if got := wertNach(args, angabe); got != wert {
			t.Errorf("%s = %q, erwartet %q (%v)", angabe, got, wert, args)
		}
	}
	if !slices.Contains(args, "language=ger") || !slices.Contains(args, "title=AAC 5.1 (aus DTS)") {
		t.Errorf("Sprache oder Titel fehlen: %v", args)
	}
}

func TestSprachCode(t *testing.T) {
	for roh, erwartet := range map[string]string{
		"de": "ger", "DE-de": "ger", "eng": "eng", "deu": "deu", "und": "", "": "", "xx": "", "deutsch": "",
	} {
		if got := sprachCode(roh); got != erwartet {
			t.Errorf("%q: %q, erwartet %q", roh, got, erwartet)
		}
	}
}

// H.265: Main10, Schlüsselbild alle keyframeSek, geschlossene Bildgruppen,
// HDR10 mit den Angaben der Quelle; NVENC mit p010le.
func TestHEVCArgumente(t *testing.T) {
	e := einstellungenFuerDatei(standardWerte(), VideoInfo{FPS: 25, FarbKurve: "smpte2084"},
		hdrAngaben{hdr10: true, masterDisplay: "G(1,2)B(3,4)R(5,6)WP(7,8)L(9,10)", maxCLL: "1000,400"})
	e.Bittiefe = 10
	args := videoArgumente(22, e, false)
	for angabe, wert := range map[string]string{
		"-c:v": encoderX265, "-preset": "superfast", "-crf": "22", "-pix_fmt": "yuv420p10le",
		"-profile:v": "main10", "-g": "50", "-dolbyvision": "0",
	} {
		if got := wertNach(args, angabe); got != wert {
			t.Errorf("%s = %q, erwartet %q (%v)", angabe, got, wert, args)
		}
	}
	params := wertNach(args, "-x265-params")
	for _, teil := range []string{"no-open-gop=1", "hdr10=1", "repeat-headers=1",
		"master-display=G(1,2)B(3,4)R(5,6)WP(7,8)L(9,10)", "max-cll=1000,400"} {
		if !strings.Contains(params, teil) {
			t.Errorf("%s fehlt in %s", teil, params)
		}
	}

	// HDR erzwingt 10 Bit, auch bei bittiefe=8.
	acht := standardWerte()
	acht.Bittiefe = 8
	if got := einstellungenFuerDatei(acht, VideoInfo{FarbKurve: "arib-std-b67"}, hdrAngaben{}).Bittiefe; got != 10 {
		t.Errorf("HLG mit bittiefe=8: %d Bit, erwartet 10", got)
	}

	e.hevcEncoderAktiv = encoderNVENC
	nvenc := videoArgumente(22, e, false)
	if wertNach(nvenc, "-c:v") != encoderNVENC || wertNach(nvenc, "-pix_fmt") != "p010le" || wertNach(nvenc, "-cq") != "22" {
		t.Errorf("NVENC: %v", nvenc)
	}
}

func TestHDRAusBildDaten(t *testing.T) {
	roh := `{"frames":[{"side_data_list":[
		{"side_data_type":"Mastering display metadata","red_x":"35400/50000","red_y":"14600/50000",
		 "green_x":"8500/50000","green_y":"39850/50000","blue_x":"6550/50000","blue_y":"2300/50000",
		 "white_point_x":"15635/50000","white_point_y":"16450/50000",
		 "min_luminance":"50/10000","max_luminance":"10000000/10000"},
		{"side_data_type":"Content light level metadata","max_content":1000,"max_average":400}]}]}`
	md, cll := hdrAusBildDaten([]byte(roh))
	if md != "G(8500,39850)B(6550,2300)R(35400,14600)WP(15635,16450)L(10000000,50)" {
		t.Errorf("master-display %q", md)
	}
	if cll != "1000,400" {
		t.Errorf("max-cll %q", cll)
	}
	if md, cll := hdrAusBildDaten([]byte(`{"frames":[{}]}`)); md != "" || cll != "" {
		t.Errorf("ohne Angaben: %q %q", md, cll)
	}
}

// Mit codec=hevc rechnet Auto-CQ mit den HEVC-Ankern, die INI behält aber
// die AV1-Werte (av1Anker).
func TestCodecWerteLassenDieAV1WerteInDerINI(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "cloudforge.ini")
	if err := os.WriteFile(pfad, []byte("codec=hevc\nankerNiedrig=20\nankerHoch=30\nhevcAnkerNiedrig=17\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e, _, err := EinstellungenLaden(pfad)
	if err != nil {
		t.Fatal(err)
	}
	if e.AnkerNiedrig != 17 || e.AnkerHoch != 26 || e.CRFMax != 34 {
		t.Errorf("HEVC-Anker erwartet: %d/%d, crfMax %d", e.AnkerNiedrig, e.AnkerHoch, e.CRFMax)
	}
	text := iniText(e)
	if !strings.Contains(text, "\nankerNiedrig=20\n") || !strings.Contains(text, "\nankerHoch=30\n") ||
		!strings.Contains(text, "\ncrfMax=44\n") || !strings.Contains(text, "\nhevcAnkerNiedrig=17\n") {
		t.Errorf("die INI muss die AV1-Werte behalten:\n%s", text)
	}
	codecWerteAnwenden(&e) // ein zweites Mal ändert nichts
	if e.av1Anker()[0] != 20 {
		t.Errorf("AV1-Wert nach zweitem Anwenden %d", e.av1Anker()[0])
	}
}

// av1nachhevc: "film.av1.mp4" wird "film.h265.mp4" im selben Ordner, und die
// Quelle selbst gilt nicht als fertiges Ergebnis.
func TestAV1NachHEVCNamen(t *testing.T) {
	ordner := t.TempDir()
	e := av1NachHEVCEinstellungen(standardWerte())
	if e.KostenDeckelProzent != 140 || e.ZielVMAF != 96 || e.ZielVMAFPerzentil != 93 || e.Codec != CodecHEVC || e.Container != ContainerMP4 {
		t.Errorf("av1nachhevc: Deckel %v, %s/%s", e.KostenDeckelProzent, e.Codec, e.Container)
	}
	quelle := filepath.Join(ordner, "film.av1.mp4")
	if err := os.WriteFile(quelle, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ZielPfadFuer(quelle, endungMP4, e); got != filepath.Join(ordner, "film.h265.mp4") {
		t.Errorf("Zielpfad %q", got)
	}
	if got := VorhandenesErgebnis(quelle, e); got != "" {
		t.Errorf("die Quelle selbst ist kein Ergebnis: %q", got)
	}
	// Ob AV1 drin ist, entscheidet der Inhalt (KandidatPruefen), nicht der Name.
	gefunden, err := VideoDateienSuchen([]string{quelle}, e)
	if err != nil || len(gefunden) != 1 {
		t.Errorf("AV1-Ergebnis muss gefunden werden: %v %v", gefunden, err)
	}
}

// Der Name zeigt nur, was drin ist — nie den Verlauf (Nutzerwunsch
// 05.12.2026), bei Umwandeln, Umpacken und av1nachhevc gleich.
func TestErgebnisNamenOhneVerlauf(t *testing.T) {
	e := standardWerte()
	for quelle, erwartet := range map[string]string{
		"film.av1.mp4":          "film.h265.mp4",
		"film.av1.h265.av1.mp4": "film.h265.mp4",
		"Film.AV1.H265.mkv":     "Film.h265.mp4",
		"Mein Film (2020).mkv":  "Mein.Film.2020.h265.mp4",
		"Mein Film AV1.mkv":     "Mein.Film.h265.mp4",
		"film.remux.h264.mp4":   "film.h265.mp4",
	} {
		if got := filepath.Base(ZielPfadFuer(filepath.Join("x", quelle), endungMP4, e)); got != erwartet {
			t.Errorf("%s: %s, erwartet %s", quelle, got, erwartet)
		}
	}
	if got := filepath.Base(UmpackPfadFuer("film.av1.h265.mkv", "h264", endungMP4, e)); got != "film.h264.mp4" {
		t.Errorf("umgepackt: %s", got)
	}
}

func TestCodecZiel(t *testing.T) {
	for _, f := range []struct{ aktuell, wunsch, erwartet string }{
		{CodecHEVC, "umschalten", CodecAV1}, {CodecAV1, "umschalten", CodecHEVC},
		{CodecAV1, "H265", CodecHEVC}, {CodecHEVC, " av1 ", CodecAV1},
	} {
		if neu, err := codecZiel(f.aktuell, f.wunsch); err != nil || neu != f.erwartet {
			t.Errorf("%s + %q: %q (%v), erwartet %q", f.aktuell, f.wunsch, neu, err, f.erwartet)
		}
	}
	if _, err := codecZiel(CodecHEVC, "vp9"); err == nil {
		t.Error("vp9 muss abgelehnt werden")
	}
}

func TestAusgabeFestlegenSchreibtBeides(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "cloudforge.ini")
	e, _, err := EinstellungenLaden(pfad)
	if err != nil {
		t.Fatal(err)
	}
	if err := AusgabeFestlegen(pfad, e, strings.NewReader("2\n2\n")); err != nil {
		t.Fatal(err)
	}
	if e, _, err = EinstellungenLaden(pfad); err != nil || e.Codec != CodecAV1 || e.Container != ContainerMKV {
		t.Errorf("nach 2/2: %s/%s (%v), erwartet av1/mkv", e.Codec, e.Container, err)
	}
	if err := AusgabeFestlegen(pfad, e, strings.NewReader("1\n\n")); err != nil {
		t.Fatal(err)
	}
	if e, _, err = EinstellungenLaden(pfad); err != nil || e.Codec != CodecHEVC || e.Container != ContainerMKV {
		t.Errorf("nach 1/leer: %s/%s (%v), erwartet hevc/mkv", e.Codec, e.Container, err)
	}
}

// Wird ein Ergebnis grösser (av1nachhevc), steht dort "+3 %", nicht "–-3 %".
func TestAenderungText(t *testing.T) {
	faelle := []struct {
		quelle, ergebnis int64
		kurz             bool
		erwartet         string
	}{
		{100, 88, true, "–12 %"},
		{100, 103, true, "+3 %"},
		{100, 88, false, "12 % kleiner"},
		{100, 103, false, "3 % groesser"},
	}
	for _, f := range faelle {
		if text := aenderungText(f.quelle, f.ergebnis, f.kurz); text != f.erwartet {
			t.Errorf("aenderungText(%d, %d, %v) = %q, erwartet %q", f.quelle, f.ergebnis, f.kurz, text, f.erwartet)
		}
	}
}

func TestGespartText(t *testing.T) {
	if text := gespartText(-4 << 20); !strings.HasSuffix(text, "mehr belegt") || strings.Contains(text, "-") {
		t.Errorf("negativ: %q", text)
	}
	if text := gespartText(4 << 20); !strings.HasSuffix(text, "gespart") {
		t.Errorf("positiv: %q", text)
	}
}
