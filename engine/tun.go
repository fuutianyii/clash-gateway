package engine

import (
	"time"

	"clash-gateway/sys"
)

type TUNStatus struct {
	AdapterExists bool
	AdapterStatus string
	ClashRunning  bool
	MihomoRunning bool
}

func GetTUNStatus() (*TUNStatus, error) {
	sys.Log("engine", "GetTUNStatus: checking Mihomo adapter")
	ts := &TUNStatus{}

	// Retry adapter check — the TUN adapter may take a few seconds to appear after Clash starts.
	var status string
	var err error
	for attempt := 1; attempt <= 5; attempt++ {
		status, err = sys.GetAdapterStatus("Mihomo")
		if err != nil {
			sys.LogError("engine", "GetAdapterStatus(Mihomo)", err)
			sys.LogInfo("engine", "GetAdapterStatus attempt %d failed, retrying...", attempt)
			return nil, err
		}
		sys.LogInfo("engine", "Mihomo adapter status (attempt %d): %s", attempt, status)
		if status != "NotFound" && status != "" {
			break
		}
		if attempt < 5 {
			time.Sleep(2 * time.Second)
		}
	}

	if status != "NotFound" && status != "" {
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
