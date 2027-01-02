; Inno Setup script for the mygo-translator (mygo) build.
; CI builds the setup EXE with: ISCC.exe /DAppVersion=2027.01.02 scripts\installer.iss
#ifndef AppVersion
#define AppVersion "2027.01.02-dev"
#endif

#define AppName "mygo-translator"
#define RepoURL "https://github.com/ara-hwang/mygo-translator"

[Setup]
AppId={{7C0D5E2A-9B46-4F8B-A1D3-2E6F5C8907A4}}
AppName={#AppName}
AppVersion={#AppVersion}
AppPublisherURL={#RepoURL}
AppSupportURL={#RepoURL}/issues
AppUpdatesURL={#RepoURL}/releases
; Paths in .iss files resolve relative to this script's folder (scripts\).
DefaultDirName={autopf}\{#AppName}
UsePreviousAppDir=no
SetupIconFile=..\resources\icon.ico
UninstallDisplayIcon={app}\mygo-translator.exe
OutputDir=..\dist
OutputBaseFilename=mygo-translator-{#AppVersion}-windows-x64-setup
WizardStyle=modern
Compression=lzma2/max
SolidCompression=yes
DisableProgramGroupPage=yes
CloseApplications=yes
RestartApplications=no
ArchitecturesInstallIn64BitMode=x64compatible
ArchitecturesAllowed=x64compatible

[Tasks]
Name: "desktopicon"; Description: "Create a &desktop shortcut"; GroupDescription: "Additional icons:"

[Files]
Source: "..\dist\mygo-translator.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\scripts\setup-runtime.ps1"; DestDir: "{app}\scripts"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#AppName}"; Filename: "{app}\mygo-translator.exe"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\mygo-translator.exe"; Tasks: desktopicon

[Run]
; Start the app as the signed-in user, not with the installer's admin token.
Filename: "{app}\mygo-translator.exe"; Description: "Launch {#AppName}"; Flags: nowait postinstall skipifsilent runasoriginaluser

[InstallDelete]
Type: files; Name: "{autoprograms}\Offline Translator.lnk"
Type: files; Name: "{autodesktop}\Offline Translator.lnk"
Type: files; Name: "{code:LegacyInstallDir}\offline-translator.exe"; Check: HasLegacyInstall
Type: files; Name: "{code:LegacyInstallDir}\README.md"; Check: HasLegacyInstall
Type: files; Name: "{code:LegacyInstallDir}\scripts\setup-runtime.ps1"; Check: HasLegacyInstall
Type: dirifempty; Name: "{code:LegacyInstallDir}\scripts"; Check: HasLegacyInstall
Type: files; Name: "{code:LegacyInstallDir}\unins000.exe"; Check: HasLegacyInstall
Type: files; Name: "{code:LegacyInstallDir}\unins000.dat"; Check: HasLegacyInstall
Type: dirifempty; Name: "{code:LegacyInstallDir}"; Check: HasLegacyInstall

[Registry]
; The app itself writes these values (mygo SetOpenAtLogin, the Run key and
; Task Manager's StartupApproved state) and names them by its mygo package
; identifier, or by its app name in a plain `go build`; delete both on uninstall.
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "{#AppName}"; Flags: uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "app.mygotranslator"; Flags: uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"; ValueType: none; ValueName: "{#AppName}"; Flags: uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"; ValueType: none; ValueName: "app.mygotranslator"; Flags: uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "Offline Translator"; Flags: deletevalue uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "app.offlinetranslator"; Flags: deletevalue uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"; ValueType: none; ValueName: "Offline Translator"; Flags: deletevalue uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"; ValueType: none; ValueName: "app.offlinetranslator"; Flags: deletevalue uninsdeletevalue

[Code]
var
  OldInstallDir: String;

function LegacyInstallDir(Param: String): String;
begin
  Result := OldInstallDir;
end;

function HasLegacyInstall: Boolean;
begin
  Result := OldInstallDir <> '';
end;

function InitializeSetup: Boolean;
var
  PreviousDir: String;
begin
  if RegQueryStringValue(HKLM64,
    'Software\Microsoft\Windows\CurrentVersion\Uninstall\{7C0D5E2A-9B46-4F8B-A1D3-2E6F5C8907A4}}_is1',
    'InstallLocation', PreviousDir) and
    FileExists(AddBackslash(PreviousDir) + 'offline-translator.exe') then
    OldInstallDir := RemoveBackslashUnlessRoot(PreviousDir);
  Result := True;
end;

procedure RegisterExtraCloseApplicationsResources;
begin
  if HasLegacyInstall then
    RegisterExtraCloseApplicationsResource(False, AddBackslash(OldInstallDir) + 'offline-translator.exe');
end;
