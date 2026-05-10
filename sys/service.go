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

	// If the service is in a transitional state, wait for it to settle.
	if status == "StopPending" || status == "StartPending" {
		Log("sys", "RemoteAccess is %s, waiting for stable state...", status)
		for i := 0; i < 10; i++ {
			time.Sleep(1 * time.Second)
			status, err = GetServiceStatus(remoteAccessService)
			if err != nil {
				LogError("sys", "GetServiceStatus(RemoteAccess)", err)
				return err
			}
			if status != "StopPending" && status != "StartPending" {
				break
			}
		}
		LogInfo("sys", "RemoteAccess status after wait: %s", status)
	}

	if status != "Running" {
		// Ensure service is not disabled (set to Automatic).
		Log("sys", "RemoteAccess not running, configuring...")
		SetServiceStartup(remoteAccessService, true)

		// Windows Server may require RRAS to be configured before it can start.
		configureRRAS()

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
// On Windows Server, the service may be disabled until explicitly configured.
// All methods are best-effort — the service may start successfully even if they fail.
func configureRRAS() {
	// Method 1: netsh routing (works on most versions, deprecated on newer)
	Log("sys", "configureRRAS: trying netsh routing ip install")
	_, err := RunPowerShell("netsh routing ip install 2>$null")
	if err != nil {
		LogInfo("sys", "configureRRAS: netsh routing ip install unavailable: %v", err)
	} else {
		LogOK("sys", "configureRRAS: netsh routing ip install")
		return
	}

	// Method 2: dism /online /enable-feature (Server 2019+)
	Log("sys", "configureRRAS: trying dism routing feature")
	_, err = RunPowerShell("dism /online /enable-feature /featurename:Routing /all /quiet /norestart 2>$null")
	if err != nil {
		LogInfo("sys", "configureRRAS: dism routing feature unavailable: %v", err)
	} else {
		LogOK("sys", "configureRRAS: dism routing feature")
		return
	}

	// Method 3: Install-RemoteAccess cmdlet (only if RemoteAccess module is available)
	Log("sys", "configureRRAS: checking Install-RemoteAccess availability")
	exists, _ := RunPowerShell("Get-Command Install-RemoteAccess -ErrorAction SilentlyContinue; if ($?) { Write-Output 'yes' } else { Write-Output 'no' }")
	if exists == "yes" {
		Log("sys", "configureRRAS: trying Install-RemoteAccess")
		_, err = RunPowerShell("Install-RemoteAccess -VpnType RoutingOnly -WarningAction SilentlyContinue 2>$null")
		if err != nil {
			LogInfo("sys", "configureRRAS: Install-RemoteAccess failed: %v", err)
		} else {
			LogOK("sys", "configureRRAS: Install-RemoteAccess")
			return
		}
	} else {
		LogInfo("sys", "configureRRAS: Install-RemoteAccess cmdlet not available, skipping")
	}

	LogInfo("sys", "configureRRAS: all methods tried, continuing (service may still start)")
}
