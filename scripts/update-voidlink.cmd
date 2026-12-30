@echo off
rem Brings the running site to the current main. Double-click it on the computer
rem the site runs on. The work is in update-voidlink.ps1.
rem The next line stays one line, because the update can replace this file.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0update-voidlink.ps1" %* && (pause & exit /b 0) || (pause & exit /b 1)
