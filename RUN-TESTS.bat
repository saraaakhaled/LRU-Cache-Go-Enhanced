@echo off
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (echo Go is not installed or is not on PATH.& pause & exit /b 1)
echo === Unit tests ===
go test ./...
if errorlevel 1 goto failed
echo === Static analysis ===
go vet ./...
if errorlevel 1 goto failed
echo === Build ===
go build ./...
if errorlevel 1 goto failed
echo All checks passed.
pause
exit /b 0
:failed
echo A check failed. Read the error above.
pause
exit /b 1
