Unicode true
RequestExecutionLevel user
!include "MUI2.nsh"
!include "x64.nsh"
!define APPKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\DeskMate"
Name "DeskMate"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\DeskMate"
Icon "${ROOT}/app.ico"
UninstallIcon "${ROOT}/app.ico"
VIProductVersion "${NUMERIC_VERSION}.0"
VIAddVersionKey "ProductName" "DeskMate"
VIAddVersionKey "FileDescription" "DeskMate Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Copyright (c) 2026 PeterChenJian"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "TradChinese"

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK "DeskMate requires 64-bit Windows."
    Abort
  ${EndIf}
FunctionEnd

Section
  SetOutPath "$INSTDIR"
  File "${ROOT}/app/DeskMate.exe"
  File "${ROOT}/app/assets.md"
  File "${ROOT}/app/LICENSE"
  File "${ROOT}/app/source-fingerprint.json"
  File "${ROOT}/app/third-party.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\DeskMate.lnk" "$INSTDIR\DeskMate.exe"
  CreateShortcut "$DESKTOP\DeskMate.lnk" "$INSTDIR\DeskMate.exe"
  WriteRegStr HKCU "${APPKEY}" "DisplayName" "DeskMate"
  WriteRegStr HKCU "${APPKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${APPKEY}" "DisplayIcon" "$INSTDIR\DeskMate.exe"
  WriteRegStr HKCU "${APPKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${APPKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${APPKEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\DeskMate.lnk"
  Delete "$DESKTOP\DeskMate.lnk"
  Delete "$INSTDIR\DeskMate.exe"
  Delete "$INSTDIR\assets.md"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\source-fingerprint.json"
  Delete "$INSTDIR\third-party.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${APPKEY}"
SectionEnd
