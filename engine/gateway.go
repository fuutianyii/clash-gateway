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
		return fmt.Errorf("start RemoteAccess: %w", err)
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
	if !ipFwd {
		return false, nil
	}
	status, err := sys.GetServiceStatus("RemoteAccess")
	if err != nil {
		return false, err
	}
	return status == "Running", nil
}

func GatewayForceOn() error {
	if err := sys.SetIPEnableRouter(true); err != nil {
		return fmt.Errorf("set IPEnableRouter: %w", err)
	}
	installed, _ := sys.CheckWindowsFeature("Routing")
	if !installed {
		_ = sys.InstallWindowsFeature("Routing")
	}
	sys.StartService("RemoteAccess")
	exists, _ := FirewallRuleExists()
	if !exists {
		_ = AddFirewallRule()
	}
	return nil
}

func GatewayForceOff() error {
	if err := sys.SetIPEnableRouter(false); err != nil {
		return err
	}
	sys.StopService("RemoteAccess")
	return nil
}

// Helpers for cmd/status.go
func GetIPEnableRouterForStatus() (bool, error) {
	return sys.GetIPEnableRouter()
}

func RemoteAccessStatus() (string, error) {
	return sys.GetServiceStatus("RemoteAccess")
}
