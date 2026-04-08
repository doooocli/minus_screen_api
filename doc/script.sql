-- 查询
SELECT r.dev_id,r.country_code,r.r1,r.r2,r.r3,l1.r1,l1.r2,l1.r3,DATE_FORMAT(CONVERT_TZ(FROM_UNIXTIME(r.rep_time), '+00:00', '+08:00'), '%Y-%m-%d') AS stat_date FROM report_devices r LEFT JOIN (SELECT c.code,c.r1,c.r2,c.r3 FROM sys_country c LEFT JOIN sys_area sa ON c.r1=sa.r1 AND c.r2=sa.r2 LEFT JOIN sys_continent sc ON c.r1=sc.r1 ) l1 ON r.country_code=l1.code WHERE r.country_code!='' AND r.r1=0
-- 修数
UPDATE report_devices r LEFT JOIN (SELECT c.code,c.r1,c.r2,c.r3 FROM sys_country c LEFT JOIN sys_area sa ON c.r1=sa.r1 AND c.r2=sa.r2 LEFT JOIN sys_continent sc ON c.r1=sc.r1 ) l1 ON r.country_code=l1.code SET r.r1=l1.r1,r.r2=l1.r2,r.r3=l1.r3 WHERE r.country_code!='' AND r.r1=0

-- 同步更新ip国家码
UPDATE report_devices t1
    JOIN (
    SELECT
    ip,
    ANY_VALUE(r1) AS r1,
    ANY_VALUE(r2) AS r2,
    ANY_VALUE(r3) AS r3,
    ANY_VALUE(r4) AS r4,
    ANY_VALUE(r5) AS r5
    FROM report_devices
    WHERE r1 != 0
    GROUP BY ip
    ) t2
ON t1.ip = t2.ip
    SET
        t1.r1 = t2.r1,
        t1.r2 = t2.r2,
        t1.r3 = t2.r3,
        t1.r4 = t2.r4,
        t1.r5 = t2.r5
WHERE
    t1.r1 = 0
  AND t1.r2 = 0
  AND t1.r3 = 0
  AND t1.r4 = 0
  AND t1.r5 = 0;