#!/bin/bash

# 工单管理功能测试脚本

BASE_URL="http://localhost:8080/api/v1"
TOKEN=""

# 颜色输出函数
print_green() {
    echo -e "\033[32m$1\033[0m"
}

print_red() {
    echo -e "\033[31m$1\033[0m"
}

print_yellow() {
    echo -e "\033[33m$1\033[0m"
}

print_blue() {
    echo -e "\033[34m$1\033[0m"
}

# 登录并获取token
login() {
    print_blue "=== 登录获取Token ==="
    response=$(curl -s -X POST "$BASE_URL/auth/login" \
        -H "Content-Type: application/json" \
        -d '{
            "username": "admin",
            "password": "password"
        }')
    
    echo "登录响应: $response"
    TOKEN=$(echo $response | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    
    if [ -n "$TOKEN" ]; then
        print_green "登录成功，Token: $TOKEN"
    else
        print_red "登录失败"
        exit 1
    fi
    echo ""
}

# 1. 创建工单
test_create_work_order() {
    print_blue "=== 测试创建工单 ==="
    
    # 创建维修工单
    print_yellow "创建维修工单..."
    response=$(curl -s -X POST "$BASE_URL/work-orders" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "title": "测试电梯故障报修",
            "description": "3号楼电梯按键失灵，门开关异常，影响正常使用，请尽快安排维修",
            "type": "maintenance",
            "priority": 5,
            "category": "电梯",
            "location": "3号楼",
            "contact_phone": "13888888888",
            "expected_time": "2025-12-31T18:00:00Z",
            "community_id": 1,
            "attachments": ["elevator_issue1.jpg", "elevator_issue2.jpg"],
            "tags": ["紧急", "电梯", "故障"],
            "urgent_level": 3,
            "estimated_hours": 2.5
        }')
    echo "创建维修工单响应: $response"
    echo ""
    
    # 创建投诉工单
    print_yellow "创建投诉工单..."
    response=$(curl -s -X POST "$BASE_URL/work-orders" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "title": "小区噪音投诉",
            "description": "夜间施工噪音过大，影响居民休息，请协调处理",
            "type": "complaint",
            "priority": 3,
            "category": "环境",
            "location": "小区内",
            "contact_phone": "13666666666",
            "community_id": 1,
            "tags": ["噪音", "投诉"],
            "urgent_level": 2,
            "estimated_hours": 1.0
        }')
    echo "创建投诉工单响应: $response"
    echo ""
    
    # 创建其他类型工单
    print_yellow "创建门禁服务工单..."
    response=$(curl -s -X POST "$BASE_URL/work-orders" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "title": "门禁卡补办申请",
            "description": "业主门禁卡丢失，需要重新办理",
            "type": "other",
            "priority": 2,
            "category": "门禁",
            "location": "物业服务中心",
            "contact_phone": "13777777777",
            "community_id": 1,
            "tags": ["门禁", "补办"],
            "urgent_level": 1,
            "estimated_hours": 0.5
        }')
    echo "创建门禁工单响应: $response"
    echo ""
}

# 2. 获取工单列表
test_get_work_order_list() {
    print_blue "=== 测试获取工单列表 ==="
    
    # 获取所有工单
    print_yellow "获取所有工单..."
    response=$(curl -s -X GET "$BASE_URL/work-orders?page=1&page_size=10" \
        -H "Authorization: Bearer $TOKEN")
    echo "工单列表响应: $response"
    echo ""
    
    # 按类型筛选
    print_yellow "筛选维修类工单..."
    response=$(curl -s -X GET "$BASE_URL/work-orders?type=maintenance" \
        -H "Authorization: Bearer $TOKEN")
    echo "维修类工单: $response"
    echo ""
    
    # 按状态筛选
    print_yellow "筛选待处理工单..."
    response=$(curl -s -X GET "$BASE_URL/work-orders?status=pending" \
        -H "Authorization: Bearer $TOKEN")
    echo "待处理工单: $response"
    echo ""
    
    # 按优先级筛选
    print_yellow "筛选高优先级工单..."
    response=$(curl -s -X GET "$BASE_URL/work-orders?priority=5" \
        -H "Authorization: Bearer $TOKEN")
    echo "高优先级工单: $response"
    echo ""
    
    # 关键词搜索
    print_yellow "关键词搜索..."
    response=$(curl -s -X GET "$BASE_URL/work-orders?keyword=电梯" \
        -H "Authorization: Bearer $TOKEN")
    echo "电梯相关工单: $response"
    echo ""
}

# 3. 获取工单详情
test_get_work_order_detail() {
    print_blue "=== 测试获取工单详情 ==="
    
    # 获取工单1的详情
    print_yellow "获取工单1详情..."
    response=$(curl -s -X GET "$BASE_URL/work-orders/1" \
        -H "Authorization: Bearer $TOKEN")
    echo "工单详情响应: $response"
    echo ""
    
    # 测试不存在的工单
    print_yellow "测试获取不存在的工单..."
    response=$(curl -s -X GET "$BASE_URL/work-orders/999" \
        -H "Authorization: Bearer $TOKEN")
    echo "不存在工单响应: $response"
    echo ""
}

# 4. 分配工单
test_assign_work_order() {
    print_blue "=== 测试分配工单 ==="
    
    # 分配工单给用户2
    print_yellow "分配工单1给用户2..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/1/assign" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "assignee_id": 2,
            "note": "分配给物业经理处理，优先级较高"
        }')
    echo "分配工单响应: $response"
    echo ""
    
    # 测试分配给不存在的用户
    print_yellow "测试分配给不存在的用户..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/1/assign" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "assignee_id": 999,
            "note": "测试错误分配"
        }')
    echo "错误分配响应: $response"
    echo ""
}

