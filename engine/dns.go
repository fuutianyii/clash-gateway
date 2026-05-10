package engine

import (
	"fmt"
	"net"

	"clash-gateway/sys"
)

type DNSStatus struct {
	ListeningOn53 bool
	ListenerPID   int
	IsMihomo      bool
	CanResolve    bool
}

func GetDNSStatus() (*DNSStatus, error) {
	sys.Log("engine", "GetDNSStatus: checking port 53")
	ds := &DNSStatus{}
	listeners, err := sys.GetTCPListeners(53)
	if err != nil {
		sys.LogError("engine", "GetTCPListeners(53)", err)
		return nil, err
	}
	ds.ListeningOn53 = len(listeners) > 0
	sys.LogInfo("engine", "port 53 listeners: %d", len(listeners))
	if ds.ListeningOn53 {
		ds.ListenerPID = listeners[0].PID
		ds.IsMihomo = isPIDMihomo(listeners[0].PID)
		sys.LogInfo("engine", "port 53 PID=%d isMihomo=%v", ds.ListenerPID, ds.IsMihomo)
	}
	ds.CanResolve = testDNSResolution()
	sys.LogInfo("engine", "DNS canResolve: %v", ds.CanResolve)
	return ds, nil
}

func isPIDMihomo(pid int) bool {
	script := fmt.Sprintf(`$p = Get-Process -Id %d -ErrorAction SilentlyContinue; if ($p.ProcessName -like '*mihomo*') { Write-Output 'yes' } else { Write-Output 'no' }`, pid)
	out, err := sys.RunPowerShell(script)
	if err != nil {
		sys.LogError("engine", fmt.Sprintf("isPIDMihomo(%d)", pid), err)
		return false
	}
	return out == "yes"
}

func testDNSResolution() bool {
	_, err := net.LookupHost("www.google.com")
	return err == nil
}
