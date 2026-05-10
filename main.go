package main

import (
	"os"

	"clash-gateway/cmd"
	"golang.org/x/sys/windows"
)

func main() {
	// Enable ANSI escape code support on Windows consoles (cmd.exe, etc.)
	enableVirtualTerminal()
	cmd.Execute()
}

func enableVirtualTerminal() {
	stdout := windows.Handle(os.Stdout.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(stdout, &mode); err == nil {
		mode |= windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
		windows.SetConsoleMode(stdout, mode)
	}
}
