@echo off
setlocal
cd /d "%~dp0"

if not exist "%~dp0trimwin.exe" (
  echo trimwin.exe was not found next to this launcher.
  echo Build it with: go build -o trimwin.exe .\cmd\trimwin
  pause
  exit /b 1
)

"%~dp0trimwin.exe"
echo.
pause
