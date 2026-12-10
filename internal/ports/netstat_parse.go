package ports

import (
	"strconv"
	"strings"
)

// parseNetstat turns the text output of `netstat -ano` into rawSocket values.
// It keeps every UDP row and the TCP rows whose state is LISTENING. It is a
// pure function so it can be tested with fixed input.
func parseNetstat(output string) ([]rawSocket, error) {
	var sockets []rawSocket
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		switch {
		case len(fields) >= 5 && strings.ToLower(fields[0]) == "tcp":
			// TCP rows carry a state column: Proto Local Foreign State PID.
			if fields[3] != "LISTENING" {
				continue
			}
			port, err := parsePort(fields[1])
			if err != nil {
				continue
			}
			pid, _ := strconv.Atoi(fields[4])
			sockets = append(sockets, rawSocket{Protocol: "tcp", Port: port, PID: pid})
		case len(fields) >= 4 && strings.ToLower(fields[0]) == "udp":
			// UDP rows have no state column: Proto Local Foreign PID.
			port, err := parsePort(fields[1])
			if err != nil {
				continue
			}
			pid, _ := strconv.Atoi(fields[3])
			sockets = append(sockets, rawSocket{Protocol: "udp", Port: port, PID: pid})
		}
	}
	return sockets, nil
}
