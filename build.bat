@echo off
echo Building goprobe...
if not exist build mkdir build
go build -ldflags="-s -w" -o build\goprobe.exe .\cmd\netscan
echo Build complete: build\goprobe.exe
