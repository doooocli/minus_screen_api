DROP TABLE IF EXISTS `report_log`;
CREATE TABLE `report_log`
(
    `id`         BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增ID',
    `event`      VARCHAR(64) NOT NULL COMMENT '事件类型',
    `raw_data`   TEXT COMMENT '内容',
    `done`       tinyint(2) NOT NULL DEFAULT 0 COMMENT '处理状态，0-否 1-是',
    `created_at` INT(11) NOT NULL DEFAULT '0',
    PRIMARY KEY (`id`),
    KEY          `module_event_idx`(`event`,`created_at`),
    KEY          `date_idx`(`created_at`)
) ENGINE=INNODB DEFAULT CHARSET=utf8mb4 COMMENT='数据日志';

DROP TABLE IF EXISTS `module_report`;
CREATE TABLE `module_report`
(
    `id`        bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
    `data_time` bigint(20) NOT NULL,
    `module_id` int(11) NOT NULL COMMENT '模块ID',
    `app_id`    varchar(64) NOT NULL COMMENT '应用ID，点击哪个应用、小程序的id',
    `click_num` int(11) NOT NULL DEFAULT 0 COMMENT '点击数',
    `req_num`   int(11) NOT NULL DEFAULT 0 COMMENT '请求数',
    PRIMARY KEY (`id`),
    UNIQUE KEY `module_time_idx`(`data_time`,`module_id`,`app_id`),
    KEY         `module_idx`(`module_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='模块与内容交互统计';


DROP TABLE IF EXISTS `user_module_report`;
CREATE TABLE `user_module_report`
(
    `id`         bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '自增ID',
    `data_time`  bigint(20) NOT NULL,
    `device_id`  varchar(64) NOT NULL comment '设备ID',
    `module_id`  int(11) NOT NULL COMMENT '模块ID',
    `app_id`     varchar(64) NOT NULL COMMENT '应用ID，点击哪个应用、小程序的id',
    `click_num`  int(11) NOT NULL DEFAULT 0 COMMENT '点击数',
    `req_num`    int(11) NOT NULL DEFAULT 0 COMMENT '请求数',
    `created_at` int(11) NOT NULL DEFAULT '0',
    PRIMARY KEY (`id`),
    UNIQUE KEY `module_device_idx`(`data_time`,`device_id`,`module_id`,`app_id`),
    KEY          `device_module_idx`(`device_id`,`module_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户使用模块统计';