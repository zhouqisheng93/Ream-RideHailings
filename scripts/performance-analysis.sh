#!/bin/bash
# 工单编号：全栈开发-网约车-Go 后端性能分析与调优工具链集成
# 性能分析工具脚本集合

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
PPROF_USER="admin"
PPROF_PASS="change-me"

# 服务监控端口映射
declare -A SERVICE_PORTS=(
    ["api-gateway"]=6060
    ["order-service"]=6070
    ["driver-service"]=6080
    ["user-service"]=6090
    ["map-service"]=6100
    ["coupon-service"]=6110
)

# 打印帮助信息
print_help() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}Go 性能分析工具链 - 脚本集合${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${GREEN}用法：${NC}"
    echo "  $0 <命令> [参数]"
    echo ""
    echo -e "${GREEN}命令：${NC}"
    echo "  cpu <服务名> [时长秒数]       - 采集 CPU 性能数据"
    echo "  heap <服务名> [样本数]        - 采集内存快照"
    echo "  goroutine <服务名>            - 导出 goroutine 堆栈"
    echo "  block <服务名>                - 分析锁竞争"
    echo "  mutex <服务名>                - 分析 mutex 争用"
    echo "  trace <服务名> [时长秒数]     - 启动运行时跟踪"
    echo "  trace-stop <服务名>           - 停止运行时跟踪"
    echo "  metrics <服务名>              - 查看运行时指标"
    echo "  prometheus <服务名>           - 获取 Prometheus 格式指标"
    echo "  flame <服务名> <profile文件>  - 生成火焰图"
    echo "  list                          - 列出所有服务监控端口"
    echo ""
    echo -e "${GREEN}示例：${NC}"
    echo "  $0 cpu order-service 30       - 采集 order-service 30s CPU 数据"
    echo "  $0 heap order-service 5       - 采集内存快照"
    echo "  $0 flame order-service heap.prof - 从 heap.prof 生成火焰图"
    echo ""
}

# 列出所有服务
list_services() {
    echo -e "${BLUE}服务监控端口映射：${NC}"
    for service in "${!SERVICE_PORTS[@]}"; do
        port=${SERVICE_PORTS[$service]}
        echo -e "  ${GREEN}$service${NC}: pprof=127.0.0.1:$port, expvar=127.0.0.1:$((port+1)), trace=127.0.0.1:$((port+2)), block=127.0.0.1:$((port+3)), prometheus=127.0.0.1:$((port+4))"
    done
}

# 获取服务端口
get_service_port() {
    local service=$1
    if [[ ! -v SERVICE_PORTS[$service] ]]; then
        echo -e "${RED}错误：未知服务 '$service'${NC}"
        echo -e "${YELLOW}可用服务：${NC}"
        list_services
        exit 1
    fi
    echo ${SERVICE_PORTS[$service]}
}

# 采集 CPU 性能数据
collect_cpu() {
    local service=$1
    local duration=${2:-30}
    local port=$(get_service_port "$service")
    
    local output_file="${service}_cpu_$(date +%s).prof"
    
    echo -e "${BLUE}采集 $service CPU 数据...${NC}"
    echo -e "  服务: $service"
    echo -e "  端口: 127.0.0.1:$port"
    echo -e "  时长: ${duration}s"
    echo -e "  输出: $output_file"
    
    curl -s -u "$PPROF_USER:$PPROF_PASS" \
        "http://127.0.0.1:$port/debug/pprof/profile?seconds=$duration" \
        -o "$output_file"
    
    echo -e "${GREEN}✓ CPU 数据已保存: $output_file${NC}"
    echo ""
    echo -e "${YELLOW}分析数据：${NC}"
    echo "  go tool pprof -http=:8080 $output_file"
    echo "  go tool pprof -top $output_file"
    echo "  go tool pprof -list=<函数名> $output_file"
}

# 采集内存快照
collect_heap() {
    local service=$1
    local sample_rate=${2:-1}
    local port=$(get_service_port "$service")
    
    local output_file="${service}_heap_$(date +%s).prof"
    
    echo -e "${BLUE}采集 $service 内存快照...${NC}"
    echo -e "  服务: $service"
    echo -e "  端口: 127.0.0.1:$port"
    echo -e "  输出: $output_file"
    
    curl -s -u "$PPROF_USER:$PPROF_PASS" \
        "http://127.0.0.1:$port/debug/pprof/heap" \
        -o "$output_file"
    
    echo -e "${GREEN}✓ 内存快照已保存: $output_file${NC}"
    echo ""
    echo -e "${YELLOW}分析数据：${NC}"
    echo "  go tool pprof -http=:8080 $output_file"
    echo "  go tool pprof -alloc_space -top $output_file"
    echo "  go tool pprof -alloc_objects -top $output_file"
}

