@echo off
"%~dp0wezremote.exe" -lan
if errorlevel 1 pause
