@echo off
rem Tao loi tat trong thu muc Startup cua tai khoan dang dung. Khong can quyen quan tri.
set "QLDA=%~dp0qlda.exe"
if not exist "%QLDA%" (
  echo Khong thay qlda.exe canh tep nay.
  pause
  exit /b 1
)
powershell -NoProfile -Command "$s=(New-Object -ComObject WScript.Shell).CreateShortcut([IO.Path]::Combine([Environment]::GetFolderPath('Startup'),'QLDA.lnk')); $s.TargetPath=$env:QLDA; $s.Arguments='-khong-mo'; $s.WorkingDirectory=[IO.Path]::GetDirectoryName($env:QLDA); $s.WindowStyle=7; $s.Save()"
if errorlevel 1 (echo KHONG TAO DUOC LOI TAT.) else (echo Xong. Lan sau dang nhap Windows, chuong trinh tu chay.)
echo Muon bo: bam Windows+R, go shell:startup, xoa loi tat QLDA.
pause
