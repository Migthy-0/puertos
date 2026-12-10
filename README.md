# puertos

A terminal app (TUI) that answers *"what is listening on my machine, and where does it come from?"*. Built to learn Go, shipped as a single binary with no daemon, no network port and no sudo.

## Stack

- Go, stdlib for the data layer (`ss -tulpn`, `/proc`).
- Bubble Tea + Lip Gloss for the terminal UI (pure Go, no system dependencies).
- Runs entirely in the terminal; it does not open any port itself.

## Features

- Lists every listening socket: port, protocol, PID, process, full command and working directory (cwd).
- Groups entries by project (cwd) and highlights dev ports (4321, 3000, 5173, 1433).
- Filter by port, process or project; toggle "dev only".
- Kill a process only after a confirmation that shows name, PID and command, with an extra warning for system or foreign processes.
- Open a project folder in your file manager (`xdg-open`).
- Manual refresh with a "last refresh ago" clock.

## Keys

- `↑`/`↓` or `j`/`k`: move
- `enter`: kill selected (opens confirmation)
- `o`: open the selected project's folder
- `r`: refresh
- `/`: filter, `esc`: clear / close filter
- `d`: toggle "dev only"
- `q`: quit

## Build & run

```sh
go build -o puertos .
./puertos
```

## Test

```sh
go test ./...
```
