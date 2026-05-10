package cmd

import (
	"clash-gateway/engine"
	"clash-gateway/output"
	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore [path]",
	Short: "Restore Clash Verge Rev configuration from backup",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		src := ""
		if len(args) > 0 {
			src = args[0]
		}
		output.Header("恢复 Clash 配置")
		if err := engine.RestoreConfig(src); err != nil {
			output.Error("恢复失败: %v", err)
			return err
		}
		if src == "" {
			src = "./backup"
		}
		output.Success("配置已从 %s 恢复", src)
		output.Warn("", "请重启 Clash Verge Rev 使配置生效")
		return nil
	},
}
