$ErrorActionPreference = "Stop"

Write-Host "Gerando executavel Windows..."

if (!(Test-Path "dist")) {
    New-Item -ItemType Directory -Path "dist" | Out-Null
}

$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"

go build -o "dist\academia-estoque.exe" .

Write-Host "Executavel criado em dist\academia-estoque.exe"
Write-Host "Copie as pastas frontend, assets e database junto do executavel."
