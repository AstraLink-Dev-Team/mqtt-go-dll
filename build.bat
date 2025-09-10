@echo off
setlocal enabledelayedexpansion

REM build.bat - Windows build helper for mqtt-sample
REM This script builds the Go DLL for Windows architectures, optionally via Makefile if available.

set SCRIPT_DIR=%~dp0
pushd "%SCRIPT_DIR%" >NUL

REM Default settings
set OUTDIR=.\out
set ARCHES=amd64 arm64
set PKG=./
set BUILD_WITH_MAKE=0

REM Parse arguments
REM Usage: build.bat [build|clean] [--arch="amd64 386" | --arch=amd64] [--nomake]
set ACTION=build
for %%A in (%*) do (
  if /I "%%~A"=="clean" set ACTION=clean
  if /I "%%~A"=="build" set ACTION=build
)

for %%A in (%*) do (
  echo %%~A | findstr /I /B /C:"--arch=" >NUL
  if not errorlevel 1 (
    set "ARCHES=%%~A"
    set "ARCHES=!ARCHES:--arch=#!"
    set "ARCHES=!ARCHES:#=!"
    REM Strip any surrounding quotes from the list of arches to avoid invalid paths like windows-"amd64"
    set "ARCHES=!ARCHES:"=!"
  )
  if /I "%%~A"=="--nomake" set BUILD_WITH_MAKE=0
)

REM Try to detect make if not explicitly disabled
where make >NUL 2>&1
if %ERRORLEVEL%==0 (
  if not "%~1"=="--nomake" set BUILD_WITH_MAKE=1
)

if /I "%ACTION%"=="clean" goto :clean
if /I "%ACTION%"=="build" goto :build

echo Unknown action: %ACTION%
exit /b 1

:build
    goto :native_build

:native_build
echo ==^> Building Windows DLLs using native batch script

for %%A in (%ARCHES%) do (
  set ARCH=%%~A
  set OUTSUB=!OUTDIR!\windows-!ARCH!
  echo !OUTSUB!
  echo !OUTDIR!\windows-!ARCH!
  if not exist "%OUTSUB%" mkdir "%OUTSUB%"
  echo -- Building for windows/!ARCH!
  set "GOOS=windows"
  set "GOARCH=!ARCH!"
  set "CGO_ENABLED=1"
  echo -- !OUTSUB!\mqttdll.dll !PKG!
  REM Use cmd.exe style env assignment for the process: we set vars then run go build
  go build -buildmode=c-shared -o "%OUTDIR%\windows-!ARCH!\mqttdll.dll" %PKG%
  if not !ERRORLEVEL!==0 (
    echo Build failed for arch !ARCH! with code !ERRORLEVEL!
    exit /b !ERRORLEVEL!
  )
)

echo Build completed successfully.
goto :done

:clean
echo Cleaning output directory "%OUTDIR%"
if exist "%OUTDIR%" (
  rmdir /S /Q "%OUTDIR%"
  if not %ERRORLEVEL%==0 (
    echo Failed to remove %OUTDIR% with code %ERRORLEVEL%
    exit /b %ERRORLEVEL%
  )
)
echo Clean completed.

:done
popd >NUL
endlocal
exit /b 0
