// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

import (
	"fmt"
	"log"
	"net/http"
	"net/http/pprof"
	"strings"
)

// initPprof 启动 pprof HTTP 服务，带 Basic Auth 鉴权
func initPprof(cfg PprofConfig) {
	if !cfg.Enable {
		log.Println("[monitor] pprof disabled")
		return
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	
	mux.Handle("/debug/pprof/allocs", pprof.Handler("allocs"))
	mux.Handle("/debug/pprof/block", pprof.Handler("block"))
	mux.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine"))
	mux.Handle("/debug/pprof/heap", pprof.Handler("heap"))
	mux.Handle("/debug/pprof/mutex", pprof.Handler("mutex"))
	mux.Handle("/debug/pprof/threadcreate", pprof.Handler("threadcreate"))

	var handler http.Handler = mux
	if cfg.Username != "" && cfg.Password != "" {
		handler = basicAuthMiddleware(cfg.Username, cfg.Password)(mux)
	}

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	go func() {
		log.Printf("[monitor] pprof listening on %s (auth=%v)", addr, cfg.Username != "")
		if err := http.ListenAndServe(addr, handler); err != nil {
			log.Printf("[monitor] pprof server error: %v", err)
		}
	}()
}

func basicAuthMiddleware(user, pass string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/metrics") || r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}

			u, p, ok := r.BasicAuth()
			if !ok || u != user || p != pass {
				w.Header().Set("WWW-Authenticate", `Basic realm="pprof"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}