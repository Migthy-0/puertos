# puertos

A terminal app (TUI) that answers *"what is listening on my machine, and where does it come from?"*. Built to learn Go, shipped as a single binary with no daemon, no network port and no sudo.

## Stack

- Go, stdlib for the data layer (`ss -tulpn` + `/proc` on Linux, `netstat -ano` + PowerShell on Windows).
- Bubble Tea + Lip Gloss for the terminal UI (pure Go, no system dependencies).
- Runs entirely in the terminal; it does not open any port itself.

## Features

- Lists every listening socket as a table: port, protocol, PID, process, full command and working directory (cwd).
- Filter tabs with live counts: `todos`, `desarrollo`, `críticos`, `infra`.
- Each project renders as its own table under a header band, with zebra-striped rows (two alternating colours) so the eye follows a line across the columns.
- Groups entries by project (cwd) and highlights dev ports (4321, 3000, 5173, 1433).
- Flags risky targets with evidence, not guesses: `crítico` when the process is root-owned or runs under `/system.slice` (DNS, printing, NTP, SSH), and `infra` when it is container networking (pasta, slirp4netns, rootlessport). The confirmation dialog names the systemd unit and the real consequence.
- Filter by port, process or project inside the active tab.
- Kill a process only after a confirmation that shows name, PID and command, with an extra warning for system or foreign processes.
- Open a project folder in your file manager (`xdg-open` on Linux, `explorer` on Windows).
- Manual refresh with a "last refresh ago" clock.

## Keys

- `↑`/`↓` or `j`/`k`: move
- `←`/`→`, `tab`/`shift+tab` or `1`-`4`: switch filter tab
- `enter`: kill selected (opens confirmation)
- `o`: open the selected project's folder
- `r`: refresh
- `/`: filter inside the active tab, `esc`: clear / close filter
- `d`: jump to the `desarrollo` tab
- `q`: quit

## Build & run

### Linux

```sh
go build -o puertos .
./puertos
```

### Windows

Cross-compile from any machine with the Go toolchain:

```sh
GOOS=windows GOARCH=amd64 go build -o puertos.exe .
```

Then run `puertos.exe` in PowerShell, Windows Terminal or cmd. It uses only what
Windows already ships: `netstat`, `tasklist`, `taskkill`, `explorer` and PowerShell
(`Get-CimInstance`, available since Windows 8).

## What differs per platform

| | Linux | Windows |
|---|---|---|
| Listening sockets | `ss -tulpn` | `netstat -ano` |
| Process name and command | `/proc/<pid>/cmdline` | PowerShell `Win32_Process` |
| Risk evidence | root-owned or `/system.slice` unit | a running Windows service (`Win32_Service`) |
| Stop a process | `SIGTERM` | `taskkill /PID <n> /T` |
| Open a folder | `xdg-open` | `explorer` |

### Honest limits on Windows

- **No working directory.** Windows does not expose a process's cwd, so ports cannot be
  grouped by project there; they appear under "sin proyecto" instead of inventing one.
  "Abrir carpeta" is therefore unavailable.
- **Ownership is not verified.** Windows does not tell us cheaply who owns a process, so
  `puertos` does not claim a process is yours. The safety warning comes from the risk
  tags (`crítico` for services, `infra` for container plumbing).
- **No graceful signal.** `taskkill` is closer to closing a window than to `SIGTERM`;
  some programs ignore it and the UI reports the real error.

## Test

```sh
go test ./...
```

The parsers for both platforms are pure functions tested on any operating system, so
`go test ./...` covers the Windows parsing too. What only a real Windows machine can
prove is the behaviour of the commands themselves.

## License

MIT. See [LICENSE](LICENSE).
