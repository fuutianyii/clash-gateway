package cmd

import (
	"os"

	"clash-gateway/engine"
	"clash-gateway/output"
	"github.com/spf13/cobra"
)

var healthCmd = &cobra.Command{
	Use:   "health",
	Short: "Run health check and exit with status code",
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Header("健康检查")
		results := engine.RunHealthCheck()
		allPassed := true
		for _, r := range results {
			if r.Passed {
				output.OK(r.Step)
			} else {
				output.Fail(r.Step, r.Detail)
				allPassed = false
			}
		}
		if !allPassed {
			os.Exit(1)
		}
		output.Success("所有检查通过")
		return nil
	},
}
