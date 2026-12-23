MPD_Mon for Windows x64
=========================

MPD_Mon records per-process CPU and I/O, NVIDIA encoder sessions and timestamped events alongside an HWiNFO sensor log. It can also capture Fortnite frame times.

Download MPD_Mon.exe from the GitHub prerelease or build from source below. Versions through v0.1.0-alpha.2 are unsigned. For signed releases, verify the publisher in Properties > Digital Signatures. There is no installer or automatic upload. PresentMon.exe is Intel's optional console tool. HWiNFO is separate.

First run
---------
1. In HWiNFO64 Sensors-only mode set the Global Polling Period to **5000 ms** and click **Set** if shown. Start a new sensor CSV. HWiNFO controls its own interval and file location.
2. Double-click MPD_Mon.exe. It takes a baseline immediately, then samples processes and NVENC sessions every five seconds. PresentMon is off by default. Keep the Fortnite FPS counter visible in the VOD.
3. Type a note and press Enter to mark an event. Use `1` for Cricut start and `2` for Cricut end. Markers are recorded when submitted without waiting for the next sample. A note with a visible VOD timestamp helps align the clocks. Switching windows can itself affect game FPS.
4. Type `STOP` and press Enter, then stop HWiNFO separately. Find the plain CSV files and status.txt in the timestamped folder under `%USERPROFILE%\MPD_Mon`. MPD_Mon leaves the HWiNFO CSV where you saved it. No compression or upload occurs.
5. Check apps.csv and encoders.csv after a short trial. CPU and I/O rates average over the elapsed interval. Brief peaks can be diluted and encoder sessions shorter than five seconds can go unseen. For individual frame times, explicitly run `.\MPD_Mon.exe --frames` from PowerShell with PresentMon installed beside it. This targets FortniteClient-Win64-Shipping.exe. Check status.txt if no frames appear.

For the actual test keep OBS outputs and Fortnite settings fixed. Compare the same scene with Design Space closed, open but idle, actively cutting, and idle again. Repeat if practical. Mark OBS output changes too. Do not use the trace alone to infer causality.

Interpretation
--------------
apps.csv sums available per-process CPU percentages by executable name for Cricut, Fortnite, OBS, Chrome and Discord. The grouping is approximate. Compare measured_count with process_count. A zero process count means no matching name. A blank means no usable interval. processes.csv includes other executable names, parent and process IDs and process I/O rates. I/O includes non-disk transfers. CPU is CPU time divided by elapsed time and logical CPU count, so one busy logical CPU is 5% on a 20-thread PC. This differs from Windows frequency-adjusted utilization. Very short processes can be missed.

encoders.csv uses NVIDIA NVML on GPU index 0. Count is repeated for each session. Session FPS is encoder telemetry, separate from game FPS. Missing driver support is logged. frames.csv is raw PresentMon output and can be large. Keep the main Fortnite swap chain when analyzing. CSV timestamps in MPD_Mon include the local UTC offset. Check the time format of HWiNFO and PresentMon when joining the files. Review logs for private application names, sensor identifiers, paths and notes before sharing.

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

Windows release signing
-----------------------
Push a new v-prefixed tag on a reviewed main commit. The Windows executable
workflow runs tests, vet and a build. Check the tag and commit before approving
the release-windows deployment. Only the signing job requests GitHub OIDC
credentials for Azure Artifact Signing. It checks the signature chain, exact
publisher and timestamp before computing SHA-256.

Download MPD_Mon-signed-windows-x64 from that run. Publish its MPD_Mon.exe
and SHA256SUMS.txt together as release assets. Never publish internal-unsigned
or rebuild the executable after signing. The workflow does not publish a release.
