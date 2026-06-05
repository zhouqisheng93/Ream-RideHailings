// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成
package monitor

import (
	"expvar"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"runtime/metrics"
	"sync"
	"time"
)

// initExpvar 启动 expvar + 自定义 runtime/metrics 端点
func initExpvar(cfg ExpvarConfig) {
	if !cfg.Enable {
		log.Println("[monitor] expvar disabled")
		return
	}

	expvar.Publish("goroutines", expvar.Func(func() interface{} {
		return runtime.NumGoroutine()
	}))

	expvar.Publish("cgocalls", expvar.Func(func() interface{} {
		return runtime.NumCgoCall()
	}))

	samples := []metrics.Sample{
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/gc/heap/goal:bytes"},
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/memory/classes/heap/free:bytes"},
		{Name: "/sched/goroutines:goroutines"},
	}

	metricsValues := make(map[string]uint64)
	var metricsMu sync.RWMutex

	for _, s := range samples {
		metricName := s.Name
		expvar.Publish(metricName, expvar.Func(func(name string) func() interface{} {
			return func() interface{} {
				metricsMu.RLock()
				v := metricsValues[name]
				metricsMu.RUnlock()
				return v
			}
		}(metricName)))
	}

	go func() {
		for {
			metrics.Read(samples)
			metricsMu.Lock()
			for _, s := range samples {
				switch s.Value.Kind() {
				case metrics.KindUint64:
					metricsValues[s.Name] = s.Value.Uint64()
				}
			}
			metricsMu.Unlock()
			time.Sleep(10 * time.Second)
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/debug/vars", expvar.Handler())

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	go func() {
		log.Printf("[monitor] expvar listening on %s", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("[monitor] expvar server error: %v", err)
		}
	}()
}
