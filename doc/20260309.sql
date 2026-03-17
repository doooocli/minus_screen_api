ALTER TABLE `user_channel_statistics` ADD COLUMN `module_click` bigint(20) NOT NULL DEFAULT 20 COMMENT '模块点击数';
ALTER TABLE `user_channel_statistics` ADD COLUMN `module_req` bigint(20) NOT NULL DEFAULT 20 COMMENT '模块加载数';
ALTER TABLE `user_channel_statistics` ADD COLUMN `module_duration` bigint(20) NOT NULL DEFAULT 20 COMMENT '模块使用时常';