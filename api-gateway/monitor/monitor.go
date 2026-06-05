// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成
//
// Package monitor 提供统一的 Go 后端性能分析工具链入口。
// 包含 pprof（CPU/内存/goroutine 分析）、gops（进程诊断）、expvar（运行时指标）。
//
// 使用方式：
//
//	import "taxi25k/api-gateway/monitor"
//
//	func main() {
//	    cfg := monitor.DefaultConfig()
//	    cfg.Pprof.Port = 6060
//	    cfg.Pprof.Username = "admin"
//	    cfg.Pprof.Password = "your-password"
//	    monitor.Init(cfg)
//	    // ... 业务启动 ...
//	}

package monitor

import "log"

// Init 启动所有性能分析服务（pprof + gops + expvar + trace + block + prometheus）
// 根据配置中各自的 Enable 字段控制开关
func Init(cfg Config) {
	log.Println("[monitor] initializing performance analysis toolchain...")

	// 1. pprof — CPU/内存/goroutine/block 分析
	initPprof(cfg.Pprof)

	// 2. gops — 进程状态实时诊断
	initGops(cfg.Gops)

	// 3. expvar — 运行时指标暴露（Prometheus 拉取用）
	initExpvar(cfg.Expvar)

	// 4. trace — 运行时事件跟踪与可视化
	initTrace(cfg.Trace)

	// 5. block profile — 锁竞争与阻塞分析
	initBlockProfile(cfg.Block)

	// 6. Prometheus exporter — 标准化指标导出
	initPrometheus(cfg.Prometheus)

	// 7. pyroscope — 持续性能采样（可选）
	initPyroscope(cfg.Pyroscope)

	log.Println("[monitor] all analysis services initialized")
}
