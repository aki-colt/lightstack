[Setup]
AppId=LightStack-{#Arch}
AppName=LightStack
AppVersion={#Version}
DefaultDirName={localappdata}\Programs\LightStack
PrivilegesRequired=lowest
ChangesEnvironment=yes
Compression=lzma2
#if Arch == "arm64"
ArchitecturesAllowed=arm64
#else
ArchitecturesAllowed=x64compatible
#endif

[Types]
Name: "both"; Description: "Client and Server"
Name: "client"; Description: "Client with CLI"
Name: "server"; Description: "Server only"
Name: "custom"; Description: "Custom"; Flags: iscustom

[Components]
Name: "client"; Description: "Desktop and CLI"; Types: both client
Name: "server"; Description: "Headless server"; Types: both server

[Tasks]
Name: "clipath"; Description: "Add the LightStack CLI to my PATH"; Components: client

[Files]
Source: "{#Client}\*"; DestDir: "{app}\client"; Components: client; Flags: recursesubdirs ignoreversion
Source: "{#Server}\*"; DestDir: "{app}\server"; Components: server; Flags: recursesubdirs ignoreversion

[Icons]
Name: "{userprograms}\LightStack"; Filename: "{app}\client\desktop.exe"; Components: client

[Run]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -NonInteractive -File ""{app}\client\cli-path.ps1"" -Mode Enable"; Components: client; Tasks: clipath; Flags: waituntilterminated
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -NonInteractive -File ""{app}\client\cli-path.ps1"" -Mode Disable"; Components: client; Tasks: not clipath; Flags: waituntilterminated

[UninstallRun]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -NonInteractive -File ""{app}\client\cli-path.ps1"" -Mode Remove"; Check: FileExists(ExpandConstant('{app}\client\cli-path.ps1')); Flags: waituntilterminated; RunOnceId: "RemoveLightStackCLIPath"
