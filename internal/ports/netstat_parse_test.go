package ports

import "testing"

const sampleNetstat = `Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:1433           0.0.0.0:0              LISTENING       1204
  TCP    [::]:443               [::]:0                 LISTENING       884
  TCP    127.0.0.1:5432         0.0.0.0:0              LISTENING       1000
  TCP    192.168.1.5:5000       10.0.0.1:80            ESTABLISHED     777
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       4
  UDP    0.0.0.0:5353           *:*                                    1204
  UDP    [::]:123               *:*                                    884
  UDP    0.0.0.0:68             *:*                                    900
`

func TestParseNetstat(t *testing.T) {
	sockets, err := parseNetstat(sampleNetstat)
	if err != nil {
		t.Fatalf("parseNetstat devolvió error: %v", err)
	}

	checks := []struct {
		index    int
		protocol string
		port     int
		pid      int
	}{
		{0, "tcp", 1433, 1204}, // TCP LISTENING
		{1, "tcp", 443, 884},   // IPv6 in brackets
		{2, "tcp", 5432, 1000},
		{3, "tcp", 135, 4},     // System PID
		{4, "udp", 5353, 1204}, // UDP
		{5, "udp", 123, 884},   // IPv6 UDP
		{6, "udp", 68, 900},
	}
	if len(sockets) != len(checks) {
		t.Fatalf("esperaba %d sockets, obtuve %d", len(checks), len(sockets))
	}
	for _, c := range checks {
		s := sockets[c.index]
		if s.Protocol != c.protocol || s.Port != c.port || s.PID != c.pid {
			t.Errorf("socket[%d] = %+v, esperaba proto=%s port=%d pid=%d",
				c.index, s, c.protocol, c.port, c.pid)
		}
	}
}

func TestParseNetstatDropsNonListeningTCP(t *testing.T) {
	out := "TCP 192.168.1.5:5000 10.0.0.1:80 ESTABLISHED 777\n" +
		"TCP 0.0.0.0:1433 0.0.0.0:0 LISTENING 1204\n"
	sockets, err := parseNetstat(out)
	if err != nil {
		t.Fatalf("parseNetstat devolvió error: %v", err)
	}
	if len(sockets) != 1 || sockets[0].Port != 1433 {
		t.Errorf("solo la fila LISTENING debe quedar, obtuve %+v", sockets)
	}
}
