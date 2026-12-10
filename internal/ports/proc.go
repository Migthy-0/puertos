package ports

import (
	"fmt"
	"os"
	"strings"
	"syscall"
)

// enrich fills Cwd, Command, IsMine, IsSystem and Risk from /proc.
func (r rawSocket) enrich() Port {
	p := Port{
		Port:     r.Port,
		Protocol: r.Protocol,
		PID:      r.PID,
		Process:  r.Process,
		IsDev:    DevPorts[r.Port],
	}
	if r.PID <= 0 {
		// We could not read the owner, so it belongs to root: unsafe to stop.
		p.Risk = RiskCritical
		p.RiskReason = "proceso de root; no puedo inspeccionarlo"
		return p
	}
	p.Command = readCmdline(r.PID)
	p.Cwd = readCwd(r.PID)
	p.IsMine = ownedByMe(r.PID)
	p.IsSystem = ownedByRoot(r.PID)

	scope, unit := procScope(r.PID)
	p.Unit = unit
	p.Risk, p.RiskReason = classifyRisk(p.Process, p.IsSystem, scope)
	return p
}

// procScope reads the cgroup of a process and reports whether it runs under
// the system slice (OS services) or the user slice (your apps). It also
// returns the systemd unit name when one is visible.
func procScope(pid int) (scope, unit string) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	if err != nil {
		return "", ""
	}

	for _, line := range strings.Split(string(b), "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		path := parts[2]
		switch {
		case strings.HasPrefix(path, "/system.slice"):
			return "system", unitFromPath(path)
		case strings.HasPrefix(path, "/user.slice"):
			return "user", ""
		case strings.HasPrefix(path, "/machine.slice"):
			return "machine", unitFromPath(path)
		}
	}
	return "", ""
}

// unitFromPath turns ".../sshd.service" into "sshd.service".
func unitFromPath(path string) string {
	idx := strings.LastIndex(path, "/")
	if idx == -1 {
		return ""
	}
	return path[idx+1:]
}

// readCwd returns the working directory of a process. In Linux
// /proc/<pid>/cwd is a symlink to that directory; Readlink resolves it.
func readCwd(pid int) string {
	dir, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
	if err != nil {
		return ""
	}
	return dir
}

// readCmdline returns the full command line. Arguments are separated by
// the NUL byte, so we split on it and join with spaces.
func readCmdline(pid int) string {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return ""
	}
	args := strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
	return strings.Join(args, " ")
}

// ownedByMe reports whether the process belongs to the current user.
func ownedByMe(pid int) bool {
	uid, ok := procUID(pid)
	return ok && uid == os.Getuid()
}

// ownedByRoot reports whether the process belongs to root (system).
func ownedByRoot(pid int) bool {
	uid, ok := procUID(pid)
	return ok && uid == 0
}

// procUID returns the owner UID of a process, and whether it could be read.
func procUID(pid int) (int, bool) {
	info, err := os.Stat(fmt.Sprintf("/proc/%d", pid))
	if err != nil {
		return 0, false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(stat.Uid), true
}
