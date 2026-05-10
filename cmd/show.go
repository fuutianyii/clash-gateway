package cmd

import (
	"fmt"
	"net"

	"clash-gateway/output"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Print configuration guide for external devices",
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Header("外部设备旁路由配置指引")
		fmt.Println()

		localIP := getLocalIP()

		output.Section("在该设备上手动设置网络参数:")
		fmt.Println()
		output.Table(
			[]string{"设置项", "值"},
			[][]string{
				{"默认网关", localIP},
				{"DNS 服务器", localIP},
				{"IP 地址", "保持当前不变（或手动指定）"},
				{"子网掩码", "255.255.255.0"},
			},
		)
		fmt.Println()
		output.Info("注意: 不要使用 DHCP 自动获取，否则网关会被设为路由器 IP。")
		output.Info("      或者在路由器 DHCP 设置中将网关改为 %s。", localIP)
		fmt.Println()
		output.Info("配置完成后，访问 whatismyipaddress.com 确认出口 IP 是否已变为 Clash 节点 IP。")
		return nil
	},
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "192.168.1.x"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			if ipnet.IP.IsPrivate() {
				return ipnet.IP.String()
			}
		}
	}
	return "192.168.1.x"
}
