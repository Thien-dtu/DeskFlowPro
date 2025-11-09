@echo off
REM DeskFlowPro Windows Server Build Script

echo Building DeskFlowPro Server for Windows...

REM Navigate to project root
cd /d "%~dp0\.."

REM Download dependencies
echo Downloading dependencies...
go mod download
go mod tidy

REM Build server (Windows only)
echo Building server executable...
go build -ldflags="-H windowsgui -s -w" -o deskflowpro-server.exe ./cmd/server

if %ERRORLEVEL% EQU 0 (
    echo.
    echo Build successful!
    echo Executable: deskflowpro-server.exe
    echo.
    echo To install as a service:
    echo   deskflowpro-server.exe install
    echo.
    echo To start the service:
    echo   deskflowpro-server.exe start
    echo.
    echo To run in console mode (for testing):
    echo   deskflowpro-server.exe
) else (
    echo.
    echo Build failed!
    exit /b 1
)
