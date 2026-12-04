// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !linux

package main

// Autogroups gibt es nur unter Linux (vorrang_linux.go). Diese Fassung dient
// nur dazu, dass sich der Quelltext auf dem Entwicklungsrechner übersetzen lässt.
func sitzungZurueckstellen() (zurueck func()) { return func() {} }
