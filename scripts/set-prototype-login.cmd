@echo off
rem Sets the login of the /prototype page. Double-click it on the computer the
rem site runs on. The password is only saved as a hash, in kite.toml.
cd /d "%~dp0.."
docker compose exec kite ./kite-service admin prototype-login
if errorlevel 1 echo Nothing was changed. The site has to be running, with a version that has the prototype page.
pause
