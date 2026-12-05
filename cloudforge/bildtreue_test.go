// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Tests zu 0.23.0: keine verlorenen Bilder bei variabler Bildrate, die
// Bildanzahl in der Prüfkette, Halbbilder und Dolby Vision.

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestEncodeArgumenteZeitbasisDerQuelle(t *testing.T) {
	e := standardWerte()
	for _, ziel := range []string{"z.mkv", "z.mp4"} {
		umwandeln := EncodeArgumente(EncodeAuftrag{Quelle: "q.mkv", Ziel: ziel, CRF: 30}, e)
		if wertNach(umwandeln, "-enc_time_base:v") != zeitbasisDerQuelle {
			t.Errorf("%s: beim Umwandeln fehlt die Zeitbasis der Quelle: %v", ziel, umwandeln)
		}
		umpacken := EncodeArgumente(EncodeAuftrag{Quelle: "q.mkv", Ziel: ziel, Umpacken: true}, e)
		if slices.Contains(umpacken, "-enc_time_base:v") {
			t.Errorf("%s: beim Umpacken wird nicht kodiert: %v", ziel, umpacken)
		}
	}
}

func TestBilderInFlags(t *testing.T) {
	if n := bilderInFlags("K__\n___\nKD_\n__D\n___\n\n"); n != 3 {
		t.Errorf("3 Bilder erwartet (ohne D), bekommen %d", n)
	}
	if n := bilderInFlags(""); n != 0 {
		t.Errorf("leer: %d", n)
	}
}

func TestBilderToleranz(t *testing.T) {
	faelle := []struct{ bilder, erlaubt int }{
		{600, 100},    // kurzer Clip: der Sockel
		{180000, 900}, // 2 h mit 25 Bildern/s: 0,5 %
		{1800, 100},   // der Fehler vom 04.12.2026 (299 fehlten) faellt auf
		{0, 100},
	}
	for _, f := range faelle {
		if bekommen := bilderToleranzFuer(f.bilder); bekommen != f.erlaubt {
			t.Errorf("%d Bilder: %d erlaubt erwartet, bekommen %d", f.bilder, f.erlaubt, bekommen)
		}
	}
}

func TestHalbbilderUndDolbyVisionAusProbe(t *testing.T) {
	roh := `{"streams":[{"index":0,"codec_type":"video","codec_name":"hevc","width":3840,"height":2160,
		"avg_frame_rate":"24000/1001","field_order":"progressive",
		"side_data_list":[{"side_data_type":"DOVI configuration record","dv_version_major":1,"dv_profile":5,"dv_level":6}]}],
		"format":{"duration":"100.0","size":"1000000"}}`
	var probe probeAusgabe
	if err := json.Unmarshal([]byte(roh), &probe); err != nil {
		t.Fatal(err)
	}
	info, err := ausProbe("film.mkv", probe)
	if err != nil {
		t.Fatal(err)
	}
	if !info.DolbyVision || info.DolbyVisionProfil != 5 || info.Halbbilder {
		t.Errorf("Dolby Vision Profil 5, progressiv erwartet: %+v", info)
	}

	for wert, erwartet := range map[string]bool{"tt": true, "bb": true, "tb": true, "bt": true,
		"progressive": false, "unknown": false, "": false} {
		if halbbilderLaut(wert) != erwartet {
			t.Errorf("field_order %q: Halbbilder %v erwartet", wert, erwartet)
		}
	}
	if dv, _ := dolbyVisionLaut([]probeSeitendaten{{Typ: "Mastering display metadata"}}); dv {
		t.Error("HDR10-Seitendaten sind kein Dolby Vision")
	}
}

// Der echte Fall vom 04.12.2026 mit ffmpeg: ein Handyvideo mit 30 fps und
// einem 60-fps-Abschnitt. Bis 0.22.1 kamen 1501 statt 1800 Bilder heraus, die
// Prüfkette sah nichts. Jetzt müssen alle Bilder ankommen, und eine Prüfung
// gegen eine Quelle mit mehr Bildern muss durchfallen.
func TestVariableBildrateBehaeltAlleBilder(t *testing.T) {
	ffmpeg := os.Getenv("CLOUDFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("CLOUDFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("CLOUDFORGE_TEST_FFMPEG und CLOUDFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "handy.mp4")
	erzeugen := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size=320x240:rate=60:duration=8",
		"-f", "lavfi", "-i", "sine=duration=8",
		"-vf", "setpts='if(lt(N,60),N/30,if(lt(N,300),2+(N-60)/60,6+(N-300)/30))/TB'",
		"-fps_mode", "passthrough", "-video_track_timescale", "600",
		"-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac", quelle)
	if ausgabe, err := erzeugen.CombinedOutput(); err != nil {
		t.Fatalf("Testvideo nicht erzeugbar: %v (%s)", err, ausgabe)
	}
	e := standardWerte()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.Preset = 12
	info, err := KopfdatenLesen(ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	vorher, err := BilderZaehlen(ctx, ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}

	// Beide Codecs (seit 0.24.0); x265 kennt CRF nur bis 51.
	for _, fall := range []struct {
		codec, endung string
		crf           int
	}{{CodecAV1, endungMKV, 55}, {CodecAV1, endungMP4, 55}, {CodecHEVC, endungMKV, 40}, {CodecHEVC, endungMP4, 40}} {
		e.Codec = fall.codec
		endung := fall.codec + fall.endung
		ergebnis := filepath.Join(ordner, "ergebnis-"+fall.codec+fall.endung)
		auftrag := EncodeAuftrag{Quelle: quelle, Ziel: ergebnis, CRF: fall.crf}
		if err := Kodieren(ctx, auftrag, e, info.DauerSek, nil); err != nil {
			t.Fatalf("%s: %v", endung, err)
		}
		nachher, err := BilderZaehlen(ctx, ffprobe, ergebnis)
		if err != nil {
			t.Fatal(err)
		}
		if nachher != vorher {
			t.Errorf("%s: %d von %d Bildern angekommen", endung, nachher, vorher)
		}
		info.GroesseBytes = DateiGroesse(ergebnis) * 2 // "kleiner geworden" soll bestehen
		if p := ErgebnisPruefen(ctx, info, quelle, ergebnis, e, nil); !p.Bestanden || p.BilderFehlen {
			t.Errorf("%s: Pruefkette gescheitert: %s", endung, p.ErsterFehler())
		}
	}

	// Gegenprobe wie der echte Fehler: Im 60-fps-Abschnitt fehlt jedes zweite
	// Bild, die Spieldauer bleibt gleich — die Kette muss durchfallen.
	halb := filepath.Join(ordner, "halb.mkv")
	kuerzen := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error", "-i", quelle,
		"-map", "0:v", "-map", "0:a", "-c:a", "copy", "-c:v", "libx265", "-preset", "ultrafast",
		"-x265-params", "log-level=error",
		"-vf", "select='not(between(n,60,299)*mod(n,2))'", "-fps_mode", "passthrough", halb)
	if ausgabe, err := kuerzen.CombinedOutput(); err != nil {
		t.Fatalf("gekuerztes Video nicht erzeugbar: %v (%s)", err, ausgabe)
	}
	info.GroesseBytes = DateiGroesse(halb) * 2
	p := ErgebnisPruefen(ctx, info, quelle, halb, e, nil)
	if p.Bestanden || !p.BilderFehlen || p.ErsterFehler()[:len("Bilder vollstaendig")] != "Bilder vollstaendig" {
		t.Errorf("fehlende Bilder muessen auffallen: %v / %s", p.Bestanden, p.ErsterFehler())
	}
}
