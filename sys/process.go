package sys

func ProcessExists(name string) (bool, error) {
	script := `if (Get-Process -Name '` + name + `' -ErrorAction SilentlyContinue) { Write-Output 'yes' } else { Write-Output 'no' }`
	out, err := RunPowerShell(script)
	if err != nil {
		return false, err
	}
	return out == "yes", nil
}
