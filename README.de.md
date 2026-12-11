<div align="center">

# ☁️ CloudForge

[English](README.md) · **Deutsch**

### Videos aus der Cloud platzsparend nach H.265 oder AV1 umwandeln – auf einem Linux-Server, ganz ohne Grafikkarte.

**Videos auf ein Schreibtisch-Symbol ziehen – CloudForge misst die Qualität, wandelt um, prüft das Ergebnis und legt es ordentlich ab.**
Das Original wird erst angefasst, wenn das Ergebnis fertig, geprüft und sicher in der Cloud liegt.

*⚙️ Das Linux-Gegenstück zu [NVENCForge](https://github.com/burnersen/NVENCForge): gleiche Idee, gleiche Ordner-Logik, gleiche Art von Einstellungsdatei – nur rechnet hier der Prozessor mit x265 oder SVT-AV1 statt der Grafikkarte mit NVENC.*

[![CI](https://github.com/burnersen/cloudForge/actions/workflows/ci.yml/badge.svg)](https://github.com/burnersen/cloudForge/actions/workflows/ci.yml)
[![Linux x86_64 | ARM64](https://img.shields.io/badge/Linux-x86__64%20%7C%20ARM64-FCC624?logo=linux&logoColor=black)](#-voraussetzungen)
[![H.265 und AV1](https://img.shields.io/badge/H.265%20%7C%20AV1-x265%20%7C%20SVT--AV1-6E4C9E)](#-so-arbeitet-cloudforge)
[![Erprobt mit pCloud Drive](https://img.shields.io/badge/Cloud-pCloud%20Drive-17BED0)](#-voraussetzungen)
[![Geschrieben in Go](https://img.shields.io/badge/Geschrieben%20in-Go-00ADD8?logo=go)](#-selbst-bauen)
[![Lizenz: GPLv3](https://img.shields.io/badge/Lizenz-GPLv3-blue)](#-lizenz)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Unterst%C3%BCtzen-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Neueste Fassung herunterladen](https://github.com/burnersen/cloudForge/releases/latest)** · **[📖 Ausführliche Anleitung](CloudForge-Installer/ANLEITUNG.txt)** · **[🌐 Webseite](https://tech.burnersen.de/tools/cloudforge/)** · **[☕ Kaffee spendieren](https://ko-fi.com/burnersen)**

<sub>🇬🇧 In English: [tech.burnersen.de/en/tools/cloudforge-en](https://tech.burnersen.de/en/tools/cloudforge-en/)</sub>

*Kostenlos für alle, privat wie beruflich – freie Software unter der [GPLv3](#-lizenz), Quelltext offen.*

</div>

> 💜 **Nutzt du CloudForge und es gefällt dir?** Ein ⭐ auf GitHub ist die einfachste Art, mir das zu sagen, und es bringt mehr, als man denkt: Sterne sind der sichtbare Beweis, dass ein Projekt gute Arbeit leistet, und darüber finden andere kleine Projekte wie dieses überhaupt erst Leute. Oder [erzähl mir, wofür du es nutzt](https://github.com/burnersen/cloudForge/issues/new), ich lese jede Nachricht. Danke, dass du da bist!

---

**📑 Inhalt**

- [Was CloudForge macht](#-was-cloudforge-macht)
- [So arbeitet CloudForge](#-so-arbeitet-cloudforge)
- [Voraussetzungen](#-voraussetzungen)
- [Einrichten](#-einrichten)
- [Benutzen](#-benutzen)
- [Einstellungen](#-einstellungen)
- [Sicherheit für deine Originale](#-sicherheit-für-deine-originale)
- [Selbst bauen](#-selbst-bauen)
- [Aufbau des Quelltexts](#-aufbau-des-quelltexts)
- [Lizenz](#-lizenz)

---

> ⚠️ **Vorher lesen:** CloudForge ist kostenlose Hobby-Software ohne jede Gewähr, die Nutzung erfolgt auf eigene Gefahr. Umwandeln kostet immer etwas Qualität: von allem, was unersetzlich ist, vorher eine unabhängige Sicherung machen. Mehr im Haftungsausschluss am Ende.

## ✨ Was CloudForge macht

CloudForge ist für große Video-Sammlungen in einem Cloud-Speicher gedacht, der auf einem Linux-Server als Ordner eingebunden ist (gebaut und erprobt mit **pCloud Drive**). Es wandelt die Videos in das platzsparende Format **H.265** (HEVC, ab Werk) oder **AV1** um und misst dabei für jede Datei selbst nach, wie stark es komprimieren darf, damit das Bild gut bleibt. Das Ergebnis ist meistens nur noch halb so groß oder kleiner.

Bedient wird es ohne Terminal: Dateien oder ganze Ordner mit der Maus auf ein Schreibtisch-Symbol ziehen, fertig.

- **Auto-CQ mit VMAF** – an mehreren Stellen jedes Films wird probeweise umgewandelt und mit dem Original verglichen. Gewählt wird die kleinste Datei, die das Qualitätsziel noch hält. Videos unter 1080p werden dafür auf 1080p vergrößert gemessen – so, wie sie im Vollbild aussehen.
- **H.265 oder AV1** – ab Werk H.265: das spielen Apple TV 4K, iPhone, Mac, Infuse und AirPlay ohne Umweg. AV1 wird bei gleicher Qualität etwa 10 % kleiner und schneller berechnet (gemessen an einem 1080p-Testclip), spielt aber längst nicht überall (das Apple TV 4K etwa zeigt dann nur Ton). Umgeschaltet wird mit einem Klick, siehe [Benutzen](#-benutzen).
- **AV1 nachträglich nach H.265** – AV1-Videos, die du aufs Symbol ziehst, werden immer H.265, ohne Lücke: auch kurze Clips, Halbbilder und AV1-Dateien in einem `output`-Ordner. Dabei gilt ein strengeres Qualitätsziel (VMAF 96, Perzentil 93), und das Bild wird höchstens 40 % größer als das AV1 (einstellbar). Der Befehl `av1nachhevc` macht das für einen ganzen Ordner an Ort und Stelle. Mit `codec=av1` geht es andersherum: H.265 wird dann immer AV1. Gemessen an einem schlanken 1080p-AV1-Testclip (1,9 Mbit/s): 30 % größer ergibt VMAF-Mittel 95,7 gegen das AV1, 62 % größer 96,6; fettere AV1 werden oft kaum größer.
- **Einfach reinziehen, der Inhalt entscheidet** – ein kurzer Blick mit ffprobe (Sekunden) entscheidet, was passiert, der Dateiname zählt nicht. Was schon passt, wird nicht angefasst, siehe [So arbeitet CloudForge](#-so-arbeitet-cloudforge).
- **Lohnt sich nicht? Dann nur umpacken** – ist eine Datei schon im Zielformat, H.264 unter 720p, aus Halbbildern (interlaced, etwa 1080i aus TV-Aufnahmen), schon sehr schlank oder würde sie kaum kleiner, bleibt das Bild bitgleich. Liegt sie auch schon im richtigen Behälter, passiert gar nichts.
- **Dolby Vision wird HDR10** – Profil 7 und 8 haben eine HDR10-Grundschicht, daraus wird ein HDR10-Video (mit Zeile im Protokoll). Profil 5 hat keine, solche Dateien überspringt CloudForge ganz, das Original bleibt, wie es ist.
- **MP4 oder MKV** – ab Werk MP4, das iPhone und andere Apple-Geräte ohne Zusatz-App abspielen (H.265 mit der Kennung `hvc1`, die Apple verlangt); auf Knopfdruck MKV. Ton: vorn AAC Stereo als Standardspur (aus Surround dialogfreundlich gemischt), bei Surround danach AAC 5.1, dann alle Originalspuren; beide AAC-Spuren entstehen aus der deutschen Spur (`tonSprache`), sonst aus der ersten. Seit 0.27.0 wird alles MP4: DTS-, TrueHD-, Opus- und FLAC-Ton ist dort nur als AAC da, Bild-Untertitel (PGS, VobSub) kommen als Datei daneben (`Film.h265.ger.sup`, Infuse und VLC laden sie), Schriften entfallen. Untertitel schalten sich nie von selbst ein, außer erzwungene. Schon fertige MKV macht der Befehl `mkv2mp4` nachträglich zu MP4, das Bild bleibt dabei bitgleich.
- **Prüfkette** – Größe, Spieldauer, Bildanzahl, Ton- und Untertitelspuren werden mit dem Original verglichen; auf Wunsch wird jedes Ergebnis komplett durchgelesen.
- **Abbrechen ist vorgesehen**: Fenster zu oder Strg+C, Halbfertiges wird weggeräumt, das Original fasst CloudForge dabei nicht an, Fertiges bleibt fertig.
- **Nächste Datei vorab holen** – während ein Film umgewandelt wird, kommt der nächste schon aus der Cloud (spart etwa 3 Minuten je Film).
- **Übersicht wie bei NVENCForge** – Fortschritt, Tempo, Restzeit und erwartete Größe; die Zeitschätzung lernt aus den letzten Filmen.
- **Automatik und Zeitplan** – einen festen Ordner abarbeiten, auf Wunsch alle 30 Minuten von selbst, ganz ohne Fenster.
- **Bilanz und Protokoll** – was dieser Lauf und alle Läufe zusammen gespart haben; ein Protokoll je Tag.
- **Du hast Vorrang** – ffmpeg rechnet und liest nur, wenn sonst niemand etwas braucht, auch gegenüber einer RDP- oder SSH-Sitzung. Arbeitest du am Rechner, tritt CloudForge zurück (gemessen: unter 5 % statt fast alle Kerne); machst du nichts, rechnet es mit voller Kraft. Ganz ohne root.

## 🔄 So arbeitet CloudForge

Zuerst entscheidet ein kurzer Blick auf den Inhalt, was mit einer Datei passiert (mit `codec=hevc` und `container=mp4`, wie ab Werk):

| Drin ist | Was passiert |
|---|---|
| H.265 in MP4 (mit `hvc1` und AAC Stereo vorn) | nichts, ist fertig und bleibt liegen |
| H.265 sonst | nur umpacken: richtiger Behälter, Kennung `hvc1`, AAC Stereo vorn (bei Surround dazu AAC 5.1) |
| H.264 | umwandeln, wenn es mindestens `mindestErsparnisProzent` kleiner wird; sonst bleibt das Bild, eine MKV wird umgepackt, eine MP4 bleibt liegen und heißt danach `NAME.h264.mp4`, damit sie beim nächsten Mal nicht wieder gemessen wird |
| AV1 | immer nach H.265 umwandeln, mit strengeren Zielen (`wechselZielVMAF`, `wechselZielVMAFPerzentil`) und höchstens `wechselMaxProzent` (140 %) des alten Bildes |
| alles andere (MPEG-2, VC-1, XviD …) | immer umwandeln, auch ohne Ersparnis |

Mit `codec=av1` gilt dasselbe mit AV1 als Ziel, und H.265 wird dann immer AV1, genau dafür ist der Umschalter da. Clips unter 30 Sekunden sind zu kurz zum Messen; sie werden mit festem, sicherem CRF umgewandelt (H.265: 18, etwa VMAF 97,5). Würden beim Umwandeln von AV1 nach H.265 (oder zurück) Bilder fehlen, bleibt das Original unangetastet und wird beim nächsten Lauf erneut versucht. Ziehst du den `output`-Ordner selbst hinein, entscheidet auch dort der Inhalt, und die Ergebnisse bleiben darin. Mit `container=mp4` wird seit 0.27.0 jede Datei MP4; MKV bleibt nur, was ohne Umwandeln ein Bildformat hätte, das in MP4 nicht spielt (etwa MPEG-2 aus Halbbildern).

Jede Datei, die umgewandelt wird, durchläuft fünf Schritte:

| Schritt | Was passiert |
|---|---|
| **1. Datei holen** | Kopie aus dem Cloud-Ordner auf die lokale Platte. Auf dem Cloud-Ordner selbst wird nie gerechnet. Kommt dabei 10 Minuten lang kein einziges Byte an (Cloud hängt), gibt CloudForge diese Datei auf und macht mit der nächsten weiter, statt ewig zu warten. |
| **2. Qualität messen** | Kurze Stücke an 5 Stellen des Films werden probeweise umgewandelt und per **VMAF** (ein Maß für die Bildqualität, 100 = wie das Original) verglichen. Gewählt wird der höchste **CRF** (Kompressionsstufe), der das Ziel mindestens hält – ab Werk ein 5-%-Perzentil von 92 (95 % der gemessenen Bilder erreichen mindestens VMAF 92) und zugleich ein Mittelwert von mindestens 95. Danach steht auch fest, wie groß das Ergebnis etwa wird; spart es zu wenig, wird die Datei nur umgepackt. Liegt die Vorhersage knapp an der Schwelle, prüft eine Größenprobe an 20 Stellen über den ganzen Film nach, bevor umgewandelt wird. |
| **3. Umwandeln** | H.265 mit x265 (ab Werk preset `superfast`, Main10) oder AV1 mit SVT-AV1 (preset 9), jeweils 10 Bit gegen Streifen in Farbverläufen, ein Schlüsselbild alle 2 Sekunden (zum Spulen und Streamen). HDR10 behält seine Farbangaben samt Mastering-Display und MaxCLL. Ton: vorn AAC Stereo (192 kbit/s, Standardspur), bei Surround AAC 5.1 (448 kbit/s), dahinter die Originale. Textuntertitel kommen in MP4 als `mov_text` mit dreistelligem Sprachcode, Bild-Untertitel wie PGS oder VobSub als Datei daneben (`.sup`, `.mks`), Ton, den MP4 nicht aufnimmt, als AAC; das Protokoll nennt es. In MKV bleiben Untertitel, Kapitel und Anhänge erhalten. Auf Wunsch wird dabei verkleinert (`maxAufloesung`, etwa 4K auf 1080p). |
| **4. Prüfen** | Das Ergebnis wird gegen das Original geprüft: Größe, Spieldauer, Anzahl der Bilder, Bildformat (bei H.265 in MP4 auch die Kennung `hvc1`), alle Spuren. |
| **5. Ergebnis ablegen** | Hochladen unter einem Zwischennamen – unter seinem richtigen Namen erscheint das Ergebnis erst, wenn es vollständig da ist. Erst dann wandert das Original nach `originals/`. |

Danach sieht der Ordner so aus:

```text
Daten/
├── output/
│   └── Film.h265.mp4     das neue, kleine Video
└── originals/
    └── Film.mp4          dein Original, unverändert
```

Der Name sagt, was drin ist: `Film.h265.mp4`, mit AV1 `Film.av1.mp4`, mit MKV `.mkv` am Ende. Nur umgepackte Dateien heißen nach ihrem Bildformat, zum Beispiel `Film.h264.mp4`. Einen Verlauf zeigt der Name nie: Wird `Film.av1.mp4` nach H.265 umgewandelt, heißt das Ergebnis `Film.h265.mp4`, nicht `Film.av1.h265.mp4`.

Der Name des Ergebnisses wird dabei aufgeräumt wie in NVENCForge: Leer- und Sonderzeichen werden zu Punkten, Angaben wie `720p` stehen am Ende. Aus `Mein Film (2020) [1080p].mkv` wird `Mein.Film.2020.1080p.h265.mp4`. Das Original behält seinen Namen.

## 📋 Voraussetzungen

- **Linux** auf x86_64 (normale PCs und Server) oder aarch64 (ARM). Die ARM-Fassung wird mitgebaut, ist aber noch nicht auf echter ARM-Hardware erprobt.
- Ein Cloud-Speicher, der als Ordner eingebunden ist – erprobt mit **pCloud Drive**. Ein ganz normaler Ordner funktioniert genauso.
- Für die Schreibtisch-Symbole ein Desktop wie **XFCE** (dort erprobt). Ohne Desktop geht alles auch im Terminal.
- `curl` oder `wget`, `tar` und `xz` für die Einrichtung. **Kein sudo, keine Paketinstallation:** ffmpeg (mit libvmaf, x265 und SVT-AV1) lädt das Einrichtungs-Skript selbst von [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds). Das ffmpeg aus den Ubuntu-Paketquellen taugt nicht, ihm fehlt libvmaf.
- **Geduld:** Ohne Grafikkarte ist das echte Arbeit. Gemessen auf 4 Kernen an 1080p mit 30 Bildern/s: H.265 (`superfast`) rechnet 1,3-mal so schnell wie Echtzeit (mit 8 Bit 1,5-mal), AV1 (preset 9) 2,15-mal. Dazu kommen einige Minuten für die Qualitätsmessung je Film. Eine Grafikkarte von Nvidia nimmt CloudForge für H.265 von selbst (NVENC), wenn ffmpeg sie benutzen kann.
- Programm, Einstellungsdatei und Anleitung sind **deutsch**.

## 📦 Einrichten

Im Terminal – als normaler Benutzer, **nicht** mit sudo:

```bash
curl -LO https://github.com/burnersen/cloudForge/releases/latest/download/CloudForge-Installer.tar.gz
tar xzf CloudForge-Installer.tar.gz
bash CloudForge-Installer/installieren.sh
```

Ohne curl geht die erste Zeile genauso mit `wget` statt `curl -LO`.

Das Paket enthält das Einrichtungs-Skript, die Anleitung und das Programm für beide Rechnertypen; das Skript nimmt das passende. Es

- kopiert CloudForge nach `~/cloudforge/` (eine vorhandene Fassung bleibt als `cloudforge.vorher` erhalten),
- lädt ffmpeg und ffprobe nach `~/cloudforge/tools/` (rund 140 MB, bevorzugt Fassung 8.1, mit der die Qualitätswerte gemessen wurden),
- legt die Einstellungsdatei `~/cloudforge/cloudforge.ini` und vier Schreibtisch-Symbole an (gleich als vertrauenswürdig markiert),
- legt die Anleitung auf den Schreibtisch und macht `cloudforge`, `mkv2mp4` und `av1nachhevc` im Terminal aufrufbar.

Mehrmals ausführen schadet nicht, die Einstellungen bleiben erhalten. **Aktualisieren** geht genauso. Was sich in welcher Fassung geändert hat, steht bei den [Releases](https://github.com/burnersen/cloudForge/releases).

## 🚀 Benutzen

| Schreibtisch-Symbol | Wozu |
|---|---|
| **CloudForge: Dateien umwandeln** | Videos oder ganze Ordner mit der Maus daraufziehen. Ein Fenster zeigt die Übersicht; am Ende steht, wo jede Datei liegt, und die Bilanz. |
| **CloudForge: Automatik** | Arbeitet immer denselben Ordner ab. Beim ersten Mal fragt es, welcher Ordner das sein soll. |
| **CloudForge: Protokoll ansehen** | Zeigt, was gerade passiert – auch wenn der Zeitplan ohne Fenster arbeitet. |
| **CloudForge: Ausgabe festlegen** | Fragt nacheinander: H.265 oder AV1? MP4 oder MKV? Die Eingabetaste allein behält den bisherigen Wert. Das gilt dann für alle weiteren Läufe. |

Alles geht auch im Terminal:

| Aufruf | Wirkung |
|---|---|
| `cloudforge DATEI_ODER_ORDNER` | umwandeln |
| `cloudforge -automatik` | den eingestellten Ordner abarbeiten |
| `cloudforge -bericht ORDNER` | nur anzeigen, was zu tun wäre und wie viel Platz es bringt |
| `cloudforge -analyse DATEI` | nur messen, welche Qualitätsstufe gewählt würde |
| `cloudforge -zeitplan an` | alle 30 Minuten von selbst abarbeiten (`aus` schaltet es ab) |
| `cloudforge -protokoll` | das Protokoll laufend ansehen |
| `cloudforge -ausgabe` | Bildformat und Behälter abfragen und festlegen (wie das Symbol) |
| `cloudforge -codec hevc` | ab jetzt H.265 erzeugen (`av1` für AV1, `umschalten` wechselt) |
| `cloudforge -container mp4` | Ergebnisse ab jetzt als MP4 speichern (`mkv` zurück, `umschalten` wechselt) |
| `av1nachhevc` | alle AV1-Videos im aktuellen Ordner nach H.265 umwandeln und als `NAME.h265.mp4` daneben legen. Das Original geht erst nach bestandener Prüfung weg, so wie `originalBehandlung` es sagt. Fragt vorher nach. |
| `mkv2mp4` | alle MKV im aktuellen Ordner nach MP4 umpacken (Bild bitgleich, vorn AAC Stereo und bei Surround AAC 5.1), nach `output/` legen und die Originale löschen – erst nach Rückfrage und nur, wenn die MP4 geprüft am Ziel liegt. Was MP4 nicht verlustfrei aufnimmt (DTS-Ton, Bild-Untertitel, Schriften), bleibt MKV. Läuft auch neben einem CloudForge-Lauf. |
| `cloudforge -starter` | die Schreibtisch-Symbole neu anlegen |
| `cloudforge -hilfe` | alle Möglichkeiten |

Immer nur ein CloudForge rechnet gleichzeitig. Zieht man während eines Laufs weitere Dateien auf das Symbol, wartet das zweite Fenster und macht danach von selbst weiter.

Die [Anleitung](CloudForge-Installer/ANLEITUNG.txt) erklärt alles Schritt für Schritt – auch, was bei Meldungen wie „übersprungen" oder „zu wenig Platz" zu tun ist.

## 🔧 Einstellungen

Die Einstellungen stehen in `~/cloudforge/cloudforge.ini`; jeder Eintrag ist dort erklärt. Die wichtigsten:

| Eintrag | Ab Werk | Bedeutung |
|---|---|---|
| `vmafPerzentil` | `5` | Woran Auto-CQ misst: am 5-%-Perzentil der Bildwerte, damit einzelne schwache Szenen nicht im Durchschnitt untergehen. `0` = am Mittelwert wie bis 0.18.0. |
| `zielVMAFPerzentil` | `92` | Qualitätsziel für das Perzentil, gilt als Untergrenze. 92 ergibt im Schnitt so große Dateien wie Mittelwert 96 (gemessen an 6 Filmen). |
| `zielVMAF` | `95` | Qualitätsziel für den Mittelwert – gilt immer, beim Perzentil als Sicherheitsnetz zusätzlich. So wird keine Datei schlechter als mit diesem Wert allein. 93 = sichtbar weicher, 98 = kaum vom Original zu unterscheiden. |
| `originalBehandlung` | `verschieben` | `verschieben` (nach `originals/`), `loeschen` oder `behalten` |
| `codec` | `hevc` | `hevc` (H.265, spielt fast überall) oder `av1` (etwas kleiner, schneller berechnet, spielt nicht überall). |
| `container` | `mp4` | `mkv` oder `mp4` (spielt auf iPhone und Mac ohne Zusatz-App). In MP4 wird DTS-Ton AAC, Bild-Untertitel kommen als `.sup` daneben, Schriften entfallen. |
| `tonSprache` | `ger` | Aus der ersten Tonspur in dieser Sprache entstehen AAC Stereo (Standard) und AAC 5.1; gibt es keine, aus der ersten Spur. Leer = immer die erste. |
| `hevcPreset` | `superfast` | x265-Preset. Gemessen auf 4 Kernen bei gleichem VMAF: `superfast` 1,3x Echtzeit, `faster` gleich groß, aber nur 1,0x, `medium` 7 % kleiner bei 0,65x, `ultrafast` 1,7x, aber 30 % größer. |
| `hevcEncoder` | `auto` | `auto` nimmt NVENC, wenn eine Nvidia-Karte da ist, sonst x265; `x265` oder `nvenc` legen es fest. |
| `keyframeSek` | `2` | Abstand der Schlüsselbilder in Sekunden (1 bis 10). |
| `wechselZielVMAF`, `wechselZielVMAFPerzentil` | `96`, `93` | Strengere Qualitätsziele, wenn AV1 zu H.265 wird (oder mit `codec=av1` H.265 zu AV1): jedes Umwandeln kostet etwas Qualität. Gilt auch für `av1nachhevc`. |
| `wechselMaxProzent` | `140` | So viel Prozent des alten Bildes darf das neue dabei höchstens kosten (100 bis 300); umgewandelt wird trotzdem. Bis 0.25.0 hieß das `av1nachhevcMaxProzent` (120), es verschwindet aus der INI. |
| `mindestErsparnisProzent` | `7` | Wird eine Datei nicht mindestens so viel kleiner, wird sie nur verlustfrei umgepackt. |
| `kostenDeckelProzent` | `0` (aus) | Deckel wie bei NVENCForge: das neue Bild darf höchstens so viel Prozent des alten kosten – notfalls unter dem Qualitätsziel. |
| `messfensterAnzahl`, `messfensterSek` | `4`, `9` | An so vielen Stellen wird die Qualität gemessen, je so viele Sekunden lang (nie unter 8). |
| `preset` | `9` | SVT-AV1-Preset (nur bei `codec=av1`): höher = schneller, aber größer bei gleicher Qualität. |
| `bittiefe` | `10` | 10 Bit beugt Streifen in Farbverläufen vor, 8 ist etwas schneller. |
| `maxAufloesung` | `0` | Höchste Auflösung des Ergebnisses (kurze Kante: 720, 1080, 1440, 2160; 0 = aus), wie in NVENCForge – größeres Material wird ohne Nachschärfen verkleinert. |
| `kerne` | `6` | Wie stark SVT-AV1 parallel rechnet; 6 ist das Maximum. |
| `varianceBoost` | `ja` | SVT-AV1 gibt ruhigen, glatten und dunklen Flächen mehr Daten – dort entstehen sonst zuerst Klötzchen. Die Datei wird beim Qualitätsziel kaum größer. |
| `tune0` | `ja` | SVT-AV1 auf den Seheindruck abgestimmt statt auf PSNR; etwa 3 % größer, ob es besser aussieht, zeigt nur das Auge. |
| `varianceBoostStaerke`, `varianceOktil` | `2`, `5` | Feinregler des Variance Boost (Stärke 1–4, Oktil 1–8), wirken nur mit `varianceBoost=ja`. Ab Werk die Empfehlung von SVT-AV1 für echte Filme. |
| `filmKorn` | `0` (aus) | Filmkorn von SVT-AV1 (1–50), nur im fertigen Film, nie in den Messproben; die Quelle wird dafür nicht entrauscht. Kostet viel Rechenzeit. |
| `parallelDateien` | `1` | So viele Dateien gleichzeitig; jede rechnet mit voller Kernzahl (aufgeteilt war es langsamer). Lohnt sich vor allem auf großen Prozessoren. |
| `vollpruefung` | `nein` | Jedes Ergebnis vor dem Ablegen komplett durchlesen (sicherer, aber langsam). |
| `quellOrdner` | leer | Der Ordner für die Automatik. |

Beim Start bringt CloudForge die Datei in Form: Reihenfolge und Erklärungen wie ab Werk, deine Werte bleiben. Weicht sie davon ab, liegt die vorherige Fassung danach als `cloudforge.ini.bak` daneben – mit eigenen Kommentaren und unbekannten Zeilen, die in der aufgeräumten Datei fehlen.

## 🔒 So schützt CloudForge deine Originale

So ist CloudForge gebaut. Eine eigene Sicherung von allem, was unersetzlich ist, ersetzt das nicht.

- **Auf dem Cloud-Ordner wird nie gerechnet:** erst herunterkopieren, dann arbeiten, dann hochkopieren.
- **Ein abgebrochener Upload sieht nie wie ein fertiges Ergebnis aus:** Dateien erscheinen erst vollständig unter ihrem richtigen Namen.
- **Das Original wird erst bewegt, wenn das Ergebnis die Prüfkette bestanden hat** – und ab Werk nur nach `originals/` verschoben, nicht gelöscht.
- **Nichts wird doppelt gemacht:** Was schon ein Ergebnis in `output/` hat, wird übersprungen, und in die Ordner `output/` und `originals/` schaut CloudForge nicht, wenn du einen Ordner reinziehst. Was schon fertig ist, bleibt unangetastet (der Inhalt entscheidet, nicht der Name). Eine H.264-Datei, bei der sich das Umwandeln nicht lohnt, heißt danach `NAME.h264.mp4` und wird nicht noch einmal gemessen.
- **Platz in der Cloud wird erst frei, wenn du die `originals/`-Ordner löschst.** Schau dir vorher ein paar Ergebnisse an.

## 🔨 Selbst bauen

Gebraucht wird nur [Go](https://go.dev/dl/) in einer aktuellen Fassung (mindestens 1.22). CloudForge nutzt ausschließlich die Standardbibliothek – keine fremden Pakete.

```bash
cd cloudforge
gofmt -l .      # darf nichts ausgeben
go vet ./...
go test ./...
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-x86_64 .
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-aarch64 .
```

Unter Windows in PowerShell sehen die beiden Bau-Befehle so aus:

```powershell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-x86_64 .
$env:GOARCH = "arm64"; go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-aarch64 .
Remove-Item Env:GOOS, Env:GOARCH   # sonst baut und testet dieses Fenster weiter für Linux
```

Danach ist der Ordner `CloudForge-Installer/` ein vollständiges Einrichtungspaket.

Die Tests mit echtem ffmpeg laufen nur, wenn `CLOUDFORGE_TEST_FFMPEG` und `CLOUDFORGE_TEST_FFPROBE` auf ein passendes ffmpeg und ffprobe zeigen (mit libvmaf, x265 und SVT-AV1); sonst werden sie übersprungen.

**Neue Fassung veröffentlichen:** `appVersion` in `cloudforge/main.go` erhöhen, committen und ein annotiertes Tag `vX.Y.Z` hochladen. Der Release-Workflow prüft, ob Tag und `appVersion` zusammenpassen, baut beide Programme, schnürt das Paket und veröffentlicht es. Die Nachricht des Tags wird zum Release-Text.

## 📁 Aufbau des Quelltexts

| Datei | Aufgabe |
|---|---|
| `main.go` | Aufrufe, Ablauf eines Laufs, Hilfe |
| `schlange.go` | Warteschlange der Dateien, auch für mehrere gleichzeitig |
| `versionen.go` | Fassungen von ffmpeg, SVT-AV1 und libvmaf fürs Protokoll |
| `verarbeiten.go` | Der Weg einer Datei von der Cloud bis zurück in die Cloud – die fünf Schritte |
| `autocq.go`, `deckel.go` | Auto-CQ (CRF-Suche nach VMAF-Ziel) und Kosten-Deckel |
| `encoder.go` | Alle ffmpeg-Aufrufe an einer Stelle |
| `codec.go`, `ton.go` | H.265 oder AV1, HDR10-Angaben, Tonspuren (AAC Stereo zuerst) und Untertitel |
| `beilagen.go` | Bild-Untertitel als Datei neben der MP4 |
| `av1nachhevc.go`, `mkv2mp4.go`, `container.go` | Die Befehle `av1nachhevc` und `mkv2mp4`, Ausgabe festlegen |
| `verify.go` | Die Prüfkette |
| `cloud.go`, `vorab.go` | Dateien zwischen Cloud und lokaler Platte bewegen, nächste Datei vorab holen |
| `scan.go`, `streams.go` | Dateisuche, Vorauswahl, Auswertung der Kopfdaten per ffprobe |
| `anzeige.go`, `bildschirm*.go`, `fortschritt.go` | Fortschritt und Übersicht im Terminal |
| `bilanz.go`, `queue.go`, `protokoll.go` | Bilanz, Gedächtnis zwischen den Läufen, Tagesprotokoll |
| `config.go` | Die Einstellungsdatei mit ihren Erklärungen |
| `bedienung.go`, `starter.go` | Bedienung ohne Technikkenntnisse, Schreibtisch-Symbole |
| `sperre_*.go`, `zeitplan.go`, `platz_*.go` | Nur ein Lauf gleichzeitig, Zeitplan (systemd-Benutzerdienst), freier Platz |
| `CloudForge-Installer/` | Einrichtungs-Skript und Anleitung |

Die Kommentare im Quelltext sind deutsch und erklären vor allem das *Warum* – oft mit den Messungen, auf denen eine Entscheidung beruht.

## 📜 Lizenz

CloudForge ist freie Software unter der [GNU General Public License, Version 3](LICENSE) – nur dieser Version (`GPL-3.0-only`).

- **Benutzen:** Jeder darf CloudForge kostenlos benutzen, privat wie beruflich, den Quelltext lesen, verändern und weitergeben.
- **Die eine Bedingung:** Wer CloudForge oder Teile davon weitergibt – unverändert, verändert oder eingebaut in ein eigenes Programm –, muss den vollständigen Quelltext mitliefern und alles unter derselben Lizenz weitergeben. Ein geschlossenes Kaufprodukt mit CloudForge darin geht damit nicht.
- **Kostenlos:** CloudForge ist und bleibt kostenlos. Die offizielle Quelle ist [github.com/burnersen/cloudForge](https://github.com/burnersen/cloudForge) – wer Geld für CloudForge verlangt, verkauft dir, was es hier gratis gibt.
- **Eigene Lizenz für Firmen:** Wer CloudForge in ein Produkt einbauen möchte, das nicht unter der GPLv3 stehen soll, kann beim Autor eine eigene Lizenz anfragen – einfach ein [Issue eröffnen](https://github.com/burnersen/cloudForge/issues).

**Worauf CloudForge aufbaut:** Umgewandelt wird mit [FFmpeg](https://ffmpeg.org/) (GPL) samt x265, SVT-AV1 und libvmaf. FFmpeg ist nicht Teil dieses Repos – das Einrichtungs-Skript lädt die fertigen Builds von [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds). Diese stehen unter ihren eigenen Lizenzen; die Lizenz oben gilt für den Code in diesem Repository.

---

## 💬 Rückmeldung

Fehler gefunden oder eine Idee? [Issue eröffnen](https://github.com/burnersen/cloudForge/issues).

---

## ☕ Unterstützen

CloudForge ist kostenlos und entsteht in meiner Freizeit, auf meiner eigenen Hardware und Stromrechnung. Wenn es dir Platz und Zeit gespart hat und du Danke sagen möchtest, kannst du [ein kleines Trinkgeld bei Ko-fi dalassen](https://ko-fi.com/burnersen), das hält die Schmiede heiß. 🔥 Völlig freiwillig, und in jedem Fall: danke fürs Benutzen!

## ⚠️ Haftungsausschluss

CloudForge ist kostenlose Hobby-Software und wird **so, wie es ist, ohne jede Gewähr** bereitgestellt. Es ist mit Sorgfalt gebaut und getestet, die Nutzung erfolgt aber **auf eigene Gefahr**. Bewahre von allem, was unersetzlich ist, eine unabhängige Sicherung auf, bevor du es umwandelst: der Ordner `originals/` ist ein Sicherheitsnetz, keine Sicherung.

Wo diese Anleitung beschreibt, was CloudForge tut, prüft oder nie tut, steht dort, wie es gedacht und gebaut ist, keine Zusage und keine Garantie: Software kann Fehler haben, und Systeme, Dienste und andere Programme verhalten sich nicht immer wie erwartet. Soweit gesetzlich zulässig, haftet der Autor nicht für Schäden oder Datenverlust durch die Nutzung dieser Software. Siehe Abschnitte 15 und 16 der [Lizenz](LICENSE).
