-- 003_resource_config.sql
-- 本版本增量：删除废弃审批详情菜单 + 资源配置独立表
-- 执行：mysql --default-character-set=utf8mb4 -u root -p arlo_admin < 003_resource_config.sql
-- 幂等，可重复执行；全新库用 001 即可，不必再跑本文件

-- ---------- 删除废弃「审批详情」整页菜单（id=225）----------
DELETE FROM `sys_role_menu` WHERE `menu_id` = 225;
DELETE FROM `sys_menu` WHERE `id` = 225;

-- ---------- 资源配置独立表 ----------
CREATE TABLE IF NOT EXISTS `sys_resource_config` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `kind` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '类型: storage / sms',
  `content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'JSON 配置内容',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_kind` (`kind`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='资源配置（文件存储/短信）';

-- 从旧 sys_config 键迁移（若存在）
INSERT INTO `sys_resource_config` (`kind`, `content`, `created_at`, `updated_at`)
SELECT 'storage', IFNULL(NULLIF(TRIM(`value`), ''), '{}'), NOW(), NOW()
FROM `sys_config`
WHERE `key` = 'sys.storage' AND `deleted_at` IS NULL
  AND NOT EXISTS (SELECT 1 FROM `sys_resource_config` WHERE `kind` = 'storage');

INSERT INTO `sys_resource_config` (`kind`, `content`, `created_at`, `updated_at`)
SELECT 'sms', IFNULL(NULLIF(TRIM(`value`), ''), '{}'), NOW(), NOW()
FROM `sys_config`
WHERE `key` = 'sys.sms' AND `deleted_at` IS NULL
  AND NOT EXISTS (SELECT 1 FROM `sys_resource_config` WHERE `kind` = 'sms');

-- 清理参数配置中的旧键
DELETE FROM `sys_config` WHERE `key` IN ('sys.storage', 'sys.sms');

-- ---------- 菜单：系统管理 → 资源配置 ----------
-- 线上若 245/246 曾被软删，仅 INSERT…NOT EXISTS 会跳过且不清理 deleted_at，需 upsert 恢复
INSERT INTO `sys_menu` (`id`, `parent_id`, `name`, `type`, `path`, `component`, `icon`, `sort`, `permission`, `status`, `visible`, `keep_alive`, `created_at`, `updated_at`, `deleted_at`)
SELECT 245, 1, '资源配置', 2, '/system/infra', 'system/infra/index', 'Cloud', 8, 'sys:infra:list', 1, 1, 1, NOW(), NOW(), NULL
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `sys_menu` WHERE `id` = 245);

INSERT INTO `sys_menu` (`id`, `parent_id`, `name`, `type`, `path`, `component`, `icon`, `sort`, `permission`, `status`, `visible`, `keep_alive`, `created_at`, `updated_at`, `deleted_at`)
SELECT 246, 245, '编辑', 3, '', '', '', 0, 'sys:infra:edit', 1, 1, 1, NOW(), NOW(), NULL
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `sys_menu` WHERE `id` = 246);

UPDATE `sys_menu` SET
  `parent_id` = 1,
  `name` = '资源配置',
  `type` = 2,
  `path` = '/system/infra',
  `component` = 'system/infra/index',
  `icon` = 'Cloud',
  `sort` = 8,
  `permission` = 'sys:infra:list',
  `status` = 1,
  `visible` = 1,
  `keep_alive` = 1,
  `deleted_at` = NULL,
  `updated_at` = NOW()
WHERE `id` = 245;

UPDATE `sys_menu` SET
  `parent_id` = 245,
  `name` = '编辑',
  `type` = 3,
  `path` = '',
  `component` = '',
  `icon` = '',
  `sort` = 0,
  `permission` = 'sys:infra:edit',
  `status` = 1,
  `visible` = 1,
  `keep_alive` = 1,
  `deleted_at` = NULL,
  `updated_at` = NOW()
WHERE `id` = 246;

INSERT INTO `sys_role_menu` (`role_id`, `menu_id`)
SELECT 1, 245 FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `sys_role_menu` WHERE `role_id` = 1 AND `menu_id` = 245);

INSERT INTO `sys_role_menu` (`role_id`, `menu_id`)
SELECT 1, 246 FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `sys_role_menu` WHERE `role_id` = 1 AND `menu_id` = 246);
