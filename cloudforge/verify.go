// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Die Prüfkette. Erst wenn hier alles besteht, darf das Original angefasst
// werden. Lieber eine Datei zu viel als fehlgeschlagen melden, als ein
// Original wegen eines übersehenen Fehlers verlieren.

import (
	"context"
	"fmt"
	"math"
	"os/exec"
	"strings"
	"time"
)

// Wie weit die Spieldauer abweichen darf.
//
// Die Toleranz muss mitwachsen: Container runden Zeitstempel, das letzte Bild
// hat eine eigene Dauer, und beim Umpacken zwischen MP4 und MKV verschiebt
// sich der Anfang leicht. Bei einem langen Film summiert sich das auf mehrere
// Sekunden, ohne dass etwas fehlt.
//
// Gemessen am 21.09.2026: Ein 120-Sekunden-Ausschnitt kam als 121,1 Sekunden
// heraus und fiel durch die frühere feste Grenze von einer Sekunde — ein
// Fehlalarm. Ein echter Abbruch fehlt dagegen um Minuten, nicht um Sekunden.
// Diese Prüfung ist die Hauptsicherung gegen abgebrochene Encodes; die
// Vollprüfung (vollpruefung=ja) ist nur ein zusätzliches Netz.
const (
	dauerToleranzMindestensSek = 2.0
	dauerToleranzAnteil        = 0.005 // 0,5 % der Spieldauer
)

// dauerToleranzFuer liefert die erlaubte Abweichung für eine Spieldauer.
func dauerToleranzFuer(dauerSek float64) float64 {
	anteilig := dauerSek * dauerToleranzAnteil
	if anteilig < dauerToleranzMindestensSek {
		return dauerToleranzMindestensSek
	}
	return anteilig
}

// PruefErgebnis hält fest, was geprüft wurde und was dabei herauskam.
type PruefErgebnis struct {
	Bestanden bool
	Schritte  []PruefSchritt

	// BilderFehlen: Gezählt wurde, und im Ergebnis fehlen (oder stehen zu
	// viel) Bilder. Dann wird seit 0.23.1 nicht umgewandelt, sondern nur
	// verlustfrei umgepackt (verarbeiten.go) — nie bei einem Zählfehler.
	BilderFehlen bool
}

// PruefSchritt ist eine einzelne Prüfung.
type PruefSchritt struct {
	Name      string
	Bestanden bool
	Befund    string
}

// ErsterFehler liefert die Beschreibung der ersten nicht bestandenen Prüfung.
func (p PruefErgebnis) ErsterFehler() string {
	for _, s := range p.Schritte {
		if !s.Bestanden {
			return s.Name + ": " + s.Befund
		}
	}
	return ""
}

// ErgebnisPruefen geht die ganze Kette durch. lokaleQuelle und ergebnisPfad
// sind lokale Pfade; die Cloud wird hier nicht angefasst (quelle.Pfad zeigt in
// die Cloud und wird deshalb nicht gelesen). melde bekommt den Fortschritt der
// längsten Prüfung, des vollständigen Dekodierens — die läuft nur mit
// vollpruefung=ja.
func ErgebnisPruefen(ctx context.Context, quelle VideoInfo, lokaleQuelle, ergebnisPfad string, e Einstellungen, melde Rueckmeldung) PruefErgebnis {
	return kettePruefen(ctx, quelle, lokaleQuelle, ergebnisPfad, e, melde, true)
}

// UmpackErgebnisPruefen prüft ein umgepacktes Ergebnis mit derselben Kette —
// nur "kleiner geworden" entfällt: Beim verlustfreien Umpacken bleibt das
// Bild gleich gross, MKV und MP4 verwalten ihre Spuren nur etwas anders. Das
// Ergebnis darf deshalb ein wenig grösser sein (NVENCForge behält es dann
// ebenfalls).
func UmpackErgebnisPruefen(ctx context.Context, quelle VideoInfo, ergebnisPfad string, e Einstellungen, melde Rueckmeldung) PruefErgebnis {
	return kettePruefen(ctx, quelle, "", ergebnisPfad, e, melde, false)
}

