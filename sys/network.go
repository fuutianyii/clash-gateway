package sys

import (
	"encoding/json"
	"strconv"
	"strings"
)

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
	raw := strings.TrimSpace(out)
	var routes []DefaultRoute
	if strings.HasPrefix(raw, "[") {
		var items []struct {
			DestinationPrefix string `json:"DestinationPrefix"`
			NextHop           string `json:"NextHop"`
			InterfaceAlias    string `json:"InterfaceAlias"`
			RouteMetric       int    `json:"RouteMetric"`
		}
		if err := json.Unmarshal([]byte(raw), &items); err != nil {
			return nil, err
		}
		for _, item := range items {
			routes = append(routes, DefaultRoute{
				Destination: item.DestinationPrefix,
				NextHop:     item.NextHop,
				Interface:   item.InterfaceAlias,
				Metric:      item.RouteMetric,
			})
		}
	} else {
		var item struct {
			DestinationPrefix string `json:"DestinationPrefix"`
			NextHop           string `json:"NextHop"`
			InterfaceAlias    string `json:"InterfaceAlias"`
			RouteMetric       int    `json:"RouteMetric"`
		}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return nil, err
		}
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
	var results []InterfaceForwarding
	raw := strings.TrimSpace(out)
	if strings.HasPrefix(raw, "[") {
		var items []struct {
			InterfaceAlias string `json:"InterfaceAlias"`
			Forwarding     string `json:"Forwarding"`
		}
		if err := json.Unmarshal([]byte(raw), &items); err != nil {
			return nil, err
		}
		for _, item := range items {
			results = append(results, InterfaceForwarding{
				Name:       item.InterfaceAlias,
				Forwarding: item.Forwarding == "Enabled",
			})
		}
	} else {
		var item struct {
			InterfaceAlias string `json:"InterfaceAlias"`
			Forwarding     string `json:"Forwarding"`
		}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return nil, err
		}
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
	var results []TCPListener
	raw := strings.TrimSpace(out)
	if strings.HasPrefix(raw, "[") {
		var items []struct {
			LocalAddress  string `json:"LocalAddress"`
			LocalPort     int    `json:"LocalPort"`
			OwningProcess int    `json:"OwningProcess"`
		}
		if err := json.Unmarshal([]byte(raw), &items); err != nil {
			return nil, err
		}
		for _, item := range items {
			results = append(results, TCPListener{
				LocalAddress: item.LocalAddress,
				LocalPort:    item.LocalPort,
				PID:          item.OwningProcess,
			})
		}
	} else {
		var item struct {
			LocalAddress  string `json:"LocalAddress"`
			LocalPort     int    `json:"LocalPort"`
			OwningProcess int    `json:"OwningProcess"`
		}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return nil, err
		}
		results = append(results, TCPListener{
			LocalAddress: item.LocalAddress,
			LocalPort:    item.LocalPort,
			PID:          item.OwningProcess,
		})
	}
	return results, nil
}

func GetAdapterStatus(name string) (string, error) {
	script := `$adapter = Get-NetAdapter -Name '` + name + `' -ErrorAction SilentlyContinue; if ($adapter) { Write-Output $adapter.Status } else { Write-Output 'NotFound' }`
	out, err := RunPowerShell(script)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func InstallWindowsFeature(name string) error {
	script := `$result = Install-WindowsFeature -Name '` + name + `' -WarningAction SilentlyContinue; if ($result.ExitCode -eq 'Success') { Write-Output 'OK' } else { Write-Output $result.ExitCode }`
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
	script := `$f = Get-WindowsFeature -Name '` + name + `' -ErrorAction SilentlyContinue; if ($f.Installed) { Write-Output 'yes' } else { Write-Output 'no' }`
	out, err := RunPowerShell(script)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "yes", nil
}
