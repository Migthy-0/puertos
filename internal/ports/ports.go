// Package ports joins the listening sockets reported by `ss` with the
// process details available under /proc.
package ports

import (
	"fmt"
	"sort"
)

// Risk levels for killing a process.
const (
	RiskNone     = ""
	RiskInfra    = "infra"
	RiskCritical = "critical"
)

// Port is one listening socket enriched with its process information.
type Port struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"` // "tcp" or "udp"
	PID      int    `json:"pid"`
	Process  string `json:"process"`
	Command  string `json:"command"`
	Cwd      string `json:"cwd"`
	IsDev    bool   `json:"isDev"`
	IsSystem bool   `json:"isSystem"`
	IsMine   bool   `json:"isMine"`

	// Risk explains how dangerous it is to stop this process.
	Risk       string `json:"risk"`
	RiskReason string `json:"riskReason"`
	Unit       string `json:"unit"` // systemd unit, when known
}

// DevPorts are the common development ports highlighted in the UI.
var DevPorts = map[int]bool{
	4321: true, // astro dev
	3000: true, // react / next
	5173: true, // vite
	1433: true, // sql server
}

// List returns every listening socket enriched with /proc data,
// deduplicated by protocol+port and sorted by port.
func List() ([]Port, error) {
	raw, err := listenSockets()
	if err != nil {
		return nil, err
	}

	// Deduplicate by protocol+port+PID: two different processes can share
	// a multicast UDP port (e.g. mDNS on 5353), so keep both. The same
	// process bound to several interfaces collapses into one row.
	best := map[string]Port{}
	for _, r := range raw {
		p := r.enrich()
		key := fmt.Sprintf("%s:%d:%d", p.Protocol, p.Port, p.PID)
		if _, ok := best[key]; !ok {
			best[key] = p
		}
	}

	list := make([]Port, 0, len(best))
	for _, p := range best {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Port != list[j].Port {
			return list[i].Port < list[j].Port
		}
		return list[i].Protocol < list[j].Protocol
	})
	return list, nil
}
