// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

import (
	"log"
)

// initPyroscope 初始化 pyroscope 持续采样
// 需要手动安装: go get -u github.com/grafana/pyroscope-go
// 然后在本文件中导入使用
func initPyroscope(cfg PyroscopeConfig) {
	if !cfg.Enable || cfg.ServerAddr == "" {
		log.Println("[monitor] pyroscope disabled or not configured")
		return
	}

	log.Printf("[monitor] pyroscope initialization (server=%s, app=%s, rate=%d Hz, profiles=%s)",
		cfg.ServerAddr, cfg.AppName, cfg.SampleRate, cfg.ProfileType)

	// 注：以下代码依赖 github.com/grafana/pyroscope-go
	// 如果项目已添加依赖，取消注释以下代码
	/*
		import "github.com/grafana/pyroscope-go"

		runtime.SetMutexProfileFraction(1)
		runtime.SetBlockProfileRate(1)

		_, err := pyroscope.Start(pyroscope.Config{
			ApplicationName: cfg.AppName,
			ServerAddress:   cfg.ServerAddr,
			SampleRate:      uint32(cfg.SampleRate),
			ProfileTypes: []pyroscope.ProfileType{
				pyroscope.ProfileTypeCPU,
				pyroscope.ProfileTypeMutexContention,
				pyroscope.ProfileTypeBlockingCalls,
			},
			OnError: func(err error) {
				log.Printf("[monitor] pyroscope error: %v", err)
			},
			Tags: map[string]string{
				"service": "taxi25k-order-service",
			},
		})
		if err != nil {
			log.Printf("[monitor] failed to start pyroscope: %v", err)
			return
		}

		log.Println("[monitor] pyroscope started successfully")
	*/

	// 临时提示信息
	log.Println("[monitor] NOTE: To enable Pyroscope, add 'github.com/grafana/pyroscope-go' dependency and uncomment code in pyroscope.go")
}

// PyroscopeProfileType 采样类型定义
type PyroscopeProfileType string

const (
	// CPU profiling
	ProfileTypeCPU PyroscopeProfileType = "cpu"
	// Mutex contention
	ProfileTypeMutex PyroscopeProfileType = "mutex"
	// Goroutine blocking
	ProfileTypeBlock PyroscopeProfileType = "block"
	// Memory allocation
	ProfileTypeMem PyroscopeProfileType = "mem"
	// All profiles
	ProfileTypeAll PyroscopeProfileType = "cpu,mutex,block,mem"
)

// PyroscopeConfig documentation and usage
const PyroscopeUsageDoc = `
Pyroscope 持续采样配置说明：

1. 安装依赖：
   go get -u github.com/grafana/pyroscope-go

2. 启动 Pyroscope 服务（Docker）：
   docker run --rm -p 4040:4040 grafana/pyroscope:latest

3. 配置示例：
   cfg := monitor.DefaultConfig()
   cfg.Pyroscope.Enable = true
   cfg.Pyroscope.ServerAddr = "http://localhost:4040"
   cfg.Pyroscope.AppName = "taxi25k-order-service"
   cfg.Pyroscope.SampleRate = 100  // 100 Hz
   cfg.Pyroscope.ProfileType = "cpu,mutex,block"
   monitor.Init(cfg)

4. 在 Pyroscope Web UI (http://localhost:4040) 查看实时采样数据

5. 支持的采样类型：
   - cpu: CPU 占用率
   - mutex: 锁竞争分析
   - block: 阻塞事件分析
   - mem: 内存分配分析

6. 优势：
   - 低开销（0.1-1%）持续采样
   - 支持历史版本对比
   - 支持标签和自定义分组
   - 性能数据可视化（火焰图）
`

// DocuPyroscopeSetup 返回 Pyroscope 设置文档
func DocPyroscopeSetup() string {
	return PyroscopeUsageDoc
}
