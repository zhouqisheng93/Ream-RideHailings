# Go 性能分析工具 - PowerShell 包装脚本
# 工单编号: 全栈开发-网约车-Go 后端性能分析与调优工具链集成

param(
    [Parameter(Position=0)]
    [string]$Command = "help",
    
    [Parameter(Position=1)]
    [string]$Service = "",
    
    [Parameter(Position=2)]
    [string]$Duration = ""
)

# 直接调用 CMD 脚本
$scriptPath = Join-Path $PSScriptRoot "perf.cmd"

if ($Duration) {
    & cmd /c "$scriptPath" $Command $Service $Duration
} elseif ($Service) {
    & cmd /c "$scriptPath" $Command $Service
} else {
    & cmd /c "$scriptPath" $Command
}
