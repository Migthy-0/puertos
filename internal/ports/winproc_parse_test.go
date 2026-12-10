package ports

import "testing"

const sampleWindowsProcs = `[
  {"pid":1433,"name":"sqlservr.exe","cmd":"","svc":"MSSQLSERVER"},
  {"pid":884,"name":"node.exe","cmd":"node server.js","svc":""},
  {"pid":5353,"name":"svchost.exe","cmd":"","svc":"Dnscache"},
  {"pid":4,"name":"System","cmd":null,"svc":null}
]`

func TestParseWindowsProcs(t *testing.T) {
	table, err := parseWindowsProcs([]byte(sampleWindowsProcs))
	if err != nil {
		t.Fatalf("parseWindowsProcs devolvió error: %v", err)
	}

	checks := []struct {
		pid  int
		name string
		cmd  string
		svc  string
	}{
		{1433, "sqlservr.exe", "", "MSSQLSERVER"}, // service-mapped pid, empty cmd
		{884, "node.exe", "node server.js", ""},
		{5353, "svchost.exe", "", "Dnscache"},
		{4, "System", "", ""}, // null cmd/svc collapse to empty
	}
	for _, c := range checks {
		info, ok := table[c.pid]
		if !ok {
			t.Errorf("pid %d no está en la tabla", c.pid)
			continue
		}
		if info.Name != c.name || info.Cmd != c.cmd || info.Svc != c.svc {
			t.Errorf("pid %d = %+v, esperaba name=%q cmd=%q svc=%q", c.pid, info, c.name, c.cmd, c.svc)
		}
	}
	if len(table) != len(checks) {
		t.Errorf("esperaba %d filas, obtuve %d", len(checks), len(table))
	}
}
