package sys

import "strings"

func ProcessExists(name string) (bool, error) {
	escaped := strings.ReplaceAll(name, "'", "''")
	script := `if (Get-Process -Name '` + escaped + `' -ErrorAction SilentlyContinue) { Write-Output 'yes' } else { Write-Output 'no' }`
	out, err := RunPowerShell(script)
	if err != nil {
		return false, err
	}
	return out == "yes", nil
}
