package engine

import (
	"strings"

	"clash-gateway/sys"
)

const fwRuleName = "Allow Forwarded Traffic for Clash Gateway"

func FirewallRuleExists() (bool, error) {
	escaped := strings.ReplaceAll(fwRuleName, "'", "''")
	script := `$rule = Get-NetFirewallRule -DisplayName '` + escaped + `' -PolicyStore PersistentStore -ErrorAction SilentlyContinue; if ($rule) { Write-Output 'yes' } else { Write-Output 'no' }`
	out, err := sys.RunPowerShell(script)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "yes", nil
}

func AddFirewallRule() error {
	escaped := strings.ReplaceAll(fwRuleName, "'", "''")
	script := `New-NetFirewallRule -DisplayName '` + escaped + `' -Direction Inbound -Action Allow -Enabled True -Profile Any -ErrorAction Stop | Out-Null; Write-Output 'OK'`
	out, err := sys.RunPowerShell(script)
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "OK" {
		return &sys.PowerShellError{Script: script, Stderr: out}
	}
	return nil
}

func RemoveFirewallRule() error {
	escaped := strings.ReplaceAll(fwRuleName, "'", "''")
	script := `Remove-NetFirewallRule -DisplayName '` + escaped + `' -ErrorAction SilentlyContinue; Write-Output 'OK'`
	_, err := sys.RunPowerShell(script)
	return err
}
