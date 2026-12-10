# puertos

A local web app that answers *"what is listening on my machine, and where does it come from?"*. Built to learn Go, served entirely from a single binary.

## Stack

- **Backend**: Go, stdlib only. Runs `ss -tulpn` and reads `/proc`.
- **Frontend**: Astro + TypeScript with a Material You look, embedded in the binary with `//go:embed`.
- Listens only on `127.0.0.1`, never exposed to the network.

## How it works

- `GET /api/ports` lists every listening socket (port, protocol, PID, process, full command, cwd) by parsing `ss -tulpn` and enriching with `/proc/<pid>/cwd` and `/proc/<pid>/cmdline`.
- `POST /api/kill` validates a PID (numeric, exists, owned by you) and sends `SIGTERM`. Commands are always run with separate arguments, never through a shell.
- `POST /api/open` opens a folder in the file manager via `xdg-open` (validated absolute directory).
- Development ports `4321`, `3000`, `5173` and `1433` are highlighted.

## Build

```sh
# 1. Build the frontend (outputs to internal/server/dist)
pnpm --dir web install
pnpm --dir web build

# 2. Build the single binary
go build -o puertos .

# 3. Run it (listens on 127.0.0.1:8787)
./puertos
```

## Test

```sh
go test ./...
```
