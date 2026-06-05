// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

// Config 性能监控总配置
type Config struct {
	Pprof      PprofConfig      // pprof HTTP 端点配置
	Gops       GopsConfig       // gops agent 配置
	Expvar     ExpvarConfig     // expvar / Prometheus 端点配置
	Trace      TraceConfig      // trace 配置
	Block      BlockConfig      // block profile 配置
	Pyroscope  PyroscopeConfig  // pyroscope 持续采样配置
	Prometheus PrometheusConfig // Prometheus exporter 配置
}

// PprofConfig pprof 配置
type PprofConfig struct {
	Enable       bool   // 是否启用
	Port         int    // 监听端口，默认 6060，仅监听 127.0.0.1
	Username     string // Basic Auth 用户名，为空则不启用认证
	Password     string // Basic Auth 密码
	CpuDuration  int    // CPU profile 采集时长（秒），默认 30
	HeapDuration int    // Heap profile 采集间隔（秒），默认 60
}

// GopsConfig gops agent 配置
type GopsConfig struct {
	Enable bool // 是否启用
}

// ExpvarConfig expvar / Prometheus 端点配置
type ExpvarConfig struct {
	Enable bool // 是否启用
	Port   int  // 监听端口，默认 6061
}

// TraceConfig trace 运行时跟踪配置
type TraceConfig struct {
	Enable      bool // 是否启用
	Port        int  // 监听端口，默认 6062
	SampleRate  int  // 采样率（万分比），默认 1000（0.1%）
	MaxDuration int  // 最长采样时长（秒），默认 60
}

// BlockConfig block profile 锁竞争分析配置
type BlockConfig struct {
	Enable    bool  // 是否启用
	Port      int   // 监听端口，默认 6063
	BlockRate int   // block profile 采样频率，默认 1（每 1ns 采样一次阻塞 > 1ns 的事件）
	Threshold int64 // 锁阻塞阈值（纳秒），默认 1000000（1ms）
}

// PrometheusConfig Prometheus exporter 配置
type PrometheusConfig struct {
	Enable bool   // 是否启用
	Port   int    // 监听端口，默认 9090
	Path   string // metrics 路径，默认 /metrics
}

// PyroscopeConfig pyroscope 持续采样配置
type PyroscopeConfig struct {
	Enable      bool   // 是否启用
	ServerAddr  string // pyroscope 服务地址，如 "http://localhost:4040"
	AppName     string // 应用名称，如 "taxi25k-order-service"
	SampleRate  int    // 采样率（Hz），默认 100
	ProfileType string // 采集类型，如 "cpu,mem"，默认 "cpu"
}

// DefaultConfig 返回建议默认值
func DefaultConfig() Config {
	return Config{
		Pprof: PprofConfig{
			Enable:       true,
			Port:         6060,
			CpuDuration:  30,
			HeapDuration: 60,
		},
		Gops: GopsConfig{
			Enable: true,
		},
		Expvar: ExpvarConfig{
			Enable: true,
			Port:   6061,
		},
		Trace: TraceConfig{
			Enable:      true,
			Port:        6062,
			SampleRate:  1000,
			MaxDuration: 60,
		},
		Block: BlockConfig{
			Enable:    true,
			Port:      6063,
			BlockRate: 1,
			Threshold: 1000000, // 1ms
		},
		Prometheus: PrometheusConfig{
			Enable: true,
			Port:   9090,
			Path:   "/metrics",
		},
		Pyroscope: PyroscopeConfig{
			Enable:      false, // 生产需显式启用
			AppName:     "taxi25k",
			SampleRate:  100,
			ProfileType: "cpu",
		},
	}
}
