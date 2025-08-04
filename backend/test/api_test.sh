#!/bin/bash

# API测试脚本
BASE_URL="http://localhost:8080/api/v1"

echo "=== Smart Property Backend API 测试 ==="
echo ""

# 测试健康检查
echo "1. 测试健康检查"
curl -s "$BASE_URL/../health" | jq .
echo ""

# 测试用户注册
echo "2. 测试用户注册"
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testapi",
    "email": "testapi@example.com",
    "phone": "13800138999",
    "password": "testpassword123",
    "real_name": "API测试用户"
  }')
echo $REGISTER_RESPONSE | jq .
echo ""

# 测试用户登录
echo "3. 测试用户登录"
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password"
  }')
echo $LOGIN_RESPONSE | jq .

# 提取token
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.data.token')
if [ "$TOKEN" == "null" ]; then
  echo "登录失败，无法获取token"
  exit 1
fi
echo ""

# 测试获取用户信息
echo "4. 测试获取当前用户信息"
curl -s -X GET "$BASE_URL/auth/profile" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo ""

# 测试更新用户信息
echo "5. 测试更新用户信息"
curl -s -X PUT "$BASE_URL/auth/profile" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "real_name": "更新后的管理员"
  }' | jq .
echo ""

# 测试获取用户列表（管理员权限）
echo "6. 测试获取用户列表（管理员权限）"
curl -s -X GET "$BASE_URL/users?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo ""

# 测试权限控制 - 使用普通用户token访问管理员接口
echo "7. 测试权限控制"
USER_LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "test_user",
    "password": "password"
  }')
USER_TOKEN=$(echo $USER_LOGIN_RESPONSE | jq -r '.data.token')

if [ "$USER_TOKEN" != "null" ]; then
  echo "使用普通用户token访问管理员接口（应该返回403）："
  curl -s -X GET "$BASE_URL/users" \
    -H "Authorization: Bearer $USER_TOKEN" | jq .
fi
echo ""

# 测试登出
echo "8. 测试用户登出"
curl -s -X POST "$BASE_URL/auth/logout" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo ""

echo "=== 测试完成 ==="
