// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

import (
	"fmt"
	"log"
	"net/http"
	"runtime"
	"runtime/pprof"
)

// initBlockProfile 启用 block profile 用于锁竞争分析
func initBlockProfile(cfg BlockConfig) {
	if !cfg.Enable {
		log.Println("[monitor] block profile disabled")
		return
	}

	// 设置 block profiling 采样率
	// 参数为纳秒，表示">= n 纳秒的阻塞事件会被采样"
	runtime.SetBlockProfileRate(int(cfg.BlockRate))

	// 设置 mutex profiling（Go 1.18+）
	runtime.SetMutexProfileFraction(1)

	mux := http.NewServeMux()

	// 锁竞争统计端点
	mux.HandleFunc("/debug/block-stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")

		// 获取 block profile
		blockProfile := pprof.Lookup("block")
		if blockProfile == nil {
			fmt.Fprintln(w, "block profile unavailable")
			return
		}

		var blockRecords []runtime.BlockProfileRecord
		n, _ := runtime.BlockProfile(blockRecords)
		if n == 0 {
			fmt.Fprintln(w, "No block profile samples collected")
			return
		}

		// 分配足够大小的 slice 并获取数据
		blockRecords = make([]runtime.BlockProfileRecord, n)
		runtime.BlockProfile(blockRecords)

		// 统计锁阻塞事件
		totalCount := int64(0)
		totalCycles := int64(0)
		for _, record := range blockRecords {
			if record.Cycles > cfg.Threshold {
				totalCount += record.Count
				totalCycles += record.Cycles * record.Count
			}
		}

		avgCycles := int64(0)
		if totalCount > 0 {
			avgCycles = totalCycles / totalCount
		}

		fmt.Fprintf(w, "=== Block Profile Statistics ===\n")
		fmt.Fprintf(w, "Threshold: %d cycles\n", cfg.Threshold)
		fmt.Fprintf(w, "Total Events: %d\n", totalCount)
		fmt.Fprintf(w, "Total Cycles: %d\n", totalCycles)
		fmt.Fprintf(w, "Average Cycles: %d\n\n", avgCycles)

		fmt.Fprintf(w, "Top Blocking Locations:\n")
		count := 0
		for _, record := range blockRecords {
			if count >= 10 {
				break
			}
			if record.Cycles > cfg.Threshold {
				fmt.Fprintf(w, "%d. Count=%d, Cycles=%d\n",
					count+1, record.Count, record.Cycles)
				for _, loc := range record.StackRecord.Stack() {
					fmt.Fprintf(w, "   %v\n", loc)
				}
				count++
			}
		}
	})

	// Mutex profile 统计端点（Go 1.18+）
	mux.HandleFunc("/debug/mutex-stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")

		// 获取 mutex profile
		mutexProfile := pprof.Lookup("mutex")
		if mutexProfile == nil {
			fmt.Fprintln(w, "mutex profile unavailable")
			return
		}

		var mutexRecords []runtime.BlockProfileRecord
		n, _ := runtime.BlockProfile(mutexRecords)
		if n == 0 {
			fmt.Fprintln(w, "No mutex profile samples collected")
			return
		}

		// 分配足够大小的 slice 并获取数据
		mutexRecords = make([]runtime.BlockProfileRecord, n)
		runtime.BlockProfile(mutexRecords)

		fmt.Fprintf(w, "=== Mutex Contention Profile ===\n")
		fmt.Fprintf(w, "Total Contentions: %d\n\n", len(mutexRecords))

		count := 0
		for _, record := range mutexRecords {
			if count >= 20 {
				break
			}
			fmt.Fprintf(w, "%d. Count=%d, Cycles=%d\n",
				count+1, record.Count, record.Cycles)
			for _, loc := range record.StackRecord.Stack() {
				fmt.Fprintf(w, "   %v\n", loc)
			}
			count++
		}
	})

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	go func() {
		log.Printf("[monitor] block profile listening on %s", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("[monitor] block profile server error: %v", err)
		}
	}()
}
