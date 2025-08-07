@echo off
echo 修复Windows环境下的构建问题...

rem 进入项目目录
cd %~dp0\..\..

rem 删除旧的node_modules目录
echo 删除旧的node_modules目录...
rmdir /s /q frontend\node_modules

rem 重新安装前端依赖
echo 重新安装前端依赖...
cd frontend
npm install

echo 修复完成！现在可以尝试运行 'wails dev' 或 'wails build' 命令了。
pause