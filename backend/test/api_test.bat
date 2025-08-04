@echo off
setlocal enabledelayedexpansion

REM API测试脚本 (Windows版本)
set BASE_URL=http://localhost:8080/api/v1

echo === Smart Property Backend API 测试 ===
echo.

echo 1. 测试健康检查
curl -s "%BASE_URL%/../health"
echo.
echo.

echo 2. 测试用户注册
curl -s -X POST "%BASE_URL%/auth/register" ^
  -H "Content-Type: application/json" ^
  -d "{\"username\":\"testapi\",\"email\":\"testapi@example.com\",\"phone\":\"13800138999\",\"password\":\"testpassword123\",\"real_name\":\"API测试用户\"}"
echo.
echo.

echo 3. 测试管理员登录
curl -s -X POST "%BASE_URL%/auth/login" ^
  -H "Content-Type: application/json" ^
  -d "{\"username\":\"admin\",\"password\":\"password\"}" > login_response.tmp

REM 显示登录响应
type login_response.tmp
echo.
echo.

echo 4. 使用获取到的token测试获取用户信息
echo 请手动从上面的登录响应中复制token，然后运行：
echo curl -s -X GET "%BASE_URL%/auth/profile" -H "Authorization: Bearer YOUR_TOKEN_HERE"
echo.

echo 5. 测试获取用户列表（需要管理员token）
echo curl -s -X GET "%BASE_URL%/users?page=1&page_size=10" -H "Authorization: Bearer YOUR_TOKEN_HERE"
echo.

echo 6. 测试普通用户登录
curl -s -X POST "%BASE_URL%/auth/login" ^
  -H "Content-Type: application/json" ^
  -d "{\"username\":\"test_user\",\"password\":\"password\"}"
echo.
echo.

REM 清理临时文件
del login_response.tmp 2>nul

echo === 测试完成 ===
echo 注意：由于Windows批处理的限制，请手动复制token进行后续测试
pause
