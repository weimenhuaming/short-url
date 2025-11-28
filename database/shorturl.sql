/*
 Navicat Premium Dump SQL

 Source Server         : study
 Source Server Type    : MySQL
 Source Server Version : 80039 (8.0.39)
 Source Host           : localhost:3306
 Source Schema         : shorturl

 Target Server Type    : MySQL
 Target Server Version : 80039 (8.0.39)
 File Encoding         : 65001

 Date: 23/11/2025 11:48:51
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for url_map
-- ----------------------------
DROP TABLE IF EXISTS `url_map`;
CREATE TABLE `url_map`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `long_url` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `short_url` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `user_defined` tinyint(1) NULL DEFAULT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `expires_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uni_url_map_short_url`(`short_url` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 23 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of url_map
-- ----------------------------
INSERT INTO `url_map` VALUES (1, 'https://blog.csdn.net/nav/mobile', 'http://ShortURL.com/123456', 1, '2025-01-11 11:14:28.066', '2025-01-11 12:14:28.066');
INSERT INTO `url_map` VALUES (2, 'https://blog.csdn.net/nav/mobile', 'http://ShortURL.com/ccebdw1', 1, '2025-01-11 11:46:02.711', '2025-01-11 12:46:02.711');
INSERT INTO `url_map` VALUES (3, 'https://blog.csdn.net/nav/mobile', 'http://ShortURL.com/hahahaha', 1, '2025-01-11 11:53:27.759', '2025-01-11 12:53:27.759');
INSERT INTO `url_map` VALUES (4, 'https://blog.csdn.net/nav/mobile', 'http://ShortURL.com/hahahah', 1, '2025-01-11 11:54:49.583', '2025-01-11 12:54:49.583');
INSERT INTO `url_map` VALUES (5, 'https://blog.csdn.net/nav/mobile', 'localhost:8080/hahahah', 1, '2025-01-11 16:50:55.083', '2025-01-11 17:50:55.083');
INSERT INTO `url_map` VALUES (6, 'https://blog.csdn.net/nav/mobile', '', 1, '2025-01-11 17:09:05.573', '2025-01-11 18:09:05.573');
INSERT INTO `url_map` VALUES (7, 'https://blog.csdn.net/nav/mobile', 'testshort', 1, '2025-01-11 17:38:16.031', '2025-01-11 18:38:16.031');
INSERT INTO `url_map` VALUES (8, 'https://blog.csdn.net/nav/mobile', '0NMiwiME', 0, '2025-01-12 16:04:57.513', '2025-01-12 17:04:57.513');
INSERT INTO `url_map` VALUES (9, 'https://blog.csdn.net/nav/mobile', 'PEMWesME', 0, '2025-01-12 16:05:13.484', '2025-01-12 17:05:13.484');
INSERT INTO `url_map` VALUES (10, 'https://blog.csdn.net/nav/mobile', 'hahahaha', 1, '2025-01-12 16:05:57.773', '2025-01-12 17:05:57.773');
INSERT INTO `url_map` VALUES (11, 'https://blog.csdn.net/nav/mobile', '1h9WCxOzr', 0, '2025-01-14 18:12:26.698', '2025-01-14 19:12:26.698');
INSERT INTO `url_map` VALUES (12, 'https://blog.csdn.net/nav/mobile', 'QBNU8JIzr', 0, '2025-01-14 18:12:53.165', '2025-01-14 19:12:53.165');
INSERT INTO `url_map` VALUES (13, 'https://blog.csdn.net/nav/mobile', 'MV3Di1bzr', 0, '2025-01-14 18:14:11.913', '2025-01-14 19:14:11.913');
INSERT INTO `url_map` VALUES (14, 'https://blog.csdn.net/nav/mobile', 'shgF3Pbzr', 0, '2025-01-14 18:14:13.632', '2025-01-14 19:14:13.632');
INSERT INTO `url_map` VALUES (15, 'https://blog.csdn.net/nav/mobile', 'aUmcQQX4q', 0, '2025-01-14 18:26:26.906', '2025-01-14 19:26:26.906');
INSERT INTO `url_map` VALUES (16, 'https://blog.csdn.net/nav/mobile', 'nYQvAhFLi', 0, '2025-01-14 18:40:50.301', '2025-01-14 19:40:50.301');
INSERT INTO `url_map` VALUES (17, 'https://blog.csdn.net/good_good_xiu/article/details/115413299', '7BKueDsLi', 0, '2025-01-14 18:42:34.394', '2025-01-14 19:42:34.394');
INSERT INTO `url_map` VALUES (18, 'https://www.csdn.net/', 'phO60wrYi', 0, '2025-01-18 17:49:58.320', '2025-01-18 18:49:58.320');
INSERT INTO `url_map` VALUES (19, 'https://www.programmercarl.com/0024.%E4%B8%A4%E4%B8%A4%E4%BA%A4%E6%8D%A2%E9%93%BE%E8%A1%A8%E4%B8%AD%E7%9A%84%E8%8A%82%E7%82%B9.html#%E7%AE%97%E6%B3%95%E5%85%AC%E5%BC%80%E8%AF%BE', '3Tg33edvr', 0, '2025-01-21 18:54:57.236', '2025-01-21 19:54:57.236');
INSERT INTO `url_map` VALUES (20, 'https://www.csdn.net/', 'qQLXR2L2N', 0, '2025-01-22 13:30:27.039', '2025-01-22 14:30:27.039');
INSERT INTO `url_map` VALUES (21, 'https://www.csdn.net/', '9OzGU01xU', 0, '2025-02-04 17:31:27.837', '2025-02-04 18:31:27.837');
INSERT INTO `url_map` VALUES (22, 'https://blog.csdn.net/nav/mobile', 'hahahah', 1, '2025-07-10 18:25:13.074', '2025-07-10 19:25:13.074');

SET FOREIGN_KEY_CHECKS = 1;
