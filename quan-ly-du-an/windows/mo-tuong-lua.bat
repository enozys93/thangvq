@echo off
rem Cho cac may trong mang noi bo mo chuong trinh. Can quyen quan tri.
set "QLDA=%~f0"
net session >nul 2>&1
if errorlevel 1 (
  powershell -NoProfile -Command "Start-Process -Verb RunAs -FilePath $env:QLDA"
  exit /b
)
if not exist "%~dp0qlda.exe" (
  echo Khong thay qlda.exe canh tep nay.
  pause
  exit /b 1
)
netsh advfirewall firewall delete rule name="QLDA" >nul 2>&1
netsh advfirewall firewall add rule name="QLDA" dir=in action=allow protocol=TCP localport=8080 program="%~dp0qlda.exe" remoteip=LocalSubnet,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
if errorlevel 1 (echo KHONG THEM DUOC QUY TAC TUONG LUA.) else (echo Xong. Cac may trong mang noi bo mo duoc cong 8080.)
pause
