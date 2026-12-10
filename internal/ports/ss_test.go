package ports

import "testing"

const sampleSS = `Netid State Recv-Q Send-Q Local Address:Port Peer Address:Port Process
tcp LISTEN 0 128 0.0.0.0:22 0.0.0.0:* users:(("sshd",pid=1234,fd=3))
tcp LISTEN 0 511 [::]:4321 [::]:* users:(("node",pid=5678,fd=20))
udp UNCONN 0 0 0.0.0.0:68 0.0.0.0:* users:(("dhclient",pid=800,fd=6))
tcp LISTEN 0 128 *:3306 *:* 
`

func TestParseSS(t *testing.T) {
	sockets, err := parseSS(sampleSS)
	if err != nil {
		t.Fatalf("parseSS devolvió error: %v", err)
	}
	if len(sockets) != 4 {
		t.Fatalf("esperaba 4 sockets, obtuve %d", len(sockets))
	}

	checks := []struct {
		index    int
		protocol string
		port     int
		process  string
		pid      int
	}{
		{0, "tcp", 22, "sshd", 1234},
		{1, "tcp", 4321, "node", 5678},
		{2, "udp", 68, "dhclient", 800},
		{3, "tcp", 3306, "", 0},
	}
	for _, c := range checks {
		s := sockets[c.index]
		if s.Protocol != c.protocol || s.Port != c.port || s.Process != c.process || s.PID != c.pid {
			t.Errorf("socket[%d] = %+v, esperaba proto=%s port=%d process=%q pid=%d",
				c.index, s, c.protocol, c.port, c.process, c.pid)
		}
	}
}

func TestParsePort(t *testing.T) {
	cases := map[string]int{
		"0.0.0.0:22":  22,
		"[::]:4321":   4321,
		"*:3306":      3306,
		"127.0.0.1:9": 9,
	}
	for addr, want := range cases {
		got, err := parsePort(addr)
		if err != nil {
			t.Fatalf("parsePort(%q) devolvió error: %v", addr, err)
		}
		if got != want {
			t.Errorf("parsePort(%q) = %d, esperaba %d", addr, got, want)
		}
	}

	if _, err := parsePort("0.0.0.0"); err == nil {
		t.Error("parsePort(\"0.0.0.0\") debió fallar por no tener puerto")
	}
}

func TestParseProcess(t *testing.T) {
	name, pid := parseProcess(`users:(("sshd",pid=1234,fd=3))`)
	if name != "sshd" || pid != 1234 {
		t.Errorf("parseProcess = (%q, %d), esperaba (%q, %d)", name, pid, "sshd", 1234)
	}

	name, pid = parseProcess("")
	if name != "" || pid != 0 {
		t.Errorf("parseProcess(\"\") = (%q, %d), esperaba vacío", name, pid)
	}
}
