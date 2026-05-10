package engine

import (
	"fmt"
	"net/http"
	"time"
)

type HealthResult struct {
	Step   string
	Passed bool
	Detail string
}

func RunHealthCheck() []HealthResult {
	var results []HealthResult

	// 1. Clash Mihomo process check
	ts, err := GetTUNStatus()
	if err != nil {
		results = append(results, HealthResult{"Clash进程", false, err.Error()})
		return results
	}
	if !ts.MihomoRunning {
		results = append(results, HealthResult{"Clash进程", false, "verge-mihomo.exe 未运行"})
		return results
	}
	results = append(results, HealthResult{"Clash进程", true, "verge-mihomo.exe 运行中"})

	// 2. Mihomo adapter check
	if !ts.AdapterExists || ts.AdapterStatus != "Up" {
		results = append(results, HealthResult{"TUN网卡", false, fmt.Sprintf("Mihomo 状态: %s", ts.AdapterStatus)})
		return results
	}
	results = append(results, HealthResult{"TUN网卡", true, "Mihomo UP"})

	// 3. Default route check
	if !IsMihomoRoutePreferred() {
		results = append(results, HealthResult{"默认路由", false, "Mihomo TUN 默认路由未生效或 metric 不是最优"})
		return results
	}
	results = append(results, HealthResult{"默认路由", true, "0.0.0.0/0 → Mihomo TUN (metric 0)"})

	// 4. DNS listener check
	ds, err := GetDNSStatus()
	if err != nil {
		results = append(results, HealthResult{"DNS监听", false, err.Error()})
		return results
	}
	if !ds.ListeningOn53 || !ds.IsMihomo {
		results = append(results, HealthResult{"DNS监听", false, "Mihomo 未监听 :53"})
		return results
	}
	results = append(results, HealthResult{"DNS监听", true, "Mihomo 监听 :53"})

	// 5. Internet connectivity
	if !checkInternetConnectivity() {
		results = append(results, HealthResult{"外网连通", false, "无法访问外网"})
		return results
	}
	results = append(results, HealthResult{"外网连通", true, "正常"})

	return results
}

func checkInternetConnectivity() bool {
	urls := []string{
		"http://www.google.com",
		"http://www.baidu.com",
		"http://httpbin.org/get",
	}
	client := &http.Client{Timeout: 5 * time.Second}
	for _, url := range urls {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == 200 {
			return true
		}
	}
	return false
}

func IsHealthy() bool {
	results := RunHealthCheck()
	for _, r := range results {
		if !r.Passed {
			return false
		}
	}
	return true
}

func CheckInternetForStatus() bool {
	return checkInternetConnectivity()
}
