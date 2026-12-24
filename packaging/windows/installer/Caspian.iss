#define AppName "Caspian-BYOC"
#ifndef AppVersion
#error "AppVersion must be supplied by the release build"
#endif
#ifndef BuildArchitecture
#define BuildArchitecture "x64"
#endif
#ifndef AllowedArchitecture
#define AllowedArchitecture "x64os"
#endif
#define Publisher "Caspian project"

[Setup]
AppId={{8E6FDF9D-613A-4D7C-A59A-49F144ABAE62}
AppName={#AppName}
AppVersion={#AppVersion}
AppPublisher={#Publisher}
DefaultDirName={autopf}\Caspian
DefaultGroupName=Caspian
ArchitecturesAllowed={#AllowedArchitecture}
ArchitecturesInstallIn64BitMode={#AllowedArchitecture}
; Windows 10 version 1607 (build 14393) is the first with Mobile Hotspot at
; all, so an older Windows has nothing for Caspian to drive and the installer
; says so rather than installing something that cannot work. Connecting needs
; version 2004 (build 19041), which is where the call that points DNS at the
; tunnel arrives; that threshold is enforced at run time with a sentence
; naming it, because a person on 1809 can still install, read the panel and
; see what their Windows cannot do. See internal/netcfg/winversion.go.
MinVersion=10.0.14393
PrivilegesRequired=admin
OutputDir=..\..\..\out\installer
OutputBaseFilename=CaspianSetup-{#AppVersion}-windows-{#BuildArchitecture}
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
LicenseFile=..\..\..\LICENSE
InfoBeforeFile=INSTALL-NOTES.txt
UninstallDisplayIcon={app}\CaspianControl.exe
SetupLogging=yes
SetupIconFile=..\caspian.ico
CloseApplications=no
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Shortcuts:"; Flags: unchecked
Name: "startupicon"; Description: "Start Caspian Control when I sign in"; GroupDescription: "Shortcuts:"; Flags: unchecked

[Files]
Source: "payload\{#BuildArchitecture}\caspian.exe"; DestDir: "{app}"; Flags: ignoreversion; BeforeInstall: StopCaspianProcesses
Source: "payload\{#BuildArchitecture}\caspian-tethering.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "payload\{#BuildArchitecture}\CaspianControl.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "payload\{#BuildArchitecture}\wintun.dll"; DestDir: "{app}"; Flags: ignoreversion
#if BuildArchitecture == "x64"
Source: "payload\{#BuildArchitecture}\WinDivert-source.zip"; DestDir: "{app}"; Flags: ignoreversion
Source: "payload\{#BuildArchitecture}\WinDivert.dll"; DestDir: "{app}"; Flags: ignoreversion
Source: "payload\{#BuildArchitecture}\WinDivert64.sys"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\..\third_party\windivert\LICENSE.txt"; DestDir: "{app}"; DestName: "WINDIVERT-LICENSE.txt"; Flags: ignoreversion
Source: "..\..\..\third_party\windivert\README.md"; DestDir: "{app}"; DestName: "WINDIVERT-CREDITS.md"; Flags: ignoreversion
#endif
Source: "..\..\..\third_party\sni-spoofing\LICENSE.txt"; DestDir: "{app}"; DestName: "SNI-SPOOFING-LICENSE.txt"; Flags: ignoreversion
Source: "..\..\..\third_party\sni-spoofing\README.md"; DestDir: "{app}"; DestName: "SNI-SPOOFING-CREDITS.md"; Flags: ignoreversion
Source: "..\..\..\NOTICE"; DestDir: "{app}"; DestName: "NOTICE.txt"; Flags: ignoreversion
Source: "..\..\..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\..\..\THIRD-PARTY-LICENSES.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\..\third_party\wintun\PREBUILT-BINARIES-LICENSE.txt"; DestDir: "{app}"; DestName: "WINTUN-LICENSE.txt"; Flags: ignoreversion
Source: "..\..\..\third_party\dotnet\LICENSE.txt"; DestDir: "{app}"; DestName: "DOTNET-LICENSE.txt"; Flags: ignoreversion
Source: "..\..\..\third_party\dotnet\ThirdPartyNotices.txt"; DestDir: "{app}"; DestName: "DOTNET-THIRD-PARTY-NOTICES.txt"; Flags: ignoreversion
Source: "state-folder.ps1"; DestDir: "{tmp}"; Flags: deleteafterinstall
Source: "service-install.ps1"; DestDir: "{tmp}"; Flags: deleteafterinstall; AfterInstall: InstallServices

[InstallDelete]
Type: files; Name: "{app}\Caspian Control.exe"
Type: files; Name: "{commondesktop}\Caspian Control.lnk"

[Icons]
Name: "{group}\Caspian Control"; Filename: "{app}\CaspianControl.exe"; WorkingDir: "{app}"
Name: "{autodesktop}\Caspian Control"; Filename: "{app}\CaspianControl.exe"; WorkingDir: "{app}"; Tasks: desktopicon
Name: "{commonstartup}\Caspian Control"; Filename: "{app}\CaspianControl.exe"; WorkingDir: "{app}"; Tasks: startupicon

; The journal in {app}\service stays, as the state folder does: it is there only
; when a stop could not undo everything, and the next installation replays it.
[UninstallDelete]
Type: filesandordirs; Name: "{app}\service\tor"
Type: dirifempty; Name: "{app}\service"
Type: dirifempty; Name: "{app}"

[Run]
Filename: "{app}\CaspianControl.exe"; Description: "Open Caspian Control"; Verb: runas; Flags: shellexec postinstall nowait skipifsilent

[UninstallRun]
; "net stop" waits until the service has stopped; "sc stop" does not.
Filename: "{sys}\net.exe"; Parameters: "stop caspian-panel /y"; Flags: runhidden waituntilterminated; RunOnceId: "StopPanel"
Filename: "{sys}\net.exe"; Parameters: "stop caspian /y"; Flags: runhidden waituntilterminated; RunOnceId: "StopCore"
Filename: "{sys}\sc.exe"; Parameters: "delete caspian-panel"; Flags: runhidden waituntilterminated; RunOnceId: "DeletePanel"
Filename: "{sys}\sc.exe"; Parameters: "delete caspian"; Flags: runhidden waituntilterminated; RunOnceId: "DeleteCore"

[Code]
var
  PasswordPage: TInputQueryWizardPage;
  StateChecked, StateKept, ServicesFailed: Boolean;

procedure InitializeWizard;
begin
  PasswordPage := CreateInputQueryPage(wpSelectTasks,
    'Protect the Caspian web panel',
    'Choose the password for the web panel.',
    'Use at least 8 characters. You will type this password in your web browser.');
  PasswordPage.Add('Panel password:', True);
  PasswordPage.Add('Type the password again:', True);
end;

// Whether saved settings will be kept is decided by the script that keeps them,
// so that Setup asks for a password exactly when one will be needed.
function IsFreshInstall: Boolean;
var
  ResultCode: Integer;
begin
  if not StateChecked then
  begin
    ExtractTemporaryFile('state-folder.ps1');
    ExtractTemporaryFile('service-install.ps1');
    StateKept := Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'),
      '-NoProfile -ExecutionPolicy Bypass -File "' + ExpandConstant('{tmp}\service-install.ps1') +
      '" -InstallDirectory "unused" -CheckState', '', SW_HIDE,
      ewWaitUntilTerminated, ResultCode) and (ResultCode = 0);
    StateChecked := True;
  end;
  Result := not StateKept;
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  // A silent installation has nobody to type a password. NextButtonClick is not
  // called for a skipped page.
  Result := (PageID = PasswordPage.ID) and (WizardSilent or not IsFreshInstall);
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  Password: String;
begin
  Result := True;
  if (CurPageID <> PasswordPage.ID) then
    exit;

  Password := Trim(PasswordPage.Values[0]);
  PasswordPage.Values[0] := Password;
  PasswordPage.Values[1] := Trim(PasswordPage.Values[1]);
  if Length(Password) < 8 then
  begin
    SuppressibleMsgBox('Use at least 8 characters for the panel password.', mbError, MB_OK, IDOK);
    Result := False;
  end
  else if Password <> PasswordPage.Values[1] then
  begin
    SuppressibleMsgBox('The two passwords do not match. Type them again.', mbError, MB_OK, IDOK);
    Result := False;
  end;
end;

procedure InstallServices;
var
  ResultCode: Integer;
  Notice: AnsiString;
  PasswordArgument: String;
begin
  // Stays set unless the script succeeds: Setup itself can report success
  // after an exception here.
  ServicesFailed := True;
  if WizardSilent then
    PasswordArgument := ' -GeneratePassword'
  else
    PasswordArgument := ' -PasswordFile "' + ExpandConstant('{tmp}\panel-password.txt') + '"';
  WizardForm.StatusLabel.Caption := 'Installing and starting Caspian services...';
  if not Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'),
    '-NoProfile -ExecutionPolicy Bypass -File "' + ExpandConstant('{tmp}\service-install.ps1') +
    '" -InstallDirectory "' + ExpandConstant('{app}') + '"' + PasswordArgument + ' -NoticeFile "' +
    ExpandConstant('{tmp}\notice.txt') + '"', '', SW_HIDE,
    ewWaitUntilTerminated, ResultCode) or (ResultCode <> 0) then
    RaiseException('Caspian service setup failed with exit code ' + IntToStr(ResultCode) + '.');
  ServicesFailed := False;
  if LoadStringFromFile(ExpandConstant('{tmp}\notice.txt'), Notice) then
    SuppressibleMsgBox(String(Notice), mbInformation, MB_OK, IDOK);
end;

// Exit code 20: a silent installation could not set up or start the services.
function GetCustomSetupExitCode: Integer;
begin
  Result := 0;
  if WizardSilent and ServicesFailed then
    Result := 20;
end;

procedure StopCaspianProcesses;
var
  ResultCode: Integer;
begin
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM CaspianControl.exe', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec(ExpandConstant('{sys}\sc.exe'), 'config caspian-panel start= disabled', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec(ExpandConstant('{sys}\sc.exe'), 'config caspian start= disabled', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  // "net stop" waits for the service to finish putting the network back.
  Exec(ExpandConstant('{sys}\net.exe'), 'stop caspian-panel /y', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec(ExpandConstant('{sys}\net.exe'), 'stop caspian /y', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Sleep(1000);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM caspian.exe', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Sleep(1000);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  PasswordLines: TArrayOfString;
begin
  if IsFreshInstall and not WizardSilent then
  begin
    SetArrayLength(PasswordLines, 1);
    PasswordLines[0] := PasswordPage.Values[0];
    if not SaveStringsToUTF8FileWithoutBOM(
      ExpandConstant('{tmp}\panel-password.txt'), PasswordLines, False) then
      RaiseException('Setup could not prepare the panel password.');
  end;
  StopCaspianProcesses;
  Result := '';
end;
