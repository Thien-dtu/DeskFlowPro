@echo off
REM DeskFlowPro Windows Server Build Script (Test version with console)

echo Building DeskFlowPro Server for Windows (Test Mode)...

REM Navigate to project root
cd /d "%~dp0\.."

REM Download dependencies
echo Downloading dependencies...
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo Failed to download dependencies!
    pause
    exit /b 1
)

go mod tidy
if %ERRORLEVEL% NEQ 0 (
    echo Failed to tidy modules!
    pause
    exit /b 1
)

REM Build server (Windows only) - WITH CONSOLE for testing
echo Building server executable...
set GOOS=windows
set GOARCH=amd64
go build -v -o deskflowpro-server-test.exe ./cmd/server

if %ERRORLEVEL% EQU 0 (
    echo.
    echo Build successful!
    echo Executable: deskflowpro-server-test.exe
    echo.
    echo This version shows console output for debugging.
    echo Run it to see any errors:
    echo   deskflowpro-server-test.exe
    echo.
    pause
) else (
    echo.
    echo Build failed! See errors above.
    echo.
    pause
    exit /b 1
)
