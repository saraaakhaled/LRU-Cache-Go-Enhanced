@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
  echo Go is not installed or is not on PATH.
  echo Install Go 1.20 or newer, then reopen this window.
  pause
  exit /b 1
)
echo Starting Cache Studio server...
start "Cache Studio - Go Server" /D "%~dp0" cmd /k "go run ./cmd/gui"
echo Waiting for the Go server to become ready...
powershell -NoProfile -ExecutionPolicy Bypass -Command "$ready=$false; for($i=0;$i -lt 45;$i++){try{$r=Invoke-WebRequest -UseBasicParsing http://127.0.0.1:8080 -TimeoutSec 1; if($r.StatusCode -eq 200){$ready=$true;break}}catch{}; Start-Sleep -Seconds 1}; if($ready){Start-Process 'http://127.0.0.1:8080'; Write-Host 'Cache Studio opened in your browser.'}else{Write-Host 'The server did not start within 45 seconds. Check the Cache Studio server window.'; exit 1}"
if errorlevel 1 pause
