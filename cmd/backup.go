package cmd

import (
	"clash-gateway/engine"
	"clash-gateway/output"
	"github.com/spf13/cobra"
)

var backupCmd = &cobra.Command{
	Use:   "backup [path]",
	Short: "Backup Clash Verge Rev configuration",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dst := ""
		if len(args) > 0 {
			dst = args[0]
		}
		output.Header("备份 Clash 配置")
		if err := engine.BackupConfig(dst); err != nil {
			output.Error("备份失败: %v", err)
			return err
		}
		if dst == "" {
			dst = "./backup"
		}
		output.Success("配置已备份到: %s", dst)
		return nil
	},
}
