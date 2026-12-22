package main

import (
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
func TestCaptureDefaults(t *testing.T) {
	if sampleInterval != 5*time.Second {
		t.Fatal(sampleInterval)
	}
	for _, tc := range []struct {
		args []string
		want bool
	}{{nil, false}, {[]string{"--frames"}, true}, {[]string{"--frames=false"}, false}} {
		got, err := frameOption(tc.args)
		if err != nil || got != tc.want {
			t.Fatalf("args %v: %t, %v", tc.args, got, err)
		}
	}
}

func TestFiveSecondRates(t *testing.T) {
	a := sample{at: time.Now(), hasIO: true}
	b := sample{at: a.at.Add(sampleInterval), cpu: 10000000, read: 10000, write: 5000, hasIO: true}
	cpu, read, write := delta(a, b, 20)
	if cpu != "1.000" || read != "2000" || write != "1000" {
		t.Fatal(cpu, read, write)
	}
}
