DROP TABLE IF EXISTS `form_submit`;
CREATE TABLE `form_submit` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `email` varchar(200) NULL COMMENT '表单数据',
    `ua` varchar(200) NOT NULL DEFAULT '' COMMENT 'ua信息',
    `ip` varchar(50) NOT NULL DEFAULT '' COMMENT 'ip地址',
    `create_time` int(11) NOT NULL DEFAULT '0',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='表单提交';
