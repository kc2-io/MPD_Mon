package main

import (
	"flag"
	"fmt"
	"strings"
	"time"
)

const sampleInterval = 5 * time.Second

func frameOption(args []string) (bool, error) {
	flags := flag.NewFlagSet("MPD_Mon", flag.ContinueOnError)
	frames := flags.Bool("frames", false, "enable per-frame Fortnite logging with PresentMon")
	if err := flags.Parse(args); err != nil {
		return false, err
	}
	if flags.NArg() != 0 {
		return false, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	return *frames, nil
}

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
