<div align="center">

# ☁️ CloudForge

**English** · [Deutsch](README.de.md)

### Shrink the videos in your cloud to H.265 or AV1 – on a Linux server, no graphics card needed.

**Drag videos onto a desktop icon – CloudForge measures the quality, converts, checks the result and files it neatly.**
The original is only touched once the result is finished, checked and safely back in the cloud.

*⚙️ The Linux counterpart of [NVENCForge](https://github.com/burnersen/NVENCForge): same idea, same folder logic, same kind of settings file – only here the processor does the work with x265 or SVT-AV1 instead of the graphics card with NVENC.*

[![CI](https://github.com/burnersen/cloudForge/actions/workflows/ci.yml/badge.svg)](https://github.com/burnersen/cloudForge/actions/workflows/ci.yml)
[![Linux x86_64 | ARM64](https://img.shields.io/badge/Linux-x86__64%20%7C%20ARM64-FCC624?logo=linux&logoColor=black)](#-requirements)
[![H.265 and AV1](https://img.shields.io/badge/H.265%20%7C%20AV1-x265%20%7C%20SVT--AV1-6E4C9E)](#-how-cloudforge-works)
[![Tested with pCloud Drive](https://img.shields.io/badge/Cloud-pCloud%20Drive-17BED0)](#-requirements)
[![Written in Go](https://img.shields.io/badge/Written%20in-Go-00ADD8?logo=go)](#-building-it-yourself)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue)](#-license)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Download the latest release](https://github.com/burnersen/cloudForge/releases/latest)** · **[📖 Full guide (German)](CloudForge-Installer/ANLEITUNG.txt)** · **[🌐 Website](https://tech.burnersen.de/en/tools/cloudforge-en/)** · **[☕ Buy me a coffee](https://ko-fi.com/burnersen)**

*Free for everyone, private and commercial – free software under the [GPLv3](#-license), open source.*

</div>

> 💜 **Do you use CloudForge and like it?** A ⭐ on GitHub is the easiest way to tell me, and it does more than you would think: stars are the visible proof that a project does good work, and they are how small projects like this one get found at all. Or [tell me what you use it for](https://github.com/burnersen/cloudForge/issues/new), I read every message. Thanks for being here!

---

**📑 Contents**

- [What CloudForge does](#-what-cloudforge-does)
- [How CloudForge works](#-how-cloudforge-works)
- [Requirements](#-requirements)
- [Installing](#-installing)
- [Using it](#-using-it)
- [Settings](#-settings)
- [How CloudForge protects your originals](#-how-cloudforge-protects-your-originals)
- [Building it yourself](#-building-it-yourself)
- [Source layout](#-source-layout)
- [License](#-license)

---

> ⚠️ **Read first:** CloudForge is free hobby software without any warranty, use it at your own risk. Converting always costs some quality: make an independent backup of anything irreplaceable first. More in the disclaimer at the end.

## ✨ What CloudForge does

CloudForge is made for large video collections in a cloud storage that is mounted as a folder on a Linux server (built and tested with **pCloud Drive**). It converts the videos to the space-saving format **H.265** (HEVC, the default) or **AV1**, and for every file it measures how hard it may compress while the picture stays good. The result is usually half the size or less.

No terminal needed: drag files or whole folders onto a desktop icon, done.

- **Auto-CQ with VMAF** – several spots of every film are converted as a trial and compared with the original. CloudForge picks the smallest file that still meets the quality target. Videos below 1080p are measured scaled up to 1080p, the way they look full screen.
- **H.265 or AV1** – H.265 by default: Apple TV 4K, iPhone, Mac, Infuse and AirPlay play it directly. AV1 is about 10 % smaller at the same quality and faster to compute (measured on a 1080p test clip), but does not play everywhere (the Apple TV 4K, for example, only plays the sound). Switching takes one click, see [Using it](#-using-it).
- **AV1 to H.265 afterwards** – AV1 videos you drop onto the icon always become H.265, without gaps: also short clips, interlaced ones and AV1 files inside an `output` folder. A stricter quality target applies (VMAF 96, percentile 93), and the picture gets at most 40 % bigger than the AV1 (adjustable). The command `av1nachhevc` does it for a whole folder in place. With `codec=av1` it works the other way round: H.265 always becomes AV1. Measured on a lean 1080p AV1 test clip (1.9 Mbit/s): 30 % bigger gives VMAF mean 95.7 against the AV1, 62 % bigger 96.6; fatter AV1 files often hardly grow.
- **Just drop files, the content decides** – a quick look with ffprobe (seconds) decides what happens, the file name does not matter. What is already right stays untouched, see [How CloudForge works](#-how-cloudforge-works).
- **Not worth it? Then only remux** – if a file is already in the target format, H.264 smaller than 720p, interlaced (such as 1080i TV recordings), already very lean, or would hardly get smaller, the picture stays bit-identical. If the container is already right too, nothing is done at all.
- **Dolby Vision becomes HDR10** – profiles 7 and 8 carry an HDR10 base layer, so they become an HDR10 video (with a line in the log). Profile 5 has none; such files are skipped and the original stays as it is.
- **MP4 or MKV** – MP4 by default, which iPhone and other Apple devices play without an extra app (H.265 with the `hvc1` tag Apple requires); MKV on request. Audio: AAC stereo first as the default track (mixed from surround so dialogue stays clear), then AAC 5.1 for surround sources, then all original tracks; both AAC tracks are made from the German track (`tonSprache`), otherwise from the first. Since 0.27.0 everything becomes MP4: DTS, TrueHD, Opus and FLAC sound is only there as AAC, picture subtitles (PGS, VobSub) go next to it as a file (`Film.h265.ger.sup`, Infuse and VLC load them), fonts are dropped. Subtitles never switch on by themselves, except forced ones. The command `mkv2mp4` turns finished MKV files into MP4 later, with a bit-identical picture.
- **Check chain** – size, duration, frame count, video format, audio and subtitle tracks are compared with the original; on request every result is read completely.
- **Cancelling is expected**: close the window or press Ctrl+C, half-done work is cleaned up, CloudForge does not touch the original, finished work stays finished.
- **Fetch the next file ahead** – while one film is converted, the next one is already coming from the cloud (saves about 3 minutes per film).
- **Overview like NVENCForge** – progress, speed, time left and expected size; the time estimate learns from the last films.
- **Automatic mode and schedule** – work through a fixed folder, on request every 30 minutes on its own, without any window.
- **Balance and log** – what this run and all runs together have saved; one log per day.
- **You come first** – ffmpeg only computes and reads when nothing else needs the machine, also against an RDP or SSH session. When you work on the computer, CloudForge steps back (measured: below 5 % instead of almost all cores); when you do nothing, it runs at full power. No root needed.

## 🔄 How CloudForge works

First a quick look at the content decides what happens with a file (with `codec=hevc` and `container=mp4`, as shipped):

| Inside | What happens |
|---|---|
| H.265 in MP4 (with `hvc1` and AAC stereo in front) | nothing, it is finished and stays where it is |
| H.265 otherwise | only remuxed: right container, `hvc1` tag, AAC stereo in front (plus AAC 5.1 for surround) |
| H.264 | converted if it gets at least `mindestErsparnisProzent` smaller; otherwise the picture stays, an MKV is remuxed, an MP4 stays and is renamed `NAME.h264.mp4`, so it is not measured again next time |
| AV1 | always converted to H.265, with stricter targets (`wechselZielVMAF`, `wechselZielVMAFPerzentil`) and at most `wechselMaxProzent` (140 %) of the old picture |
| anything else (MPEG-2, VC-1, XviD …) | always converted, also without saving space |

With `codec=av1` the same applies with AV1 as the target, and H.265 then always becomes AV1, which is what the switch is for. Clips under 30 seconds are too short to measure; they are converted with a fixed, safe CRF (H.265: 18, about VMAF 97.5). If frames would be missing after converting AV1 to H.265 (or back), the original stays untouched and is tried again on the next run. If you drop the `output` folder itself, its files are handled by content too and the results stay in it. With `container=mp4` every file becomes MP4 since 0.27.0; only a file that is just remuxed and whose video format does not play in MP4 (such as interlaced MPEG-2) stays MKV.

Every file that is converted goes through five steps:

| Step | What happens |
|---|---|
| **1. Fetch the file** | Copy from the cloud folder to the local disk. CloudForge never computes on the cloud folder itself. If not a single byte arrives for 10 minutes (the cloud hangs), CloudForge gives up on this file and moves on to the next instead of waiting forever. |
| **2. Measure quality** | Short pieces at 5 spots of the film are converted as a trial and compared with **VMAF** (a measure of picture quality, 100 = like the original). CloudForge picks the highest **CRF** (compression level) that still meets the target – by default a 5 % percentile of 92 (95 % of the measured frames reach at least VMAF 92) and at the same time a mean of at least 95. After that, the size of the result is roughly known; if it saves too little, the file is only remuxed. If the prediction is close to the threshold, a size probe at 20 spots across the whole film checks again before converting. |
| **3. Convert** | H.265 with x265 (by default preset `superfast`, Main10) or AV1 with SVT-AV1 (preset 9), both 10 bit against banding in gradients, a keyframe every 2 seconds (for seeking and streaming). HDR10 keeps its colour information including mastering display and MaxCLL. Audio: AAC stereo first (192 kbit/s, default track), AAC 5.1 for surround (448 kbit/s), the originals behind. Text subtitles go into MP4 as `mov_text` with a three-letter language code, picture subtitles such as PGS or VobSub as a file next to it (`.sup`, `.mks`), sound MP4 cannot hold as AAC; the log says so. In MKV, subtitles, chapters and attachments stay. On request the picture is scaled down (`maxAufloesung`, such as 4K to 1080p). |
| **4. Check** | The result is checked against the original: size, duration, frame count, video format (for H.265 in MP4 also the `hvc1` tag), all tracks. |
| **5. File the result** | Upload under a temporary name – the result only appears under its real name once it is complete. Only then does the original move to `originals/`. |

Afterwards the folder looks like this:

```text
Data/
├── output/
│   └── Film.h265.mp4     the new, small video
└── originals/
    └── Film.mp4          your original, unchanged
```

The name says what is inside: `Film.h265.mp4`, with AV1 `Film.av1.mp4`, with MKV ending in `.mkv`. Remuxed files are named after their video format, for example `Film.h264.mp4`. A name never shows a history: when `Film.av1.mp4` is converted to H.265, the result is `Film.h265.mp4`, not `Film.av1.h265.mp4`.

The name of the result is tidied up like in NVENCForge: spaces and special characters become dots, details like `720p` go to the end. `My Film (2020) [1080p].mkv` becomes `My.Film.2020.1080p.h265.mp4`. The original keeps its name.

## 📋 Requirements

- **Linux** on x86_64 (normal PCs and servers) or aarch64 (ARM). The ARM build is made, but not yet tried on real ARM hardware.
- A cloud storage mounted as a folder – tested with **pCloud Drive**. A plain folder works just as well.
- For the desktop icons a desktop like **XFCE** (tested there). Without a desktop everything works in the terminal too.
- `curl` or `wget`, `tar` and `xz` for the setup. **No sudo, no package installation:** the setup script fetches ffmpeg (with libvmaf, x265 and SVT-AV1) itself from [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds). The ffmpeg from the Ubuntu repositories does not work, it lacks libvmaf.
- **Patience:** without a graphics card this is real work. Measured on 4 cores with 1080p at 30 frames/s: H.265 (`superfast`) runs at 1.3 times real time (1.5 times with 8 bit), AV1 (preset 9) at 2.15 times. Add a few minutes per film for the quality measurement. If ffmpeg can use an Nvidia card, CloudForge takes it for H.265 by itself (NVENC).
- The program, the settings file and the guide are in **German**.

## 📦 Installing

In the terminal – as a normal user, **not** with sudo:

```bash
curl -LO https://github.com/burnersen/cloudForge/releases/latest/download/CloudForge-Installer.tar.gz
tar xzf CloudForge-Installer.tar.gz
bash CloudForge-Installer/installieren.sh
```

Without curl, the first line works the same with `wget` instead of `curl -LO`.

The package holds the setup script, the guide and the program for both machine types; the script takes the right one. It

- copies CloudForge to `~/cloudforge/` (an existing version is kept as `cloudforge.vorher`),
- fetches ffmpeg and ffprobe into `~/cloudforge/tools/` (about 140 MB, preferably version 8.1, which the quality values were measured with),
- creates the settings file `~/cloudforge/cloudforge.ini` and four desktop icons (marked as trusted right away),
- puts the guide on the desktop and makes `cloudforge`, `mkv2mp4` and `av1nachhevc` callable in the terminal.

Running it several times does no harm, the settings are kept. **Updating** works the same way. What changed in which version is in the [releases](https://github.com/burnersen/cloudForge/releases).

## 🚀 Using it

| Desktop icon | What for |
|---|---|
| **CloudForge: Dateien umwandeln** | Drag videos or whole folders onto it. A window shows the overview; at the end it says where every file is, and the balance. |
| **CloudForge: Automatik** | Always works through the same folder. The first time it asks which folder that is. |
| **CloudForge: Protokoll ansehen** | Shows what is happening right now – also when the schedule runs without a window. |
| **CloudForge: Ausgabe festlegen** | Asks one after the other: H.265 or AV1? MP4 or MKV? Enter alone keeps the current value. That then applies to all further runs. |

Everything works in the terminal too:

| Command | Effect |
|---|---|
| `cloudforge FILE_OR_FOLDER` | convert |
| `cloudforge -automatik` | work through the configured folder |
| `cloudforge -bericht FOLDER` | only show what would be done and how much space it saves |
| `cloudforge -analyse FILE` | only measure which quality level would be chosen |
| `cloudforge -zeitplan an` | work through it every 30 minutes on its own (`aus` turns it off) |
| `cloudforge -protokoll` | follow the log |
| `cloudforge -ausgabe` | ask for and set video format and container (like the icon) |
| `cloudforge -codec hevc` | make H.265 from now on (`av1` for AV1, `umschalten` toggles) |
| `cloudforge -container mp4` | save results as MP4 from now on (`mkv` back, `umschalten` toggles) |
| `av1nachhevc` | convert all AV1 videos in the current folder to H.265 and put them next to it as `NAME.h265.mp4`. The original only goes after the check has passed, the way `originalBehandlung` says. Asks first. |
| `mkv2mp4` | remux all MKV in the current folder to MP4 (picture bit-identical, AAC stereo and for surround AAC 5.1 in front), put them into `output/` and delete the originals – only after asking and only once the MP4 is checked at its destination. What MP4 cannot take without loss (DTS sound, picture subtitles, fonts) stays MKV. Also runs next to a CloudForge run. |
| `cloudforge -starter` | create the desktop icons again |
| `cloudforge -hilfe` | all options |

Only one CloudForge computes at a time. If you drag more files onto the icon during a run, the second window waits and continues by itself afterwards.

The [guide](CloudForge-Installer/ANLEITUNG.txt) (German) explains everything step by step – also what to do with messages like "übersprungen" (skipped) or "zu wenig Platz" (not enough space).

## 🔧 Settings

The settings are in `~/cloudforge/cloudforge.ini`; every entry is explained there (in German). The most important ones:

| Entry | Default | Meaning |
|---|---|---|
| `vmafPerzentil` | `5` | What Auto-CQ measures: the 5 % percentile of the frame values, so single weak scenes do not get lost in the average. `0` = the mean, as up to 0.18.0. |
| `zielVMAFPerzentil` | `92` | Quality target for the percentile, a lower limit. 92 gives files as big as a mean of 96 on average (measured on 6 films). |
| `zielVMAF` | `95` | Quality target for the mean – always applies, with the percentile as an extra safety net. So no file gets worse than with this value alone. 93 = visibly softer, 98 = hardly distinguishable from the original. |
| `originalBehandlung` | `verschieben` | `verschieben` (move to `originals/`), `loeschen` (delete) or `behalten` (keep) |
| `codec` | `hevc` | `hevc` (H.265, plays almost everywhere) or `av1` (a bit smaller, faster to compute, does not play everywhere). |
| `container` | `mp4` | `mkv` or `mp4` (plays on iPhone and Mac without an extra app). In MP4, DTS sound becomes AAC, picture subtitles go next to it as `.sup`, fonts are dropped. |
| `tonSprache` | `ger` | AAC stereo (default) and AAC 5.1 are made from the first audio track in this language; if there is none, from the first track. Empty = always the first. |
| `hevcPreset` | `superfast` | x265 preset. Measured on 4 cores at the same VMAF: `superfast` 1.3x real time, `faster` the same size but only 1.0x, `medium` 7 % smaller at 0.65x, `ultrafast` 1.7x but 30 % bigger. |
| `hevcEncoder` | `auto` | `auto` takes NVENC if there is an Nvidia card, otherwise x265; `x265` or `nvenc` fix it. |
| `keyframeSek` | `2` | Distance between keyframes in seconds (1 to 10). |
| `wechselZielVMAF`, `wechselZielVMAFPerzentil` | `96`, `93` | Stricter quality targets when AV1 becomes H.265 (or H.265 becomes AV1 with `codec=av1`): every conversion costs some quality. Also used by `av1nachhevc`. |
| `wechselMaxProzent` | `140` | In that case the new picture may cost at most this percentage of the old one (100 to 300); converted anyway. Up to 0.25.0 this was `av1nachhevcMaxProzent` (120), which is removed from the INI. |
| `mindestErsparnisProzent` | `7` | If a file does not get at least this much smaller, it is only remuxed without loss. |
| `kostenDeckelProzent` | `0` (off) | Cap like in NVENCForge: the new picture may cost at most this percentage of the old one – below the quality target if need be. |
| `messfensterAnzahl`, `messfensterSek` | `4`, `9` | At this many spots the quality is measured, each this many seconds long (never below 8). |
| `preset` | `9` | SVT-AV1 preset (only with `codec=av1`): higher = faster, but bigger at the same quality. |
| `bittiefe` | `10` | 10 bit prevents banding in gradients, 8 is a bit faster. |
| `maxAufloesung` | `0` | Highest resolution of the result (short edge: 720, 1080, 1440, 2160; 0 = off), like in NVENCForge – bigger material is scaled down without sharpening. |
| `kerne` | `6` | How much SVT-AV1 computes in parallel; 6 is the maximum. |
| `varianceBoost` | `ja` | SVT-AV1 gives calm, smooth and dark areas more data – that is where blocks appear first. At the quality target the file hardly grows. |
| `tune0` | `ja` | SVT-AV1 tuned for visual impression instead of PSNR; about 3 % bigger, only your eyes can tell whether it looks better. |
| `varianceBoostStaerke`, `varianceOktil` | `2`, `5` | Fine controls of the variance boost (strength 1–4, octile 1–8), only with `varianceBoost=ja`. By default SVT-AV1's recommendation for real films. |
| `filmKorn` | `0` (off) | Film grain of SVT-AV1 (1–50), only in the finished film, never in the measuring samples; the source is not denoised for it. Costs a lot of computing time. |
| `parallelDateien` | `1` | This many files at the same time; each computes with the full number of cores (splitting them was slower). Mainly worth it on big processors. |
| `vollpruefung` | `nein` | Read every result completely before filing it (safer, but slow). |
| `quellOrdner` | empty | The folder for automatic mode. |

At start, CloudForge puts the file into shape: order and explanations as shipped, your values stay. If it differed, the previous version is kept next to it as `cloudforge.ini.bak` – with your own comments and unknown lines that are missing from the tidied file.

## 🔒 How CloudForge protects your originals

This is how CloudForge is built. It does not replace your own backup of anything irreplaceable.

- **It never computes on the cloud folder:** first copy down, then work, then copy up.
- **An interrupted upload never looks like a finished result:** files only appear under their real name once complete.
- **The original only moves once the result has passed the check chain** – and by default it is only moved to `originals/`, not deleted.
- **Nothing is done twice:** whatever already has a result in `output/` is skipped, and CloudForge does not look into the folders `output/` and `originals/` when you drop a folder. What is already finished stays untouched (the content decides, not the name). An H.264 file that is not worth converting is called `NAME.h264.mp4` afterwards and is not measured again.
- **Space in the cloud is only freed once you delete the `originals/` folders.** Look at a few results first.

## 🔨 Building it yourself

All you need is a current [Go](https://go.dev/dl/) (at least 1.22). CloudForge only uses the standard library – no third-party packages.

```bash
cd cloudforge
gofmt -l .      # must print nothing
go vet ./...
go test ./...
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-x86_64 .
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-aarch64 .
```

On Windows in PowerShell the two build commands look like this:

```powershell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-x86_64 .
$env:GOARCH = "arm64"; go build -trimpath -ldflags="-s -w" -o ../CloudForge-Installer/cloudforge-aarch64 .
Remove-Item Env:GOOS, Env:GOARCH   # otherwise this window keeps building and testing for Linux
```

After that, the folder `CloudForge-Installer/` is a complete setup package.

The tests with a real ffmpeg only run when `CLOUDFORGE_TEST_FFMPEG` and `CLOUDFORGE_TEST_FFPROBE` point to a suitable ffmpeg and ffprobe (with libvmaf, x265 and SVT-AV1); otherwise they are skipped.

**Publishing a new version:** raise `appVersion` in `cloudforge/main.go`, commit, and push an annotated tag `vX.Y.Z`. The release workflow checks that tag and `appVersion` match, builds both programs, packs the package and publishes it. The tag message becomes the release text.

## 📁 Source layout

| File | Job |
|---|---|
| `main.go` | Commands, the course of a run, help |
| `schlange.go` | Queue of files, also for several at once |
| `versionen.go` | Versions of ffmpeg, SVT-AV1 and libvmaf for the log |
| `verarbeiten.go` | The way of one file from the cloud back to the cloud – the five steps |
| `autocq.go`, `deckel.go` | Auto-CQ (CRF search for the VMAF target) and the cost cap |
| `encoder.go` | All ffmpeg calls in one place |
| `codec.go`, `ton.go` | H.265 or AV1, HDR10 data, audio tracks (AAC stereo first) and subtitles |
| `beilagen.go` | picture subtitles as a file next to the MP4 |
| `av1nachhevc.go`, `mkv2mp4.go`, `container.go` | The commands `av1nachhevc` and `mkv2mp4`, setting the output |
| `verify.go` | The check chain |
| `cloud.go`, `vorab.go` | Moving files between cloud and local disk, fetching the next file ahead |
| `scan.go`, `streams.go` | File search, preselection, reading the headers with ffprobe |
| `anzeige.go`, `bildschirm*.go`, `fortschritt.go` | Progress and overview in the terminal |
| `bilanz.go`, `queue.go`, `protokoll.go` | Balance, memory between runs, daily log |
| `config.go` | The settings file with its explanations |
| `bedienung.go`, `starter.go` | Use without technical knowledge, desktop icons |
| `sperre_*.go`, `zeitplan.go`, `platz_*.go` | Only one run at a time, schedule (systemd user service), free space |
| `CloudForge-Installer/` | Setup script and guide |

The comments in the source are German and mainly explain the *why* – often with the measurements a decision is based on.

## 📜 License

CloudForge is free software under the [GNU General Public License, version 3](LICENSE) – this version only (`GPL-3.0-only`).

- **Use:** anyone may use CloudForge for free, private and commercial, read the source, change it and pass it on.
- **The one condition:** whoever passes on CloudForge or parts of it – unchanged, changed or built into their own program – must include the complete source and pass everything on under the same license. A closed commercial product with CloudForge inside is not possible that way.
- **Free:** CloudForge is and stays free. The official source is [github.com/burnersen/cloudForge](https://github.com/burnersen/cloudForge) – whoever asks money for CloudForge sells you what you get here for free.
- **Separate license for companies:** if you want to build CloudForge into a product that should not be under the GPLv3, you can ask the author for a separate license – just [open an issue](https://github.com/burnersen/cloudForge/issues).

**What CloudForge builds on:** converting is done with [FFmpeg](https://ffmpeg.org/) (GPL) including x265, SVT-AV1 and libvmaf. FFmpeg is not part of this repo – the setup script fetches the ready builds from [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds). They are under their own licenses; the license above applies to the code in this repository.

---

## 💬 Feedback

Found a bug or have an idea? [Open an issue](https://github.com/burnersen/cloudForge/issues).

---

## ☕ Support

CloudForge is free and made in my spare time, on my own hardware and electricity bill. If it saved you space and time and you want to say thanks, you can [leave a small tip on Ko-fi](https://ko-fi.com/burnersen), it keeps the forge hot. 🔥 Completely voluntary, and either way: thanks for using it!

## ⚠️ Disclaimer

CloudForge is free hobby software and is provided **as is, without any warranty**. It is built and tested with care, but you use it **at your own risk**. Keep an independent backup of anything irreplaceable before converting it: the `originals/` folder is a safety net, not a backup.

Where this guide describes what CloudForge does, checks or never does, it says how it is meant and built, not a promise and not a guarantee: software can have bugs, and systems, services and other programs do not always behave as expected. As far as the law allows, the author is not liable for damage or data loss caused by using this software. See sections 15 and 16 of the [license](LICENSE).
