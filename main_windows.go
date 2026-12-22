package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func stamp() string { return time.Now().Format("2006-01-02T15:04:05.000Z07:00") }
func frames(dir string, log *os.File) func() {
	skip := func() {}
	exe, e := os.Executable()
	must(e)
	bin := filepath.Join(filepath.Dir(exe), "PresentMon.exe")
	raw, e := os.ReadFile(bin)
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "809c339627136cb618b1c702a330045614d90bed42a9a4c74f0d817d8142845a" {
		fmt.Println("PresentMon missing or unexpected version. Skipping frames.")
		return skip
	}
	session := fmt.Sprintf("MPD_Mon-%d", os.Getpid())
	out := filepath.Join(dir, "frames.csv")
	cmd := exec.Command(bin, "--session_name", session, "--process_name", "FortniteClient-Win64-Shipping.exe", "--date_time", "--no_track_input", "--no_console_stats", "--output_file", out)
	cmd.Stdout = log
	cmd.Stderr = log
	if e := cmd.Start(); e != nil {
		fmt.Println(e)
		return skip
	}
	done := make(chan struct{})
	go func() {
		e := cmd.Wait()
		close(done)
		if e != nil {
			fmt.Println("PresentMon exited. Check status.txt for permissions or errors.", e)
		}
	}()
	return func() {
		select {
		case <-done:
			return
		default:
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		stop := exec.CommandContext(ctx, bin, "--session_name", session, "--terminate_existing_session")
		stop.Stdout = log
		stop.Stderr = log
		_ = stop.Run()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			fmt.Println("PresentMon timeout. Last frames may be missing.")
			_ = cmd.Process.Kill()
			<-done
		}
		if s, e := os.Stat(out); e != nil || s.Size() < 1024 {
			fmt.Println("No substantial frame log. Check status.txt and the game process name.")
		}
	}
}
func capture(dir string, withFrames bool, lines <-chan string) {
	log, e := os.Create(filepath.Join(dir, "status.txt"))
	must(e)
	defer log.Close()
	fmt.Fprintf(log, "Start %s, logical CPUs %d, frames requested %t\n", stamp(), runtime.NumCPU(), withFrames)
	create := func(name, header string) (*csv.Writer, func()) {
		f, e := os.Create(filepath.Join(dir, name+".csv"))
		must(e)
		w := csv.NewWriter(f)
		must(w.Write(strings.Split(header, ",")))
		return w, func() { w.Flush(); must(f.Close()); must(w.Error()) }
	}
	summary, end := create("apps", "time,group,process_count,measured_count,cpu_pct_machine")
	defer end()
	proc, end := create("processes", "time,exe,pid,parent_pid,cpu_pct_machine,read_bytes_sec,write_bytes_sec,status")
	defer end()
	enc, end := create("encoders", "time,count,session,pid,exe,codec_id,width,height,encoder_fps,latency_us")
	defer end()
	marks, end := create("events", "time,event")
	defer end()
	mark := func(m string) {
		t := stamp()
		must(marks.Write([]string{t, m}))
		marks.Flush()
		must(marks.Error())
		fmt.Println(t, m)
	}
	a, e := nv()
	if e != nil {
		fmt.Println("NVENC tracking unavailable:", e)
		fmt.Fprintln(log, e)
	} else {
		defer a.close()
	}
	if withFrames {
		stop := frames(dir, log)
		defer stop()
	}
	fmt.Println("Enter 1 for Cricut start, 2 for Cricut end, or type any event note. Type STOP and press Enter to finish.")
	mark("Capture started")
	var prev state
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	warned := false
	for {
		t := stamp()
		var names map[uint32]string
		prev, names, e = snapshot(prev, t, proc, summary)
		must(e)
		if a != nil {
			if err := a.log(t, names, enc); err != nil && !warned {
				warned = true
				fmt.Println(err)
				fmt.Fprintln(log, t, err)
			}
		}
		summary.Flush()
		must(summary.Error())
		proc.Flush()
		enc.Flush()
		must(proc.Error())
		must(enc.Error())
	wait:
		for {
			select {
			case <-tick.C:
				break wait
			case line, ok := <-lines:
				if !ok || strings.EqualFold(line, "STOP") {
					mark("Capture stopped")
					return
				}
				switch line {
				case "1":
					line = "Cricut start"
				case "2":
					line = "Cricut end"
				case "":
					continue
				}
				mark(line)
			}
		}
	}
}
func main() {
	lines := make(chan string)
	go func() {
		defer close(lines)
		in := bufio.NewScanner(os.Stdin)
		for in.Scan() {
			lines <- strings.TrimSpace(in.Text())
		}
	}()
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("Capture error:", e)
		}
		fmt.Println("Press Enter to close.")
		<-lines
	}()
	root, e := os.UserHomeDir()
	must(e)
	dir := filepath.Join(root, "MPD_Mon", time.Now().Format("20060102-150405"))
	must(os.MkdirAll(filepath.Dir(dir), 0700))
	must(os.Mkdir(dir, 0700))
	fmt.Println("Saving to", dir)
	fmt.Println("Start HWiNFO CSV logging first. Add per-frame Fortnite capture? [y/N] then Enter")
	line, ok := <-lines
	if !ok {
		return
	}
	capture(dir, strings.EqualFold(line, "y"), lines)
	fmt.Println("Stop HWiNFO logging. Paste the full path to its CSV, or press Enter to skip.")
	for {
		hw := strings.Trim(<-lines, "\"")
		if hw != "" {
			s, e := os.Stat(hw)
			if e != nil || !s.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(hw), ".csv") {
				fmt.Println("CSV not found. Retry or press Enter to skip.")
				continue
			}
		}
		fmt.Println("Compressing...")
		must(pack(dir, hw))
		fmt.Println("Saved", dir+".zip")
		return
	}
}
