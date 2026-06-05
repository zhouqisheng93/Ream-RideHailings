# 性能分析工具链 - 部署检查清单

## ✅ 代码实现完成度

### 核心监控包 (api-gateway/monitor/)
- [x] config.go - 完整的配置结构体（支持7个工具）
- [x] monitor.go - 统一入口和初始化
- [x] pprof.go - CPU/内存/Goroutine/Block/Mutex 分析
- [x] gops.go - 进程实时诊断
- [x] expvar.go - 运行时指标暴露
- [x] trace.go - 运行时事件跟踪（HTTP API）
- [x] block.go - 锁竞争分析（Block + Mutex Profile）
- [x] prometheus.go - Prometheus 标准化指标导出
- [x] pyroscope.go - 持续采样框架集成

### 服务集成 (各 cmd/main.go)
- [x] api-gateway/cmd/main.go - 完整配置示例
- [x] order_srv/cmd/main.go - 监控初始化集成
- [x] driver_srv/cmd/main.go - 监控初始化集成
- [x] user-srv/cmd/main.go - 监控初始化集成
- [x] common/init/monitor_init.go - 统一初始化函数 + 端口映射

### 工具脚本
- [x] scripts/performance-analysis.sh - Linux/Mac 完整脚本
- [x] scripts/perf.bat - Windows 完整脚本

### 文档
- [x] docs/PERFORMANCE_ANALYSIS_GUIDE.md - 500+ 行完整指南
- [x] docs/QUICK_REFERENCE.md - 快速参考卡片
- [x] docs/IMPLEMENTATION_SUMMARY.md - 实现总结

---

## 🔧 部署步骤

### 1. 代码更新验证
```bash
# 检查编译是否正常
cd api-gateway/cmd
go build -v

cd ../../order_srv/cmd
go build -v

cd ../../driver_srv/cmd
go build -v

cd ../../user-srv/cmd
go build -v

cd ../..
```

### 2. 依赖检查
```bash
# 确保已有必要依赖
go get github.com/google/gops/agent
# 其他依赖应已存在

# 查看主要依赖
go list -m all | grep -E "(pprof|expvar|trace)"
```

### 3. 启动验证

#### 启动 Order Service
```bash
go run order_srv/cmd/main.go &
ORDER_PID=$!
sleep 2
```

#### 验证各端口
```bash
# 验证 pprof（需认证）
curl -u admin:change-me http://127.0.0.1:6070/debug/pprof/ 2>/dev/null | head -5

# 验证 expvar
curl http://127.0.0.1:6071/debug/vars 2>/dev/null | jq '.goroutines'

# 验证 trace
curl http://127.0.0.1:6072/trace/status 2>/dev/null

# 验证 block
curl http://127.0.0.1:6073/debug/block-stats 2>/dev/null | head -3

# 验证 prometheus
curl http://127.0.0.1:6074/metrics 2>/dev/null | head -5
```

### 4. 脚本权限
```bash
# Linux/Mac
chmod +x scripts/performance-analysis.sh

# Windows 默认可执行
# 确保已安装 curl
```

### 5. 文档部署
```bash
# 复制文档到易访问位置
# 或在 README 中添加链接
```

---

## 📊 监控端口确认

运行以下命令查看所有服务监控端口：

```bash
# Linux/Mac
./scripts/performance-analysis.sh list

# Windows
perf.bat list
```

**预期输出：**
```
api-gateway:    127.0.0.1:6060-6064
order-service:  127.0.0.1:6070-6074
driver-service: 127.0.0.1:6080-6084
user-service:   127.0.0.1:6090-6094
map-service:    127.0.0.1:6100-6104
coupon-service: 127.0.0.1:6110-6114
```

---

## 🔐 安全配置

### 修改 pprof 认证密码

在各服务的 main.go 中修改：

**api-gateway/cmd/main.go**
```go
cfg.Pprof.Username = "your-secure-username"
cfg.Pprof.Password = "your-secure-password"
```

**order_srv/cmd/main.go**
```go
// monitor_init.go 中修改
// 或在此处覆盖
```

### 生产环境建议

