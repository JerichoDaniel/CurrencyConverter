@echo off

chcp 65001 >nul

go build -o converter.exe ./cmd

if errorlevel 1 (
    echo Ошибка: Не удалось собрать программу. Проверьте наличие установленного go: https://go.dev/dl/
    pause
    exit /b 1
)

:menu
echo Выберите действие:
echo 1 - Конвертировать валюту
echo 2 - Показать справку
echo 3 - Выйти
echo.

set /p choice=:

if "%choice%"=="1" goto convert
if "%choice%"=="2" goto help
if "%choice%"=="3" exit /b 1

cls
goto menu

:convert
cls
set /p from=Исходная валюта (Например USD):
if "%from%"=="" goto convert

set /p to=Целевая валюта (Например RUB):
if "%to%"=="" goto convert

set /p amount=Колличество:
if "%amount%"=="" set amount=1
set amount=%amount:,=.%


converter.exe --from %from% --to %to% --amount %amount%
echo.
pause
cls
goto menu

:help
echo.
start "" notepad README.md
cls
goto menu