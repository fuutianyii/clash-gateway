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
	ds := &DNSStatus{}
	listeners, err := sys.GetTCPListeners(53)
	if err != nil {
		return nil, err
	}
	ds.ListeningOn53 = len(listeners) > 0
	if ds.ListeningOn53 {
		ds.ListenerPID = listeners[0].PID
		ds.IsMihomo = isPIDMihomo(listeners[0].PID)
	}
	ds.CanResolve = testDNSResolution()
	return ds, nil
}

func isPIDMihomo(pid int) bool {
	script := fmt.Sprintf(`$p = Get-Process -Id %d -ErrorAction SilentlyContinue; if ($p.ProcessName -like '*mihomo*') { Write-Output 'yes' } else { Write-Output 'no' }`, pid)
	out, err := sys.RunPowerShell(script)
	if err != nil {
		return false
	}
	return out == "yes"
}

func testDNSResolution() bool {
	_, err := net.LookupHost("www.google.com")
	return err == nil
}
