package engine

import (
	"fmt"

	"clash-gateway/sys"
)

func GatewayOn() error {
	sys.Log("engine", "GatewayOn: starting")

	if err := sys.SetIPEnableRouter(true); err != nil {
		sys.LogError("engine", "set IPEnableRouter", err)
		return fmt.Errorf("set IPEnableRouter: %w", err)
	}
	sys.LogOK("engine", "set IPEnableRouter=1")

	installed, err := sys.CheckWindowsFeature("Routing")
	if err != nil {
		sys.LogError("engine", "check Routing feature", err)
		return fmt.Errorf("check Routing feature: %w", err)
	}
	sys.LogInfo("engine", "Routing feature installed: %v", installed)
	if !installed {
		if err := sys.InstallWindowsFeature("Routing"); err != nil {
			sys.LogError("engine", "install Routing feature", err)
			return fmt.Errorf("install Routing feature: %w", err)
		}
		sys.LogOK("engine", "install Routing feature")
	}

	if err := sys.EnsureRemoteAccessRunning(); err != nil {
		sys.LogInfo("engine", "RemoteAccess: %v (non-fatal, continuing)", err)
	} else {
		sys.LogOK("engine", "RemoteAccess running")
	}

	exists, err := FirewallRuleExists()
	if err != nil {
		sys.LogError("engine", "check firewall rule", err)
		return fmt.Errorf("check firewall rule: %w", err)
	}
	sys.LogInfo("engine", "firewall rule exists: %v", exists)
	if !exists {
		if err := AddFirewallRule(); err != nil {
			sys.LogError("engine", "add firewall rule", err)
			return fmt.Errorf("add firewall rule: %w", err)
		}
		sys.LogOK("engine", "add firewall rule")
	}

	sys.LogOK("engine", "GatewayOn complete")
	return nil
}

func GatewayOff() error {
	sys.Log("engine", "GatewayOff: starting")

	if err := sys.SetIPEnableRouter(false); err != nil {
		sys.LogError("engine", "set IPEnableRouter=0", err)
		return fmt.Errorf("set IPEnableRouter: %w", err)
	}
	sys.LogOK("engine", "set IPEnableRouter=0")

	status, err := sys.GetServiceStatus("RemoteAccess")
	if err != nil {
		sys.LogError("engine", "get RemoteAccess status", err)
		return fmt.Errorf("get RemoteAccess status: %w", err)
	}
	sys.LogInfo("engine", "RemoteAccess status: %s", status)
	if status == "Running" {
		if err := sys.StopService("RemoteAccess"); err != nil {
			sys.LogError("engine", "stop RemoteAccess", err)
			return fmt.Errorf("stop RemoteAccess: %w", err)
		}
		sys.LogOK("engine", "stop RemoteAccess")
	}

	sys.LogOK("engine", "GatewayOff complete")
	return nil
}

func IsGatewayOn() (bool, error) {
	ipFwd, err := sys.GetIPEnableRouter()
	if err != nil {
		sys.LogError("engine", "IsGatewayOn check", err)
		return false, err
	}
	sys.LogInfo("engine", "IsGatewayOn: IPEnableRouter=%v", ipFwd)
	return ipFwd, nil
}

func GatewayForceOn() {
	sys.Log("engine", "GatewayForceOn: starting")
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
	sys.LogOK("engine", "GatewayForceOn complete")
}

func GatewayForceOff() {
	sys.Log("engine", "GatewayForceOff: starting")
	sys.SetIPEnableRouter(false)
	sys.StopService("RemoteAccess")
	sys.LogOK("engine", "GatewayForceOff complete")
}

func GetIPEnableRouterForStatus() (bool, error) {
	return sys.GetIPEnableRouter()
}

func RemoteAccessStatus() (string, error) {
	return sys.GetServiceStatus("RemoteAccess")
}
