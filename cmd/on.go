package cmd

import (
	"fmt"

	"clash-gateway/engine"
	"clash-gateway/output"
	"github.com/spf13/cobra"
)

var forceOn bool

var onCmd = &cobra.Command{
	Use:   "on",
	Short: "Enable sidecar gateway mode",
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Header("开启旁路由模式")
		var err error
		if forceOn {
			engine.GatewayForceOn()
		} else {
			err = engine.GatewayOn()
		}
		if err != nil {
			output.Error("开启失败: %v", err)
			return err
		}
		output.Success("旁路由模式已开启")
		fmt.Println()
		output.Section("外部设备请配置:")
		output.Info("默认网关:  此电脑的局域网 IP")
		output.Info("DNS 服务器: 此电脑的局域网 IP")
		fmt.Println()
		output.Info("使用 'clash-gateway status' 查看详细状态")
		return nil
	},
}

func init() {
	onCmd.Flags().BoolVar(&forceOn, "force", false, "强制开启，跳过验证")
}
