package sys

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ensureJSONArray wraps a single JSON object in an array if needed,
// so callers always unmarshal into a slice.
func ensureJSONArray(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "[]"
	}
	if !strings.HasPrefix(raw, "[") {
		raw = "[" + raw + "]"
	}
	return raw
}

type DefaultRoute struct {
	Destination string
	NextHop     string
	Interface   string
	Metric      int
}

type InterfaceForwarding struct {
	Name       string
	Forwarding bool
}

type TCPListener struct {
	LocalAddress string
	LocalPort    int
	PID          int
}

func GetDefaultRoutes() ([]DefaultRoute, error) {
	script := `Get-NetRoute -DestinationPrefix '0.0.0.0/0' -AddressFamily IPv4 | Select-Object DestinationPrefix, NextHop, InterfaceAlias, RouteMetric | ConvertTo-Json`
	out, err := RunPowerShell(script)
	if err != nil {
		return nil, err
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, nil
	}
	raw := ensureJSONArray(out)
	var items []struct {
		DestinationPrefix string `json:"DestinationPrefix"`
		NextHop           string `json:"NextHop"`
		InterfaceAlias    string `json:"InterfaceAlias"`
		RouteMetric       int    `json:"RouteMetric"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, err
	}
	var routes []DefaultRoute
	for _, item := range items {
		routes = append(routes, DefaultRoute{
			Destination: item.DestinationPrefix,
			NextHop:     item.NextHop,
			Interface:   item.InterfaceAlias,
			Metric:      item.RouteMetric,
		})
	}
	return routes, nil
}

func GetInterfaceForwarding() ([]InterfaceForwarding, error) {
	script := `Get-NetIPInterface -AddressFamily IPv4 | Where-Object { $_.InterfaceAlias -notlike '*Loopback*' } | Select-Object InterfaceAlias, Forwarding | ConvertTo-Json`
	out, err := RunPowerShell(script)
	if err != nil {
		return nil, err
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, nil
	}
	raw := ensureJSONArray(out)
	var items []struct {
		InterfaceAlias string `json:"InterfaceAlias"`
		Forwarding     string `json:"Forwarding"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, err
	}
	var results []InterfaceForwarding
	for _, item := range items {
		results = append(results, InterfaceForwarding{
			Name:       item.InterfaceAlias,
			Forwarding: item.Forwarding == "Enabled",
		})
	}
	return results, nil
}

func GetTCPListeners(port int) ([]TCPListener, error) {
	script := `Get-NetTCPConnection -LocalPort ` + strconv.Itoa(port) + ` -ErrorAction SilentlyContinue | Select-Object LocalAddress, LocalPort, OwningProcess | ConvertTo-Json`
	out, err := RunPowerShell(script)
	if err != nil {
		return nil, err
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, nil
	}
	raw := ensureJSONArray(out)
	var items []struct {
		LocalAddress  string `json:"LocalAddress"`
		LocalPort     int    `json:"LocalPort"`
		OwningProcess int    `json:"OwningProcess"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, err
	}
	var results []TCPListener
	for _, item := range items {
		results = append(results, TCPListener{
			LocalAddress: item.LocalAddress,
			LocalPort:    item.LocalPort,
			PID:          item.OwningProcess,
		})
	}
	return results, nil
}

// HasMihomoDefaultRoute checks if there is a default route via the Mihomo TUN gateway (198.18.0.2).
// Uses "route print -4" which works on ALL Windows versions without requiring PowerShell modules.
func HasMihomoDefaultRoute() (bool, error) {
	out, err := RunCmd("route", "print", "-4")
	if err != nil {
		return false, err
	}
	// Look for a line like:    0.0.0.0          0.0.0.0       198.18.0.2 ...
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 4 && fields[0] == "0.0.0.0" && fields[3] == "198.18.0.2" {
			return true, nil
		}
	}
	return false, nil
}

func GetAdapterStatus(name string) (string, error) {
	escaped := strings.ReplaceAll(name, "'", "''")
	script := `$adapter = Get-NetAdapter -Name '` + escaped + `' -ErrorAction SilentlyContinue; if ($adapter) { Write-Output $adapter.Status } else { Write-Output 'NotFound' }`
	out, err := RunPowerShell(script)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func InstallWindowsFeature(name string) error {
	escaped := strings.ReplaceAll(name, "'", "''")
	script := `$result = Install-WindowsFeature -Name '` + escaped + `' -WarningAction SilentlyContinue; if ($result.ExitCode -eq 'Success') { Write-Output 'OK' } else { Write-Output $result.ExitCode }`
	out, err := RunPowerShell(script)
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "OK" {
		return &PowerShellError{Script: script, Stderr: out}
	}
	return nil
}

func CheckWindowsFeature(name string) (bool, error) {
	escaped := strings.ReplaceAll(name, "'", "''")
	script := `$f = Get-WindowsFeature -Name '` + escaped + `' -ErrorAction SilentlyContinue; if ($f.Installed) { Write-Output 'yes' } else { Write-Output 'no' }`
	out, err := RunPowerShell(script)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "yes", nil
}
