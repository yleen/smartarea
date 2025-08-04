#!/bin/bash

# 聊天功能API测试脚本
BASE_URL="http://localhost:8080/api/v1"

echo "=== 聊天功能 API 测试 ==="
echo ""

# 获取管理员token
echo "1. 管理员登录获取token"
ADMIN_LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password"
  }')
echo $ADMIN_LOGIN_RESPONSE | jq .

ADMIN_TOKEN=$(echo $ADMIN_LOGIN_RESPONSE | jq -r '.data.token')
if [ "$ADMIN_TOKEN" == "null" ]; then
  echo "管理员登录失败，无法获取token"
  exit 1
fi
echo ""

# 获取普通用户token
echo "2. 普通用户登录获取token"
USER_LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "test_user",
    "password": "password"
  }')
echo $USER_LOGIN_RESPONSE | jq .

USER_TOKEN=$(echo $USER_LOGIN_RESPONSE | jq -r '.data.token')
echo ""

# 测试创建群聊（管理员权限）
echo "3. 测试创建群聊（管理员权限）"
CREATE_GROUP_RESPONSE=$(curl -s -X POST "$BASE_URL/groups" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "API测试群聊",
    "description": "这是通过API创建的测试群聊，用于功能验证",
    "type": "normal",
    "max_members": 100,
    "is_public": true
  }')
echo $CREATE_GROUP_RESPONSE | jq .

GROUP_ID=$(echo $CREATE_GROUP_RESPONSE | jq -r '.data.id')
echo ""

# 测试获取群聊列表
echo "4. 测试获取群聊列表（管理员视图）"
curl -s -X GET "$BASE_URL/groups?page=1&page_size=10" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
echo ""

# 测试邀请用户加入群聊
if [ "$GROUP_ID" != "null" ] && [ "$GROUP_ID" != "" ]; then
  echo "5. 测试邀请用户加入群聊（管理员权限）"
  curl -s -X POST "$BASE_URL/groups/$GROUP_ID/invite" \
    -H "Authorization: Bearer $ADMIN_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{
      "user_ids": [3],
      "message": "邀请您加入API测试群聊，进行功能验证"
    }' | jq .
  echo ""
fi

# 测试获取我的邀请列表（普通用户）
if [ "$USER_TOKEN" != "null" ]; then
  echo "6. 测试获取我的邀请列表（普通用户）"
  INVITATIONS_RESPONSE=$(curl -s -X GET "$BASE_URL/invitations?status=pending" \
    -H "Authorization: Bearer $USER_TOKEN")
  echo $INVITATIONS_RESPONSE | jq .
  
  INVITATION_ID=$(echo $INVITATIONS_RESPONSE | jq -r '.data[0].id')
  echo ""
  
  # 测试接受邀请
  if [ "$INVITATION_ID" != "null" ] && [ "$INVITATION_ID" != "" ]; then
    echo "7. 测试接受群聊邀请（普通用户）"
    curl -s -X POST "$BASE_URL/invitations/$INVITATION_ID/respond" \
      -H "Authorization: Bearer $USER_TOKEN" \
      -H "Content-Type: application/json" \
      -d '{"action": "accept"}' | jq .
    echo ""
  fi
else
  echo "6. 普通用户token无效，跳过邀请测试"
  echo ""
fi

# 测试发送消息
if [ "$GROUP_ID" != "null" ] && [ "$GROUP_ID" != "" ] && [ "$USER_TOKEN" != "null" ]; then
  echo "8. 测试发送消息（普通用户）"
  SEND_MESSAGE_RESPONSE=$(curl -s -X POST "$BASE_URL/groups/$GROUP_ID/messages" \
    -H "Authorization: Bearer $USER_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{
      "content": "这是一条API测试消息，验证群聊功能是否正常工作。",
      "message_type": "text"
    }')
  echo $SEND_MESSAGE_RESPONSE | jq .
  
  MESSAGE_ID=$(echo $SEND_MESSAGE_RESPONSE | jq -r '.data.id')
  echo ""
  
  # 测试获取消息列表
  echo "9. 测试获取消息列表"
  curl -s -X GET "$BASE_URL/groups/$GROUP_ID/messages?page=1&page_size=20" \
    -H "Authorization: Bearer $USER_TOKEN" | jq .
  echo ""
  
  # 测试标记消息已读
  if [ "$MESSAGE_ID" != "null" ] && [ "$MESSAGE_ID" != "" ]; then
    echo "10. 测试标记消息已读"
    curl -s -X POST "$BASE_URL/messages/$MESSAGE_ID/read" \
      -H "Authorization: Bearer $USER_TOKEN" | jq .
    echo ""
  fi
else
  echo "8. 群聊ID或用户token无效，跳过消息测试"
  echo ""
fi

# 测试获取群聊详情
if [ "$GROUP_ID" != "null" ] && [ "$GROUP_ID" != "" ]; then
  echo "11. 测试获取群聊详情"
  curl -s -X GET "$BASE_URL/groups/$GROUP_ID" \
    -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
  echo ""
fi

# 测试聊天统计
echo "12. 测试获取聊天统计"
curl -s -X GET "$BASE_URL/groups/stats" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
echo ""

# 测试权限控制 - 普通用户尝试创建群聊
if [ "$USER_TOKEN" != "null" ]; then
  echo "13. 测试权限控制（普通用户尝试创建群聊，应该返回403）"
  curl -s -X POST "$BASE_URL/groups" \
    -H "Authorization: Bearer $USER_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{
      "name": "普通用户测试群",
      "description": "普通用户不应该能创建群聊",
      "type": "normal",
      "max_members": 50
    }' | jq .
else
  echo "13. 普通用户token无效，跳过权限测试"
fi
echo ""

# 测试筛选和搜索功能
echo "14. 测试群聊搜索和筛选"
curl -s -X GET "$BASE_URL/groups?keyword=API&type=normal&is_public=true&my_groups=false" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
echo ""

echo "=== 聊天功能测试完成 ==="
