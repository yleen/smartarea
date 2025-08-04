-- 初始化数据库脚本

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS smart_property 
CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;

USE smart_property;

-- 用户表
CREATE TABLE IF NOT EXISTS `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `email` varchar(100) NOT NULL COMMENT '邮箱',
  `phone` varchar(20) DEFAULT NULL COMMENT '手机号',
  `password` varchar(255) NOT NULL COMMENT '密码',
  `avatar` varchar(255) DEFAULT NULL COMMENT '头像',
  `real_name` varchar(50) DEFAULT NULL COMMENT '真实姓名',
  `role` varchar(20) NOT NULL DEFAULT 'user' COMMENT '角色 admin/manager/user',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 1:正常 0:禁用',
  `last_login_at` datetime(3) DEFAULT NULL COMMENT '最后登录时间',
  `login_count` int NOT NULL DEFAULT '0' COMMENT '登录次数',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_users_username` (`username`),
  UNIQUE KEY `idx_users_email` (`email`),
  UNIQUE KEY `idx_users_phone` (`phone`),
  KEY `idx_users_deleted_at` (`deleted_at`),
  KEY `idx_users_role` (`role`),
  KEY `idx_users_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 小区表
CREATE TABLE IF NOT EXISTS `communities` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL COMMENT '小区名称',
  `address` varchar(255) DEFAULT NULL COMMENT '地址',
  `description` text COMMENT '描述',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 1:正常 0:禁用',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_communities_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='小区表';

-- 插入示例数据
INSERT INTO `users` (`username`, `email`, `real_name`, `role`, `password`, `status`, `created_at`, `updated_at`) VALUES
('admin', 'admin@example.com', '系统管理员', 'admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 1, NOW(), NOW()),
('manager', 'manager@example.com', '物业经理', 'manager', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 1, NOW(), NOW()),
('test_user', 'test@example.com', '测试用户', 'user', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 1, NOW(), NOW());

INSERT INTO `communities` (`name`, `address`, `description`, `status`, `created_at`, `updated_at`) VALUES
('示例小区A', '北京市朝阳区xxx路1号', '这是一个示例小区', 1, NOW(), NOW()),
('示例小区B', '上海市浦东新区xxx路2号', '这是另一个示例小区', 1, NOW(), NOW());

-- 公告表
CREATE TABLE IF NOT EXISTS `announcements` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(200) NOT NULL COMMENT '公告标题',
  `content` text COMMENT '公告内容',
  `summary` varchar(500) DEFAULT NULL COMMENT '公告摘要',
  `type` varchar(20) NOT NULL DEFAULT 'normal' COMMENT '公告类型：normal普通,urgent紧急,notice通知',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：0草稿,1已发布,2已下线',
  `priority` tinyint NOT NULL DEFAULT '0' COMMENT '优先级：0普通,1重要,2紧急',
  `publish_at` datetime(3) DEFAULT NULL COMMENT '发布时间',
  `expire_at` datetime(3) DEFAULT NULL COMMENT '过期时间',
  `view_count` int NOT NULL DEFAULT '0' COMMENT '浏览次数',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否置顶',
  `author_id` bigint unsigned NOT NULL COMMENT '发布者ID',
  `community_id` bigint unsigned DEFAULT NULL COMMENT '关联小区ID',
  `tags` varchar(200) DEFAULT NULL COMMENT '标签（JSON格式）',
  `attachments` text COMMENT '附件（JSON格式）',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_announcements_deleted_at` (`deleted_at`),
  KEY `idx_announcements_author_id` (`author_id`),
  KEY `idx_announcements_community_id` (`community_id`),
  KEY `idx_announcements_type` (`type`),
  KEY `idx_announcements_status` (`status`),
  KEY `idx_announcements_priority` (`priority`),
  KEY `idx_announcements_is_top` (`is_top`),
  KEY `idx_announcements_publish_at` (`publish_at`),
  CONSTRAINT `fk_announcements_author` FOREIGN KEY (`author_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_announcements_community` FOREIGN KEY (`community_id`) REFERENCES `communities` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='公告表';

-- 公告浏览记录表
CREATE TABLE IF NOT EXISTS `announcement_views` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `announcement_id` bigint unsigned NOT NULL COMMENT '公告ID',
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `viewed_at` datetime(3) NOT NULL COMMENT '查看时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_announcement_views_unique` (`announcement_id`, `user_id`, `viewed_at`),
  KEY `idx_announcement_views_announcement_id` (`announcement_id`),
  KEY `idx_announcement_views_user_id` (`user_id`),
  KEY `idx_announcement_views_viewed_at` (`viewed_at`),
  CONSTRAINT `fk_announcement_views_announcement` FOREIGN KEY (`announcement_id`) REFERENCES `announcements` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_announcement_views_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='公告浏览记录表';

-- 插入示例公告数据
INSERT INTO `announcements` (`title`, `content`, `summary`, `type`, `status`, `priority`, `publish_at`, `is_top`, `author_id`, `community_id`, `tags`, `created_at`, `updated_at`) VALUES
('重要通知：小区停水通知', '尊敬的业主：\n\n因市政管网维修，本小区将于明日上午8:00-18:00停水，请提前做好储水准备。给您带来不便，敬请谅解。\n\n物业服务中心\n2025年7月30日', '小区将于明日停水，请提前储水', 'urgent', 1, 2, NOW(), 1, 1, 1, '["停水","通知","紧急"]', NOW(), NOW()),
('小区环境整治活动通知', '为了营造更好的居住环境，小区将开展环境整治活动，包括绿化修剪、道路清洁等工作。活动期间可能产生一定噪音，请业主理解配合。', '小区环境整治活动即将开展', 'notice', 1, 1, NOW(), 0, 1, 1, '["环境","整治","活动"]', NOW(), NOW()),
('物业费缴费通知', '各位业主：\n\n2025年下半年物业费已开始收缴，请及时缴费。可通过以下方式缴费：\n1. 物业服务中心现场缴费\n2. 微信小程序缴费\n3. 支付宝缴费\n\n感谢您的配合！', '2025年下半年物业费开始收缴', 'normal', 1, 0, NOW(), 0, 1, NULL, '["物业费","缴费"]', NOW(), NOW());

-- 群聊表
CREATE TABLE IF NOT EXISTS `chat_groups` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL COMMENT '群聊名称',
  `description` varchar(500) DEFAULT NULL COMMENT '群聊描述',
  `avatar` varchar(255) DEFAULT NULL COMMENT '群聊头像',
  `type` varchar(20) NOT NULL DEFAULT 'normal' COMMENT '群聊类型：normal普通群聊,official官方群聊',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1正常,0已解散',
  `max_members` int NOT NULL DEFAULT '200' COMMENT '最大成员数',
  `creator_id` bigint unsigned NOT NULL COMMENT '创建者ID',
  `community_id` bigint unsigned DEFAULT NULL COMMENT '所属社区ID',
  `is_public` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否公开可见',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_chat_groups_deleted_at` (`deleted_at`),
  KEY `idx_chat_groups_creator_id` (`creator_id`),
  KEY `idx_chat_groups_community_id` (`community_id`),
  KEY `idx_chat_groups_type` (`type`),
  KEY `idx_chat_groups_status` (`status`),
  KEY `idx_chat_groups_is_public` (`is_public`),
  CONSTRAINT `fk_chat_groups_creator` FOREIGN KEY (`creator_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_chat_groups_community` FOREIGN KEY (`community_id`) REFERENCES `communities` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='群聊表';

-- 群聊成员表
CREATE TABLE IF NOT EXISTS `chat_group_members` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `group_id` bigint unsigned NOT NULL COMMENT '群聊ID',
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `role` varchar(20) NOT NULL DEFAULT 'member' COMMENT '角色：admin管理员,member普通成员',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1正常,0已退出',
  `joined_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '加入时间',
  `inviter_id` bigint unsigned DEFAULT NULL COMMENT '邀请人ID',
  `mute_until` datetime(3) DEFAULT NULL COMMENT '禁言到期时间',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_group_user` (`group_id`, `user_id`),
  KEY `idx_chat_group_members_deleted_at` (`deleted_at`),
  KEY `idx_chat_group_members_group_id` (`group_id`),
  KEY `idx_chat_group_members_user_id` (`user_id`),
  KEY `idx_chat_group_members_inviter_id` (`inviter_id`),
  CONSTRAINT `fk_chat_group_members_group` FOREIGN KEY (`group_id`) REFERENCES `chat_groups` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_chat_group_members_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_chat_group_members_inviter` FOREIGN KEY (`inviter_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='群聊成员表';

-- 聊天消息表
CREATE TABLE IF NOT EXISTS `chat_messages` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `group_id` bigint unsigned NOT NULL COMMENT '群聊ID',
  `sender_id` bigint unsigned NOT NULL COMMENT '发送者ID',
  `content` text COMMENT '消息内容',
  `message_type` varchar(20) NOT NULL DEFAULT 'text' COMMENT '消息类型：text文本,image图片,file文件,system系统消息',
  `file_url` varchar(500) DEFAULT NULL COMMENT '文件URL',
  `file_name` varchar(255) DEFAULT NULL COMMENT '文件名',
  `file_size` bigint DEFAULT NULL COMMENT '文件大小',
  `reply_to_id` bigint unsigned DEFAULT NULL COMMENT '回复的消息ID',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1正常,0已撤回',
  `read_count` int NOT NULL DEFAULT '0' COMMENT '已读人数',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_chat_messages_deleted_at` (`deleted_at`),
  KEY `idx_chat_messages_group_id` (`group_id`),
  KEY `idx_chat_messages_sender_id` (`sender_id`),
  KEY `idx_chat_messages_reply_to_id` (`reply_to_id`),
  KEY `idx_chat_messages_created_at` (`created_at`),
  CONSTRAINT `fk_chat_messages_group` FOREIGN KEY (`group_id`) REFERENCES `chat_groups` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_chat_messages_sender` FOREIGN KEY (`sender_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_chat_messages_reply_to` FOREIGN KEY (`reply_to_id`) REFERENCES `chat_messages` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='聊天消息表';

-- 消息阅读记录表
CREATE TABLE IF NOT EXISTS `chat_message_reads` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `message_id` bigint unsigned NOT NULL COMMENT '消息ID',
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `read_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '阅读时间',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_message_user` (`message_id`, `user_id`),
  KEY `idx_chat_message_reads_deleted_at` (`deleted_at`),
  KEY `idx_chat_message_reads_message_id` (`message_id`),
  KEY `idx_chat_message_reads_user_id` (`user_id`),
  CONSTRAINT `fk_chat_message_reads_message` FOREIGN KEY (`message_id`) REFERENCES `chat_messages` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_chat_message_reads_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='消息阅读记录表';

-- 群聊邀请表
CREATE TABLE IF NOT EXISTS `chat_invitations` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `group_id` bigint unsigned NOT NULL COMMENT '群聊ID',
  `inviter_id` bigint unsigned NOT NULL COMMENT '邀请人ID',
  `invitee_id` bigint unsigned NOT NULL COMMENT '被邀请人ID',
  `status` varchar(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending待处理,accepted已接受,rejected已拒绝,expired已过期',
  `message` varchar(500) DEFAULT NULL COMMENT '邀请消息',
  `expires_at` datetime(3) NOT NULL COMMENT '过期时间',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_chat_invitations_deleted_at` (`deleted_at`),
  KEY `idx_chat_invitations_group_id` (`group_id`),
  KEY `idx_chat_invitations_inviter_id` (`inviter_id`),
  KEY `idx_chat_invitations_invitee_id` (`invitee_id`),
  KEY `idx_chat_invitations_status` (`status`),
  CONSTRAINT `fk_chat_invitations_group` FOREIGN KEY (`group_id`) REFERENCES `chat_groups` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_chat_invitations_inviter` FOREIGN KEY (`inviter_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_chat_invitations_invitee` FOREIGN KEY (`invitee_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='群聊邀请表';

-- 插入示例群聊数据
INSERT INTO `chat_groups` (`name`, `description`, `type`, `status`, `max_members`, `creator_id`, `community_id`, `is_public`, `created_at`, `updated_at`) VALUES
('物业服务群', '小区物业服务官方群，用于发布重要通知和处理业主问题', 'official', 1, 500, 1, 1, 1, NOW(), NOW()),
('业主交流群', '业主之间日常交流和互助的群聊', 'normal', 1, 200, 1, 1, 1, NOW(), NOW()),
('技术交流群', '技术爱好者交流群', 'normal', 1, 100, 2, NULL, 0, NOW(), NOW());

-- 插入群聊成员数据
INSERT INTO `chat_group_members` (`group_id`, `user_id`, `role`, `status`, `joined_at`, `inviter_id`) VALUES
(1, 1, 'admin', 1, NOW(), NULL),  -- 管理员加入物业服务群
(1, 2, 'admin', 1, NOW(), 1),     -- 物业经理加入物业服务群
(1, 3, 'member', 1, NOW(), 1),    -- 普通用户加入物业服务群
(2, 1, 'admin', 1, NOW(), NULL),  -- 管理员加入业主交流群
(2, 3, 'member', 1, NOW(), 1),    -- 普通用户加入业主交流群
(3, 2, 'admin', 1, NOW(), NULL),  -- 物业经理创建技术交流群
(3, 3, 'member', 1, NOW(), 2);    -- 普通用户加入技术交流群

-- 插入示例消息数据
INSERT INTO `chat_messages` (`group_id`, `sender_id`, `content`, `message_type`, `status`, `created_at`, `updated_at`) VALUES
(1, 1, '欢迎大家加入物业服务群！有任何问题可以在这里反馈。', 'text', 1, NOW(), NOW()),
(1, 2, '感谢大家对物业工作的支持，我们会努力为大家提供更好的服务。', 'text', 1, NOW(), NOW()),
(1, 3, '物业服务很好，点赞！', 'text', 1, NOW(), NOW()),
(2, 1, '群聊 "业主交流群" 创建成功！', 'system', 1, NOW(), NOW()),
(2, 3, '大家好，很高兴加入这个群！', 'text', 1, NOW(), NOW()),
(3, 2, '欢迎技术爱好者们交流讨论！', 'text', 1, NOW(), NOW());

-- 插入示例邀请数据
INSERT INTO `chat_invitations` (`group_id`, `inviter_id`, `invitee_id`, `status`, `message`, `expires_at`, `created_at`, `updated_at`) VALUES
(1, 1, 3, 'accepted', '邀请您加入物业服务群，方便接收重要通知', DATE_ADD(NOW(), INTERVAL 7 DAY), NOW(), NOW());

-- 工单表
CREATE TABLE IF NOT EXISTS `work_orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(200) NOT NULL COMMENT '工单标题',
  `description` text NOT NULL COMMENT '工单描述',
  `type` varchar(50) NOT NULL COMMENT '工单类型：maintenance(维修),complaint(投诉),suggestion(建议),cleaning(清洁),security(安保),other(其他)',
  `priority` int NOT NULL DEFAULT '3' COMMENT '优先级：1最低-5最高',
  `status` varchar(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending(待处理),processing(处理中),completed(已完成),rejected(已拒绝),closed(已关闭)',
  `category` varchar(50) NOT NULL COMMENT '工单分类：如电梯,水电,门禁,环境等',
  `location` varchar(200) DEFAULT NULL COMMENT '位置描述',
  `contact_phone` varchar(20) DEFAULT NULL COMMENT '联系电话',
  `expected_time` datetime(3) DEFAULT NULL COMMENT '期望处理时间',
  `creator_id` bigint unsigned NOT NULL COMMENT '创建者ID',
  `assignee_id` bigint unsigned DEFAULT NULL COMMENT '分配给的处理人员ID',
  `community_id` bigint unsigned DEFAULT NULL COMMENT '所属社区ID',
  `attachments` json DEFAULT NULL COMMENT '附件信息JSON格式',
  `tags` json DEFAULT NULL COMMENT '标签JSON格式',
  `urgent_level` int NOT NULL DEFAULT '2' COMMENT '紧急程度：1普通,2紧急,3非常紧急',
  `estimated_hours` decimal(4,1) DEFAULT NULL COMMENT '预估处理时长(小时)',
  `actual_hours` decimal(4,1) DEFAULT NULL COMMENT '实际处理时长(小时)',
  `completed_at` datetime(3) DEFAULT NULL COMMENT '完成时间',
  `closed_at` datetime(3) DEFAULT NULL COMMENT '关闭时间',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_work_orders_deleted_at` (`deleted_at`),
  KEY `idx_work_orders_creator_id` (`creator_id`),
  KEY `idx_work_orders_assignee_id` (`assignee_id`),
  KEY `idx_work_orders_community_id` (`community_id`),
  KEY `idx_work_orders_type` (`type`),
  KEY `idx_work_orders_status` (`status`),
  KEY `idx_work_orders_priority` (`priority`),
  KEY `idx_work_orders_urgent_level` (`urgent_level`),
  KEY `idx_work_orders_created_at` (`created_at`),
  CONSTRAINT `fk_work_orders_creator` FOREIGN KEY (`creator_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_work_orders_assignee` FOREIGN KEY (`assignee_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_work_orders_community` FOREIGN KEY (`community_id`) REFERENCES `communities` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单表';

-- 工单评论表
CREATE TABLE IF NOT EXISTS `work_order_comments` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `work_order_id` bigint unsigned NOT NULL COMMENT '工单ID',
  `user_id` bigint unsigned NOT NULL COMMENT '评论者ID',
  `content` text NOT NULL COMMENT '评论内容',
  `comment_type` varchar(20) NOT NULL DEFAULT 'comment' COMMENT '评论类型：comment(评论),solution(解决方案),feedback(反馈)',
  `is_internal` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否内部评论(仅工作人员可见)',
  `attachments` json DEFAULT NULL COMMENT '附件信息JSON格式',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_work_order_comments_deleted_at` (`deleted_at`),
  KEY `idx_work_order_comments_work_order_id` (`work_order_id`),
  KEY `idx_work_order_comments_user_id` (`user_id`),
  KEY `idx_work_order_comments_created_at` (`created_at`),
  CONSTRAINT `fk_work_order_comments_work_order` FOREIGN KEY (`work_order_id`) REFERENCES `work_orders` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_work_order_comments_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单评论表';

-- 工单操作日志表
CREATE TABLE IF NOT EXISTS `work_order_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `work_order_id` bigint unsigned NOT NULL COMMENT '工单ID',
  `user_id` bigint unsigned NOT NULL COMMENT '操作者ID',
  `action` varchar(50) NOT NULL COMMENT '操作类型：create,assign,status_change,comment,update',
  `old_value` varchar(500) DEFAULT NULL COMMENT '原值',
  `new_value` varchar(500) DEFAULT NULL COMMENT '新值',
  `description` varchar(500) DEFAULT NULL COMMENT '操作描述',
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_work_order_logs_work_order_id` (`work_order_id`),
  KEY `idx_work_order_logs_user_id` (`user_id`),
  KEY `idx_work_order_logs_action` (`action`),
  KEY `idx_work_order_logs_created_at` (`created_at`),
  CONSTRAINT `fk_work_order_logs_work_order` FOREIGN KEY (`work_order_id`) REFERENCES `work_orders` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_work_order_logs_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单操作日志表';

-- 工单分配记录表
CREATE TABLE IF NOT EXISTS `work_order_assignments` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `work_order_id` bigint unsigned NOT NULL COMMENT '工单ID',
  `assignee_id` bigint unsigned NOT NULL COMMENT '被分配人ID',
  `assigner_id` bigint unsigned NOT NULL COMMENT '分配人ID',
  `assigned_at` datetime(3) NOT NULL COMMENT '分配时间',
  `is_active` tinyint(1) NOT NULL DEFAULT '1' COMMENT '是否为当前分配',
  `note` varchar(500) DEFAULT NULL COMMENT '分配备注',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_work_order_assignments_work_order_id` (`work_order_id`),
  KEY `idx_work_order_assignments_assignee_id` (`assignee_id`),
  KEY `idx_work_order_assignments_assigner_id` (`assigner_id`),
  KEY `idx_work_order_assignments_is_active` (`is_active`),
  CONSTRAINT `fk_work_order_assignments_work_order` FOREIGN KEY (`work_order_id`) REFERENCES `work_orders` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_work_order_assignments_assignee` FOREIGN KEY (`assignee_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_work_order_assignments_assigner` FOREIGN KEY (`assigner_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单分配记录表';

-- 工单模板表
CREATE TABLE IF NOT EXISTS `work_order_templates` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL COMMENT '模板名称',
  `type` varchar(50) NOT NULL COMMENT '工单类型',
  `category` varchar(50) NOT NULL COMMENT '分类',
  `title_template` varchar(200) NOT NULL COMMENT '标题模板',
  `description_template` text NOT NULL COMMENT '描述模板',
  `default_priority` int NOT NULL DEFAULT '3' COMMENT '默认优先级',
  `default_urgent_level` int NOT NULL DEFAULT '2' COMMENT '默认紧急程度',
  `estimated_hours` decimal(4,1) DEFAULT NULL COMMENT '预估时长',
  `default_assignee_id` bigint unsigned DEFAULT NULL COMMENT '默认分配人',
  `is_active` tinyint(1) NOT NULL DEFAULT '1' COMMENT '是否启用',
  `creator_id` bigint unsigned NOT NULL COMMENT '创建者ID',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_work_order_templates_deleted_at` (`deleted_at`),
  KEY `idx_work_order_templates_type` (`type`),
  KEY `idx_work_order_templates_category` (`category`),
  KEY `idx_work_order_templates_is_active` (`is_active`),
  CONSTRAINT `fk_work_order_templates_creator` FOREIGN KEY (`creator_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_work_order_templates_assignee` FOREIGN KEY (`default_assignee_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单模板表';

-- 工单通知表
CREATE TABLE IF NOT EXISTS `work_order_notifications` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `work_order_id` bigint unsigned NOT NULL COMMENT '工单ID',
  `user_id` bigint unsigned NOT NULL COMMENT '接收用户ID',
  `type` varchar(50) NOT NULL COMMENT '通知类型：assigned,status_change,comment,overdue',
  `title` varchar(200) NOT NULL COMMENT '通知标题',
  `content` text NOT NULL COMMENT '通知内容',
  `is_read` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已读',
  `read_at` datetime(3) DEFAULT NULL COMMENT '阅读时间',
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_work_order_notifications_work_order_id` (`work_order_id`),
  KEY `idx_work_order_notifications_user_id` (`user_id`),
  KEY `idx_work_order_notifications_type` (`type`),
  KEY `idx_work_order_notifications_is_read` (`is_read`),
  KEY `idx_work_order_notifications_created_at` (`created_at`),
  CONSTRAINT `fk_work_order_notifications_work_order` FOREIGN KEY (`work_order_id`) REFERENCES `work_orders` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_work_order_notifications_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单通知表';

-- 插入示例工单数据
INSERT INTO `work_orders` (`title`, `description`, `type`, `priority`, `status`, `category`, `location`, `contact_phone`, `creator_id`, `assignee_id`, `community_id`, `urgent_level`, `estimated_hours`, `created_at`, `updated_at`) VALUES
('电梯故障报修', '1号楼电梯停运，按键无反应，请尽快安排维修人员检查', 'maintenance', 5, 'processing', '电梯', '1号楼', '13800138001', 3, 2, 1, 3, 2.0, NOW(), NOW()),
('小区环境投诉', '小区绿化带有垃圾未及时清理，影响小区整体环境', 'complaint', 3, 'pending', '环境', '小区绿化带', '13800138002', 3, 1, 1, 2, 1.0, NOW(), NOW()),
('门禁卡申请', '新住户需要办理门禁卡，请协助处理', 'other', 2, 'completed', '门禁', '物业服务中心', '13800138003', 3, 2, 1, 1, 0.5, NOW(), NOW()),
('水管漏水报修', '2号楼地下室水管破裂，需要紧急处理', 'maintenance', 5, 'processing', '水电', '2号楼地下室', '13800138004', 3, 2, 1, 3, 3.0, NOW(), NOW());

-- 插入示例评论数据
INSERT INTO `work_order_comments` (`work_order_id`, `user_id`, `content`, `comment_type`, `is_internal`, `created_at`, `updated_at`) VALUES
(1, 2, '已安排维修师傅前往现场检查，预计今天下午完成修复', 'comment', 0, NOW(), NOW()),
(1, 3, '谢谢，请尽快处理，很多业主在等电梯', 'comment', 0, NOW(), NOW()),
(2, 1, '已安排清洁人员处理，感谢您的反馈', 'solution', 0, NOW(), NOW()),
(3, 2, '门禁卡已制作完成，请到物业服务中心领取', 'solution', 0, NOW(), NOW()),
(4, 2, '紧急情况，已联系专业水管维修公司，正在赶往现场', 'comment', 0, NOW(), NOW());

-- 插入示例操作日志数据
INSERT INTO `work_order_logs` (`work_order_id`, `user_id`, `action`, `description`, `created_at`) VALUES
(1, 3, 'create', '创建了工单', NOW()),
(1, 1, 'assign', '系统自动分配工单给物业经理', NOW()),
(1, 2, 'status_change', '工单状态从 pending 变更为 processing', NOW()),
(2, 3, 'create', '创建了工单', NOW()),
(2, 1, 'assign', '系统自动分配工单给系统管理员', NOW()),
(3, 3, 'create', '创建了工单', NOW()),
(3, 2, 'status_change', '工单状态从 pending 变更为 completed', NOW()),
(4, 3, 'create', '创建了工单', NOW()),
(4, 1, 'assign', '系统自动分配工单给物业经理', NOW());

-- 插入示例分配记录数据
INSERT INTO `work_order_assignments` (`work_order_id`, `assignee_id`, `assigner_id`, `assigned_at`, `is_active`, `note`, `created_at`, `updated_at`) VALUES
(1, 2, 1, NOW(), 1, '系统自动分配', NOW(), NOW()),
(2, 1, 1, NOW(), 1, '系统自动分配', NOW(), NOW()),
(3, 2, 1, NOW(), 1, '系统自动分配', NOW(), NOW()),
(4, 2, 1, NOW(), 1, '系统自动分配', NOW(), NOW());

-- 插入示例通知数据
INSERT INTO `work_order_notifications` (`work_order_id`, `user_id`, `type`, `title`, `content`, `is_read`, `created_at`) VALUES
(1, 2, 'assigned', '新工单分配', '您有新的工单需要处理：电梯故障报修', 1, NOW()),
(2, 1, 'assigned', '新工单分配', '您有新的工单需要处理：小区环境投诉', 0, NOW()),
(3, 2, 'assigned', '新工单分配', '您有新的工单需要处理：门禁卡申请', 1, NOW()),
(4, 2, 'assigned', '新工单分配', '您有新的工单需要处理：水管漏水报修', 0, NOW()),
(1, 3, 'processing', '工单处理中', '您的工单 "电梯故障报修" 状态已更新为：processing', 0, NOW()),
(3, 3, 'completed', '工单已完成', '您的工单 "门禁卡申请" 状态已更新为：completed', 0, NOW());

-- 插入示例模板数据
INSERT INTO `work_order_templates` (`name`, `type`, `category`, `title_template`, `description_template`, `default_priority`, `default_urgent_level`, `estimated_hours`, `default_assignee_id`, `is_active`, `creator_id`, `created_at`, `updated_at`) VALUES
('电梯维修模板', 'maintenance', '电梯', '{位置}电梯故障', '电梯出现故障，具体表现：{故障描述}，请安排维修人员及时处理', 4, 3, 2.0, 2, 1, 1, NOW(), NOW()),
('水电维修模板', 'maintenance', '水电', '{位置}水电故障', '发现水电设施故障，具体情况：{故障描述}，需要专业人员检修', 4, 2, 1.5, 2, 1, 1, NOW(), NOW()),
('环境投诉模板', 'complaint', '环境', '{位置}环境问题投诉', '关于{位置}的环境问题投诉：{问题描述}，请及时处理', 3, 2, 1.0, 1, 1, 1, NOW(), NOW()),
('门禁服务模板', 'other', '门禁', '门禁{服务类型}申请', '门禁相关服务申请：{具体需求}，请协助处理', 2, 1, 0.5, 2, 1, 1, NOW(), NOW());
