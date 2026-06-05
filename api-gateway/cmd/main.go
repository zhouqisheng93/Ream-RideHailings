package main

import (
	"log"
	"taxi25k/api-gateway/monitor"
	"taxi25k/api-gateway/router"
	_ "taxi25k/common/init"
	"taxi25k/common/srv_client"
	"taxi25k/common/ws"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化 WebSocket Hub
	ws.InitHub()

	srv_client.GrpcInit()

	// 初始化完整的性能监控工具链
	cfg := monitor.DefaultConfig()

	// 配置 pprof - CPU/内存/goroutine 分析
	cfg.Pprof.Enable = true
	cfg.Pprof.Port = 6060
	cfg.Pprof.Username = "admin"
	cfg.Pprof.Password = "change-me" // 生产环境请修改

	// 配置 gops - 进程诊断
	cfg.Gops.Enable = true

	// 配置 expvar - 运行时指标
	cfg.Expvar.Enable = true
	cfg.Expvar.Port = 6061

	// 配置 trace - 运行时事件跟踪
	cfg.Trace.Enable = true
	cfg.Trace.Port = 6062
	cfg.Trace.SampleRate = 1000 // 0.1% 采样率
	cfg.Trace.MaxDuration = 60  // 最长采样时长（秒）

	// 配置 block profile - 锁竞争分析
	cfg.Block.Enable = true
	cfg.Block.Port = 6063
	cfg.Block.BlockRate = 1
	cfg.Block.Threshold = 1000000 // 1ms

	// 配置 Prometheus exporter
	cfg.Prometheus.Enable = true
	cfg.Prometheus.Port = 9090
	cfg.Prometheus.Path = "/metrics"

	// 配置 Pyroscope（可选，需要外部服务）
	cfg.Pyroscope.Enable = false // 需要时显式启用
	// cfg.Pyroscope.ServerAddr = "http://localhost:4040"
	// cfg.Pyroscope.AppName = "taxi25k-api-gateway"

	monitor.Init(cfg)

	r := gin.Default()

	router.Router(r)
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("服务启动失败")
	}
}
