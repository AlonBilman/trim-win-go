@echo off
setlocal
cd /d "%~dp0"

net session >nul 2>&1
if not "%errorlevel%"=="0" (
  echo Requesting Administrator permission for TrimWin...
  powershell.exe -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
  exit /b
)

if not exist "%~dp0trimwin.exe" (
  echo trimwin.exe was not found next to this launcher.
  echo Build it with: go build -o trimwin.exe .\cmd\trimwin
  pause
  exit /b 1
)

"%~dp0trimwin.exe"
echo.
pause
