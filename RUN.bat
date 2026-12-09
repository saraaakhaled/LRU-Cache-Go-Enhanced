@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
  echo Go is not installed. Install Go 1.20 or newer from https://go.dev/dl/
  pause
  exit /b 1
)
echo Running tests...
go test ./...
if errorlevel 1 goto failed
echo.
echo Starting interactive LRU demo...
go run ./cmd/demo
goto end
:failed
echo Project checks failed. Read the error above.
pause
exit /b 1
:end
pause
