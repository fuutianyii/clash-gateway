package engine

import "clash-gateway/sys"

type TUNStatus struct {
	AdapterExists bool
	AdapterStatus string
	ClashRunning  bool
	MihomoRunning bool
}

func GetTUNStatus() (*TUNStatus, error) {
	sys.Log("engine", "GetTUNStatus: checking Mihomo adapter")
	status, err := sys.GetAdapterStatus("Mihomo")
	if err != nil {
		sys.LogError("engine", "GetAdapterStatus(Mihomo)", err)
		return nil, err
	}
	sys.LogInfo("engine", "Mihomo adapter status: %s", status)
	ts := &TUNStatus{}
	if status != "NotFound" {
		ts.AdapterExists = true
		ts.AdapterStatus = status
	}
	ok, err := sys.ProcessExists("clash-verge")
	if err == nil {
		ts.ClashRunning = ok
		sys.LogInfo("engine", "clash-verge process: %v", ok)
	}
	ok, err = sys.ProcessExists("verge-mihomo")
	if err == nil {
		ts.MihomoRunning = ok
		sys.LogInfo("engine", "verge-mihomo process: %v", ok)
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