// kettePruefen: Ist lokaleQuelle gesetzt (nur beim Umwandeln), wird zusätzlich
// die Bildanzahl verglichen. Beim Umpacken wird jedes Paket 1:1 kopiert, dort
// kann kein Bild verloren gehen.
func kettePruefen(ctx context.Context, quelle VideoInfo, lokaleQuelle, ergebnisPfad string, e Einstellungen, melde Rueckmeldung, mussKleinerSein bool) PruefErgebnis {
	ergebnis := PruefErgebnis{Bestanden: true}

	pruefe := func(name string, bestanden bool, befund string) {
		ergebnis.Schritte = append(ergebnis.Schritte, PruefSchritt{
			Name: name, Bestanden: bestanden, Befund: befund,
		})
		if !bestanden {
			ergebnis.Bestanden = false
		}
	}

	// 1. Überhaupt vorhanden und nicht leer?
	groesse := DateiGroesse(ergebnisPfad)
	if groesse == 0 {
		pruefe("Datei vorhanden", false, "Ergebnisdatei fehlt oder ist leer")
		return ergebnis
	}
	pruefe("Datei vorhanden", true, fmt.Sprintf("%.0f MB", float64(groesse)/1024/1024))

	// 2. Kleiner als die Quelle? Sonst war die ganze Mühe umsonst.
	if mussKleinerSein && !e.immerUmwandeln {
		kleiner := ProzentKleiner(quelle.GroesseBytes, groesse)
		if kleiner <= 0 {
			pruefe("Kleiner geworden", false,
				fmt.Sprintf("Ergebnis ist %.1f%% GROESSER als die Quelle", -kleiner))
			return ergebnis
		}
		pruefe("Kleiner geworden", true, fmt.Sprintf("%.1f%% kleiner", kleiner))
	}

	// 3. Kopfdaten lesbar, und stimmen sie mit der Quelle überein?
	neu, err := KopfdatenLesen(e.FFprobePfad, ergebnisPfad)
	if err != nil {
		pruefe("Kopfdaten lesbar", false, err.Error())
		return ergebnis
	}
	pruefe("Kopfdaten lesbar", true, neu.VideoCodec)

	// Bildformat (seit 0.24.0): umgewandelt das eingestellte, umgepackt das
	// der Quelle. H.265 in MP4 braucht die Apple-Kennung hvc1.
	mp4 := istMP4(ergebnisPfad)
	sollCodec := quelle.VideoCodec
	if mussKleinerSein {
		sollCodec = e.Codec
	}
	if !strings.EqualFold(neu.VideoCodec, sollCodec) {
		pruefe("Bildformat stimmt", false, fmt.Sprintf("erwartet %s, im Ergebnis %s", sollCodec, neu.VideoCodec))
		return ergebnis
	}
	if mp4 && neu.VideoCodec == "hevc" && neu.VideoKennung != hevcAppleKennung {
		pruefe("Bildformat stimmt", false, fmt.Sprintf("H.265 mit Kennung %q statt %q - spielt auf Apple-Geraeten nicht",
			neu.VideoKennung, hevcAppleKennung))
		return ergebnis
	}
	pruefe("Bildformat stimmt", true, neu.VideoCodec+kennungText(neu.VideoKennung, mp4))

	dauerDiff := abweichung(neu.DauerSek, quelle.DauerSek)
	erlaubt := dauerToleranzFuer(quelle.DauerSek)
	if dauerDiff > erlaubt {
		pruefe("Spieldauer stimmt", false,
			fmt.Sprintf("%.1f s Unterschied, erlaubt sind %.1f s (Quelle %.1f s, Ergebnis %.1f s)",
				dauerDiff, erlaubt, quelle.DauerSek, neu.DauerSek))
		return ergebnis
	}
	pruefe("Spieldauer stimmt", true,
		fmt.Sprintf("%.1f s Unterschied, erlaubt %.1f s", dauerDiff, erlaubt))

	// Tonspuren (seit 0.24.0): so viele, wie tonPlan vorsieht, und die erste
	// ist AAC mit höchstens zwei Kanälen (seit 0.27.0).
	sollTon := len(tonPlan(quelle.Tonspuren, mp4, e.TonSprache))
	if len(neu.Tonspuren) != sollTon {
		pruefe("Tonspuren vollstaendig", false,
			fmt.Sprintf("Quelle hat %d, erwartet %d, Ergebnis %d", len(quelle.Tonspuren), sollTon, len(neu.Tonspuren)))
		return ergebnis
	}
	if sollTon > 0 && !istStereoAAC(neu.Tonspuren[0]) {
		pruefe("Tonspuren vollstaendig", false, fmt.Sprintf("erste Tonspur ist %s mit %d Kanaelen statt AAC Stereo",
			neu.Tonspuren[0].Codec, neu.Tonspuren[0].Kanaele))
		return ergebnis
	}
	pruefe("Tonspuren vollstaendig", true, fmt.Sprintf("%d Spuren, erste AAC Stereo", len(neu.Tonspuren)))

	// Nur die Anzahl zählt: eine MP4-Textspur kommt absichtlich als SRT an.
	// In MP4 kommen Bild-Untertitel als Datei daneben (beilagen.go).
	sollUntertitel := len(untertitelPlan(quelle.UntertitelCodecs, quelle.UntertitelSprachen, quelle.UntertitelErzwungen, mp4))
	if len(neu.UntertitelCodecs) != sollUntertitel {
		pruefe("Untertitel vollstaendig", false,
			fmt.Sprintf("Quelle hat %d, erwartet %d, Ergebnis %d", len(quelle.UntertitelCodecs), sollUntertitel, len(neu.UntertitelCodecs)))
		return ergebnis
	}
	pruefe("Untertitel vollstaendig", true, fmt.Sprintf("%d Spuren", len(neu.UntertitelCodecs)))

	// Bildanzahl (seit 0.23.0): Die Spieldauer allein reicht nicht — sie ist
	// die der längsten Spur, und der Ton wird 1:1 kopiert. Fehlen Bilder im
	// Film, bleibt sie trotzdem gleich (so geschehen bis 0.22.1 bei variabler
	// Bildrate, siehe zeitbasisDerQuelle).
	if lokaleQuelle != "" {
		vorher, err := BilderZaehlen(ctx, e.FFprobePfad, lokaleQuelle)
		if err == nil {
			var nachher int
			nachher, err = BilderZaehlen(ctx, e.FFprobePfad, ergebnisPfad)
			if err == nil {
				diff, erlaubt := vorher-nachher, bilderToleranzFuer(vorher)
				if diff < 0 {
					diff = -diff
				}
				if diff > erlaubt {
					ergebnis.BilderFehlen = true
					pruefe("Bilder vollstaendig", false,
						fmt.Sprintf("Quelle %d Bilder, Ergebnis %d - %d Unterschied, erlaubt sind %d", vorher, nachher, diff, erlaubt))
					return ergebnis
				}
				pruefe("Bilder vollstaendig", true, fmt.Sprintf("%d von %d Bildern", nachher, vorher))
			}
		}
		if err != nil {
			if ctx.Err() != nil {
				pruefe("Bilder vollstaendig", false, ErrAbgebrochen.Error())
				return ergebnis
			}
			pruefe("Bilder vollstaendig", false, "Bilder nicht zaehlbar: "+err.Error())
			return ergebnis
		}
	}

	// 4. Die teuerste Prüfung: lässt sich die Datei von vorn bis hinten
	// fehlerfrei dekodieren? Sie findet seltene Schäden mitten im Bild, die
	// Größe, Spieldauer und Spuren nicht verraten. Weil sie gemessen 23-27
	// Minuten je 55-Minuten-Film kostet, läuft sie nur auf Wunsch. Ausgelassen
	// wird sie gar nicht erst als Schritt vermerkt — geprüft ist dann nichts.
	if !e.Vollpruefung {
		return ergebnis
	}
	if err := VollstaendigDekodierbar(ctx, ergebnisPfad, neu.DauerSek, e, melde); err != nil {
		pruefe("Vollstaendig abspielbar", false, err.Error())
		return ergebnis
	}
	pruefe("Vollstaendig abspielbar", true, "ohne Fehler durchgelaufen")

	return ergebnis
}

