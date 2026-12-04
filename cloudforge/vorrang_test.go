// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestSchonendeKette(t *testing.T) {
	alle := func(name string) (string, error) { return "/usr/bin/" + name, nil }
	erwartet := []string{"/usr/bin/nice", "-n", "19", "/usr/bin/chrt", "--idle", "0", "/usr/bin/ionice", "-c", "3"}
	if kette := schonendeKette(alle); !slices.Equal(kette, erwartet) {
		t.Errorf("Kette %v, erwartet %v", kette, erwartet)
	}
	ohneChrt := func(name string) (string, error) {
		if name == "chrt" {
			return "", errors.New("fehlt")
		}
		return "/bin/" + name, nil
	}
	if kette := strings.Join(schonendeKette(ohneChrt), " "); kette != "/bin/nice -n 19 /bin/ionice -c 3" {
		t.Errorf("ohne chrt: %s", kette)
	}
	keins := func(string) (string, error) { return "", errors.New("fehlt") }
	if kette := schonendeKette(keins); len(kette) != 0 {
		t.Errorf("ohne Hilfsprogramme: %v", kette)
	}
}

// Die Kette muss den Exit-Code des Programms durchreichen — daran erkennt
// CloudForge, ob ffmpeg gescheitert ist.
func TestSchonenderBefehlReichtExitCodeDurch(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("kein sh")
	}
	befehl := schonenderBefehl(context.Background(), sh, "-c", "exit 7")
	var exitFehler *exec.ExitError
	if err := befehl.Run(); !errors.As(err, &exitFehler) || exitFehler.ExitCode() != 7 {
		t.Errorf("Exit-Code 7 erwartet, bekommen %v", err)
	}
}

func TestZeitplanDienstGibtVorrang(t *testing.T) {
	dienst := zeitplanDienst("/home/x/cloudforge/cloudforge", "/home/x/cloudforge/cloudforge.ini")
	for _, zeile := range []string{"Nice=19\n", "CPUSchedulingPolicy=idle\n", "IOSchedulingClass=idle\n"} {
		if !strings.Contains(dienst, zeile) {
			t.Errorf("Dienst ohne %q:\n%s", zeile, dienst)
		}
	}
}
