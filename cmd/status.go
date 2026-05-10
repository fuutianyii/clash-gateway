package cmd

import (
	"fmt"
	"os"

	"clash-gateway/engine"
	"clash-gateway/output"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current gateway status",
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Header("旁路由状态")

		on, err := engine.IsGatewayOn()
		if err != nil {
			output.Fail("旁路由模式", err.Error())
		} else if on {
			output.OK("旁路由模式")
		} else {
			output.Fail("旁路由模式", "未开启")
		}

		ipFwd, err := engine.GetIPEnableRouterForStatus()
		if err != nil {
			output.Fail("IP 转发", err.Error())
		} else if ipFwd {
			output.OK("IP 转发")
		} else {
			output.Fail("IP 转发", "未启用")
		}

		svcStatus, err := engine.RemoteAccessStatus()
		if err != nil {
			output.Fail("RemoteAccess", err.Error())
		} else if svcStatus == "Running" {
			output.OK("RemoteAccess")
		} else {
			output.Fail("RemoteAccess", svcStatus)
		}

		ts, err := engine.GetTUNStatus()
		if err != nil {
			output.Fail("TUN 网卡", err.Error())
		} else if ts.AdapterExists && ts.AdapterStatus == "Up" {
			output.OK("TUN 网卡")
		} else {
			output.Fail("TUN 网卡", ts.AdapterStatus)
		}

		if ts != nil && ts.MihomoRunning {
			output.OK("Clash Mihomo")
		} else {
			output.Fail("Clash Mihomo", "未运行")
		}

		if engine.IsMihomoRoutePreferred() {
			output.OK("默认路由")
		} else {
			output.Fail("默认路由", "Mihomo TUN 路由未生效")
		}

		ds, err := engine.GetDNSStatus()
		if err != nil {
			output.Fail("DNS 监听", err.Error())
		} else if ds.ListeningOn53 && ds.IsMihomo {
			output.OK("DNS 监听")
		} else {
			output.Fail("DNS 监听", "Mihomo 未监听 :53")
		}

		if engine.CheckInternetForStatus() {
			output.OK("外网连通")
		} else {
			output.Fail("外网连通", "无法访问")
		}

		fmt.Println()
		output.Section("外部设备配置指引")
		output.Info("默认网关:  此电脑的局域网 IP")
		output.Info("DNS 服务器: 此电脑的局域网 IP")

		if !engine.IsHealthy() {
			os.Exit(1)
		}
		return nil
	},
}
