MPD_Mon for Windows x64
=========================

MPD_Mon records per-process CPU and I/O, NVIDIA encoder sessions and timestamped events alongside an HWiNFO sensor log. It can also capture Fortnite frame times.

Build from source using the instructions below or extract the full Windows package. MPD_Mon.exe is an unsigned local diagnostic tool. There is no installer or automatic upload. PresentMon.exe is Intel's optional console tool. HWiNFO is separate.

First run
---------
1. Open HWiNFO64 in Sensors-only mode. Set sensor polling to 1000 ms if practical. Start logging to a new CSV and note where you saved it. Check that CPU temperatures, effective clocks, power and thermal limit flags, and GPU usage are present.
2. Start MPD_Mon.exe. Press Enter for process and encoder data alone. For individual frame timings, type Y and press Enter. This requires the optional PresentMon console build and targets FortniteClient-Win64-Shipping.exe. If HWiNFO already captures the FPS data you need, leave this off.
3. Run a short trial with Fortnite active and OBS streaming or recording. Type a note and press Enter to mark an event. Type 1 then Enter for Cricut start and 2 then Enter for Cricut end. These markers record when Enter was pressed. Switching windows can itself affect game FPS. You can also note times separately.
4. Type STOP then Enter. Stop HWiNFO logging. Copy the full path of the HWiNFO CSV and paste it into the prompt. Press Enter to package it with the other logs. A blank line skips it.
5. Check the ZIP in the MPD_Mon folder under your Windows user profile. The original files are retained. Verify apps.csv contains readable CPU values, encoders.csv shows the expected sessions, and frames.csv has rows if requested. Check status.txt for errors. If PresentMon reports ETW access denied, use an account with performance logging rights. Use STOP to allow logs to close.

For the actual test keep OBS outputs and Fortnite settings fixed. Compare the same scene with Design Space closed, open but idle, actively cutting, and idle again. Repeat if practical. Mark OBS output changes too. Do not use the trace alone to infer causality.

Interpretation
--------------
apps.csv sums available per-process CPU percentages by executable name for Cricut, Fortnite, OBS, Chrome and Discord. The grouping is approximate. Compare measured_count with process_count. A zero process count means no matching name. A blank means no usable interval. processes.csv includes other executable names, parent and process IDs and process I/O rates. I/O includes non-disk transfers. CPU is CPU time divided by elapsed time and logical CPU count, so one busy logical CPU is 5% on a 20-thread PC. This differs from Windows frequency-adjusted utilization. Very short processes can be missed.

encoders.csv uses NVIDIA NVML on GPU index 0. Count is repeated for each session. Session FPS is encoder telemetry, separate from game FPS. Missing driver support is logged. frames.csv is raw PresentMon output and can be large. Keep the main Fortnite swap chain when analyzing. CSV timestamps in MPD_Mon include the local UTC offset. Check the time format of HWiNFO and PresentMon when joining the files. The ZIP bundles the logs without merging or changing the originals. It can contain private application names, sensor identifiers, paths and notes. Review it before sharing.

Build
-----
Use Go 1.23 or newer in the project directory. For Windows x64 run

```powershell
go test ./...
go build -trimpath -o MPD_Mon.exe .
```

For frame capture, place the optional PresentMon binary beside MPD_Mon.exe.
The optional executable is the unmodified PresentMon-2.6.1-x64.exe renamed PresentMon.exe. MPD_Mon checks the SHA-256 digest before launching it.
[Download PresentMon 2.6.1 from Intel](https://github.com/GameTechDev/PresentMon/releases/tag/v2.6.1)
