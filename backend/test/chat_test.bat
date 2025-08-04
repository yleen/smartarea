@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

set BASE_URL=http://localhost:8080/api/v1

echo === 聊天功能 API 测试 ===
echo.

echo 1. 管理员登录获取token
curl -s -X POST "%BASE_URL%/auth/login" ^
  -H "Content-Type: application/json" ^
  -d "{\"username\": \"admin\", \"password\": \"password\"}" > temp_admin.json

type temp_admin.json
echo.

:: 解析管理员token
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

echo 3. 测试创建群聊（管理员权限）
curl -s -X POST "%BASE_URL%/groups" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!" ^
  -H "Content-Type: application/json" ^
  -d "{\"name\": \"API测试群聊\", \"description\": \"这是通过API创建的测试群聊，用于功能验证\", \"type\": \"normal\", \"max_members\": 100, \"is_public\": true}" > temp_create_group.json

type temp_create_group.json
echo.

for /f "tokens=2 delims=:," %%a in ('type temp_create_group.json ^| findstr /c:"id"') do (
    set GROUP_ID=%%a
    set GROUP_ID=!GROUP_ID:"=!
    set GROUP_ID=!GROUP_ID: =!
    goto :got_group_id
)
:got_group_id

echo 4. 测试获取群聊列表（管理员视图）
curl -s -X GET "%BASE_URL%/groups?page=1&page_size=10" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!"
echo.
echo.

if not "!GROUP_ID!"=="" (
    echo 5. 测试邀请用户加入群聊（管理员权限）
    curl -s -X POST "%BASE_URL%/groups/!GROUP_ID!/invite" ^
      -H "Authorization: Bearer !ADMIN_TOKEN!" ^
      -H "Content-Type: application/json" ^
      -d "{\"user_ids\": [3], \"message\": \"邀请您加入API测试群聊，进行功能验证\"}"
    echo.
    echo.
)

if not "!USER_TOKEN!"=="" (
    echo 6. 测试获取我的邀请列表（普通用户）
    curl -s -X GET "%BASE_URL%/invitations?status=pending" ^
      -H "Authorization: Bearer !USER_TOKEN!" > temp_invitations.json
    
    type temp_invitations.json
    echo.
    
    for /f "tokens=2 delims=:," %%a in ('type temp_invitations.json ^| findstr /c:"id"') do (
        set INVITATION_ID=%%a
        set INVITATION_ID=!INVITATION_ID:"=!
        set INVITATION_ID=!INVITATION_ID: =!
        goto :got_invitation_id
    )
    :got_invitation_id
    
    if not "!INVITATION_ID!"=="" (
        echo 7. 测试接受群聊邀请（普通用户）
        curl -s -X POST "%BASE_URL%/invitations/!INVITATION_ID!/respond" ^
          -H "Authorization: Bearer !USER_TOKEN!" ^
          -H "Content-Type: application/json" ^
          -d "{\"action\": \"accept\"}"
        echo.
        echo.
    )
) else (
    echo 6. 普通用户token无效，跳过邀请测试
    echo.
)

if not "!GROUP_ID!"=="" if not "!USER_TOKEN!"=="" (
    echo 8. 测试发送消息（普通用户）
    curl -s -X POST "%BASE_URL%/groups/!GROUP_ID!/messages" ^
      -H "Authorization: Bearer !USER_TOKEN!" ^
      -H "Content-Type: application/json" ^
      -d "{\"content\": \"这是一条API测试消息，验证群聊功能是否正常工作。\", \"message_type\": \"text\"}" > temp_send_message.json
    
    type temp_send_message.json
    echo.
    
    for /f "tokens=2 delims=:," %%a in ('type temp_send_message.json ^| findstr /c:"id"') do (
        set MESSAGE_ID=%%a
        set MESSAGE_ID=!MESSAGE_ID:"=!
        set MESSAGE_ID=!MESSAGE_ID: =!
        goto :got_message_id
    )
    :got_message_id
    
    echo 9. 测试获取消息列表
    curl -s -X GET "%BASE_URL%/groups/!GROUP_ID!/messages?page=1&page_size=20" ^
      -H "Authorization: Bearer !USER_TOKEN!"
    echo.
    echo.
    
    if not "!MESSAGE_ID!"=="" (
        echo 10. 测试标记消息已读
        curl -s -X POST "%BASE_URL%/messages/!MESSAGE_ID!/read" ^
          -H "Authorization: Bearer !USER_TOKEN!"
        echo.
        echo.
    )
) else (
    echo 8. 群聊ID或用户token无效，跳过消息测试
    echo.
)

if not "!GROUP_ID!"=="" (
    echo 11. 测试获取群聊详情
    curl -s -X GET "%BASE_URL%/groups/!GROUP_ID!" ^
      -H "Authorization: Bearer !ADMIN_TOKEN!"
    echo.
    echo.
)

echo 12. 测试获取聊天统计
curl -s -X GET "%BASE_URL%/groups/stats" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!"
echo.
echo.

if not "!USER_TOKEN!"=="" (
    echo 13. 测试权限控制（普通用户尝试创建群聊，应该返回403）
    curl -s -X POST "%BASE_URL%/groups" ^
      -H "Authorization: Bearer !USER_TOKEN!" ^
      -H "Content-Type: application/json" ^
      -d "{\"name\": \"普通用户测试群\", \"description\": \"普通用户不应该能创建群聊\", \"type\": \"normal\", \"max_members\": 50}"
    echo.
    echo.
) else (
    echo 13. 普通用户token无效，跳过权限测试
    echo.
)

echo 14. 测试群聊搜索和筛选
curl -s -X GET "%BASE_URL%/groups?keyword=API&type=normal&is_public=true&my_groups=false" ^
  -H "Authorization: Bearer !ADMIN_TOKEN!"
echo.
echo.

echo === 聊天功能测试完成 ===

:end
:: 清理临时文件
if exist temp_admin.json del temp_admin.json
if exist temp_user.json del temp_user.json
if exist temp_create_group.json del temp_create_group.json
if exist temp_invitations.json del temp_invitations.json
if exist temp_send_message.json del temp_send_message.json

pause
