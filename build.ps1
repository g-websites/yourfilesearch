# 文件检索工具 · 构建脚本
# 用法：
#   powershell -ExecutionPolicy Bypass -File .\build.ps1 -Test   # 先出测试包，交由人工验证
#   powershell -ExecutionPolicy Bypass -File .\build.ps1          # 验证通过后出正式包
# 版本号：改仓库根目录的 VERSION 文件（例如 1.2.0），构建时自动注入到 exe 与文件属性
param([string]$Version = "", [switch]$Test)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$go = "D:\software\Go\bin\go.exe"
if (-not (Test-Path $go)) {
    $cmd = Get-Command go -ErrorAction SilentlyContinue
    if ($cmd) { $go = $cmd.Source }
}
if (-not $go) { throw "未找到 Go，请先安装 Go 1.21+" }

if (-not $Version) {
    $verFile = Join-Path $root "VERSION"
    if (Test-Path $verFile) { $Version = (Get-Content $verFile -Raw -Encoding UTF8).Trim() }
}
if (-not $Version) { $Version = "0.0.0" }
Write-Host "==> 版本 $Version" -ForegroundColor Cyan
if ($Test) {
    $exeName = "文件检索工具-test-$Version.exe"
} else {
    $exeName = "文件检索工具-release-$Version.exe"
}

# 同步 Windows 资源版本号（资源管理器 → 属性 → 详细信息 → 文件版本）
$winres = $null
$winresCandidates = @()
if ($env:USERPROFILE) { $winresCandidates += (Join-Path $env:USERPROFILE "go\bin\go-winres.exe") }
if ($env:USERNAME) { $winresCandidates += ("C:\Users\" + $env:USERNAME + "\go\bin\go-winres.exe") }
$winresCandidates += "C:\Users\Administrator\go\bin\go-winres.exe"
$cmdWinres = Get-Command go-winres -ErrorAction SilentlyContinue
if ($cmdWinres) { $winresCandidates += $cmdWinres.Source }
foreach ($cand in $winresCandidates) {
    if ($cand -and (Test-Path -LiteralPath $cand)) { $winres = $cand; break }
}
if ($winres) {
    $parts = @($Version.Split("."))
    while ($parts.Count -lt 4) { $parts += "0" }
    $num = ($parts[0..3] -join ".")
    Push-Location (Join-Path $root "build")
    & $winres simply --arch amd64 --manifest gui --icon appicon.png --product-name "文件检索工具" `
        --file-description "文件检索工具 · 本地目录占用分析与实时监听" `
        --original-filename $exeName --file-version $num --product-version $num | Out-Null
    Pop-Location
    $syso = Join-Path $root "build\rsrc_windows_amd64.syso"
    if (Test-Path $syso) { Move-Item $syso (Join-Path $root "rsrc_windows_amd64.syso") -Force }
} else {
    Write-Host "==> 未找到 go-winres，跳过资源版本更新（exe 仍可正常构建，仅缺少图标/文件属性）" -ForegroundColor Yellow
}

$env:Path = (Split-Path -Parent $go) + ";" + $env:Path
$env:GOFLAGS = "-mod=mod"
if (-not $env:GOPROXY) { $env:GOPROXY = "https://goproxy.cn,direct" }
if (-not $env:GOSUMDB) { $env:GOSUMDB = "sum.golang.google.cn" }

$outDir = Join-Path $root "dist"
if (-not (Test-Path $outDir)) { New-Item -ItemType Directory -Path $outDir | Out-Null }

Write-Host "==> go build (Wails desktop / production)" -ForegroundColor Cyan
$buildTime = Get-Date -Format "yyyy-MM-dd HH:mm"
Write-Host "==> 打包时间 $buildTime" -ForegroundColor Cyan
& $go build -trimpath -tags "desktop,production" `
    -ldflags "-w -s -H windowsgui -X main.appVersion=$Version -X 'main.buildTime=$buildTime'" `
    -o (Join-Path $outDir $exeName) .

if ($LASTEXITCODE -ne 0) { throw "构建失败" }

Write-Host "==> 完成: $outDir\$exeName (v$Version)" -ForegroundColor Green