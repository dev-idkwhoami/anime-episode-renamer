!include "MUI2.nsh"

Name "Anime Episode Renamer"
OutFile "build\bin\aer-setup.exe"
InstallDir "$LOCALAPPDATA\AnimeEpisodeRenamer"
RequestExecutionLevel user

!define MUI_ICON "build\windows\icon.ico"
!define MUI_UNICON "build\windows\icon.ico"

!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section "Install"
  SetOutPath "$INSTDIR"
  File "build\bin\aer.exe"

  ; Start Menu shortcut
  CreateDirectory "$SMPROGRAMS\Anime Episode Renamer"
  CreateShortcut "$SMPROGRAMS\Anime Episode Renamer\Anime Episode Renamer.lnk" "$INSTDIR\aer.exe"
  CreateShortcut "$SMPROGRAMS\Anime Episode Renamer\Uninstall.lnk" "$INSTDIR\uninstall.exe"

  ; Desktop shortcut
  CreateShortcut "$DESKTOP\Anime Episode Renamer.lnk" "$INSTDIR\aer.exe"

  ; Add to user PATH
  nsExec::ExecToLog 'powershell -NoProfile -Command "\
    $$p = [Environment]::GetEnvironmentVariable(\"Path\", \"User\"); \
    if ($$p -notlike \"*$INSTDIR*\") { \
      [Environment]::SetEnvironmentVariable(\"Path\", \"$$p;$INSTDIR\", \"User\") \
    }"'

  ; Notify running processes of the env change
  SendMessage ${HWND_BROADCAST} ${WM_WININICHANGE} 0 "STR:Environment" /TIMEOUT=5000

  ; Uninstaller
  WriteUninstaller "$INSTDIR\uninstall.exe"
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\aer.exe"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Anime Episode Renamer\Anime Episode Renamer.lnk"
  Delete "$SMPROGRAMS\Anime Episode Renamer\Uninstall.lnk"
  RMDir "$SMPROGRAMS\Anime Episode Renamer"
  Delete "$DESKTOP\Anime Episode Renamer.lnk"

  ; Remove from user PATH
  nsExec::ExecToLog 'powershell -NoProfile -Command "\
    $$p = [Environment]::GetEnvironmentVariable(\"Path\", \"User\"); \
    $$p = ($$p.Split(\";\") | Where-Object { $$_ -ne \"$INSTDIR\" }) -join \";\"; \
    [Environment]::SetEnvironmentVariable(\"Path\", $$p, \"User\")"'

  SendMessage ${HWND_BROADCAST} ${WM_WININICHANGE} 0 "STR:Environment" /TIMEOUT=5000
SectionEnd