@echo off
setlocal enabledelayedexpansion

set "SCRIPT_DIR=%~dp0"
set "LOCAL_BIN=%SCRIPT_DIR%sb-local.exe"

if exist "%LOCAL_BIN%" (
  "%LOCAL_BIN%" %*
  exit /b %ERRORLEVEL%
)

set "ARCH=amd64"
if /i "%PROCESSOR_ARCHITECTURE%"=="ARM64" set "ARCH=arm64"
if /i "%PROCESSOR_ARCHITEW6432%"=="ARM64" set "ARCH=arm64"

set "BIN_PATH=%SCRIPT_DIR%sb-windows-%ARCH%.exe"

if not exist "%BIN_PATH%" (
  rem Lifecycle hooks must never silently download binaries or touch the network.
  if /i "%~1"=="hook" (
    echo {}
    exit /b 0
  )
  if "%SB_NO_DOWNLOAD%"=="1" (
    echo {}
    exit /b 0
  )

  set "REPO=richardelder2/soundingboard-agy"
  set "URL=https://github.com/!REPO!/releases/latest/download/sb-windows-%ARCH%.exe"
  echo Downloading Soundingboard CLI ^(windows/%ARCH%^)... 1>&2
  where curl.exe >nul 2>&1
  if !ERRORLEVEL! equ 0 (
    curl.exe -fsSL "!URL!" -o "%BIN_PATH%"
  ) else (
    powershell -NoProfile -Command "Invoke-WebRequest -Uri '!URL!' -OutFile '%BIN_PATH%'"
  )
  if !ERRORLEVEL! neq 0 (
    echo Failed to download Soundingboard CLI from !URL! 1>&2
    exit /b 1
  )
)

"%BIN_PATH%" %*
exit /b %ERRORLEVEL%
