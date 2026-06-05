# Go 性能分析工具链 - 快速参考

## 🚀 30 秒快速开始

```bash
# 1. 启动服务
go run order_srv/cmd/main.go

# 2. 采集 CPU 数据（30 秒）
curl -u admin:change-me "http://127.0.0.1:6070/debug/pprof/profile?seconds=30" -o cpu.prof

# 3. 分析数据
go tool pprof -http=:8080 cpu.prof
```

---

## 📊 各工具端口速查

```
Order Service:
  pprof    : http://127.0.0.1:6070/debug/pprof/
  expvar   : http://127.0.0.1:6071/debug/vars
  trace    : http://127.0.0.1:6072/trace/start
  block    : http://127.0.0.1:6073/debug/block-stats
  prometheus: http://127.0.0.1:6074/metrics
```

---

## 🔧 常用命令（使用脚本）

```bash
# Linux/Mac
./scripts/performance-analysis.sh cpu order-service 30      # CPU 分析
./scripts/performance-analysis.sh heap order-service         # 内存分析
./scripts/performance-analysis.sh block order-service        # 锁竞争分析
./scripts/performance-analysis.sh metrics order-service      # 运行时指标

# Windows
perf.bat cpu order-service 30
perf.bat heap order-service
perf.bat block order-service
perf.bat metrics order-service
```

---

## 🎯 常见场景

### 问题：接口很慢

```bash
# 1. 采集 CPU 数据
curl -u admin:change-me "http://127.0.0.1:6070/debug/pprof/profile?seconds=30" -o slow.prof

# 2. 查看热点
go tool pprof -top slow.prof

# 3. 查看代码
go tool pprof -list=functionName slow.prof
```

### 问题：内存持续增长

```bash
# 1. 采集多个内存快照
curl -u admin:change-me "http://127.0.0.1:6070/debug/pprof/heap" -o heap1.prof
sleep 60
curl -u admin:change-me "http://127.0.0.1:6070/debug/pprof/heap" -o heap2.prof

# 2. 比较变化
go tool pprof -base heap1.prof heap2.prof

# 3. 查看增长对象
go tool pprof -alloc_objects heap2.prof
```

### 问题：高并发下卡顿

```bash
# 1. 查看锁竞争
curl "http://127.0.0.1:6073/debug/block-stats"

# 2. 采集详细数据
curl -u admin:change-me "http://127.0.0.1:6070/debug/pprof/mutex" -o mutex.prof

# 3. 分析
go tool pprof -http=:8080 mutex.prof
```

---

## 🔐 认证信息

默认：
- 用户名：`admin`
- 密码：`change-me`

**⚠️ 生产环境务必修改！**

在代码中修改：
```go
cfg.Pprof.Username = "your-user"
cfg.Pprof.Password = "your-secure-password"
```

---

## 📈 Prometheus 指标

```
process_goroutines              # Goroutine 数量
process_memory_alloc_bytes      # 内存占用
process_memory_total_alloc_bytes # 总分配内存
process_gc_total                # GC 次数
process_gc_pause_ns             # GC 停顿时间
go_gc_heap_allocs_bytes         # 堆分配量
go_gc_heap_freed_bytes          # 堆释放量
```

---

## 🛠️ 工具安装

```bash
# pprof（Go 内置，无需安装）

# gops 进程诊断工具
go install github.com/google/gops@latest

# go-torch 火焰图（可选）
go install github.com/uber/go-torch@latest

# Pyroscope CLI（可选）
brew install pyroscope

# Docker 启动 Pyroscope 服务
docker run -p 4040:4040 grafana/pyroscope:latest
```

---

## 📚 详细文档

见 [PERFORMANCE_ANALYSIS_GUIDE.md](./PERFORMANCE_ANALYSIS_GUIDE.md)

---

## 🎓 核心概念

| 工具 | 用途 | 采样开销 | 何时使用 |
|------|------|--------|---------|
| **pprof** | CPU/内存/锁分析 | 低 | 开发/性能测试 |
| **gops** | 进程快速诊断 | 极低 | 快速检查 |
| **expvar** | 运行时指标 | 极低 | 实时监控 |
| **trace** | 事件时间线 | 中等 | 深度分析 |
| **Prometheus** | 标准化指标 | 极低 | 生产监控 |
| **Pyroscope** | 连续采样 | 极低 | 长期监控 |

---

## ⚡ 性能优化检查清单

- [ ] 使用 CPU profiling 定位热点函数
- [ ] 使用 Heap profiling 检查内存泄漏
- [ ] 分析 block profile 减少锁竞争
- [ ] 检查 Goroutine 数量是否合理
- [ ] 验证 GC 停顿时间
- [ ] 使用缓存减少重复计算
- [ ] 优化数据库查询（SQL 慢查询日志）
- [ ] 采用异步处理降低 P99 延迟
- [ ] 使用连接池复用资源
- [ ] 配置适当的超时时间

---

## 📞 故障排除

```bash
# pprof 无法访问
# 解决：检查密码、确认服务启动、检查防火墙

# 分析文件太大
# 解决：减少采样时长、使用 -base 比较

# go tool pprof 很慢
# 解决：使用 -top 快速查看、增加内存

# Goroutine 泄漏
# 解决：检查 channel 接收/发送平衡、defer 释放资源
```

---

**快速帮助：** `./scripts/performance-analysis.sh help`
