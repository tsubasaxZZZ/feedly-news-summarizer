SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";
CREATE TABLE `daily_news` (
`publish_date` date
,`news_count` bigint(21)
);

CREATE TABLE `item` (
  `id` varchar(1024) CHARACTER SET utf8 NOT NULL,
  `title` text CHARACTER SET utf8 NOT NULL,
  `author` varchar(255) CHARACTER SET utf8 NOT NULL,
  `published` timestamp(6) NOT NULL,
  `crawled` timestamp(6) NOT NULL,
  `url` varchar(2048) CHARACTER SET utf8 NOT NULL,
  `content` text CHARACTER SET utf8 NOT NULL,
  `summarizedByAI` text CHARACTER SET utf8,
  `summarizedByAIShort` text CHARACTER SET utf8,
  `origin_id` bigint(20) UNSIGNED NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COLLATE=utf8_bin;
CREATE TABLE `news_view` (
`id` varchar(1024)
,`title` text
,`author` varchar(255)
,`published` timestamp(6)
,`crawled` timestamp(6)
,`url` varchar(2048)
,`content` text
,`summarizedByAI` text
,`origin_id` bigint(20) unsigned
,`origin_title` varchar(255)
);

CREATE TABLE `origin` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `title` varchar(255) CHARACTER SET utf8 NOT NULL,
  `streamId` varchar(1024) CHARACTER SET utf8 NOT NULL,
  `htmlUrl` varchar(1024) CHARACTER SET utf8 NOT NULL,
  `created_date` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COLLATE=utf8_bin;

CREATE TABLE `transaction` (
  `id` varchar(512) COLLATE utf8_bin NOT NULL,
  `item_id` varchar(512) CHARACTER SET utf8 NOT NULL,
  `updated` bigint(20) UNSIGNED NOT NULL,
  `header` json NOT NULL,
  `created_date` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COLLATE=utf8_bin;
DROP TABLE IF EXISTS `daily_news`;

CREATE ALGORITHM=UNDEFINED DEFINER=`tsunomur`@`%` SQL SECURITY DEFINER VIEW `daily_news`  AS SELECT cast(`item`.`published` as date) AS `publish_date`, count(0) AS `news_count` FROM `item` GROUP BY `publish_date` ;
DROP TABLE IF EXISTS `news_view`;

CREATE ALGORITHM=UNDEFINED DEFINER=`tsunomur`@`%` SQL SECURITY DEFINER VIEW `news_view`  AS SELECT `item`.`id` AS `id`, `item`.`title` AS `title`, `item`.`author` AS `author`, `item`.`published` AS `published`, `item`.`crawled` AS `crawled`, `item`.`url` AS `url`, `item`.`content` AS `content`, `item`.`summarizedByAI` AS `summarizedByAI`, `item`.`origin_id` AS `origin_id`, `origin`.`title` AS `origin_title` FROM (`item` join `origin` on((`item`.`origin_id` = `origin`.`id`))) ;


ALTER TABLE `item`
  ADD PRIMARY KEY (`id`),
  ADD KEY `origin_id` (`origin_id`);

ALTER TABLE `origin`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `streamId` (`streamId`) USING BTREE;

ALTER TABLE `transaction`
  ADD PRIMARY KEY (`id`,`item_id`) USING BTREE,
  ADD UNIQUE KEY `item_id` (`item_id`,`id`) USING BTREE;


ALTER TABLE `origin`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;


ALTER TABLE `item`
  ADD CONSTRAINT `item_ibfk_1` FOREIGN KEY (`origin_id`) REFERENCES `origin` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE `transaction`
  ADD CONSTRAINT `transaction_ibfk_1` FOREIGN KEY (`item_id`) REFERENCES `item` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;
COMMIT;
