package cmd

import (
	"clash-gateway/engine"
	"clash-gateway/output"
	"github.com/spf13/cobra"
)

var forceOff bool

var offCmd = &cobra.Command{
	Use:   "off",
	Short: "Disable sidecar gateway mode",
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Header("关闭旁路由模式")
		var err error
		if forceOff {
			engine.GatewayForceOff()
		} else {
			err = engine.GatewayOff()
		}
		if err != nil {
			output.Error("关闭失败: %v", err)
			return err
		}
		output.Success("旁路由模式已关闭")
		return nil
	},
}

func init() {
	offCmd.Flags().BoolVar(&forceOff, "force", false, "强制关闭，不确认")
}
