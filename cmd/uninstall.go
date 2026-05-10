package cmd

import (
	"clash-gateway/output"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Remove Windows service",
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Header("卸载 Windows 服务")
		m, err := mgr.Connect()
		if err != nil {
			output.Error("无法连接服务管理器 (需要管理员权限): %v", err)
			return err
		}
		defer m.Disconnect()
		s, err := m.OpenService("ClashGateway")
		if err != nil {
			output.Warn("", "服务不存在")
			return nil
		}
		defer s.Close()
		q, _ := s.Query()
		if q.State != svc.Stopped {
			s.Control(svc.Stop)
		}
		if err := s.Delete(); err != nil {
			output.Error("删除服务失败: %v", err)
			return err
		}
		output.Success("服务 'ClashGateway' 已卸载")
		return nil
	},
}
