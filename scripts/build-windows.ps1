param(
  [string]$IconPng = "build\appicon.png",
  [string]$Output = "dist\academia-estoque.exe"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

if (-not (Test-Path $IconPng)) {
  throw "Icone nao encontrado: $IconPng"
}

Push-Location "frontend"
try {
  cmd /c npm.cmd run build
  if ($LASTEXITCODE -ne 0) { throw "Falha no build do frontend." }
} finally {
  Pop-Location
}

go run .\tools\winresgen -png $IconPng -ico "build\windows\icon.ico" -syso "movfit_resources_windows_amd64.syso"
go build -tags "production,desktop" -ldflags "-s -w -H windowsgui" -o $Output .

Write-Host "Executavel gerado: $Output"
