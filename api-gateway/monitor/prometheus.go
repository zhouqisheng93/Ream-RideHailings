// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

import (
	"fmt"
	"log"
	"net/http"
	"runtime"
	"runtime/metrics"
	"strings"
	"sync"
	"time"
)

// PrometheusMetrics 存储 Prometheus 格式的指标
type PrometheusMetrics struct {
	mu      sync.RWMutex
	metrics map[string]interface{}
}

var pmMetrics = &PrometheusMetrics{
	metrics: make(map[string]interface{}),
}

// initPrometheus 启动 Prometheus metrics 导出服务
func initPrometheus(cfg PrometheusConfig) {
	if !cfg.Enable {
		log.Println("[monitor] prometheus disabled")
		return
	}

	if cfg.Path == "" {
		cfg.Path = "/metrics"
	}

	// 启动后台定期更新指标
	go updatePrometheusMetrics()

	mux := http.NewServeMux()

	// 标准 Prometheus metrics 端点
	mux.HandleFunc(cfg.Path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		fmt.Fprint(w, generatePrometheusMetrics())
	})

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	go func() {
		log.Printf("[monitor] prometheus exporter listening on %s%s", addr, cfg.Path)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("[monitor] prometheus server error: %v", err)
		}
	}()
}

// updatePrometheusMetrics 定期更新 Prometheus 指标
func updatePrometheusMetrics() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		pmMetrics.mu.Lock()

		// Goroutine 数量
		pmMetrics.metrics["goroutines"] = runtime.NumGoroutine()

		// CGO 调用数
		pmMetrics.metrics["cgo_calls"] = runtime.NumCgoCall()

		// 内存统计
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		pmMetrics.metrics["mem_alloc_bytes"] = m.Alloc
		pmMetrics.metrics["mem_total_alloc_bytes"] = m.TotalAlloc
		pmMetrics.metrics["mem_sys_bytes"] = m.Sys
		pmMetrics.metrics["mem_num_gc"] = m.NumGC
		pmMetrics.metrics["mem_gc_pause_ns"] = int64(m.PauseNs[(m.NumGC+255)%256])

		// runtime/metrics 采集（Go 1.16+）
		samples := []metrics.Sample{
			{Name: "/gc/cycles/total:gc-cycles"},
			{Name: "/gc/heap/allocs:bytes"},
			{Name: "/gc/heap/freed:bytes"},
			{Name: "/gc/heap/goal:bytes"},
			{Name: "/memory/classes/heap/objects:bytes"},
			{Name: "/memory/classes/heap/free:bytes"},
			{Name: "/sched/goroutines:goroutines"},
			{Name: "/sched/latencies:seconds"},
		}
		metrics.Read(samples)

		for _, s := range samples {
			switch s.Value.Kind() {
			case metrics.KindUint64:
				pmMetrics.metrics[normalizeMetricName(s.Name)] = s.Value.Uint64()
			case metrics.KindFloat64:
				pmMetrics.metrics[normalizeMetricName(s.Name)] = s.Value.Float64()
			}
		}

		pmMetrics.mu.Unlock()
	}
}

// generatePrometheusMetrics 生成 Prometheus 格式的指标输出
func generatePrometheusMetrics() string {
	pmMetrics.mu.RLock()
	defer pmMetrics.mu.RUnlock()

	var out strings.Builder

	// HELP 和 TYPE 注释
	out.WriteString("# HELP process_goroutines Current number of goroutines\n")
	out.WriteString("# TYPE process_goroutines gauge\n")
	if v, ok := pmMetrics.metrics["goroutines"].(int); ok {
		fmt.Fprintf(&out, "process_goroutines %d\n", v)
	}

	out.WriteString("\n# HELP process_cgo_calls Total number of cgo calls\n")
	out.WriteString("# TYPE process_cgo_calls counter\n")
	if v, ok := pmMetrics.metrics["cgo_calls"].(int); ok {
		fmt.Fprintf(&out, "process_cgo_calls %d\n", v)
	}

	out.WriteString("\n# HELP process_memory_alloc_bytes Current memory allocation in bytes\n")
	out.WriteString("# TYPE process_memory_alloc_bytes gauge\n")
	if v, ok := pmMetrics.metrics["mem_alloc_bytes"].(uint64); ok {
		fmt.Fprintf(&out, "process_memory_alloc_bytes %d\n", v)
	}

	out.WriteString("\n# HELP process_memory_total_alloc_bytes Total memory allocated in bytes\n")
	out.WriteString("# TYPE process_memory_total_alloc_bytes counter\n")
	if v, ok := pmMetrics.metrics["mem_total_alloc_bytes"].(uint64); ok {
		fmt.Fprintf(&out, "process_memory_total_alloc_bytes %d\n", v)
	}

	out.WriteString("\n# HELP process_memory_sys_bytes System memory in bytes\n")
	out.WriteString("# TYPE process_memory_sys_bytes gauge\n")
	if v, ok := pmMetrics.metrics["mem_sys_bytes"].(uint64); ok {
		fmt.Fprintf(&out, "process_memory_sys_bytes %d\n", v)
	}

	out.WriteString("\n# HELP process_gc_total Total number of garbage collections\n")
	out.WriteString("# TYPE process_gc_total counter\n")
	if v, ok := pmMetrics.metrics["mem_num_gc"].(uint32); ok {
		fmt.Fprintf(&out, "process_gc_total %d\n", v)
	}

	out.WriteString("\n# HELP process_gc_pause_ns Last GC pause duration in nanoseconds\n")
	out.WriteString("# TYPE process_gc_pause_ns gauge\n")
	if v, ok := pmMetrics.metrics["mem_gc_pause_ns"].(int64); ok {
		fmt.Fprintf(&out, "process_gc_pause_ns %d\n", v)
	}

	out.WriteString("\n# HELP go_runtime_metrics Additional runtime metrics\n")
	out.WriteString("# TYPE go_runtime_metrics gauge\n")
	if v, ok := pmMetrics.metrics["gc_cycles_total"].(uint64); ok {
		fmt.Fprintf(&out, "go_gc_cycles_total %d\n", v)
	}

	if v, ok := pmMetrics.metrics["gc_heap_allocs_bytes"].(uint64); ok {
		fmt.Fprintf(&out, "go_gc_heap_allocs_bytes %d\n", v)
	}

	if v, ok := pmMetrics.metrics["gc_heap_freed_bytes"].(uint64); ok {
		fmt.Fprintf(&out, "go_gc_heap_freed_bytes %d\n", v)
	}

	return out.String()
}

// normalizeMetricName 规范化 runtime/metrics 名称为 Prometheus 格式
func normalizeMetricName(name string) string {
	// /gc/cycles/total:gc-cycles -> gc_cycles_total
	name = strings.TrimPrefix(name, "/")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.Split(name, ":")[0]
	return name
}
