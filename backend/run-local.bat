@echo off
setlocal EnableExtensions DisableDelayedExpansion

set "SCRIPT_DIR=%~dp0"

set "ENV_FILE=%~1"
if not defined ENV_FILE set "ENV_FILE=.env.local"
set "ENV_PATH=%SCRIPT_DIR%\%ENV_FILE%"

if not exist "%ENV_PATH%" (
  echo Env file not found: %ENV_PATH%
  echo Copy .env.local.example to .env.local first.
  exit /b 1
)

for /f "usebackq tokens=1,* delims==" %%A in ("%ENV_PATH%") do (
  if not "%%~A"=="" call :set_env "%%~A" "%%~B"
)

set "GOARCH=amd64"
set "GOTOOLCHAIN=auto"
set "GOPATH=%SCRIPT_DIR%\.local-run\.gopath"
set "GOCACHE=%SCRIPT_DIR%\.local-run\.gocache"
set "GOMODCACHE=%SCRIPT_DIR%\.local-run\.gomodcache"
if not defined DATA_DIR set "DATA_DIR=.\.local-data"

if not exist "%GOPATH%" mkdir "%GOPATH%"
if not exist "%GOCACHE%" mkdir "%GOCACHE%"
if not exist "%GOMODCACHE%" mkdir "%GOMODCACHE%"
if not exist "%SCRIPT_DIR%\.local-data" mkdir "%SCRIPT_DIR%\.local-data"

set "FRONTEND_DIST=%SCRIPT_DIR%\internal\web\dist\index.html"
if not exist "%FRONTEND_DIST%" (
  echo Frontend assets not found: %FRONTEND_DIST%
  echo Run "npm run build" in the frontend directory first.
  exit /b 1
)

echo Using env file: %ENV_PATH%
echo DATA_DIR: %DATA_DIR%
echo GOCACHE: %GOCACHE%
echo GOMODCACHE: %GOMODCACHE%
echo Frontend embed: enabled

pushd "%SCRIPT_DIR%"
go build -tags embed -o "%SCRIPT_DIR%\server.exe" .\cmd\server
if errorlevel 1 goto :fail

"%SCRIPT_DIR%\server.exe"
set "EXIT_CODE=%ERRORLEVEL%"
popd
exit /b %EXIT_CODE%

:fail
set "EXIT_CODE=%ERRORLEVEL%"
popd
exit /b %EXIT_CODE%

:set_env
set "KEY=%~1"
set "VALUE=%~2"

if not defined KEY goto :eof
if "%KEY:~0,1%"=="#" goto :eof

set "%KEY%=%VALUE%"
goto :eof
