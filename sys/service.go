package sys

import (
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const remoteAccessService = "RemoteAccess"

func ServiceExists(name string) (bool, error) {
	m, err := mgr.Connect()
	if err != nil {
		return false, err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return false, nil
	}
	s.Close()
	return true, nil
}

func StartService(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return err
	}
	defer s.Close()
	return s.Start()
}

func StopService(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return err
	}
	defer s.Close()
	_, err = s.Control(svc.Stop)
	return err
}

func GetServiceStatus(name string) (string, error) {
	m, err := mgr.Connect()
	if err != nil {
		return "", err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return "", err
	}
	defer s.Close()
	q, err := s.Query()
	if err != nil {
		return "", err
	}
	switch q.State {
	case svc.Running:
		return "Running", nil
	case svc.Stopped:
		return "Stopped", nil
	case svc.StartPending:
		return "StartPending", nil
	case svc.StopPending:
		return "StopPending", nil
	default:
		return "Unknown", nil
	}
}

func SetServiceStartup(name string, auto bool) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return err
	}
	defer s.Close()
	cfg, err := s.Config()
	if err != nil {
		return err
	}
	if auto {
		cfg.StartType = mgr.StartAutomatic
	} else {
		cfg.StartType = mgr.StartManual
	}
	return s.UpdateConfig(cfg)
}

func EnsureRemoteAccessRunning() error {
	status, err := GetServiceStatus(remoteAccessService)
	if err != nil {
		LogError("sys", "GetServiceStatus(RemoteAccess)", err)
		return err
	}
	LogInfo("sys", "RemoteAccess status: %s", status)
	if status != "Running" {
		// Ensure service is not disabled (set to Automatic).
		Log("sys", "RemoteAccess not running, configuring...")
		SetServiceStartup(remoteAccessService, true)

		// Windows Server requires RRAS to be configured before it can start.
		if err := configureRRAS(); err != nil {
			LogError("sys", "configureRRAS", err)
		}

		if err := StartService(remoteAccessService); err != nil {
			LogError("sys", "StartService(RemoteAccess)", err)
			return err
		}
		LogOK("sys", "RemoteAccess started")
		time.Sleep(2 * time.Second)
	}
	return nil
}

// configureRRAS installs the IP routing component so RemoteAccess can start.
// On Windows Server, the service is disabled until explicitly configured.
func configureRRAS() error {
	// Try netsh first (works on most versions)
	Log("sys", "configureRRAS: trying netsh routing ip install")
	_, err := RunPowerShell("netsh routing ip install 2>$null")
	if err != nil {
		LogError("sys", "netsh routing ip install", err)
		// Fallback: try Install-RemoteAccess (Server 2016+)
		Log("sys", "configureRRAS: trying Install-RemoteAccess fallback")
		_, err = RunPowerShell("Install-RemoteAccess -VpnType RoutingOnly -WarningAction SilentlyContinue 2>$null")
		if err != nil {
			LogError("sys", "Install-RemoteAccess fallback", err)
		}
	}
	return err
}
