@echo off
rem thincloud-console offline launcher (Windows x64)
rem No install, no pip, no network: uses the bundled embeddable Python.
setlocal
set "ROOT=%~dp0"
"%ROOT%runtime\python.exe" "%ROOT%app\launcher.py" %*
endlocal