# 导出 goroutine 堆栈
export_goroutines() {
    local service=$1
    local port=$(get_service_port "$service")
    
    local output_file="${service}_goroutines_$(date +%s).txt"
    
    echo -e "${BLUE}导出 $service goroutine 堆栈...${NC}"
    
    curl -s -u "$PPROF_USER:$PPROF_PASS" \
        "http://127.0.0.1:$port/debug/pprof/goroutine?debug=2" \
        -o "$output_file"
    
    echo -e "${GREEN}✓ Goroutine 堆栈已保存: $output_file${NC}"
    echo ""
    echo "前 20 行："
    head -20 "$output_file"
}

# 分析锁竞争
analyze_block() {
    local service=$1
    local block_port=$(($(get_service_port "$service") + 3))
    
    echo -e "${BLUE}分析 $service 锁竞争...${NC}"
    
    curl -s "http://127.0.0.1:$block_port/debug/block-stats"
}

# 分析 mutex
analyze_mutex() {
    local service=$1
    local block_port=$(($(get_service_port "$service") + 3))
    
    echo -e "${BLUE}分析 $service Mutex 争用...${NC}"
    
    curl -s "http://127.0.0.1:$block_port/debug/mutex-stats"
}

# 启动 trace
start_trace() {
    local service=$1
    local duration=${2:-60}
    local trace_port=$(($(get_service_port "$service") + 2))
    
    echo -e "${BLUE}启动 $service 运行时跟踪（$duration 秒）...${NC}"
    
    local result=$(curl -s -X POST "http://127.0.0.1:$trace_port/trace/start")
    echo "$result"
}

# 停止 trace
stop_trace() {
    local service=$1
    local trace_port=$(($(get_service_port "$service") + 2))
    
    echo -e "${BLUE}停止 $service 运行时跟踪...${NC}"
    
    curl -s -X POST "http://127.0.0.1:$trace_port/trace/stop"
}

# 查看运行时指标
view_metrics() {
    local service=$1
    local expvar_port=$(($(get_service_port "$service") + 1))
    
    echo -e "${BLUE}$service 运行时指标：${NC}"
    curl -s "http://127.0.0.1:$expvar_port/debug/vars" | python3 -m json.tool 2>/dev/null || \
    curl -s "http://127.0.0.1:$expvar_port/debug/vars"
}

# 获取 Prometheus 格式指标
get_prometheus_metrics() {
    local service=$1
    local prom_port=$(($(get_service_port "$service") + 4))
    
    echo -e "${BLUE}$service Prometheus 格式指标：${NC}"
    curl -s "http://127.0.0.1:$prom_port/metrics"
}

# 生成火焰图
generate_flame_graph() {
    local service=$1
    local profile_file=$2
    
    if [[ ! -f "$profile_file" ]]; then
        echo -e "${RED}错误：profile 文件不存在: $profile_file${NC}"
        exit 1
    fi
    
    if ! command -v go-torch &> /dev/null; then
        echo -e "${YELLOW}安装 go-torch：${NC}"
        echo "  go install github.com/uber/go-torch@latest"
        exit 1
    fi
    
    local output_file="${service}_flame_$(date +%s).svg"
    
    echo -e "${BLUE}生成 $service 火焰图...${NC}"
    
    go-torch --file="$output_file" --binary="$profile_file"
    
    echo -e "${GREEN}✓ 火焰图已生成: $output_file${NC}"
    echo "  在浏览器中打开：file://$PWD/$output_file"
}

# 主逻辑
main() {
    if [[ $# -eq 0 ]]; then
        print_help
        exit 0
    fi
    
    local cmd=$1
    
    case $cmd in
        cpu)
            collect_cpu "$2" "$3"
            ;;
        heap)
            collect_heap "$2" "$3"
            ;;
        goroutine)
            export_goroutines "$2"
            ;;
        block)
            analyze_block "$2"
            ;;
        mutex)
            analyze_mutex "$2"
            ;;
        trace)
            start_trace "$2" "$3"
            ;;
        trace-stop)
            stop_trace "$2"
            ;;
        metrics)
            view_metrics "$2"
            ;;
        prometheus)
            get_prometheus_metrics "$2"
            ;;
        flame)
            generate_flame_graph "$2" "$3"
            ;;
        list)
            list_services
            ;;
        *)
            echo -e "${RED}错误：未知命令 '$cmd'${NC}"
            print_help
            exit 1
            ;;
    esac
}

main "$@"
