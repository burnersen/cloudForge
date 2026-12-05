// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Die Tabelle aus entscheidung.go, mit H.265 und mit AV1 als Ziel.
func TestBildWeg(t *testing.T) {
	faelle := []struct {
		ziel, quelle string
		dolbyVision  bool
		erwartet     bildEntscheidung
	}{
		{CodecHEVC, "hevc", false, bildBleibt},
		{CodecHEVC, "hevc", true, bildPruefen}, // Dolby Vision wird HDR10
		{CodecHEVC, "h264", false, bildPruefen},
		{CodecHEVC, "av1", false, bildImmerUmwandeln},
		{CodecHEVC, "mpeg2video", false, bildImmerUmwandeln},
		{CodecHEVC, "vc1", false, bildImmerUmwandeln},
		{CodecAV1, "av1", false, bildBleibt},
		{CodecAV1, "hevc", false, bildPruefen},
		{CodecAV1, "h264", false, bildPruefen},
		{CodecAV1, "mpeg4", false, bildImmerUmwandeln},
	}
	for _, f := range faelle {
		e := standardWerte()
		e.Codec = f.ziel
		info := VideoInfo{VideoCodec: f.quelle, Breite: 1920, Hoehe: 1080, DolbyVision: f.dolbyVision}
		if bekommen := bildWeg(info, e); bekommen != f.erwartet {
			t.Errorf("Ziel %s, Quelle %s (DV %v): %d erwartet, bekommen %d", f.ziel, f.quelle, f.dolbyVision, f.erwartet, bekommen)
		}
	}
	// Soll verkleinert werden, muss auch ein H.265 neu gerechnet werden.
	e := standardWerte()
	e.MaxAufloesung = 1080
	if bekommen := bildWeg(VideoInfo{VideoCodec: "hevc", Breite: 3840, Hoehe: 2160}, e); bekommen != bildPruefen {
		t.Errorf("4K-H.265 mit maxAufloesung=1080: bildPruefen erwartet, bekommen %d", bekommen)
	}
}

