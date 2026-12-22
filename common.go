package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type sample struct {
	start, cpu, read, write uint64
	hasIO                   bool
	at                      time.Time
}

func delta(a, b sample, n int) (cpu, read, write string) {
	dt := b.at.Sub(a.at).Seconds()
	if a.start != b.start || dt <= 0 || b.cpu < a.cpu || n < 1 {
		return
	}
	cpu = fmt.Sprintf("%.3f", float64(b.cpu-a.cpu)/1e5/dt/float64(n))
	if a.hasIO && b.hasIO && b.read >= a.read && b.write >= a.write {
		read = fmt.Sprintf("%.0f", float64(b.read-a.read)/dt)
		write = fmt.Sprintf("%.0f", float64(b.write-a.write)/dt)
	}
	return
}
func pack(dir, hw string) (err error) {
	f, e := os.OpenFile(dir+".zip", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	z := zip.NewWriter(f)
	defer func() {
		if e := z.Close(); err == nil {
			err = e
		}
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			os.Remove(f.Name())
		}
	}()
	add := func(path, name string) error {
		src, e := os.Open(path)
		if e != nil {
			return e
		}
		defer src.Close()
		dst, e := z.Create(name)
		if e != nil {
			return e
		}
		_, e = io.Copy(dst, src)
		return e
	}
	files, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	for _, p := range files {
		if p.Type().IsRegular() {
			if e := add(filepath.Join(dir, p.Name()), p.Name()); e != nil {
				return e
			}
		}
	}
	if hw != "" {
		if !strings.EqualFold(filepath.Ext(hw), ".csv") {
			return fmt.Errorf("expected a CSV")
		}
		return add(hw, "HWiNFO.csv")
	}
	return nil
}

type group struct {
	count, measured int
	cpu             float64
}

func category(name string) string {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "cricut"):
		return "Cricut"
	case strings.HasPrefix(n, "fortniteclient"):
		return "Fortnite"
	case n == "obs64.exe" || strings.HasPrefix(n, "obs-browser"):
		return "OBS"
	case n == "chrome.exe":
		return "Chrome"
	case strings.HasPrefix(n, "discord"):
		return "Discord"
	}
	return ""
}
