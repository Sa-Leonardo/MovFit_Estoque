[Setup]
AppId={{A0E2F4C8-6C36-4A94-A928-MOVFITESTOQUE}}
AppName=MovFit Estoque
AppVersion=1.0.0
AppPublisher=MovFit
DefaultDirName={autopf}\MovFit Estoque
DefaultGroupName=MovFit Estoque
OutputDir=..\dist
OutputBaseFilename=MovFit-Estoque-Setup
Compression=lzma
SolidCompression=yes
WizardStyle=modern
SetupIconFile=..\build\windows\icon.ico
UninstallDisplayIcon={app}\academia-estoque.exe

[Languages]
Name: "brazilianportuguese"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"

[Tasks]
Name: "desktopicon"; Description: "Criar atalho na area de trabalho"; GroupDescription: "Atalhos:"; Flags: checkedonce

[Files]
Source: "..\dist\academia-estoque-sem-terminal.exe"; DestDir: "{app}"; DestName: "academia-estoque.exe"; Flags: ignoreversion

[Icons]
Name: "{group}\MovFit Estoque"; Filename: "{app}\academia-estoque.exe"; WorkingDir: "{app}"
Name: "{autodesktop}\MovFit Estoque"; Filename: "{app}\academia-estoque.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\academia-estoque.exe"; Description: "Abrir MovFit Estoque"; Flags: nowait postinstall skipifsilent
