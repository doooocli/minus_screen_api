DROP TABLE IF EXISTS `app_patch_pkg`;
CREATE TABLE `app_patch_pkg` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `name` varchar(64) NOT NULL DEFAULT '' COMMENT '补丁名称',
    `patch_code` varchar(64) NOT NULL DEFAULT '' COMMENT '补丁code',
    `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注信息',
    `app_version_channel_id` int(11) NOT NULL DEFAULT 0 COMMENT '渠道APP版本ID',
    `channel_id` varchar(64) NOT NULL COMMENT '渠道编号',
    `version` varchar(255) NOT NULL DEFAULT '' COMMENT 'app版本号',
    `file_url` varchar(255) NOT NULL,
    `file_md5` varchar(255) NOT NULL,
    `size` bigint(20) NOT NULL,
    `status` tinyint(4) NOT NULL DEFAULT '1',
    `create_time` int(11) NOT NULL DEFAULT '0',
    PRIMARY KEY (`id`),
    UNIQUE KEY `un_patch_code` (`patch_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='app热更新表';

DROP TABLE IF EXISTS `app_patch_task`;
CREATE TABLE `app_patch_task` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `patch_pkg_id` int(11) NOT NULL DEFAULT 0 COMMENT '补丁包ID',
    `channel_id` varchar(64) NOT NULL COMMENT '渠道编号',
    `version` varchar(255) NOT NULL DEFAULT '' COMMENT 'app版本号',
    `dev_id` text NOT NULL COMMENT '设备ID列表，逗号分隔',
    `dev_model` text NOT NULL COMMENT '设备型号列表，逗号分隔',
    `country_region` text NOT NULL COMMENT '国家地区列表，逗号分隔',
    `ch` text NOT NULL COMMENT '渠道列表，逗号分隔',
    `full` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否全量更新',
    `remark` text NOT NULL COMMENT '备注',
    `status` tinyint(4) NOT NULL DEFAULT '1',
    `create_time` int(11) NOT NULL DEFAULT '0',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;