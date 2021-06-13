@echo off
cd /d "%~dp0"
".runtime\quay.exe"
exit /b %ERRORLEVEL%
