@echo off
set STUB_EXIT=21
"%~dp0stub.exe" replace src\calc.py "--input=%~dp0sp dir\req-sp.txt"
echo exit=%errorlevel%
