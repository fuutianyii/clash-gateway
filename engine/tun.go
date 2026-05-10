package engine

import "clash-gateway/sys"

type TUNStatus struct {
	AdapterExists bool
	AdapterStatus string
	ClashRunning  bool
	MihomoRunning bool
}

func GetTUNStatus() (*TUNStatus, error) {
	status, err := sys.GetAdapterStatus("Mihomo")
	if err != nil {
		return nil, err
	}
	ts := &TUNStatus{}
	if status != "NotFound" {
		ts.AdapterExists = true
		ts.AdapterStatus = status
	}
	ok, err := sys.ProcessExists("clash-verge")
	if err == nil {
		ts.ClashRunning = ok
	}
	ok, err = sys.ProcessExists("verge-mihomo")
	if err == nil {
		ts.MihomoRunning = ok
	}
	return ts, nil
}

func IsTUNReady() bool {
	ts, err := GetTUNStatus()
	if err != nil {
		return false
	}
	return ts.AdapterExists && ts.AdapterStatus == "Up" && ts.MihomoRunning
}
