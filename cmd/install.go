package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"clash-gateway/output"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/svc/mgr"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install as Windows service (auto-start)",
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Header("安装 Windows 服务")
		exePath, err := os.Executable()
		if err != nil {
			output.Error("无法获取当前程序路径: %v", err)
			return err
		}
		exePath, err = filepath.Abs(exePath)
		if err != nil {
			output.Error("无法解析路径: %v", err)
			return err
		}
		m, err := mgr.Connect()
		if err != nil {
			output.Error("无法连接服务管理器 (需要管理员权限): %v", err)
			return err
		}
		defer m.Disconnect()

		s, err := m.OpenService("ClashGateway")
		if err == nil {
			s.Close()
			output.Warn("", "服务已存在，请先运行 'clash-gateway uninstall' 卸载旧服务")
			return fmt.Errorf("service already installed")
		}

		s, err = m.CreateService("ClashGateway", exePath, mgr.Config{
			DisplayName: "Clash Gateway Service",
			Description: "Manages Windows IP forwarding for Clash Verge Rev sidecar gateway",
			StartType:   mgr.StartAutomatic,
		}, "serve")
		if err != nil {
			output.Error("创建服务失败: %v", err)
			return err
		}
		s.Close()
		output.Success("服务 'ClashGateway' 安装成功 (开机自启)")
		fmt.Println()
		output.Info("启动服务: sc start ClashGateway")
		output.Info("查看状态: sc query ClashGateway")
		output.Info("停止服务: sc stop ClashGateway")
		return nil
	},
}
