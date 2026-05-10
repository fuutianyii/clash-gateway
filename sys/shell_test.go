package sys

import "testing"

func TestRunPowerShell_Output(t *testing.T) {
	out, err := RunPowerShell("Write-Output 'hello'")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if out != "hello" {
		t.Fatalf("expected 'hello', got %q", out)
	}
}

func TestRunPowerShell_Error(t *testing.T) {
	_, err := RunPowerShell("Get-Command _nonexistent_")
	if err == nil {
		t.Fatal("expected error for failing command, got nil")
	}
}
