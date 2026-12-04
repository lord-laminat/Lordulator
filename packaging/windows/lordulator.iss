#ifndef Version
  #error Version is required
#endif
#ifndef StageDir
  #error StageDir is required
#endif
#ifndef OutputPath
  #error OutputPath is required
#endif
[Setup]
AppId={{379FDE48-9514-4C5B-A025-34A3F4E12F06}
AppName=Lordulator
AppVersion={#Version}
AppPublisher=lord-laminat
AppPublisherURL=https://github.com/lord-laminat/Lordulator
DefaultDirName={localappdata}\Programs\Lordulator
DefaultGroupName=Lordulator
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir={#OutputPath}
OutputBaseFilename=lordulator_{#Version}_windows_amd64_setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
LicenseFile={#StageDir}\licenses\LICENSE
UninstallDisplayIcon={app}\lordulator.exe
[Files]
Source: "{#StageDir}\lordulator.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#StageDir}\licenses\*"; DestDir: "{app}\licenses"; Flags: ignoreversion recursesubdirs createallsubdirs
[Icons]
Name: "{group}\Lordulator"; Filename: "{app}\lordulator.exe"; WorkingDir: "{app}"
