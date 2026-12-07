@echo off
rem thincloud-console offline launcher (Windows x64/arm64)
rem No install, no runtime dependency, no network: runs the bundled static binary.
setlocal
set "ROOT=%~dp0"
"%ROOT%bin\console.exe" %*
endlocal
