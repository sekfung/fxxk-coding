@echo off
REM coding2gitea 使用示例脚本 (Windows版本)
REM 请根据您的实际情况修改以下变量

REM Coding.net 配置
set CODING_SERVER=https://coding.net
set CODING_TOKEN=your_coding_token_here
set CODING_PROJECT=your_team/your_project

REM Gitea 配置
set GITEA_SERVER=https://gitea.example.com
set GITEA_TOKEN=your_gitea_token_here
set GITEA_PROJECT=your_org/your_project

REM 检查可执行文件是否存在
if not exist "coding2gitea.exe" (
    echo 错误: coding2gitea.exe 可执行文件不存在
    echo 请先运行: make build-windows
    pause
    exit /b 1
)

REM 检查令牌是否设置
if "%CODING_TOKEN%"=="your_coding_token_here" (
    echo 错误: 请设置您的 Coding.net 访问令牌
    pause
    exit /b 1
)

if "%GITEA_TOKEN%"=="your_gitea_token_here" (
    echo 错误: 请设置您的 Gitea 访问令牌
    pause
    exit /b 1
)

REM 执行迁移
echo 开始迁移项目: %CODING_PROJECT% -^> %GITEA_PROJECT%
echo Coding服务器: %CODING_SERVER%
echo Gitea服务器: %GITEA_SERVER%
echo.

coding2gitea.exe ^
    --codingserver "%CODING_SERVER%" ^
    --codingtoken "%CODING_TOKEN%" ^
    --codingproject "%CODING_PROJECT%" ^
    --giteaserver "%GITEA_SERVER%" ^
    --giteatoken "%GITEA_TOKEN%" ^
    --giteaproject "%GITEA_PROJECT%"

echo.
echo 迁移脚本执行完成！
echo 请按照上面的说明手动执行 git 命令来完成实际的代码迁移。
pause