@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

set BASE_URL=http://localhost:8080/api/v1

echo === 公告系统 API 测试 ===
echo.

echo 1. 管理员登录获取token
curl -s -X POST "%BASE_URL%/auth/login" ^
  -H "Content-Type: application/json" ^
  -d "{\"username\": \"admin\", \"password\": \"password\"}" > temp_admin.json

type temp_admin.json
echo.

:: 解析管理员token（简化版本，实际项目中建议使用jq）
for /f "tokens=2 delims=:," %%a in ('type temp_admin.json ^| findstr /c:"token"') do (
    set ADMIN_TOKEN=%%a
    set ADMIN_TOKEN=!ADMIN_TOKEN:"=!
    set ADMIN_TOKEN=!ADMIN_TOKEN: =!
)

if "!ADMIN_TOKEN!"=="" (
    echo 管理员登录失败，无法获取token
    goto :end
)

echo 2. 普通用户登录获取token
curl -s -X POST "%BASE_URL%/auth/login" ^
  -H "Content-Type: application/json" ^
  -d "{\"username\": \"test_user\", \"password\": \"password\"}" > temp_user.json

type temp_user.json
echo.

for /f "tokens=2 delims=:," %%a in ('type temp_user.json ^| findstr /c:"token"') do (
    set USER_TOKEN=%%a
    set USER_TOKEN=!USER_TOKEN:"=!
    set USER_TOKEN=!USER_TOKEN: =!
)

echo 3. 测试创建公告（管理员权限）
curl -s -X POST "%BASE_URL%/announcements" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!" ^
  -H "Content-Type: application/json" ^
  -d "{\"title\": \"API测试公告\", \"content\": \"这是通过API创建的测试公告内容，包含详细的说明信息。\", \"summary\": \"API测试公告摘要\", \"type\": \"notice\", \"priority\": 1, \"is_top\": true, \"tags\": [\"API测试\", \"自动化\"], \"attachments\": []}" > temp_create.json

type temp_create.json
echo.

for /f "tokens=2 delims=:," %%a in ('type temp_create.json ^| findstr /c:"id"') do (
    set ANNOUNCEMENT_ID=%%a
    set ANNOUNCEMENT_ID=!ANNOUNCEMENT_ID:"=!
    set ANNOUNCEMENT_ID=!ANNOUNCEMENT_ID: =!
    goto :got_id
)
:got_id

echo 4. 测试获取公告统计（管理员权限）
curl -s -X GET "%BASE_URL%/announcements/stats" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!"
echo.
echo.

echo 5. 测试获取公告列表（管理员视图）
curl -s -X GET "%BASE_URL%/announcements?page=1&page_size=5" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!"
echo.
echo.

if not "!USER_TOKEN!"=="" (
    echo 6. 测试获取公告列表（普通用户视图）
    curl -s -X GET "%BASE_URL%/announcements?page=1&page_size=5" ^
      -H "Authorization: Bearer !USER_TOKEN!"
    echo.
    echo.
) else (
    echo 6. 普通用户token无效，跳过测试
    echo.
)

echo 7. 测试获取公开公告列表（无需认证）
curl -s -X GET "%BASE_URL%/public/announcements?page=1&page_size=5"
echo.
echo.

if not "!ANNOUNCEMENT_ID!"=="" (
    echo 8. 测试获取公告详情（用户查看）
    if not "!USER_TOKEN!"=="" (
        curl -s -X GET "%BASE_URL%/announcements/!ANNOUNCEMENT_ID!" ^
          -H "Authorization: Bearer !USER_TOKEN!"
    ) else (
        echo 普通用户token无效，使用公开接口
        curl -s -X GET "%BASE_URL%/public/announcements/!ANNOUNCEMENT_ID!"
    )
    echo.
    echo.

    echo 9. 测试更新公告（管理员权限）
    curl -s -X PUT "%BASE_URL%/announcements/!ANNOUNCEMENT_ID!" ^
      -H "Authorization: Bearer !ADMIN_TOKEN!" ^
      -H "Content-Type: application/json" ^
      -d "{\"title\": \"API测试公告（已更新）\", \"summary\": \"这是更新后的公告摘要\", \"priority\": 2, \"tags\": [\"API测试\", \"自动化\", \"已更新\"]}"
    echo.
    echo.

    echo 10. 测试更新公告状态
    curl -s -X PUT "%BASE_URL%/announcements/!ANNOUNCEMENT_ID!/status" ^
      -H "Authorization: Bearer !ADMIN_TOKEN!" ^
      -H "Content-Type: application/json" ^
      -d "{\"status\": 2}"
    echo.
    echo.
)

if not "!USER_TOKEN!"=="" (
    echo 11. 测试权限控制（普通用户尝试创建公告，应该返回403）
    curl -s -X POST "%BASE_URL%/announcements" ^
      -H "Authorization: Bearer !USER_TOKEN!" ^
      -H "Content-Type: application/json" ^
      -d "{\"title\": \"普通用户测试公告\", \"content\": \"普通用户不应该能创建公告\"}"
    echo.
    echo.
) else (
    echo 11. 普通用户token无效，跳过测试
    echo.
)

echo 12. 测试公告搜索和筛选
curl -s -X GET "%BASE_URL%/announcements?keyword=通知&type=urgent&is_top=true" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!"
echo.
echo.

echo === 公告系统测试完成 ===

:end
:: 清理临时文件
if exist temp_admin.json del temp_admin.json
if exist temp_user.json del temp_user.json
if exist temp_create.json del temp_create.json

pause
