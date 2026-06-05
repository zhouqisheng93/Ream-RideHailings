// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitoring

import (
	"fmt"
	"log"
	"taxi25k/api-gateway/monitor"
)

// InitServiceMonitor 初始化微服务的监控工具链
// serviceName: 服务名称，如 "order-service", "driver-service" 等
// basePort: 监控服务的基础端口（pprof 将在 basePort，其他服务依次递增）
func InitServiceMonitor(serviceName string, basePort int) {
	cfg := monitor.DefaultConfig()

	// pprof 配置
	cfg.Pprof.Enable = true
	cfg.Pprof.Port = basePort
	cfg.Pprof.Username = "admin"
	cfg.Pprof.Password = "change-me"

	// gops 配置
	cfg.Gops.Enable = true

	// expvar 配置
	cfg.Expvar.Enable = true
	cfg.Expvar.Port = basePort + 1

	// trace 配置
	cfg.Trace.Enable = true
	cfg.Trace.Port = basePort + 2
	cfg.Trace.SampleRate = 1000
	cfg.Trace.MaxDuration = 60

	// block profile 配置
	cfg.Block.Enable = true
	cfg.Block.Port = basePort + 3
	cfg.Block.BlockRate = 1
	cfg.Block.Threshold = 1000000

	// Prometheus exporter 配置
	cfg.Prometheus.Enable = true
	cfg.Prometheus.Port = basePort + 4
	cfg.Prometheus.Path = "/metrics"

	monitor.Init(cfg)

	log.Printf("[monitor] Performance analysis toolchain initialized for %s (ports: %d-%d)",
		serviceName, basePort, basePort+4)
}

// InitServiceMonitorWithPyroscope 初始化微服务的监控工具链（包括 Pyroscope）
func InitServiceMonitorWithPyroscope(serviceName string, basePort int, pyroscopeAddr string) {
	cfg := monitor.DefaultConfig()

	// pprof 配置
	cfg.Pprof.Enable = true
	cfg.Pprof.Port = basePort
	cfg.Pprof.Username = "admin"
	cfg.Pprof.Password = "change-me"

	// gops 配置
	cfg.Gops.Enable = true

	// expvar 配置
	cfg.Expvar.Enable = true
	cfg.Expvar.Port = basePort + 1

	// trace 配置
	cfg.Trace.Enable = true
	cfg.Trace.Port = basePort + 2
	cfg.Trace.SampleRate = 1000
	cfg.Trace.MaxDuration = 60

	// block profile 配置
	cfg.Block.Enable = true
	cfg.Block.Port = basePort + 3
	cfg.Block.BlockRate = 1
	cfg.Block.Threshold = 1000000

	// Prometheus exporter 配置
	cfg.Prometheus.Enable = true
	cfg.Prometheus.Port = basePort + 4
	cfg.Prometheus.Path = "/metrics"

	// Pyroscope 配置
	cfg.Pyroscope.Enable = true
	cfg.Pyroscope.ServerAddr = pyroscopeAddr
	cfg.Pyroscope.AppName = fmt.Sprintf("taxi25k-%s", serviceName)
	cfg.Pyroscope.SampleRate = 100
	cfg.Pyroscope.ProfileType = "cpu,mutex,block,mem"

	monitor.Init(cfg)

	log.Printf("[monitor] Performance analysis toolchain initialized for %s with Pyroscope (ports: %d-%d, server: %s)",
		serviceName, basePort, basePort+4, pyroscopeAddr)
}

// ServiceMonitorPortMapping 各个服务的监控端口映射（便于文档记录）
// 定义了所有服务的基础端口，其他监控端口依次递增
var ServiceMonitorPortMapping = map[string]int{
	"api-gateway":       6060,
	"order-service":     6070,
	"driver-service":    6080,
	"user-service":      6090,
	"map-service":       6100,
	"coupon-service":    6110,
	"flood-service":     6120,
	"personnel-service": 6130,
	"msg-service":       6140,
	"tracking-service":  6150,
	"remind-service":    6160,
}

// GetServiceMonitorPort 获取指定服务的监控基础端口
func GetServiceMonitorPort(serviceName string) int {
	if port, ok := ServiceMonitorPortMapping[serviceName]; ok {
		return port
	}
	// 默认端口
	return 6060
}
