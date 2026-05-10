package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "clash-gateway",
	Short: "Manage Windows sidecar gateway for Clash Verge Rev",
	Long: `clash-gateway is a tool to enable/disable Windows IP forwarding
so other devices on the LAN can route through Clash without proxy settings.`,
	SilenceUsage: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
