package ports

import "encoding/json"

// parseWindowsProcs turns the JSON emitted by the PowerShell process query
// into a procTable. It is a pure function so it can be tested with fixed input.
func parseWindowsProcs(data []byte) (procTable, error) {
	var rows []struct {
		PID  int    `json:"pid"`
		Name string `json:"name"`
		Cmd  string `json:"cmd"`
		Svc  string `json:"svc"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	table := make(procTable, len(rows))
	for _, r := range rows {
		table[r.PID] = procInfo{PID: r.PID, Name: r.Name, Cmd: r.Cmd, Svc: r.Svc}
	}
	return table, nil
}
