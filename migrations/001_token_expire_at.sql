-- Token 有效期支持：TokenModel.Api_insert / Api_find 现在读写 expire_at 字段。
-- 表前缀以 conf.ini 的 [database] 配置为准，默认空前缀即 `token`。

ALTER TABLE `token`
    ADD COLUMN `expire_at` DATETIME NULL DEFAULT NULL AFTER `token`,
    ADD INDEX `idx_token_uid_token_expire` (`uid`, `token`, `expire_at`);

-- 存量 token 没有有效期记录，统一按默认 7 天续期；如需强制重新登录，
-- 把下面的 NOW() + INTERVAL 7 DAY 改成 NOW() 即可。
UPDATE `token` SET `expire_at` = DATE_ADD(NOW(), INTERVAL 7 DAY) WHERE `expire_at` IS NULL;

ALTER TABLE `token` MODIFY COLUMN `expire_at` DATETIME NOT NULL;
