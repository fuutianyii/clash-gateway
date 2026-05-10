package engine

import (
	"fmt"

	"clash-gateway/sys"
)

func GatewayOn() error {
	if err := sys.SetIPEnableRouter(true); err != nil {
		return fmt.Errorf("set IPEnableRouter: %w", err)
	}

	installed, err := sys.CheckWindowsFeature("Routing")
	if err != nil {
		return fmt.Errorf("check Routing feature: %w", err)
	}
	if !installed {
		if err := sys.InstallWindowsFeature("Routing"); err != nil {
			return fmt.Errorf("install Routing feature: %w", err)
		}
	}

	if err := sys.EnsureRemoteAccessRunning(); err != nil {
		// RemoteAccess may fail on some Windows Server versions (e.g. 2016).
		// Basic IP forwarding still works with just IPEnableRouter=1.
		// Don't block — continue with the remaining steps.
	}

	exists, err := FirewallRuleExists()
	if err != nil {
		return fmt.Errorf("check firewall rule: %w", err)
	}
	if !exists {
		if err := AddFirewallRule(); err != nil {
			return fmt.Errorf("add firewall rule: %w", err)
		}
	}

	return nil
}

func GatewayOff() error {
	if err := sys.SetIPEnableRouter(false); err != nil {
		return fmt.Errorf("set IPEnableRouter: %w", err)
	}

	status, err := sys.GetServiceStatus("RemoteAccess")
	if err != nil {
		return fmt.Errorf("get RemoteAccess status: %w", err)
	}
	if status == "Running" {
		if err := sys.StopService("RemoteAccess"); err != nil {
			return fmt.Errorf("stop RemoteAccess: %w", err)
		}
	}

	return nil
}

func IsGatewayOn() (bool, error) {
	ipFwd, err := sys.GetIPEnableRouter()
	if err != nil {
		return false, err
	}
	return ipFwd, nil
}

func GatewayForceOn() {
	sys.SetIPEnableRouter(true)
	installed, _ := sys.CheckWindowsFeature("Routing")
	if !installed {
		_ = sys.InstallWindowsFeature("Routing")
	}
	sys.StartService("RemoteAccess")
	exists, _ := FirewallRuleExists()
	if !exists {
		_ = AddFirewallRule()
	}
}

func GatewayForceOff() {
	sys.SetIPEnableRouter(false)
	sys.StopService("RemoteAccess")
}

// Helpers for cmd/status.go
func GetIPEnableRouterForStatus() (bool, error) {
	return sys.GetIPEnableRouter()
}

func RemoteAccessStatus() (string, error) {
	return sys.GetServiceStatus("RemoteAccess")
}
