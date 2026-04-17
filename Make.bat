@echo off
REM ADE Testing Script for Windows
REM ================================

setlocal EnableDelayedExpansion

set VERSION=2.0.0
set BINARY_NAME=ade.exe
set TESTGEN_NAME=generate-testdata.exe

echo.
echo ╔═══════════════════════════════════════════════════════╗
echo ║                                                       ║
echo ║   ADE Test Suite - Windows                            ║
echo ║   Version %VERSION%                                   ║
echo ║                                                       ║
echo ╚═══════════════════════════════════════════════════════╝
echo.

REM Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    exit /b 1
)

REM Parse command
set COMMAND=%1
if "%COMMAND%"=="" set COMMAND=help

if /i "%COMMAND%"=="help" goto :help
if /i "%COMMAND%"=="build" goto :build
if /i "%COMMAND%"=="generate" goto :generate
if /i "%COMMAND%"=="test" goto :test
if /i "%COMMAND%"=="demo" goto :demo
if /i "%COMMAND%"=="quick" goto :quick
if /i "%COMMAND%"=="clean" goto :clean

echo [ERROR] Unknown command: %COMMAND%
goto :help

:help
echo Available commands:
echo   build     - Build ADE and test data generator
echo   generate  - Generate synthetic test data
echo   test      - Run full test suite
echo   demo      - Run complete demo (build + generate + extract)
echo   quick     - Quick validation test
echo   clean     - Clean all generated files
echo   help      - Show this help message
echo.
echo Usage: test.bat [command]
echo Example: test.bat demo
goto :end

:build
echo [1/2] Building ADE...
go build -o %BINARY_NAME% ./cmd/ade
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Failed to build ADE
    exit /b 1
)
echo [SUCCESS] Built: %BINARY_NAME%

echo [2/2] Building test data generator...
go build -o %TESTGEN_NAME% ./cmd/generate-testdata
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Failed to build test generator
    exit /b 1
)
echo [SUCCESS] Built: %TESTGEN_NAME%
echo.
echo [SUCCESS] Build complete!
goto :end

:generate
echo [INFO] Checking for test data generator...
if not exist %TESTGEN_NAME% (
    echo [INFO] Test generator not found, building...
    call :build
)

echo [INFO] Generating synthetic test data...
%TESTGEN_NAME%
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Failed to generate test data
    exit /b 1
)

echo.
echo [SUCCESS] Test data generated in: .\test\fixtures
echo.
echo Generated files:
dir /b .\test\fixtures\*.dx 2>nul
dir /b .\test\fixtures\*.rx 2>nul
goto :end

:test
echo [1/4] Building binaries...
call :build
if %ERRORLEVEL% neq 0 goto :end

echo [2/4] Generating test data...
call :generate
if %ERRORLEVEL% neq 0 goto :end

echo [3/4] Running Go tests...
go test ./... -v
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Tests failed
    exit /b 1
)

echo [4/4] Running integration test...
%BINARY_NAME% -datadir .\test\fixtures -output .\test_output -verbose
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Integration test failed
    exit /b 1
)

echo.
echo [SUCCESS] All tests passed!
echo.
echo Output files:
dir /b .\test_output\
goto :end

:demo
echo.
echo ╔═══════════════════════════════════════════════════════╗
echo ║   ADE Complete Demo                                   ║
echo ╚═══════════════════════════════════════════════════════╝
echo.

echo [1/4] Building binaries...
call :build
if %ERRORLEVEL% neq 0 goto :end

echo.
echo [2/4] Generating synthetic test data...
%TESTGEN_NAME% -complex
if %ERRORLEVEL% neq 0 goto :end

echo.
echo Test data generated:
dir .\test\fixtures\ | findstr /i ".dx .rx manifest"

echo.
echo [3/4] Running extraction...
%BINARY_NAME% -datadir .\test\fixtures -output .\demo_output -formats cbor,json,csv -verbose

echo.
echo [4/4] Validating results...
if not exist .\demo_output\sample1.json (
    echo [ERROR] Expected output file not found
    exit /b 1
)

echo.
echo Demo Results:
echo ═══════════════════════════════════════════════════════
dir .\demo_output\
echo.

echo Sample JSON structure:
type .\demo_output\sample1.json | findstr /i "name date unit"

echo.
echo ╔═══════════════════════════════════════════════════════╗
echo ║   ✅ Demo Complete!                                   ║
echo ╚═══════════════════════════════════════════════════════╝
echo.
echo Results saved to: .\demo_output\
echo.
goto :end

:quick
echo [INFO] Running quick validation test...
echo.

if not exist %BINARY_NAME% (
    echo [1/3] Building ADE...
    go build -o %BINARY_NAME% ./cmd/ade
)

if not exist %TESTGEN_NAME% (
    echo [2/3] Building test generator...
    go build -o %TESTGEN_NAME% ./cmd/generate-testdata
)

echo [3/3] Generating and testing...
%TESTGEN_NAME% -output .\quick-test-data
%BINARY_NAME% -datadir .\quick-test-data -output .\quick-test-output

if exist .\quick-test-output\sample1.json (
    echo.
    echo [SUCCESS] Quick test passed!
    echo Files extracted:
    dir /b .\quick-test-output\
) else (
    echo [ERROR] Quick test failed - no output files
    exit /b 1
)

echo.
echo Cleaning up...
rmdir /s /q .\quick-test-data 2>nul
rmdir /s /q .\quick-test-output 2>nul
echo [SUCCESS] Quick test complete!
goto :end

:clean
echo [INFO] Cleaning all generated files...

if exist %BINARY_NAME% (
    del /f /q %BINARY_NAME%
    echo Deleted: %BINARY_NAME%
)

if exist %TESTGEN_NAME% (
    del /f /q %TESTGEN_NAME%
    echo Deleted: %TESTGEN_NAME%
)

if exist .\test\fixtures\ (
    del /f /q .\test\fixtures\*.dx 2>nul
    del /f /q .\test\fixtures\*.rx 2>nul
    del /f /q .\test\fixtures\manifest.xml 2>nul
    echo Cleaned: .\test\fixtures\
)

if exist .\test_output\ (
    rmdir /s /q .\test_output
    echo Deleted: .\test_output\
)

if exist .\demo_output\ (
    rmdir /s /q .\demo_output
    echo Deleted: .\demo_output\
)

if exist .\output\ (
    rmdir /s /q .\output
    echo Deleted: .\output\
)

echo [SUCCESS] Clean complete!
goto :end

:end
echo.
endlocal