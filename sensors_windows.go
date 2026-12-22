package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

func str(i uint32) string { return strconv.FormatUint(uint64(i), 10) }

var ioCounters = syscall.NewLazyDLL("kernel32.dll").NewProc("GetProcessIoCounters")

func query(pid uint32) (s sample, ok bool) {
	h, e := syscall.OpenProcess(0x1000, false, pid)
	if e != nil {
		return
	}
	defer syscall.CloseHandle(h)
	var creation, end, k, u syscall.Filetime
	if syscall.GetProcessTimes(h, &creation, &end, &k, &u) != nil {
		return
	}
	ticks := func(t syscall.Filetime) uint64 { return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime) }
	var counters [6]uint64
	r, _, _ := ioCounters.Call(uintptr(h), uintptr(unsafe.Pointer(&counters)))
	return sample{ticks(creation), ticks(k) + ticks(u), counters[3], counters[4], r != 0, time.Now()}, true
}

type state map[uint32]sample

func snapshot(prev state, stamp string, w, summary *csv.Writer) (state, map[uint32]string, error) {
	next := state{}
	groups := map[string]group{}
	names := map[uint32]string{}
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return prev, names, e
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = syscall.Process32First(h, &p); e == nil; e = syscall.Process32Next(h, &p) {
		id := p.ProcessID
		if id == 0 {
			continue
		}
		name := syscall.UTF16ToString(p.ExeFile[:])
		names[id] = name
		cpu, r, b := "", "", ""
		status := "unavailable"
		if s, ok := query(id); ok {
			next[id] = s
			status = "baseline"
			if a, ok := prev[id]; ok {
				cpu, r, b = delta(a, s, runtime.NumCPU())
				if cpu != "" {
					status = "ok"
				}
			}
		}
		if key := category(name); key != "" {
			g := groups[key]
			g.count++
			if cpu != "" {
				v, _ := strconv.ParseFloat(cpu, 64)
				g.cpu += v
				g.measured++
			}
			groups[key] = g
		}
		if e := w.Write([]string{stamp, name, str(id), str(p.ParentProcessID), cpu, r, b, status}); e != nil {
			return next, names, e
		}
	}
	for _, key := range []string{"Cricut", "Fortnite", "OBS", "Chrome", "Discord"} {
		g := groups[key]
		total := ""
		if g.measured > 0 || g.count == 0 {
			total = fmt.Sprintf("%.3f", g.cpu)
		}
		if err := summary.Write([]string{stamp, key, strconv.Itoa(g.count), strconv.Itoa(g.measured), total}); err != nil {
			return next, names, err
		}
	}
	if e == syscall.ERROR_NO_MORE_FILES {
		e = nil
	}
	return next, names, e
}

type encoder struct {
	dll      *syscall.LazyDLL
	device   uintptr
	sessions *syscall.LazyProc
}

func nv() (*encoder, error) {
	d := syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "nvml.dll"))
	init, dev, get := d.NewProc("nvmlInit_v2"), d.NewProc("nvmlDeviceGetHandleByIndex_v2"), d.NewProc("nvmlDeviceGetEncoderSessions")
	for _, p := range []*syscall.LazyProc{init, dev, get, d.NewProc("nvmlShutdown")} {
		if e := p.Find(); e != nil {
			return nil, e
		}
	}
	if r, _, _ := init.Call(); r != 0 {
		return nil, fmt.Errorf("NVML init %d", r)
	}
	a := &encoder{dll: d, sessions: get}
	if r, _, _ := dev.Call(0, uintptr(unsafe.Pointer(&a.device))); r != 0 {
		a.close()
		return nil, fmt.Errorf("GPU 0 unavailable %d", r)
	}
	return a, nil
}
func (a *encoder) close() { a.dll.NewProc("nvmlShutdown").Call() }
func (a *encoder) log(stamp string, names map[uint32]string, w *csv.Writer) error {
	var s [64][8]uint32
	n := uint32(len(s))
	rc, _, _ := a.sessions.Call(a.device, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&s)))
	if rc != 0 || n > 64 {
		return fmt.Errorf("NVML sessions error %d, count %d", rc, n)
	}
	if n == 0 {
		return w.Write([]string{stamp, "0", "", "", "", "", "", "", "", ""})
	}
	for _, v := range s[:n] {
		if e := w.Write([]string{stamp, str(n), str(v[0]), str(v[1]), names[v[1]], str(v[3]), str(v[4]), str(v[5]), str(v[6]), str(v[7])}); e != nil {
			return e
		}
	}
	return nil
}
