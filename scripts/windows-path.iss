const
  EnvKey = 'Environment';
  OwnerValue = 'LIGHTSTACK_MANAGED_CLI_DIRECTORY';
  CreatedValue = 'LIGHTSTACK_CREATED_USER_PATH';

// Preserve REG_SZ and REG_EXPAND_SZ without expanding environment variables.
function RegGetValue(Key: LongWord; SubKey, Name: String; Flags: LongWord;
  var Kind: LongWord; Data, Size: LongWord): Integer;
  external 'RegGetValueW@advapi32.dll stdcall';

function WritePath(Value: String; Kind: LongWord): Boolean;
begin
  if Kind = 1 then Result := RegWriteStringValue(HKCU, EnvKey, 'Path', Value)
  else Result := RegWriteExpandStringValue(HKCU, EnvKey, 'Path', Value);
end;

function ExistingCommand(SearchPath: String): Boolean;
var
  Extensions: TArrayOfString;
  I: Integer;
begin
  Result := True;
  Extensions := StringSplit('.exe;.cmd;.bat;.com;.ps1;' + GetEnv('PATHEXT'), [';'], stExcludeEmpty);
  for I := 0 to GetArrayLength(Extensions) - 1 do
    if FileSearch('lightstack' + Extensions[I], SearchPath) <> '' then Exit;
  Result := False;
end;

function AddClient(Folder, Raw: String; Kind: LongWord; Missing: Boolean): Boolean;
var
  Updated: String;
begin
  Result := False;
  if ExistingCommand(GetEnv('PATH') + ';' + Raw) then Exit;
  Updated := Raw;
  if Raw <> '' then Updated := Raw + ';';
  Updated := Updated + Folder;
  if Length(Updated) >= 32767 then Exit;
  if not RegWriteStringValue(HKCU, EnvKey, OwnerValue, Folder) then Exit;
  if Missing and not RegWriteStringValue(HKCU, EnvKey, CreatedValue, Folder) then begin
    RegDeleteValue(HKCU, EnvKey, OwnerValue);
    Exit;
  end;
  Result := WritePath(Updated, Kind);
  if not Result then begin
    RegDeleteValue(HKCU, EnvKey, OwnerValue);
    if Missing then RegDeleteValue(HKCU, EnvKey, CreatedValue);
  end;
end;

function RegisterClient(Enable: Boolean): Boolean;
var
  Folder, Owner, Raw, Updated, Created: String;
  Parts: TArrayOfString;
  I, Matches, Kept: Integer;
  Kind: LongWord;
  Missing: Boolean;
begin
  Result := False;
  Folder := ExpandConstant('{app}\client');
  Owner := '';
  RegQueryStringValue(HKCU, EnvKey, OwnerValue, Owner);
  if (not Enable) and (CompareText(Owner, Folder) <> 0) then begin
    Result := True;
    Exit;
  end;
  if (Pos(';', Folder) <> 0) or
     ((Owner <> '') and (CompareText(Owner, Folder) <> 0)) then Exit;
  Missing := not RegValueExists(HKCU, EnvKey, 'Path');
  Raw := '';
  Kind := 2;
  if not Missing then begin
    if RegGetValue(HKCU, EnvKey, 'Path', $1000FFFF, Kind, 0, 0) <> 0 then Exit;
    if (Kind <> 1) and (Kind <> 2) then Exit;
    if not RegQueryStringValue(HKCU, EnvKey, 'Path', Raw) then Exit;
  end;
  Parts := StringSplit(Raw, [';'], stAll);
  Updated := '';
  Kept := 0;
  Matches := 0;
  for I := 0 to GetArrayLength(Parts) - 1 do begin
    if CompareText(Parts[I], Folder) = 0 then
      Matches := Matches + 1
    else begin
      if Kept > 0 then Updated := Updated + ';';
      Updated := Updated + Parts[I];
      Kept := Kept + 1;
    end;
  end;
  if Matches > 1 then Exit;
  if Enable then begin
    if Owner <> '' then Result := Matches = 1
    else if Matches = 0 then Result := AddClient(Folder, Raw, Kind, Missing);
    Exit;
  end;
  Created := '';
  RegQueryStringValue(HKCU, EnvKey, CreatedValue, Created);
  if Matches = 1 then begin
    if (Updated = '') and (CompareText(Created, Folder) = 0) then begin
      if not RegDeleteValue(HKCU, EnvKey, 'Path') then Exit;
    end else if not WritePath(Updated, Kind) then Exit;
  end;
  if CompareText(Created, Folder) = 0 then RegDeleteValue(HKCU, EnvKey, CreatedValue);
  Result := RegDeleteValue(HKCU, EnvKey, OwnerValue);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
    if WizardIsComponentSelected('client') then
      if not RegisterClient(WizardIsTaskSelected('clipath')) then begin
        Log('LightStack CLI PATH conflict or registry error.');
        SuppressibleMsgBox('Could not update user PATH. Check for an existing command or use ' +
          ExpandConstant('{app}\client\lightstack.exe'), mbInformation, MB_OK, IDOK);
      end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    if not RegisterClient(False) then Log('Could not remove the managed LightStack PATH entry.');
end;
