package cmd

import (
	"fmt"
	"time"

	"clash-gateway/engine"
	"clash-gateway/output"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/svc"
)

var interval int

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run in foreground with periodic health checks",
	RunE: func(cmd *cobra.Command, args []string) error {
		if interval < 5 {
			interval = 5
		}
		isSvc, err := svc.IsWindowsService()
		if err != nil {
			return fmt.Errorf("failed to determine service status: %w", err)
		}
		if isSvc {
			return runAsService()
		}
		return runInteractive()
	},
}

func runInteractive() error {
	output.Info("前台服务模式启动，每 %d 秒健康检查 (Ctrl+C 退出)", interval)
	fmt.Println()
	for {
		results := engine.RunHealthCheck()
		now := time.Now().Format("15:04:05")
		for _, r := range results {
			if r.Passed {
				output.OK(r.Step)
			} else {
				output.Fail(r.Step, r.Detail)
			}
		}
		fmt.Printf("\n── %s ── 下次检查: %ds 后 ──\n\n", now, interval)
		time.Sleep(time.Duration(interval) * time.Second)
	}
}

func runAsService() error {
	return svc.Run("ClashGateway", &gatewayService{})
}

type gatewayService struct{}

func (s *gatewayService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (ssec bool, errno uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown
	changes <- svc.Status{State: svc.StartPending}
	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

loop:
	for {
		select {
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				changes <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				changes <- svc.Status{State: svc.StopPending}
				break loop
			}
		case <-ticker.C:
			engine.RunHealthCheck()
		}
	}
	changes <- svc.Status{State: svc.Stopped}
	return
}

func init() {
	serveCmd.Flags().IntVar(&interval, "interval", 30, "健康检查间隔（秒，最小 5 秒）")
}