// Wie viele Bilder dürfen fehlen? Am Anfang mancher Quellen stehen Bilder,
// die sich nicht dekodieren lassen (TV-Aufnahme beginnt mitten in einer
// Bildgruppe) — die kann auch das Ergebnis nicht haben. Dafür gibt es einen
// festen Sockel; bei langen Filmen wächst die Toleranz wie die der
// Spieldauer mit (0,5 %). Der Fehler, gegen den die Prüfung schützt, war viel
// grösser: 8 bis 17 % der Bilder (zeitbasisDerQuelle).
const bilderToleranzMindestens = 100

func bilderToleranzFuer(bilder int) int {
	return max(bilderToleranzMindestens, int(math.Round(float64(bilder)*dauerToleranzAnteil)))
}

// bilderZeitlimit: Gezählt werden nur die Pakete, ohne zu dekodieren — das
// dauert auf der lokalen Platte Sekunden. Das Limit ist nur ein Netz.
const bilderZeitlimit = 15 * time.Minute

// BilderZaehlen zählt die Bilder der ersten Filmspur, ohne sie zu dekodieren.
// Pakete, die die Datei nur ausblendet (Kennzeichen D, versteckter Vorlauf
// einer geschnittenen MP4, siehe VorlaufVersteckt), zählen nicht mit: Auch
// beim Umwandeln fallen sie weg.
func BilderZaehlen(ctx context.Context, ffprobePfad, pfad string) (int, error) {
	ctx, abbrechen := context.WithTimeout(ctx, bilderZeitlimit)
	defer abbrechen()
	befehl := exec.CommandContext(ctx, ffprobePfad,
		"-v", "error",
		"-select_streams", ersteFilmspurAuswahl,
		"-show_entries", "packet=flags",
		"-of", "csv=p=0",
		pfad,
	)
	ausgabe, err := befehl.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe fehlgeschlagen: %w", fehlerText(err))
	}
	return bilderInFlags(string(ausgabe)), nil
}

