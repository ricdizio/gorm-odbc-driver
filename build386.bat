@echo off

REM Set the binary name
set BINARY=gorm-example

REM Get the latest Git hash
for /f %%i in ('git rev-parse --short HEAD') do set GIT_HASH=%%i

REM Define the build output directory
set BUILD_DIR=build\386

REM Create the build output directory if it doesn't exist
if not exist %BUILD_DIR% mkdir %BUILD_DIR%

REM Set Go Environment Variables
set CGO_ENABLED=1
set GOARCH=386
set GOOS=windows

REM Build the binary for intel386 architecture with the Git hash as the version
REM go build -o %BUILD_DIR%\%BINARY%.exe -ldflags "-w -s -X main.version=%GIT_HASH%" main.go
go build -o %BUILD_DIR%\%BINARY%.exe example/main.go

REM Print a success message
echo Built %BINARY% with version %GIT_HASH%

REM Keep the terminal open so you can see messages
echo.
echo Build completed. Press any key to exit...
pause >nul