# 5. 更新工单状态
test_update_work_order_status() {
    print_blue "=== 测试更新工单状态 ==="
    
    # 更新为处理中
    print_yellow "更新工单状态为处理中..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/1/status" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "status": "processing",
            "note": "已安排维修师傅前往现场检查"
        }')
    echo "更新状态响应: $response"
    echo ""
    
    # 更新为已完成
    print_yellow "更新工单状态为已完成..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/3/status" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "status": "completed",
            "note": "门禁卡已制作完成，请到物业中心领取",
            "actual_hours": 0.3
        }')
    echo "完成工单响应: $response"
    echo ""
    
    # 测试无效状态
    print_yellow "测试无效状态..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/1/status" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "status": "invalid_status",
            "note": "测试无效状态"
        }')
    echo "无效状态响应: $response"
    echo ""
}

# 6. 添加工单评论
test_create_work_order_comment() {
    print_blue "=== 测试添加工单评论 ==="
    
    # 添加普通评论
    print_yellow "添加工单评论..."
    response=$(curl -s -X POST "$BASE_URL/work-orders/1/comments" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "content": "维修师傅已到现场，正在检查电梯故障原因",
            "comment_type": "comment",
            "is_internal": false,
            "attachments": ["repair_progress.jpg"]
        }')
    echo "添加评论响应: $response"
    echo ""
    
    # 添加解决方案评论
    print_yellow "添加解决方案评论..."
    response=$(curl -s -X POST "$BASE_URL/work-orders/1/comments" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "content": "已更换电梯按钮面板，门开关传感器已调试完成，电梯恢复正常运行",
            "comment_type": "solution",
            "is_internal": false,
            "attachments": ["repair_complete.jpg", "test_result.jpg"]
        }')
    echo "解决方案评论响应: $response"
    echo ""
    
    # 添加内部评论
    print_yellow "添加内部评论..."
    response=$(curl -s -X POST "$BASE_URL/work-orders/1/comments" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "content": "此次维修成本较高，建议下次制定预防性维护计划",
            "comment_type": "comment",
            "is_internal": true
        }')
    echo "内部评论响应: $response"
    echo ""
}

# 7. 获取工单统计
test_get_work_order_stats() {
    print_blue "=== 测试获取工单统计 ==="
    
    print_yellow "获取工单统计数据..."
    response=$(curl -s -X GET "$BASE_URL/work-orders/stats" \
        -H "Authorization: Bearer $TOKEN")
    echo "统计数据响应: $response"
    echo ""
}

