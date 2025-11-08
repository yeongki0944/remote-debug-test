@echo off
echo 🔨 Building with debug mode...
echo ================================

REM 디버그 모드 빌드
go build -tags=debugger -gcflags=all=-N -gcflags=all=-l -o app-debug.exe

if %ERRORLEVEL% EQU 0 (
    echo ✅ Debug build completed: app-debug.exe
    echo.
    echo To run with delve:
    echo   dlv exec .\app-debug.exe --headless --listen=:2345 --api-version=2 --accept-multiclient
    echo.
    echo Or run directly:
    echo   .\app-debug.exe
) else (
    echo ❌ Build failed
    exit /b 1
)

echo.
echo 🏭 Building production mode...
echo ================================

REM 프로덕션 모드 빌드
go build -o app.exe

if %ERRORLEVEL% EQU 0 (
    echo ✅ Production build completed: app.exe
    echo.
    echo To run:
    echo   .\app.exe
) else (
    echo ❌ Build failed
    exit /b 1
)
