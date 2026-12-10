package ports

import "testing"

func TestClassifyRisk(t *testing.T) {
	cases := []struct {
		name     string
		process  string
		isSystem bool
		scope    string
		want     string
	}{
		{"root owned daemon", "sshd", true, "system", RiskCritical},
		{"system slice unit", "systemd-resolve", false, "system", RiskCritical},
		{"container network helper", "pasta.avx2", false, "user", RiskInfra},
		{"container network helper rootless", "slirp4netns", false, "user", RiskInfra},
		{"ordinary app", "spotify", false, "user", RiskNone},
		{"unknown scope, own process", "node", false, "", RiskNone},
		{"empty process name", "", false, "", RiskNone},
	}

	for _, c := range cases {
		got, _ := classifyRisk(c.process, c.isSystem, c.scope)
		if got != c.want {
			t.Errorf("%s: classifyRisk(%q, system=%v, scope=%q) = %q, esperaba %q",
				c.name, c.process, c.isSystem, c.scope, got, c.want)
		}
	}
}

func TestClassifyRiskGivesReason(t *testing.T) {
	if _, reason := classifyRisk("sshd", true, "system"); reason == "" {
		t.Error("los procesos críticos deben explicar el motivo")
	}
}

func TestUnitFromPath(t *testing.T) {
	cases := map[string]string{
		"/system.slice/sshd.service":             "sshd.service",
		"/system.slice/systemd-resolved.service": "systemd-resolved.service",
		"/system.slice":                          "system.slice",
		"":                                       "",
	}
	for path, want := range cases {
		if got := unitFromPath(path); got != want {
			t.Errorf("unitFromPath(%q) = %q, esperaba %q", path, got, want)
		}
	}
}
