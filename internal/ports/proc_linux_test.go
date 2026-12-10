//go:build linux

package ports

import "testing"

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