- [ ] 修改默认密码
- [ ] 仅在内网访问监控端口
- [ ] 使用 VPN/堡垒机 访问
- [ ] 配置防火墙规则
- [ ] 启用 HTTPS（可选）

---

## 📈 Prometheus 集成步骤

### 1. 安装 Prometheus（可选）

```bash
# Docker 启动
docker run -p 9090:9090 prom/prometheus

# 或下载二进制
https://prometheus.io/download/
```

### 2. 配置文件 (prometheus.yml)

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'taxi25k-order-service'
    static_configs:
      - targets: ['127.0.0.1:6074']
    
  - job_name: 'taxi25k-driver-service'
    static_configs:
      - targets: ['127.0.0.1:6084']
    
  - job_name: 'taxi25k-user-service'
    static_configs:
      - targets: ['127.0.0.1:6094']

  - job_name: 'taxi25k-api-gateway'
    static_configs:
      - targets: ['127.0.0.1:6064']
```

### 3. 验证指标抓取

```bash
# 访问 Prometheus UI
http://localhost:9090

# 执行查询
process_goroutines{job="taxi25k-order-service"}
process_memory_alloc_bytes{job="taxi25k-order-service"}
process_gc_total{job="taxi25k-order-service"}
```

---

## 📊 Grafana 集成步骤（可选）

### 1. 启动 Grafana

```bash
docker run -p 3000:3000 grafana/grafana
```

### 2. 添加 Prometheus 数据源

- URL: `http://localhost:9090`
- Access: Browser

### 3. 创建 Dashboard

**导入预设仪表板或创建自定义面板：**

```yaml
# Panel 1: Goroutine 数量
SELECT process_goroutines

# Panel 2: 内存占用
SELECT process_memory_alloc_bytes / 1024 / 1024  # MB

# Panel 3: GC 次数
SELECT rate(process_gc_total[5m])

# Panel 4: GC 停顿时间
SELECT process_gc_pause_ns / 1000000  # 转换为 ms
```

---

## 🧪 功能测试

### 1. CPU Profiling 测试

```bash
# 启动压力测试
ab -n 10000 -c 100 http://localhost:8000/api/test

# 采集 CPU 数据
./scripts/performance-analysis.sh cpu order-service 10

# 分析
go tool pprof -http=:8080 order_service_cpu_*.prof
```

### 2. 内存泄漏测试

```bash
# 采集初始快照
./scripts/performance-analysis.sh heap order-service > heap1.txt

# 等待并重复操作
sleep 60

# 采集第二个快照
./scripts/performance-analysis.sh heap order-service > heap2.txt

# 比较
go tool pprof -base order_service_heap_*.prof
```

### 3. 锁竞争测试

```bash
# 高并发访问
ab -n 5000 -c 200 http://localhost:8000/api/concurrent-operation

# 查看锁统计
./scripts/performance-analysis.sh block order-service
```

### 4. 指标验证

```bash
# 检查 expvar
curl http://127.0.0.1:6071/debug/vars | jq '.goroutines'

# 检查 Prometheus
curl http://127.0.0.1:6074/metrics | grep process_goroutines
```

---

## 📋 文档清单

确保以下文档已部署：

- [x] PERFORMANCE_ANALYSIS_GUIDE.md - 500+ 行完整指南
- [x] QUICK_REFERENCE.md - 快速参考
- [x] IMPLEMENTATION_SUMMARY.md - 实现总结
- [x] 源代码中的注释和 Godoc

### 文档位置
```
docs/
├── PERFORMANCE_ANALYSIS_GUIDE.md
├── QUICK_REFERENCE.md
├── IMPLEMENTATION_SUMMARY.md
└── README.md (应包含指向以上文档的链接)
```

---

## 🚀 上线前检查

