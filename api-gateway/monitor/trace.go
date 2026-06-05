// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/trace"
	"sync"
	"time"
)

var (
	traceActiveFlag = false
	traceMu         sync.Mutex
)

// initTrace 启动 trace HTTP 服务
// 提供 /trace/start 和 /trace/stop 接口进行动态采样
func initTrace(cfg TraceConfig) {
	if !cfg.Enable {
		log.Println("[monitor] trace disabled")
		return
	}

	if cfg.MaxDuration <= 0 {
		cfg.MaxDuration = 60
	}

	mux := http.NewServeMux()

	// 启动 trace 采样
	mux.HandleFunc("/trace/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		traceMu.Lock()
		defer traceMu.Unlock()

		if traceActiveFlag {
			http.Error(w, "trace already running", http.StatusConflict)
			return
		}

		traceDuration := time.Duration(cfg.MaxDuration) * time.Second
		filename := filepath.Join(os.TempDir(), fmt.Sprintf("trace_%d.out", time.Now().Unix()))

		f, err := os.Create(filename)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to create trace file: %v", err), http.StatusInternalServerError)
			return
		}

		if err := trace.Start(f); err != nil {
			f.Close()
			http.Error(w, fmt.Sprintf("failed to start trace: %v", err), http.StatusInternalServerError)
			return
		}

		traceActiveFlag = true
		log.Printf("[monitor] trace started (duration: %v, output: %s)", traceDuration, filename)

		// 自动停止 trace
		go func() {
			time.Sleep(traceDuration)
			traceMu.Lock()
			defer traceMu.Unlock()
			if traceActiveFlag {
				trace.Stop()
				f.Close()
				traceActiveFlag = false
				log.Printf("[monitor] trace stopped, output: %s", filename)
			}
		}()

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"started","duration_sec":%d,"output":"%s"}`, cfg.MaxDuration, filename)
	})

	// 停止 trace 采样
	mux.HandleFunc("/trace/stop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		traceMu.Lock()
		defer traceMu.Unlock()

		if !traceActiveFlag {
			http.Error(w, "trace not running", http.StatusBadRequest)
			return
		}

		trace.Stop()
		traceActiveFlag = false

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"stopped"}`)
		log.Println("[monitor] trace stopped")
	})

	// 获取 trace 状态
	mux.HandleFunc("/trace/status", func(w http.ResponseWriter, r *http.Request) {
		traceMu.Lock()
		status := "idle"
		if traceActiveFlag {
			status = "active"
		}
		traceMu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"%s"}`, status)
	})

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	go func() {
		log.Printf("[monitor] trace HTTP service listening on %s", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("[monitor] trace server error: %v", err)
		}
	}()
}
