param(
  [string]$TargetPath = "$PSScriptRoot\..\dist\academia-estoque.exe",
  [string]$ShortcutName = "MovFit Estoque"
)

$ErrorActionPreference = "Stop"
$ResolvedTarget = (Resolve-Path $TargetPath).Path
$Desktop = [Environment]::GetFolderPath("Desktop")
$ShortcutPath = Join-Path $Desktop ($ShortcutName + ".lnk")

$Shell = New-Object -ComObject WScript.Shell
$Shortcut = $Shell.CreateShortcut($ShortcutPath)
$Shortcut.TargetPath = $ResolvedTarget
$Shortcut.WorkingDirectory = Split-Path $ResolvedTarget
$Shortcut.IconLocation = "$ResolvedTarget,0"
$Shortcut.Description = "MovFit Estoque"
$Shortcut.Save()

Write-Host "Atalho criado: $ShortcutPath"
