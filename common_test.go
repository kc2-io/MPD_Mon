package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDelta(t *testing.T) {
	a := sample{1, 100, 300, 200, true, time.Now()}
	b := sample{1, 20000100, 2300, 8200, true, a.at.Add(2 * time.Second)}
	c, r, w := delta(a, b, 20)
	if c != "5.000" || r != "1000" || w != "4000" {
		t.Fatal(c, r, w)
	}
	b.start++
	if c, _, _ := delta(a, b, 20); c != "" {
		t.Fatal("reused pid")
	}
}
func TestCategory(t *testing.T) {
	if category("Cricut Design Space.exe") != "Cricut" || category("obs-browser-page.exe") != "OBS" || category("other.exe") != "" {
		t.Fatal("group")
	}
}
func TestZip(t *testing.T) {
	d := t.TempDir()
	dir := filepath.Join(d, "run")
	os.Mkdir(dir, 0700)
	hw := filepath.Join(d, "hardware.csv")
	os.WriteFile(hw, []byte("sensor"), 0600)
	os.WriteFile(filepath.Join(dir, "apps.csv"), []byte("cpu"), 0600)
	if err := pack(dir, hw); err != nil {
		t.Fatal(err)
	}
	z, e := zip.OpenReader(dir + ".zip")
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 2 || z.File[1].Name != "HWiNFO.csv" {
		t.Fatal(z.File)
	}
	if pack(dir, hw) == nil {
		t.Fatal("overwriting")
	}
}
