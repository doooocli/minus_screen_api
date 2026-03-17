DROP TABLE IF EXISTS `adsense_account`;
CREATE TABLE `adsense_account` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
    `account_id` varchar(64) NOT NULL DEFAULT '' COMMENT '账号 id',
    `alias_name` varchar(64) DEFAULT '' COMMENT '别名',
    `client_id` varchar(256) NOT NULL DEFAULT '' COMMENT '客户端 id',
    `client_secret` varchar(256) NOT NULL DEFAULT '' COMMENT '秘钥',
    `redirect_uri` text COMMENT '回调地址',
    `authorization_uri` text COMMENT '授权链接',
    `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态',
    `auth_status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '授权状态1-未授权2-已经授权3-授权过期',
    `remark` text COMMENT '备注',
    `token` json DEFAULT NULL COMMENT '{access_token,expires_in,refresh_token,scope,token_type}',
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '添加时间',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='adsense 账号配置';

DROP TABLE IF EXISTS `channel_ad_unit`;
CREATE TABLE `channel_ad_unit` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
    `module_id` int(11) NOT NULL COMMENT '模块ID',
    `channel_id` varchar(64) NOT NULL COMMENT '渠道号',
    `position` int(11) NOT NULL DEFAULT '1' COMMENT '广告位置',
    `platform` varchar(64) NOT NULL DEFAULT 'adsense' COMMENT '广告平台',
    `account_id` varchar(64) NOT NULL DEFAULT '' COMMENT '账号 id',
    `ad_unit` varchar(100) NOT NULL DEFAULT '' COMMENT '广告位 id',
    `ad_script` varchar(5000) NOT NULL DEFAULT '' COMMENT '广告脚本',
    `ad_html` varchar(5000) NOT NULL DEFAULT '' COMMENT '广告标签',
    `ad_hosts` varchar(5000) NOT NULL DEFAULT '' COMMENT '部署域名',
    `remark` text COMMENT '备注',
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '添加时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `un_date_ad_unit` (`channel_id`, `account_id`,`ad_unit`),
    KEY `i_ad_unit` (`ad_unit`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='渠道广告位绑定';


DROP TABLE IF EXISTS `ad_unit_data`;
CREATE TABLE `ad_unit_data` (
`id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
`module_id` int(11) NOT NULL COMMENT '模块ID',
`channel_id` varchar(64) NOT NULL COMMENT '渠道编号',
`stat_date` varchar(20) NOT NULL COMMENT '统计日期',
`source_key` varchar(64) NOT NULL DEFAULT '' COMMENT '数据源标识adsense/admanager',
`site_app` varchar(100) NOT NULL DEFAULT '' COMMENT '网站/APP',
`account_id` varchar(64) NOT NULL DEFAULT '' COMMENT '账号 id',
`ad_unit` varchar(100) NOT NULL DEFAULT '' COMMENT '广告位',
`country` varchar(50) NOT NULL DEFAULT '',
`requests` int(11) NOT NULL DEFAULT '0' COMMENT '请求数',
`matched_requests` int(11) NOT NULL DEFAULT '0' COMMENT '请求匹配数',
`clicks` int(11) NOT NULL DEFAULT '0' COMMENT '点击数',
`ctr` varchar(16) DEFAULT NULL COMMENT '点击率',
`cpc` varchar(16) DEFAULT NULL COMMENT '每次点击费用',
`coverage` varchar(16) DEFAULT NULL COMMENT '覆盖率',
`estimated_revenue` decimal(10,4) DEFAULT NULL COMMENT '预计收入',
`impressions` int(11) NOT NULL DEFAULT '0' COMMENT '广告展示次数',
`active_view_viewability` varchar(16) DEFAULT '0' COMMENT '可见展示次数百分比',
`ecpm` decimal(10,4) DEFAULT NULL,
`updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
`created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '添加时间',
PRIMARY KEY (`id`) USING BTREE,
UNIQUE KEY `un_date_ad_unit` (`stat_date`,`source_key`,`site_app`,`ad_unit`,`country`),
KEY `i_source_key` (`source_key`),
KEY `i_channel_id` (`channel_id`),
KEY `i_site_app` (`site_app`),
KEY `i_ad_unit` (`ad_unit`),
KEY `i_account_id` (`account_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='广告位统计数据';