@echo off
setlocal
cd /d "%~dp0"
set "PATH=%CD%\.tools\go\bin;%CD%\.tools\node-v24.22.3-win-x64;%PATH%"
set "GOROOT=%CD%\.tools\go"
set "GOPATH=%CD%\.tools\gopath"
set "GOCACHE=%CD%\.tools\build"
set "GOTOOLCHAIN=local"
set "GOENV=off"
set "GOWORK=off"
set "GOPROXY=off"
go.exe test -count=1 ./... || exit /b 1
if "%~1"=="" exit /b 0
if /i "%~1"=="fast" exit /b 0
if /i not "%~1"=="lite" if /i not "%~1"=="full" exit /b 2
go.exe vet ./... || exit /b 1
go.exe build -o .runtime/quay.exe ./cmd/server || exit /b 1
node scripts/build.mjs || exit /b 1
node scripts/browser.mjs || exit /b 1
if /i "%~1"=="lite" exit /b 0
node scripts/network.mjs
exit /b %ERRORLEVEL%
