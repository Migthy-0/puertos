# Portabilidad a Windows

`puertos` hoy depende de Linux (ss, /proc, xdg-open, señales). El objetivo es que el
mismo binario fuente compile y se comporte igual en Windows, sin romper Linux.

## Specs

- **S1** — "por si alguien mas lo instala funcione exactamente igual": el binario debe
  compilar para Windows (`GOOS=windows GOARCH=amd64 go build`) y ofrecer la misma
  interfaz: pestañas, cebra, etiquetas, leyenda, confirmación al matar y abrir carpeta.
- **S2** — Misma información por puerto donde el sistema la exponga: puerto, protocolo,
  PID, nombre del proceso, comando completo.
- **S3** — Honestidad de datos: Windows no expone el directorio de trabajo (cwd) de un
  proceso. Donde no haya dato, la interfaz debe decirlo, nunca inventarlo.
- **S4** — El riesgo se clasifica con evidencia, no con listas de nombres: en Linux por
  dueño root y *slice* de systemd; en Windows por servicio del sistema y ayudantes de
  contenedores.
- **S5** — "por eso queria que los textos fueran descriptivos ... pensando en otros":
  todo el texto visible sigue en español, descriptivo, y la leyenda explica las etiquetas.
- **S6** — Regresión cero en Linux: el comportamiento actual y sus pruebas se conservan.
- **S7** — Los parsers de salida de comandos deben ser funciones puras y probarse en
  cualquier sistema operativo (sin ejecutar ningún comando en las pruebas).

## Tasks

- **T1 · linux (commit)** — Separar la capa de plataforma con build tags: `listenSockets`,
  `enrichSocket`, `validatePIDOS`, `signalTerm` y `openWithSystem` por sistema operativo;
  parsers puros en archivos compartidos. Linux debe quedar idéntico (S6, S7).
- **T2 · windows (commit)** — Escáner con `netstat -ano` + una llamada de PowerShell
  (`Win32_Process` + `Win32_Service`); matar con `taskkill`; abrir carpeta con `explorer`.
  Clasificación de riesgo por servicio del sistema e infra de contenedores (S1-S5).
- **T3 · docs (commit)** — README con build para Windows, requisitos y límites honestos (S3, S5).

## Log

- **L1** — "si instalo esto en windows funciona?" — verificado: no compila
  (`undefined: syscall.Kill`, `undefined: syscall.Stat_t`) y además usaría `ss`, `/proc`,
  `xdg-open` y systemd, que no existen en Windows.
- **L2** — "Sí, hazlo portable" — autorizado el trabajo con build tags.
- **L3** — "ahora si tienes via libre a portrearlo asi tal cual a windows, por si alguien
  mas lo instala funcione exactamente igual, por eso queria que los textos fueran
  descriptivos mi amor, pensando en otros" — autorización explícita y criterio de
  comportamiento idéntico + textos descriptivos.
- **L4** — "puedes hacer que el moverse entre pestañas sea con las felchas de navegacion
  tambien, es deicr con tab y flechas" — hecho antes de T1 (commit 3d69681).
- **L5** — T1+T2 implementados: `internal/ports` separado por build tags (`linux`/`windows`)
  con parsers puros compartidos (`ss_parse.go`, `netstat_parse.go`, `winproc_parse.go`).
  Verificado: `gofmt -l internal main.go` limpio, `go vet ./...` limpio,
  `GOOS=windows go vet ./...` limpio, `go test ./...` OK (14 tests),
  `go build -o /tmp/puertos-linux .` OK,
  `GOOS=windows GOARCH=amd64 go build -o /tmp/puertos.exe .` OK (PE32+).
  Regresión cero: el `ss -tulpn` real parseado por el código nuevo produce 72 filas
  idénticas a las del código anterior.
