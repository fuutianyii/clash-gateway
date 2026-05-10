package sys

import (
	"bytes"
	"os/exec"
	"strings"
)

func RunPowerShell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return "", &PowerShellError{
			Script: script,
			Stderr: strings.TrimSpace(stderr.String()),
			Err:    err,
		}
	}
	return strings.TrimSpace(stdout.String()), nil
}

type PowerShellError struct {
	Script string
	Stderr string
	Err    error
}

func (e *PowerShellError) Error() string {
	return "powershell: " + e.Stderr
}

func (e *PowerShellError) Unwrap() error {
	return e.Err
}