# 8. 获取工单通知
test_get_work_order_notifications() {
    print_blue "=== 测试获取工单通知 ==="
    
    # 获取所有通知
    print_yellow "获取所有通知..."
    response=$(curl -s -X GET "$BASE_URL/work-orders/notifications" \
        -H "Authorization: Bearer $TOKEN")
    echo "所有通知响应: $response"
    echo ""
    
    # 仅获取未读通知
    print_yellow "获取未读通知..."
    response=$(curl -s -X GET "$BASE_URL/work-orders/notifications?unread_only=true" \
        -H "Authorization: Bearer $TOKEN")
    echo "未读通知响应: $response"
    echo ""
}

# 9. 标记通知为已读
test_mark_notification_read() {
    print_blue "=== 测试标记通知为已读 ==="
    
    # 标记通知1为已读
    print_yellow "标记通知1为已读..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/notifications/1/read" \
        -H "Authorization: Bearer $TOKEN")
    echo "标记已读响应: $response"
    echo ""
    
    # 测试不存在的通知
    print_yellow "测试标记不存在的通知..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/notifications/999/read" \
        -H "Authorization: Bearer $TOKEN")
    echo "不存在通知响应: $response"
    echo ""
}

# 10. 权限测试（使用普通用户登录）
test_user_permissions() {
    print_blue "=== 测试普通用户权限 ==="
    
    # 使用普通用户登录
    print_yellow "普通用户登录..."
    response=$(curl -s -X POST "$BASE_URL/auth/login" \
        -H "Content-Type: application/json" \
        -d '{
            "username": "test_user",
            "password": "password"
        }')
    
    USER_TOKEN=$(echo $response | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    echo "普通用户Token: $USER_TOKEN"
    echo ""
    
    # 普通用户创建工单
    print_yellow "普通用户创建工单..."
    response=$(curl -s -X POST "$BASE_URL/work-orders" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $USER_TOKEN" \
        -d '{
            "title": "普通用户工单",
            "description": "测试普通用户创建工单",
            "type": "other",
            "priority": 3,
            "category": "测试",
            "location": "测试位置",
            "community_id": 1,
            "urgent_level": 2
        }')
    echo "普通用户创建工单响应: $response"
    echo ""
    
    # 普通用户尝试分配工单（应该失败）
    print_yellow "普通用户尝试分配工单..."
    response=$(curl -s -X PUT "$BASE_URL/work-orders/1/assign" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $USER_TOKEN" \
        -d '{
            "assignee_id": 2,
            "note": "普通用户尝试分配"
        }')
    echo "普通用户分配工单响应: $response"
    echo ""
    
    # 普通用户查看自己的工单
    print_yellow "普通用户查看自己的工单..."
    response=$(curl -s -X GET "$BASE_URL/work-orders?my_work_orders=true" \
        -H "Authorization: Bearer $USER_TOKEN")
    echo "普通用户工单列表: $response"
    echo ""
}

# 11. 错误测试
test_error_cases() {
    print_blue "=== 测试错误情况 ==="
    
    # 无效token测试
    print_yellow "测试无效token..."
    response=$(curl -s -X GET "$BASE_URL/work-orders" \
        -H "Authorization: Bearer invalid_token")
    echo "无效token响应: $response"
    echo ""
    
    # 缺少必填字段
    print_yellow "测试缺少必填字段..."
    response=$(curl -s -X POST "$BASE_URL/work-orders" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "description": "缺少标题的工单"
        }')
    echo "缺少字段响应: $response"
    echo ""
    
    # 无效优先级
    print_yellow "测试无效优先级..."
    response=$(curl -s -X POST "$BASE_URL/work-orders" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d '{
            "title": "无效优先级工单",
            "description": "测试无效优先级",
            "type": "other",
            "priority": 10,
            "category": "测试",
            "urgent_level": 2
        }')
    echo "无效优先级响应: $response"
    echo ""
}

# 主测试函数
main() {
    print_green "开始工单管理功能测试..."
    echo ""
    
    # 执行所有测试
    login
    test_create_work_order
    test_get_work_order_list
    test_get_work_order_detail
    test_assign_work_order
    test_update_work_order_status
    test_create_work_order_comment
    test_get_work_order_stats
    test_get_work_order_notifications
    test_mark_notification_read
    test_user_permissions
    test_error_cases
    
    print_green "工单管理功能测试完成！"
}

# 执行测试
main
