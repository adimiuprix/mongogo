@echo off
echo ========================================
echo Building MongoDB Service Manager
echo ========================================
echo.

echo [1/2] Building debug version (with console)...
go build -o mongogo-debug.exe
if %errorlevel% neq 0 (
    echo ERROR: Failed to build debug version
    pause
    exit /b 1
)
echo OK: mongogo-debug.exe created

echo.
echo [2/2] Building release version (no console)...
go build -ldflags="-H windowsgui" -o mongogo.exe
if %errorlevel% neq 0 (
    echo ERROR: Failed to build release version
    pause
    exit /b 1
)
echo OK: mongogo.exe created

echo.
echo ========================================
echo Build completed successfully!
echo ========================================
echo.
echo Run: mongogo.exe (normal mode)
echo Run: mongogo-debug.exe (debug mode with console)
echo.
echo Icon: app.ico is embedded in both executables
echo.
pause
