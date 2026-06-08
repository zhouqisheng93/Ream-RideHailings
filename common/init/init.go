package init

import "runtime/debug"

func init() {
	// GC 调优：降低 GC 触发频率，减少 GC 开销
	// GOGC=200 表示堆增长到上次 GC 后的 200% 才触发下一次 GC
	// 适合内存相对充裕的生产环境，可显著降低 GC 暂停频率
	debug.SetGCPercent(200)

	ViperInit()
	//NacosInit()
	MysqlInit()
	RedisInt()
	EsInit()
}
