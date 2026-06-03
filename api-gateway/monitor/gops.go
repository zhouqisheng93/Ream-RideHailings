// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

import (
	"log"

	"github.com/google/gops/agent"
)

// initGops 启动 gops agent，用于进程诊断
func initGops(cfg GopsConfig) {
	if !cfg.Enable {
		log.Println("[monitor] gops disabled")
		return
	}

	if err := agent.Listen(agent.Options{}); err != nil {
		log.Printf("[monitor] gops agent error: %v", err)
		return
	}

	log.Println("[monitor] gops agent started")
}