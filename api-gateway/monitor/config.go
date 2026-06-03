// 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成

package monitor

// Config 性能监控总配置
type Config struct {
	Pprof  PprofConfig  // pprof HTTP 端点配置
	Gops   GopsConfig   // gops agent 配置
	Expvar ExpvarConfig // expvar / Prometheus 端点配置
}

// PprofConfig pprof 配置
type PprofConfig struct {
	Enable   bool   // 是否启用
	Port     int    // 监听端口，默认 6060，仅监听 127.0.0.1
	Username string // Basic Auth 用户名，为空则不启用认证
	Password string // Basic Auth 密码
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

// DefaultConfig 返回建议默认值
func DefaultConfig() Config {
	return Config{
		Pprof: PprofConfig{
			Enable: true,
			Port:   6060,
		},
		Gops: GopsConfig{
			Enable: true,
		},
		Expvar: ExpvarConfig{
			Enable: true,
			Port:   6061,
		},
	}
}
