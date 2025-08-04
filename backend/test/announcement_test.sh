#!/bin/bash

# 公告系统API测试脚本
BASE_URL="http://localhost:8080/api/v1"

echo "=== 公告系统 API 测试 ==="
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

# 测试创建公告（管理员权限）
echo "3. 测试创建公告（管理员权限）"
CREATE_RESPONSE=$(curl -s -X POST "$BASE_URL/announcements" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "API测试公告",
    "content": "这是通过API创建的测试公告内容，包含详细的说明信息。",
    "summary": "API测试公告摘要",
    "type": "notice",
    "priority": 1,
    "is_top": true,
    "tags": ["API测试", "自动化"],
    "attachments": []
  }')
echo $CREATE_RESPONSE | jq .

ANNOUNCEMENT_ID=$(echo $CREATE_RESPONSE | jq -r '.data.id')
echo ""

# 测试获取公告统计（管理员权限）
echo "4. 测试获取公告统计（管理员权限）"
curl -s -X GET "$BASE_URL/announcements/stats" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
echo ""

# 测试获取公告列表（管理员）
echo "5. 测试获取公告列表（管理员视图）"
curl -s -X GET "$BASE_URL/announcements?page=1&page_size=5" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
echo ""

# 测试获取公告列表（普通用户）
echo "6. 测试获取公告列表（普通用户视图）"
if [ "$USER_TOKEN" != "null" ]; then
  curl -s -X GET "$BASE_URL/announcements?page=1&page_size=5" \
    -H "Authorization: Bearer $USER_TOKEN" | jq .
else
  echo "普通用户token无效，跳过测试"
fi
echo ""

# 测试获取公开公告列表（无需认证）
echo "7. 测试获取公开公告列表（无需认证）"
curl -s -X GET "$BASE_URL/public/announcements?page=1&page_size=5" | jq .
echo ""

# 测试获取公告详情
if [ "$ANNOUNCEMENT_ID" != "null" ] && [ "$ANNOUNCEMENT_ID" != "" ]; then
  echo "8. 测试获取公告详情（用户查看）"
  if [ "$USER_TOKEN" != "null" ]; then
    curl -s -X GET "$BASE_URL/announcements/$ANNOUNCEMENT_ID" \
      -H "Authorization: Bearer $USER_TOKEN" | jq .
  else
    echo "普通用户token无效，使用公开接口"
    curl -s -X GET "$BASE_URL/public/announcements/$ANNOUNCEMENT_ID" | jq .
  fi
  echo ""

  # 测试更新公告
  echo "9. 测试更新公告（管理员权限）"
  curl -s -X PUT "$BASE_URL/announcements/$ANNOUNCEMENT_ID" \
    -H "Authorization: Bearer $ADMIN_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{
      "title": "API测试公告（已更新）",
      "summary": "这是更新后的公告摘要",
      "priority": 2,
      "tags": ["API测试", "自动化", "已更新"]
    }' | jq .
  echo ""

  # 测试更新公告状态
  echo "10. 测试更新公告状态"
  curl -s -X PUT "$BASE_URL/announcements/$ANNOUNCEMENT_ID/status" \
    -H "Authorization: Bearer $ADMIN_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{
      "status": 2
    }' | jq .
  echo ""
fi

# 测试权限控制 - 普通用户尝试创建公告
echo "11. 测试权限控制（普通用户尝试创建公告，应该返回403）"
if [ "$USER_TOKEN" != "null" ]; then
  curl -s -X POST "$BASE_URL/announcements" \
    -H "Authorization: Bearer $USER_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{
      "title": "普通用户测试公告",
      "content": "普通用户不应该能创建公告"
    }' | jq .
else
  echo "普通用户token无效，跳过测试"
fi
echo ""

# 测试搜索和筛选
echo "12. 测试公告搜索和筛选"
curl -s -X GET "$BASE_URL/announcements?keyword=通知&type=urgent&is_top=true" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
echo ""

echo "=== 公告系统测试完成 ==="
