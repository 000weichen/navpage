# 使用 docker buildx 构建多架构镜像（linux/amd64 + linux/arm64）
#
# 用法：
#   .\scripts\buildx.ps1                                        # 构建双架构并导出为 OCI 压缩包 build\navpage-<版本>.tar
#   .\scripts\buildx.ps1 -Image ghcr.io/me/navpage -Push        # 构建并推送到镜像仓库
#   .\scripts\buildx.ps1 -Platforms linux/amd64 -Load           # 只构建单个架构并加载到本地 docker
param(
  [string]$Image = 'navpage',
  [string]$Version = '',
  [string]$Platforms = 'linux/amd64,linux/arm64',
  [string]$Builder = 'navpage-builder',
  [switch]$Push,
  [switch]$Load
)
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')

if (-not $Version) {
  $Version = (git describe --tags --always 2>$null)
  if (-not $Version) { $Version = 'dev' }
}

docker buildx inspect $Builder *> $null
if ($LASTEXITCODE -ne 0) {
  docker buildx create --name $Builder --driver docker-container | Out-Null
}

$output = @()
if ($Push) {
  $output = @('--push')
} elseif ($Load) {
  $output = @('--load')
} else {
  New-Item -ItemType Directory -Force -Path build | Out-Null
  $output = @('--output', "type=oci,dest=build/navpage-$Version.tar")
}

Write-Host ">> 构建 ${Image}:${Version}  平台: $Platforms"
docker buildx build `
  --builder $Builder `
  --platform $Platforms `
  --build-arg "VERSION=$Version" `
  -t "${Image}:${Version}" `
  -t "${Image}:latest" `
  @output `
  .
if ($LASTEXITCODE -ne 0) { throw "构建失败" }
Write-Host '>> 完成'