// bilderInFlags zählt die Pakete ohne Kennzeichen D (siehe vorlaufInFlags).
func bilderInFlags(ausgabe string) int {
	anzahl := 0
	for _, zeile := range strings.Split(ausgabe, "\n") {
		zeile = strings.TrimSpace(zeile)
		if zeile != "" && !strings.Contains(zeile, "D") {
			anzahl++
		}
	}
	return anzahl
}

// VollstaendigDekodierbar liest die Datei einmal komplett durch und meldet
// jeden Fehler, den ffmpeg dabei findet.
//
// Gemessen am 23.09.2026 auf dem VPS: 2,0- bis 2,4-fache Echtzeit bei nur
// gut zwei belegten Kernen. Aufgerufen wird sie nur mit vollpruefung=ja.
func VollstaendigDekodierbar(ctx context.Context, pfad string, dauerSek float64, e Einstellungen, melde Rueckmeldung) error {
	args := []string{"-nostdin", "-xerror", "-i", pfad, "-f", "null", "-"}

	meldungen, err := ffmpegLaufen(ctx, e.FFmpegPfad, args, dauerSek, melde)
	if err != nil {
		if err == ErrAbgebrochen {
			return err
		}
		return fmt.Errorf("Dekodieren gescheitert: %w", err)
	}

	// -xerror bricht bei schweren Fehlern ab; leichtere landen nur als Text
	// in der Ausgabe. Auch die sind hier ein Grund zum Misstrauen.
	if meldung := strings.TrimSpace(meldungen); meldung != "" {
		return fmt.Errorf("Fehler beim Dekodieren: %s", letzteZeilen(meldung, 2))
	}
	return nil
}

func kennungText(kennung string, mp4 bool) string {
	if !mp4 || kennung == "" {
		return ""
	}
	return " (" + kennung + ")"
}
