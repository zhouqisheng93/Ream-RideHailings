@echo off
REM Go 性能分析工具集合 - 工单编号: 全栈开发-网约车-Go 后端性能分析与调优工具链集成

setlocal enabledelayedexpansion

set "PPROF_USER=admin"
set "PPROF_PASS=change-me"

if "%1"=="" (
    call :show_help
    exit /b 0
)

if "%1"=="list" (
    call :show_list
    exit /b 0
)

if "%1"=="cpu" (
    call :collect_cpu %2 %3
    exit /b 0
)

if "%1"=="heap" (
    call :collect_heap %2
    exit /b 0
)

if "%1"=="goroutine" (
    call :collect_goroutine %2
    exit /b 0
)

if "%1"=="block" (
    call :show_block %2
    exit /b 0
)

if "%1"=="metrics" (
    call :show_metrics %2
    exit /b 0
)

if "%1"=="prometheus" (
    call :show_prometheus %2
    exit /b 0
)

echo 未知命令: %1
call :show_help
exit /b 1

REM ==================== 子程序 ====================

:show_help
echo.
echo =====================================
echo Go 性能分析工具 - Windows 脚本
echo =====================================
echo.
echo 用法: perf.cmd [命令] [服务名] [参数]
echo.
echo 命令:
echo   list               - 查看服务端口映射
echo   cpu [服务名] [秒数] - 采集CPU数据(默认30秒)
echo   heap [服务名]      - 采集内存快照
echo   goroutine [服务名] - 导出goroutine堆栈
echo   block [服务名]     - 查看锁竞争统计
echo   metrics [服务名]   - 查看运行时指标
echo   prometheus [服务名] - Prometheus格式指标
echo.
echo 可用服务:
echo   api-gateway, order-service, driver-service
echo   user-service, map-service, coupon-service
echo.
echo 示例:
echo   perf.cmd list
echo   perf.cmd cpu order-service 30
echo   perf.cmd heap order-service
echo.
exit /b 0

:show_list
echo.
echo 服务监控端口映射:
echo.
echo api-gateway      6060-6064 (pprof, expvar, trace, block, prometheus)
echo order-service    6070-6074
echo driver-service   6080-6084
echo user-service     6090-6094
echo map-service      6100-6104
echo coupon-service   6110-6114
echo.
exit /b 0

:get_port
set "service=%1"
if "%service%"=="api-gateway" (
    set "port=6060"
) else if "%service%"=="order-service" (
    set "port=6070"
) else if "%service%"=="driver-service" (
    set "port=6080"
) else if "%service%"=="user-service" (
    set "port=6090"
) else if "%service%"=="map-service" (
    set "port=6100"
) else if "%service%"=="coupon-service" (
    set "port=6110"
) else (
    echo 错误: 未知服务 "%service%"
    call :show_list
    exit /b 1
)
exit /b 0

:collect_cpu
setlocal
call :get_port %1
if !errorlevel! neq 0 exit /b 1

set "duration=%2"
if "!duration!"=="" set "duration=30"

for /f "tokens=2-4 delims=/ " %%a in ('date /t') do (set "yy=%%c" & set "mm=%%a" & set "dd=%%b")
for /f "tokens=1-2 delims=/:" %%a in ('time /t') do (set "hh=%%a" & set "mm=%%b")

set "filename=!service!_!yy!!mm!!dd!_!hh!!mm!_cpu.prof"

echo.
echo 采集 !service! CPU 数据...
echo   端口: 127.0.0.1:!port!
echo   时长: !duration!秒
echo   文件: !filename!
echo.

curl -u !PPROF_USER!:!PPROF_PASS! -o !filename! "http://127.0.0.1:!port!/debug/pprof/profile?seconds=!duration!"

echo.
echo 保存完成: !filename!
echo 分析方法: go tool pprof -http=:8080 !filename!
echo.
endlocal
exit /b 0

:collect_heap
setlocal
call :get_port %1
if !errorlevel! neq 0 exit /b 1

for /f "tokens=2-4 delims=/ " %%a in ('date /t') do (set "yy=%%c" & set "mm=%%a" & set "dd=%%b")
for /f "tokens=1-2 delims=/:" %%a in ('time /t') do (set "hh=%%a" & set "mm=%%b")

set "filename=!service!_!yy!!mm!!dd!_!hh!!mm!_heap.prof"

echo.
echo 采集 !service! 内存快照...
echo   端口: 127.0.0.1:!port!
echo   文件: !filename!
echo.

curl -u !PPROF_USER!:!PPROF_PASS! -o !filename! "http://127.0.0.1:!port!/debug/pprof/heap"

echo.
echo 保存完成: !filename!
echo 分析方法: go tool pprof -http=:8080 !filename!
echo.
endlocal
exit /b 0

:collect_goroutine
setlocal
call :get_port %1
if !errorlevel! neq 0 exit /b 1

for /f "tokens=2-4 delims=/ " %%a in ('date /t') do (set "yy=%%c" & set "mm=%%a" & set "dd=%%b")
for /f "tokens=1-2 delims=/:" %%a in ('time /t') do (set "hh=%%a" & set "mm=%%b")

set "filename=!service!_!yy!!mm!!dd!_!hh!!mm!_goroutines.txt"

echo.
echo 导出 !service! goroutine堆栈...
echo.

curl -u !PPROF_USER!:!PPROF_PASS! -o !filename! "http://127.0.0.1:!port!/debug/pprof/goroutine?debug=2"

echo 保存完成: !filename!
echo.
endlocal
exit /b 0

:show_block
setlocal
call :get_port %1
if !errorlevel! neq 0 exit /b 1

set /a "block_port=!port!+3"

echo.
echo 查看 !service! 锁竞争统计 (端口: !block_port!)
echo.

curl "http://127.0.0.1:!block_port!/debug/block-stats"

echo.
endlocal
exit /b 0

:show_metrics
setlocal
call :get_port %1
if !errorlevel! neq 0 exit /b 1

set /a "expvar_port=!port!+1"

echo.
echo 查看 !service! 运行时指标 (端口: !expvar_port!)
echo.

curl "http://127.0.0.1:!expvar_port!/debug/vars"

echo.
endlocal
exit /b 0

:show_prometheus
setlocal
call :get_port %1
if !errorlevel! neq 0 exit /b 1

set /a "prom_port=!port!+4"

echo.
echo 查看 !service! Prometheus格式指标 (端口: !prom_port!)
echo.

curl "http://127.0.0.1:!prom_port!/metrics"

echo.
endlocal
exit /b 0