```bash
# 1. 代码编译检查
go build ./...  # 应该成功

# 2. 依赖完整性
go mod tidy

# 3. 监控服务启动
go run order_srv/cmd/main.go &
sleep 3

# 4. 端口可达性
netstat -an | grep 607  # 应该显示监听的端口

# 5. HTTP 端点验证
curl -u admin:change-me http://127.0.0.1:6070/debug/pprof/ > /dev/null && echo "✓ pprof OK"
curl http://127.0.0.1:6071/debug/vars > /dev/null && echo "✓ expvar OK"
curl http://127.0.0.1:6074/metrics > /dev/null && echo "✓ prometheus OK"

# 6. 脚本可执行性
./scripts/performance-analysis.sh list > /dev/null && echo "✓ script OK"

# 7. 文档完整性
test -f docs/PERFORMANCE_ANALYSIS_GUIDE.md && echo "✓ docs OK"
```

---

## 🆘 故障排除

### 问题 1：端口被占用

```bash
# 查看占用端口的进程
lsof -i :6070

# 终止进程
kill -9 <PID>

# 或更改配置中的端口
cfg.Pprof.Port = 7070
```

### 问题 2：pprof 认证失败

```bash
# 检查密码
# 默认：admin / change-me

# 使用正确的认证
curl -u admin:change-me http://127.0.0.1:6070/debug/pprof/
```

### 问题 3：脚本找不到命令

```bash
# 安装所需工具
go install github.com/google/gops@latest

# 或手动执行 curl 命令
curl -u admin:change-me "http://127.0.0.1:6070/debug/pprof/profile?seconds=30" -o cpu.prof
```

### 问题 4：profile 文件无法分析

```bash
# 确保 go tool 存在
go version

# 检查 profile 文件
file cpu.prof

# 使用详细输出
go tool pprof -http=:8080 -v cpu.prof
```

---

## ✨ 高阶配置

### 自定义监控端口

```go
// 在 monitor_init.go 中修改端口映射
var ServiceMonitorPortMapping = map[string]int{
    "order-service": 6070,  // 修改这里
    // ...
}
```

### 启用 Pyroscope

```go
// 在 order_srv/cmd/main.go 中
cfg := monitor.DefaultConfig()
cfg.Pyroscope.Enable = true
cfg.Pyroscope.ServerAddr = "http://pyroscope.internal:4040"
cfg.Pyroscope.AppName = "taxi25k-order-service"
cfg.Pyroscope.SampleRate = 100
cfg.Pyroscope.ProfileType = "cpu,mutex,block,mem"
monitor.Init(cfg)
```

### 降低采样频率（减少开销）

```go
cfg.Trace.SampleRate = 100  // 从 1000 (0.1%) 改为 100 (0.01%)
cfg.Block.BlockRate = 10    // 增加采样阈值
```

---

## 📞 常见问题 (FAQ)

**Q: 生产环境是否安全启用？**  
A: 是的。前 6 个工具开销极低，可安全启用。Pyroscope 需要显式启用。

**Q: 能否修改监控端口？**  
A: 可以，在 config.go 中修改相应字段。

**Q: 如何在不重启服务的情况下启用 trace？**  
A: 使用 HTTP API：`curl -X POST http://127.0.0.1:6072/trace/start`

**Q: profile 数据包含业务信息吗？**  
A: 不包含。只包含代码级性能数据，无业务数据。

---

## 📚 参考资源

- [完整使用指南](PERFORMANCE_ANALYSIS_GUIDE.md)
- [快速参考卡片](QUICK_REFERENCE.md)
- [实现总结](IMPLEMENTATION_SUMMARY.md)
- Go pprof 官方文档
- Prometheus 官方文档

---

## ✅ 最终确认清单

在上线前，请确保以下所有项目都已完成：

- [ ] 所有代码已编译并测试通过
- [ ] 依赖项已安装和验证
- [ ] 监控服务可正常启动
- [ ] 所有 HTTP 端点可访问
- [ ] 脚本可正常执行
- [ ] 文档已部署并易于访问
- [ ] 已修改默认 pprof 密码
- [ ] 防火墙规则已配置
- [ ] 监控告警已配置（如使用 Prometheus）
- [ ] 开发团队已培训

---

**部署日期：** [填入日期]  
**部署人员：** [填入名称]  
**测试环境：** [填入环境]  
**备注：** [如有特殊说明]

---

**工单编号：** 全栈开发-网约车-Go 后端性能分析与调优工具链集成  
**最后更新：** 2024年