func TestBehaelterPasst(t *testing.T) {
	aac := []Tonspur{{Codec: "aac", Kanaele: 2}}
	faelle := []struct {
		name      string
		container string
		info      VideoInfo
		erwartet  bool
	}{
		{"H.265 MP4 hvc1 AAC", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1", Tonspuren: aac}, true},
		{"H.265 MP4 hev1", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hev1", Tonspuren: aac}, false},
		{"H.265 MP4 nur AC-3", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1", Tonspuren: []Tonspur{{Codec: "ac3", Kanaele: 6}}}, false},
		{"H.265 MP4 ohne Ton", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1"}, true},
		{"H.265 MKV", ContainerMP4, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: aac}, false},
		{"H.265 MKV mit DTS dahinter", ContainerMP4, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: append(aac, Tonspur{Codec: "dts"})}, true},
		{"H.265 MKV nur DTS", ContainerMP4, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: []Tonspur{{Codec: "dts", Kanaele: 6}}}, false},
		{"H.264 MP4 AAC", ContainerMP4, VideoInfo{Pfad: "a.MP4", VideoCodec: "h264", Tonspuren: aac}, true},
		{"H.264 AVI", ContainerMP4, VideoInfo{Pfad: "a.avi", VideoCodec: "h264", Tonspuren: aac}, false},
		{"MKV eingestellt, MKV da", ContainerMKV, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: aac}, true},
		{"MKV eingestellt, MP4 da", ContainerMKV, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1", Tonspuren: aac}, false},
	}
	for _, f := range faelle {
		e := standardWerte()
		e.Container = f.container
		if bekommen := behaelterPasst(f.info, e); bekommen != f.erwartet {
			t.Errorf("%s: %v erwartet", f.name, f.erwartet)
		}
	}
}

func TestH264KennungSetzen(t *testing.T) {
	ordner := t.TempDir()
	pfad := func(name string) string { return filepath.Join(ordner, name) }
	for _, name := range []string{"film.mp4", "serie.H264.mp4", "alt.AV1.mkv"} {
		dateiAnlegen(t, pfad(name))
	}
	if neu, err := h264KennungSetzen(pfad("film.mp4")); err != nil || neu != pfad("film.h264.mp4") {
		t.Errorf("film.mp4: %s (%v)", neu, err)
	}
	if neu, err := h264KennungSetzen(pfad("serie.H264.mp4")); err != nil || neu != pfad("serie.H264.mp4") {
		t.Errorf("schon gekennzeichnet: %s (%v)", neu, err)
	}
	if neu, err := h264KennungSetzen(pfad("alt.AV1.mkv")); err != nil || neu != pfad("alt.h264.mkv") {
		t.Errorf("falsche Kennung muss dem Inhalt weichen: %s (%v)", neu, err)
	}
	// Ist der Name schon vergeben, bleibt alles, wie es ist.
	dateiAnlegen(t, pfad("film.av1.mp4"))
	if neu, err := h264KennungSetzen(pfad("film.av1.mp4")); err == nil || neu != pfad("film.av1.mp4") {
		t.Errorf("belegter Name: %s (%v)", neu, err)
	}
	if DateiGroesse(pfad("film.h264.mp4")) == 0 || DateiGroesse(pfad("film.av1.mp4")) == 0 {
		t.Error("eine Datei ist verschwunden")
	}
}

// Jeder Fall der Tabelle mit echten Dateien, durch den ganzen Ablauf einer
// Datei. Gemessen wird dabei nie: Was hier liegt, ist entweder fertig, wird
// nur umgepackt oder ist zu kurz. Dauert Sekunden.
func TestEntscheidungMitEchtemFFmpeg(t *testing.T) {
	ffmpeg := os.Getenv("CLOUDFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("CLOUDFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("CLOUDFORGE_TEST_FFMPEG und CLOUDFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ctx := context.Background()
	ordner := t.TempDir()
	e := standardWerte()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.ArbeitsOrdner = filepath.Join(ordner, "arbeit")
	e.PlatzReserveGB = 0
	if err := os.MkdirAll(e.ArbeitsOrdner, 0o755); err != nil {
		t.Fatal(err)
	}
	pfad := func(name string) string { return filepath.Join(ordner, name) }
	erzeugen := func(name, groesse string, sek string, argumente ...string) string {
		befehl := exec.Command(ffmpeg, append([]string{"-nostdin", "-loglevel", "error", "-y",
			"-f", "lavfi", "-i", "testsrc2=size=" + groesse + ":rate=25:duration=" + sek,
			"-f", "lavfi", "-i", "sine=duration=" + sek}, append(argumente, "-shortest", pfad(name))...)...)
		if aus, err := befehl.CombinedOutput(); err != nil {
			t.Fatalf("%s nicht erzeugbar: %v (%s)", name, err, aus)
		}
		return pfad(name)
	}
	x265 := []string{"-c:v", "libx265", "-preset", "ultrafast", "-x265-params", "log-level=error"}
	mit := func(a []string, b ...string) []string { return append(append([]string{}, a...), b...) }

	fertigMP4 := erzeugen("fertig.mp4", "1280x720", "3", mit(x265, "-tag:v", "hvc1", "-c:a", "aac")...)
	hevcMKV := erzeugen("serie.mkv", "1280x720", "3", mit(x265, "-c:a", "aac")...)
	hev1 := erzeugen("hev1.mp4", "1280x720", "3", mit(x265, "-tag:v", "hev1", "-c:a", "aac")...)
	kleinH264 := erzeugen("klein.av1.mp4", "720x540", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	geprueft := erzeugen("geprueft.h264.mkv", "1280x720", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	nurOpus := erzeugen("opus.mkv", "1280x720", "3", mit(x265, "-c:a", "libopus")...)
	aacUndOpus := erzeugen("zweiton.mkv", "1280x720", "3", mit(x265, "-map", "0", "-map", "1", "-map", "1",
		"-c:a:0", "aac", "-c:a:1", "libopus")...)
	mpeg2Lang := erzeugen("dvd.mpg", "1280x720", "31", "-c:v", "mpeg2video", "-q:v", "20", "-c:a", "mp2")

	a := &Ablauf{Einstellungen: e, Anzeige: NeueAnzeige()}
	faelle := []struct {
		name, quelle string
		status       string
		danach       string // wo das Ergebnis liegt ("" = keins)
		original     string // wo das Original danach liegt
	}{
		{"H.265 in MP4: fertig", fertigMP4, StatusUebersprungen, "", fertigMP4},
		{"H.265 in MKV: umpacken", hevcMKV, StatusUmgepackt, pfad("output/serie.h265.mp4"), pfad("originals/serie.mkv")},
		{"H.265 als hev1: Kennung richten", hev1, StatusUmgepackt, pfad("output/hev1.h265.mp4"), pfad("originals/hev1.mp4")},
		{"H.264 unter 720p in MP4: bleibt, Name zeigt H.264", kleinH264, StatusUebersprungen, "", pfad("klein.h264.mp4")},
		{"H.264 schon geprueft, MKV: umpacken", geprueft, StatusUmgepackt, pfad("output/geprueft.h264.mp4"), pfad("originals/geprueft.h264.mkv")},
		{"Opus allein: MKV mit AAC vorn", nurOpus, StatusUmgepackt, pfad("output/opus.h265.mkv"), pfad("originals/opus.mkv")},
		{"AAC vorn, Opus dahinter: bleibt MKV", aacUndOpus, StatusUebersprungen, "", aacUndOpus},
	}
	for _, f := range faelle {
		ergebnis := a.EineDatei(ctx, f.quelle)
		if ergebnis.Eintrag.Status != f.status {
			t.Errorf("%s: Status %q (%s), erwartet %q", f.name, ergebnis.Eintrag.Status, ergebnis.Eintrag.Meldung, f.status)
			continue
		}
		if f.danach != "" && DateiGroesse(f.danach) == 0 {
			t.Errorf("%s: Ergebnis %s fehlt (%s)", f.name, f.danach, ergebnis.Eintrag.Meldung)
		}
		if DateiGroesse(f.original) == 0 {
			t.Errorf("%s: Original nicht unter %s (%s)", f.name, f.original, ergebnis.Eintrag.Meldung)
		}
	}

	pruefen := func(datei, erwartet string) {
		t.Helper()
		info, err := KopfdatenLesen(ffprobe, datei)
		if err != nil {
			t.Errorf("%s: %v", datei, err)
			return
		}
		var ton []string
		for _, spur := range info.Tonspuren {
			ton = append(ton, spur.Codec)
		}
		if bekommen := info.VideoCodec + "/" + info.VideoKennung + "/" + strings.Join(ton, ","); bekommen != erwartet {
			t.Errorf("%s: %s, erwartet %s", filepath.Base(datei), bekommen, erwartet)
		}
	}
	pruefen(pfad("output/serie.h265.mp4"), "hevc/hvc1/aac")
	pruefen(pfad("output/hev1.h265.mp4"), "hevc/hvc1/aac")
	pruefen(pfad("output/opus.h265.mkv"), "hevc/[0][0][0][0]/aac,opus") // MKV kennt keine Kennung

	// H.264 in MP4, das sich nach der Messung nicht lohnt: bleibt liegen und
	// heisst danach .h264.mp4 — beim nächsten Mal wird nicht mehr gemessen.
	lohntNicht := erzeugen("lohnt-nicht.mp4", "1280x720", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	lohntInfo, err := KopfdatenLesen(ffprobe, lohntNicht)
	if err != nil {
		t.Fatal(err)
	}
	behalten := a.bildBehalten(ctx, umpackAuftrag{quellPfad: lohntNicht, info: lohntInfo,
		grund: "lohnt nicht umzuwandeln: Test", beginn: time.Now()})
	if behalten.Eintrag.Status != StatusUebersprungen || DateiGroesse(pfad("lohnt-nicht.h264.mp4")) == 0 {
		t.Errorf("lohnt nicht: %q (%s), erwartet liegen lassen als lohnt-nicht.h264.mp4",
			behalten.Eintrag.Status, behalten.Eintrag.Meldung)
	}
	if k := KandidatPruefen(pfad("lohnt-nicht.h264.mp4"), e); k.Grund != SchonGeprueft || !k.LiegtRichtig {
		t.Errorf("zweites Mal: SchonGeprueft erwartet, bekommen %q", k.Grund)
	}

	// Weder H.265 noch H.264: wird immer umgewandelt, ohne Mindestersparnis.
	if k := KandidatPruefen(mpeg2Lang, e); !k.Lohnt() || !k.ImmerUmwandeln {
		t.Errorf("MPEG-2: immer umwandeln erwartet, bekommen %q", k.Grund)
	}
	// Ein zweites Mal hineingezogen, ist alles in Sekunden erledigt.
	for _, datei := range []string{pfad("output/serie.h265.mp4"), pfad("klein.h264.mp4"), fertigMP4} {
		if k := KandidatPruefen(datei, e); !k.NurUmpacken() || !k.LiegtRichtig {
			t.Errorf("%s: muss fertig sein, bekommen %q", filepath.Base(datei), k.Grund)
		}
	}
}
