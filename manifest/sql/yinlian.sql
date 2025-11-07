
-- ----------------------------
-- Table structure for account_user_analytics
-- ----------------------------
DROP TABLE IF EXISTS "account_user_analytics";
CREATE TABLE "account_user_analytics" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_spend" decimal(10,2) NOT NULL DEFAULT 0.00,
  "user_refund" decimal(10,2) NOT NULL DEFAULT 0.00,
  "user_order_buy_num" int8 NOT NULL DEFAULT 0,
  "user_order_return_num" int8 NOT NULL DEFAULT 0,
  "user_product_buy_num" int8 NOT NULL DEFAULT 0,
  "user_product_return_num" int8 NOT NULL DEFAULT 0,
  "version" int8 NOT NULL DEFAULT 0,
  PRIMARY KEY ("user_id")
)
;
COMMENT ON COLUMN "account_user_analytics"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_analytics"."user_spend" IS '消费总额';
COMMENT ON COLUMN "account_user_analytics"."user_refund" IS '退款总额';
COMMENT ON COLUMN "account_user_analytics"."user_order_buy_num" IS '有效订单数量';
COMMENT ON COLUMN "account_user_analytics"."user_order_return_num" IS '退单数量';
COMMENT ON COLUMN "account_user_analytics"."user_product_buy_num" IS '购买数量';
COMMENT ON COLUMN "account_user_analytics"."user_product_return_num" IS '退货数量';
COMMENT ON COLUMN "account_user_analytics"."version" IS '版本';
COMMENT ON TABLE "account_user_analytics" IS '用户角色信息表';

-- ----------------------------
-- Table structure for account_user_base
-- ----------------------------
DROP TABLE IF EXISTS "account_user_base" cascade;
DROP SEQUENCE IF EXISTS account_user_base_user_id_seq;
CREATE SEQUENCE account_user_base_user_id_seq START WITH 10002 INCREMENT BY 1;
CREATE TABLE "account_user_base" (
  "user_id" int8 NOT NULL DEFAULT nextval('account_user_base_user_id_seq'),
  "user_account" varchar(100) NOT NULL DEFAULT '',
  "user_password" varchar(100) NOT NULL DEFAULT '',
  "user_salt" varchar(100) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "account_user_base"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_base"."user_account" IS '用户账号';
COMMENT ON COLUMN "account_user_base"."user_password" IS '用户密码';
COMMENT ON COLUMN "account_user_base"."user_salt" IS 'salt值';
COMMENT ON TABLE "account_user_base" IS '用户基本信息表';
-- ----------------------------
-- Records of account_user_base
-- ----------------------------
BEGIN;
INSERT INTO "account_user_base" ("user_id", "user_account", "user_password", "user_salt") VALUES (10001, 'admin', 'b0c729e389a08be29e987a8d28ed481b', '1hc9b271000d5bb1e3yfd4uu00y6sy90');
COMMIT;


-- ----------------------------
-- Table structure for account_user_bind_connect
-- ----------------------------
DROP TABLE IF EXISTS "account_user_bind_connect";
CREATE TABLE "account_user_bind_connect" (
  "bind_id" varchar(100) NOT NULL DEFAULT '',
  "bind_type" int4 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "bind_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "bind_nickname" varchar(50) NOT NULL DEFAULT '',
  "bind_icon" varchar(255) NOT NULL DEFAULT '',
  "bind_openid" varchar(100) NOT NULL DEFAULT '',
  "bind_unionid" varchar(100) NOT NULL DEFAULT '',
  "bind_active" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "account_user_bind_connect"."bind_id" IS '绑定标记';
COMMENT ON COLUMN "account_user_bind_connect"."bind_type" IS '绑定类型(EMUN):1-mobile;  2-email;   13-weixin公众号';
COMMENT ON COLUMN "account_user_bind_connect"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_bind_connect"."bind_time" IS '绑定时间';
COMMENT ON COLUMN "account_user_bind_connect"."bind_nickname" IS '用户名称';
COMMENT ON COLUMN "account_user_bind_connect"."bind_icon" IS '用户图标';
COMMENT ON COLUMN "account_user_bind_connect"."bind_openid" IS '访问编号';
COMMENT ON COLUMN "account_user_bind_connect"."bind_unionid" IS 'unionid';
COMMENT ON COLUMN "account_user_bind_connect"."bind_active" IS '是否激活(BOOL):0-未激活;1-激活';
COMMENT ON TABLE "account_user_bind_connect" IS '用户绑定表';

-- ----------------------------
-- Table structure for account_user_block
-- ----------------------------
DROP TABLE IF EXISTS "account_user_block";
CREATE TABLE "account_user_block" (
  "user_black_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "black_id" int8 NOT NULL DEFAULT 0,
  "user_black_time" numeric(20,0) NOT NULL DEFAULT 0,
  PRIMARY KEY ("user_black_id")
)
;
COMMENT ON COLUMN "account_user_block"."user_black_id" IS '黑名单编号';
COMMENT ON COLUMN "account_user_block"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_block"."black_id" IS '拉黑用户编号';
COMMENT ON COLUMN "account_user_block"."user_black_time" IS '拉黑时间';
COMMENT ON TABLE "account_user_block" IS '用户黑名单表';

-- ----------------------------
-- Table structure for account_user_channel
-- ----------------------------
DROP TABLE IF EXISTS "account_user_channel";
CREATE TABLE "account_user_channel" (
  "user_channel_id" SERIAL8 NOT NULL,
  "user_channel_name" varchar(500) NOT NULL DEFAULT '',
  "user_channel_prefix" varchar(20) NOT NULL DEFAULT '',
  "user_channel_enable" int4 NOT NULL DEFAULT 0,
  "user_channel_buildin"int2 NOT NULL DEFAULT 0,
  PRIMARY KEY ("user_channel_id")
)
;
COMMENT ON COLUMN "account_user_channel"."user_channel_id" IS '渠道编号';
COMMENT ON COLUMN "account_user_channel"."user_channel_name" IS '渠道名称';
COMMENT ON COLUMN "account_user_channel"."user_channel_prefix" IS '渠道前缀';
COMMENT ON COLUMN "account_user_channel"."user_channel_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "account_user_channel"."user_channel_buildin" IS '是否内置(BOOL):0-非内置;1-内置';
COMMENT ON TABLE "account_user_channel" IS '用户渠道表';

-- ----------------------------
-- Table structure for account_user_channel_code
-- ----------------------------
DROP TABLE IF EXISTS "account_user_channel_code";
CREATE TABLE "account_user_channel_code" (
  "ucc_id" SERIAL8 NOT NULL,
  "ucc_code" varchar(50) NOT NULL DEFAULT '',
  "ucc_enable" bool NOT NULL DEFAULT true,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_channel_id" int8 NOT NULL DEFAULT 0,
  "ucc_used" int4 NOT NULL DEFAULT 0,
  "ucc_use_time" int8 NOT NULL DEFAULT 0,
  "ucc_create_time" int8 NOT NULL DEFAULT 0,
  "ucc_is_unique" int4 NOT NULL DEFAULT 1,
  "ucc_use_num"int8 NOT NULL DEFAULT 0,
  PRIMARY KEY ("ucc_id")
)
;
COMMENT ON COLUMN "account_user_channel_code"."ucc_id" IS '渠道编号';
COMMENT ON COLUMN "account_user_channel_code"."ucc_code" IS '渠道名称';
COMMENT ON COLUMN "account_user_channel_code"."ucc_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "account_user_channel_code"."user_id" IS '会员编号';
COMMENT ON COLUMN "account_user_channel_code"."user_channel_id" IS '渠道编号';
COMMENT ON COLUMN "account_user_channel_code"."ucc_used" IS '是否使用(BOOL):0-未使用;1-已使用';
COMMENT ON COLUMN "account_user_channel_code"."ucc_use_time" IS '使用时间';
COMMENT ON COLUMN "account_user_channel_code"."ucc_create_time" IS '创建时间';
COMMENT ON COLUMN "account_user_channel_code"."ucc_is_unique" IS '唯一使用(BOOL):0-不限制;1-可用一次';
COMMENT ON COLUMN "account_user_channel_code"."ucc_use_num" IS '使用次数';
COMMENT ON TABLE "account_user_channel_code" IS '用户渠道邀请码表';

-- ----------------------------
-- Table structure for account_user_delivery_address
-- ----------------------------
DROP TABLE IF EXISTS "account_user_delivery_address";
CREATE TABLE "account_user_delivery_address" (
  "ud_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "ud_name" varchar(20) NOT NULL DEFAULT '',
  "ud_intl" varchar(6) NOT NULL DEFAULT '+86',
  "ud_mobile" varchar(20) NOT NULL DEFAULT '',
  "ud_telephone" varchar(30) NOT NULL DEFAULT '',
  "ud_province_id" int8 NOT NULL DEFAULT 0,
  "ud_province" varchar(10) NOT NULL DEFAULT '',
  "ud_city_id" int8 NOT NULL DEFAULT 0,
  "ud_city" varchar(10) NOT NULL DEFAULT '',
  "ud_county_id" int8 NOT NULL DEFAULT 0,
  "ud_county" varchar(50) NOT NULL DEFAULT '',
  "ud_address" varchar(255) NOT NULL DEFAULT '',
  "ud_postalcode" varchar(30) NOT NULL DEFAULT '',
  "ud_tag_name" varchar(50) NOT NULL DEFAULT '',
  "ud_longitude" float8 NOT NULL DEFAULT 0,
  "ud_latitude" float8 NOT NULL DEFAULT 0,
  "ud_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "ud_is_default" bool NOT NULL DEFAULT false,
  PRIMARY KEY ("ud_id")
)
;
COMMENT ON COLUMN "account_user_delivery_address"."ud_id" IS '地址编号';
COMMENT ON COLUMN "account_user_delivery_address"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_delivery_address"."ud_name" IS '联系人';
COMMENT ON COLUMN "account_user_delivery_address"."ud_intl" IS '国家编码';
COMMENT ON COLUMN "account_user_delivery_address"."ud_mobile" IS '手机号码';
COMMENT ON COLUMN "account_user_delivery_address"."ud_telephone" IS '联系电话';
COMMENT ON COLUMN "account_user_delivery_address"."ud_province_id" IS '省编号';
COMMENT ON COLUMN "account_user_delivery_address"."ud_province" IS '省份';
COMMENT ON COLUMN "account_user_delivery_address"."ud_city_id" IS '市编号';
COMMENT ON COLUMN "account_user_delivery_address"."ud_city" IS '市';
COMMENT ON COLUMN "account_user_delivery_address"."ud_county_id" IS '县';
COMMENT ON COLUMN "account_user_delivery_address"."ud_county" IS '县区';
COMMENT ON COLUMN "account_user_delivery_address"."ud_address" IS '详细地址';
COMMENT ON COLUMN "account_user_delivery_address"."ud_postalcode" IS '邮政编码';
COMMENT ON COLUMN "account_user_delivery_address"."ud_tag_name" IS '地址标签(ENUM):1001-家里;1002-公司';
COMMENT ON COLUMN "account_user_delivery_address"."ud_longitude" IS '经度';
COMMENT ON COLUMN "account_user_delivery_address"."ud_latitude" IS '纬读';
COMMENT ON COLUMN "account_user_delivery_address"."ud_time" IS '添加时间';
COMMENT ON COLUMN "account_user_delivery_address"."ud_is_default" IS '是否默认(BOOL):0-非默认;1-默认';
COMMENT ON TABLE "account_user_delivery_address" IS '用户地址表';

-- ----------------------------
-- Table structure for account_user_distribution
-- ----------------------------
DROP TABLE IF EXISTS "account_user_distribution";
CREATE TABLE "account_user_distribution" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_parent_id" int8 NOT NULL DEFAULT 0,
  "user_partner_id" int8 NOT NULL DEFAULT 0,
  "user_team_count" int8 NOT NULL DEFAULT 0,
  "user_province_team_id" int8 NOT NULL DEFAULT 0,
  "user_city_team_id" int8 NOT NULL DEFAULT 0,
  "user_county_team_id" int8 NOT NULL DEFAULT 0,
  "role_level_id" int4 NOT NULL DEFAULT 1001,
  "ucc_id" int8 NOT NULL DEFAULT 0,
  "activity_id" int8 NOT NULL DEFAULT 0,
  "user_time" numeric(20,0) NOT NULL DEFAULT 0,
  "user_fans_num" int8 NOT NULL DEFAULT 0,
  "user_is_sp" bool NOT NULL DEFAULT false,
  "user_is_da" int8 NOT NULL DEFAULT 0,
  "user_is_ca" int8 NOT NULL DEFAULT 0,
  "user_is_pa" int8 NOT NULL DEFAULT 0,
  "user_is_pt" bool NOT NULL DEFAULT false,
  "user_active" bool NOT NULL DEFAULT true,
  "user_voucher_ids" varchar(1024) NOT NULL DEFAULT '',
  PRIMARY KEY ("user_id")
)
;
COMMENT ON COLUMN "account_user_distribution"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_distribution"."user_parent_id" IS '上级用户编号';
COMMENT ON COLUMN "account_user_distribution"."user_partner_id" IS '所属城市合伙人';
COMMENT ON COLUMN "account_user_distribution"."user_team_count" IS '团队人数';
COMMENT ON COLUMN "account_user_distribution"."user_province_team_id" IS '所属省公司';
COMMENT ON COLUMN "account_user_distribution"."user_city_team_id" IS '所属市公司';
COMMENT ON COLUMN "account_user_distribution"."user_county_team_id" IS '所属区公司';
COMMENT ON COLUMN "account_user_distribution"."role_level_id" IS '角色等级';
COMMENT ON COLUMN "account_user_distribution"."ucc_id" IS '渠道编号';
COMMENT ON COLUMN "account_user_distribution"."activity_id" IS '活动编号';
COMMENT ON COLUMN "account_user_distribution"."user_time" IS '注册时间';
COMMENT ON COLUMN "account_user_distribution"."user_fans_num" IS '粉丝数量:冗余';
COMMENT ON COLUMN "account_user_distribution"."user_is_sp" IS '服务商(BOOL):0-否;1-是;';
COMMENT ON COLUMN "account_user_distribution"."user_is_da" IS '区代理(BOOL):0-否;1-是为区Id;';
COMMENT ON COLUMN "account_user_distribution"."user_is_ca" IS '市代理(BOOL):0-否;1-是为市Id;';
COMMENT ON COLUMN "account_user_distribution"."user_is_pa" IS '省代理(BOOL):0-否;1-是为省Id;';
COMMENT ON COLUMN "account_user_distribution"."user_is_pt" IS '城市合伙人(BOOL):0-否;1-是;';
COMMENT ON COLUMN "account_user_distribution"."user_active" IS '是否有效(BOOL):0-未生效;1-有效';
COMMENT ON COLUMN "account_user_distribution"."user_voucher_ids" IS '分销优惠券';
COMMENT ON TABLE "account_user_distribution" IS '粉丝来源关系表';

-- ----------------------------
-- Table structure for account_user_friend
-- ----------------------------
DROP TABLE IF EXISTS "account_user_friend";
CREATE TABLE "account_user_friend" (
  "user_friend_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "friend_id" int8 NOT NULL DEFAULT 0,
  "friend_note" varchar(50) NOT NULL DEFAULT '',
  "user_friend_addtime" bigint NOT NULL DEFAULT 0,
  "friend_state" int2 NOT NULL DEFAULT 1,
  "friend_invite"int2 NOT NULL DEFAULT 0,
  PRIMARY KEY ("user_friend_id")
)
;
COMMENT ON COLUMN "account_user_friend"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_friend"."friend_id" IS '好友编号';
COMMENT ON COLUMN "account_user_friend"."friend_note" IS '备注名称';
COMMENT ON COLUMN "account_user_friend"."user_friend_addtime" IS '添加时间';
COMMENT ON COLUMN "account_user_friend"."friend_state" IS '关注状态(ENUM):1-单向关注;2-双向关注';
COMMENT ON COLUMN "account_user_friend"."friend_invite" IS '邀请状态(ENUM):0-新邀请;2-处理完成后邀请';
COMMENT ON TABLE "account_user_friend" IS '用户好友关系表';

-- ----------------------------
-- Table structure for account_user_group
-- ----------------------------
DROP TABLE IF EXISTS "account_user_group";
CREATE TABLE "account_user_group" (
  "group_id" SERIAL8 NOT NULL,
  "group_name" varchar(30) NOT NULL DEFAULT '',
  "group_type" int2 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "group_num"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_group"."group_id" IS '好友组编号';
COMMENT ON COLUMN "account_user_group"."group_name" IS '组名称';
COMMENT ON COLUMN "account_user_group"."group_type" IS '群组类型(ENUM):0-临时组上限100人;  1-普通组上限300人; 2-VIP组 上限500人';
COMMENT ON COLUMN "account_user_group"."user_id" IS '管理员';
COMMENT ON COLUMN "account_user_group"."group_num" IS '数量';
COMMENT ON TABLE "account_user_group" IS '好友管理组';

-- ----------------------------
-- Table structure for account_user_group_rel
-- ----------------------------
DROP TABLE IF EXISTS "account_user_group_rel";
CREATE TABLE "account_user_group_rel" (
  "group_rel_id" SERIAL8 NOT NULL,
  "group_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_group_rel"."group_rel_id" IS '好友组编号';
COMMENT ON COLUMN "account_user_group_rel"."group_id" IS '组名称';
COMMENT ON COLUMN "account_user_group_rel"."user_id" IS '用户';
COMMENT ON TABLE "account_user_group_rel" IS '好友组关系';

-- ----------------------------
-- Table structure for account_user_history
-- ----------------------------
DROP TABLE IF EXISTS "account_user_history";
CREATE TABLE "account_user_history" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_history_password" varchar(255) NOT NULL DEFAULT '',
  "user_history_ip" varchar(255) NOT NULL DEFAULT '',
  "user_history_time" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_history"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_history"."user_history_password" IS '历史密码';
COMMENT ON COLUMN "account_user_history"."user_history_ip" IS '历史 IP';
COMMENT ON COLUMN "account_user_history"."user_history_time" IS '修改时间';
COMMENT ON TABLE "account_user_history" IS '用户密码历史信息表';

-- ----------------------------
-- Table structure for account_user_info
-- ----------------------------
DROP TABLE IF EXISTS "account_user_info";
CREATE TABLE "account_user_info" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_account" varchar(100) NOT NULL DEFAULT '',
  "user_nickname" varchar(50) NOT NULL DEFAULT '',
  "user_avatar" varchar(255) NOT NULL DEFAULT '',
  "user_state" int4 NOT NULL DEFAULT 1,
  "user_mobile" varchar(20) NOT NULL DEFAULT '',
  "user_intl" varchar(6) NOT NULL DEFAULT '+86',
  "user_gender" int2 NOT NULL DEFAULT 1,
  "user_birthday" date NOT NULL DEFAULT '2000-01-01',
  "user_email" varchar(50) NOT NULL DEFAULT '',
  "user_level_id" int4 NOT NULL DEFAULT 0,
  "user_realname" varchar(20) NOT NULL DEFAULT '',
  "user_idcard" varchar(30) NOT NULL DEFAULT '',
  "user_idcard_images" varchar(1024) NOT NULL DEFAULT '',
  "user_is_authentication" int2 NOT NULL DEFAULT 0,
  "tag_ids" varchar(512) NOT NULL DEFAULT '',
  "user_from" int4 NOT NULL DEFAULT 2310,
  "user_new" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "account_user_info"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_info"."user_account" IS '用户账号';
COMMENT ON COLUMN "account_user_info"."user_nickname" IS '用户昵称';
COMMENT ON COLUMN "account_user_info"."user_avatar" IS '用户头像';
COMMENT ON COLUMN "account_user_info"."user_state" IS '状态(ENUM):0-锁定;1-已激活;2-未激活;';
COMMENT ON COLUMN "account_user_info"."user_mobile" IS '手机号码(mobile)';
COMMENT ON COLUMN "account_user_info"."user_intl" IS '国家编码';
COMMENT ON COLUMN "account_user_info"."user_gender" IS '性别(ENUM):0-保密;1-男;  2-女;';
COMMENT ON COLUMN "account_user_info"."user_birthday" IS '生日(DATE)';
COMMENT ON COLUMN "account_user_info"."user_email" IS '用户邮箱(email)';
COMMENT ON COLUMN "account_user_info"."user_level_id" IS '等级编号';
COMMENT ON COLUMN "account_user_info"."user_realname" IS '真实姓名';
COMMENT ON COLUMN "account_user_info"."user_idcard" IS '身份证';
COMMENT ON COLUMN "account_user_info"."user_idcard_images" IS '身份证图片(DTO)';
COMMENT ON COLUMN "account_user_info"."user_is_authentication" IS '认证状态(ENUM):0-未认证;1-待审核;2-认证通过;3-认证失败';
COMMENT ON COLUMN "account_user_info"."tag_ids" IS '用户标签(DOT)';
COMMENT ON COLUMN "account_user_info"."user_from" IS '用户来源(ENUM):2310-其它;2311-pc;2312-H5;2313-APP;2314-小程序;2315-公众号';
COMMENT ON COLUMN "account_user_info"."user_new" IS '新人标识(BOOL):0-不是;1-是';
COMMENT ON TABLE "account_user_info" IS '用户详细信息表';
-- ----------------------------
-- Records of account_user_info
-- ----------------------------
BEGIN;
INSERT INTO "account_user_info" ("user_id", "user_account", "user_nickname", "user_avatar", "user_state", "user_mobile", "user_intl", "user_gender", "user_birthday", "user_email", "user_level_id", "user_realname", "user_idcard", "user_idcard_images", "user_is_authentication", "tag_ids", "user_from", "user_new") VALUES (10001, 'admin', '系统管理员', '', 1, '13388888888', '+86', 2, '2023-10-26', 'admin@yinglian.com', 1001, '颖链', '341222199310239898', '', 2, '', 2310, 'f');
COMMIT;

-- ----------------------------
-- Table structure for account_user_invoice
-- ----------------------------
DROP TABLE IF EXISTS "account_user_invoice";
CREATE TABLE "account_user_invoice" (
  "user_invoice_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "invoice_title" varchar(50) NOT NULL DEFAULT '',
  "invoice_company_code" varchar(100) NOT NULL DEFAULT '',
  "invoice_content" varchar(50) NOT NULL DEFAULT '',
  "invoice_is_company" bool NOT NULL DEFAULT true,
  "invoice_is_electronic" bool NOT NULL DEFAULT true,
  "invoice_type" int4 NOT NULL DEFAULT 0,
  "invoice_datetime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "invoice_address" varchar(255) NOT NULL DEFAULT '',
  "invoice_phone" varchar(255) NOT NULL DEFAULT '',
  "invoice_bankname" varchar(255) NOT NULL DEFAULT '',
  "invoice_bankaccount" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_mobile" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_email" varchar(255) NOT NULL DEFAULT '',
  "invoice_is_default" int2 NOT NULL DEFAULT 0,
  "invoice_contact_name" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_area" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_address" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "account_user_invoice"."user_invoice_id" IS '发票编号';
COMMENT ON COLUMN "account_user_invoice"."user_id" IS '所属用户';
COMMENT ON COLUMN "account_user_invoice"."invoice_title" IS '发票抬头';
COMMENT ON COLUMN "account_user_invoice"."invoice_company_code" IS '纳税人识别号';
COMMENT ON COLUMN "account_user_invoice"."invoice_content" IS '发票内容';
COMMENT ON COLUMN "account_user_invoice"."invoice_is_company" IS '公司开票(BOOL):0-个人;1-公司';
COMMENT ON COLUMN "account_user_invoice"."invoice_is_electronic" IS '电子发票(ENUM):0-纸质发票;1-电子发票';
COMMENT ON COLUMN "account_user_invoice"."invoice_type" IS '发票类型(ENUM):1-普通发票;2-增值税专用发票';
COMMENT ON COLUMN "account_user_invoice"."invoice_datetime" IS '添加时间';
COMMENT ON COLUMN "account_user_invoice"."invoice_address" IS '单位地址';
COMMENT ON COLUMN "account_user_invoice"."invoice_phone" IS '单位电话';
COMMENT ON COLUMN "account_user_invoice"."invoice_bankname" IS '开户银行';
COMMENT ON COLUMN "account_user_invoice"."invoice_bankaccount" IS '银行账号';
COMMENT ON COLUMN "account_user_invoice"."invoice_contact_mobile" IS '收票人手机';
COMMENT ON COLUMN "account_user_invoice"."invoice_contact_email" IS '收票人邮箱';
COMMENT ON COLUMN "account_user_invoice"."invoice_is_default" IS '是否默认';
COMMENT ON COLUMN "account_user_invoice"."invoice_contact_name" IS '收票人';
COMMENT ON COLUMN "account_user_invoice"."invoice_contact_area" IS '收票人地区';
COMMENT ON COLUMN "account_user_invoice"."invoice_contact_address" IS '收票详细地址';
COMMENT ON TABLE "account_user_invoice" IS '用户发票管理表';

-- ----------------------------
-- Table structure for account_user_level
-- ----------------------------
DROP TABLE IF EXISTS "account_user_level";
DROP SEQUENCE IF EXISTS account_user_level_user_level_id_seq;
CREATE SEQUENCE account_user_level_user_level_id_seq START WITH 1004 INCREMENT BY 1;
CREATE TABLE "account_user_level" (
  "user_level_id" int8 NOT NULL DEFAULT nextval('account_user_level_user_level_id_seq'),
  "user_level_name" varchar(50) NOT NULL DEFAULT '',
  "user_level_exp" int8 NOT NULL DEFAULT 0,
  "user_level_spend" int8 NOT NULL DEFAULT 0,
  "user_level_logo" varchar(255) NOT NULL DEFAULT '',
  "user_level_rate" int4 NOT NULL DEFAULT 0,
  "user_level_time" numeric(20,0) NOT NULL DEFAULT 0,
  "user_level_is_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "account_user_level"."user_level_id" IS '等级编号';
COMMENT ON COLUMN "account_user_level"."user_level_name" IS '等级名称';
COMMENT ON COLUMN "account_user_level"."user_level_exp" IS '升级经验值';
COMMENT ON COLUMN "account_user_level"."user_level_spend" IS '累计消费';
COMMENT ON COLUMN "account_user_level"."user_level_logo" IS '等级图标';
COMMENT ON COLUMN "account_user_level"."user_level_rate" IS '折扣率百分比';
COMMENT ON COLUMN "account_user_level"."user_level_time" IS '修改时间';
COMMENT ON COLUMN "account_user_level"."user_level_is_buildin" IS '系统内置(BOOL):0-否;1-是';
COMMENT ON TABLE "account_user_level" IS '用户等级表-平台';
-- ----------------------------
-- Records of account_user_level
-- ----------------------------
BEGIN;
INSERT INTO "account_user_level" ("user_level_id", "user_level_name", "user_level_exp", "user_level_spend", "user_level_logo", "user_level_rate", "user_level_time", "user_level_is_buildin") VALUES (1001, 'vip1', 100, 0, 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230914/a20b208b4da04b13af76d8f9703054ca.png', 100, 20230829143055, 'f'), (1002, 'vip2', 0, 2, 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230914/ddd36d38be35474691ef1dedf807dcf0.png', 95, 20230829143058, 'f'), (1003, 'vip3', 0, 3, 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230914/6bb643e537854d1ab9bd53e6f801183a.png', 90, 20230829140104, 'f');
COMMIT;

-- ----------------------------
-- Table structure for account_user_level_log
-- ----------------------------
DROP TABLE IF EXISTS "account_user_level_log";
CREATE TABLE "account_user_level_log" (
  "user_level_log_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_level_id" int4 NOT NULL DEFAULT 0,
  "user_level_pre_id" int4 NOT NULL DEFAULT 0,
  "operate_remark" varchar(50) NOT NULL DEFAULT '',
  "operate_user_id" int8 NOT NULL DEFAULT 0,
  "create_time" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_level_log"."user_level_log_id" IS '日志编号';
COMMENT ON COLUMN "account_user_level_log"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_level_log"."user_level_id" IS '当前等级ID';
COMMENT ON COLUMN "account_user_level_log"."user_level_pre_id" IS '之前等级ID';
COMMENT ON COLUMN "account_user_level_log"."operate_remark" IS '操作备注';
COMMENT ON COLUMN "account_user_level_log"."operate_user_id" IS '操作人';
COMMENT ON COLUMN "account_user_level_log"."create_time" IS '操作时间';
COMMENT ON TABLE "account_user_level_log" IS '用户等级记录表';

-- ----------------------------
-- Table structure for account_user_login
-- ----------------------------
DROP TABLE IF EXISTS "account_user_login";
CREATE TABLE "account_user_login" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_active_time" numeric(20,0) NOT NULL DEFAULT 0,
  "user_reg_ip" varchar(15) NOT NULL DEFAULT '',
  "user_reg_date" date NOT NULL DEFAULT CURRENT_DATE,
  "user_reg_time" numeric(20,0) NOT NULL DEFAULT 0,
  "user_count_login" int8 NOT NULL DEFAULT 0,
  "user_lastlogin_ip" varchar(15) NOT NULL DEFAULT '',
  "user_lastlogin_time" numeric(20,0) NOT NULL DEFAULT 0,
  "user_clientid" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "account_user_login"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_login"."user_active_time" IS '激活时间';
COMMENT ON COLUMN "account_user_login"."user_reg_ip" IS '注册IP';
COMMENT ON COLUMN "account_user_login"."user_reg_date" IS '注册日期';
COMMENT ON COLUMN "account_user_login"."user_reg_time" IS '注册时间';
COMMENT ON COLUMN "account_user_login"."user_count_login" IS '登录次数';
COMMENT ON COLUMN "account_user_login"."user_lastlogin_ip" IS '上次登录IP';
COMMENT ON COLUMN "account_user_login"."user_lastlogin_time" IS '上次登录时间';
COMMENT ON COLUMN "account_user_login"."user_clientid" IS 'APPCID(DOT)';
COMMENT ON TABLE "account_user_login" IS '用户登录信息表';

-- ----------------------------
-- Table structure for account_user_login_history
-- ----------------------------
DROP TABLE IF EXISTS "account_user_login_history";
CREATE TABLE "account_user_login_history" (
  "user_login_history_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_account" varchar(50) NOT NULL DEFAULT '',
  "user_login_ip" varchar(15) NOT NULL DEFAULT '',
  "user_login_time" numeric(20,0) NOT NULL DEFAULT 0,
  "user_login_state" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "account_user_login_history"."user_login_history_id" IS '日志编号';
COMMENT ON COLUMN "account_user_login_history"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_login_history"."user_account" IS '用户账号';
COMMENT ON COLUMN "account_user_login_history"."user_login_ip" IS '登录IP';
COMMENT ON COLUMN "account_user_login_history"."user_login_time" IS '登录时间';
COMMENT ON COLUMN "account_user_login_history"."user_login_state" IS '登录状态(BOOL):0-登录失败;1-登录成功';
COMMENT ON TABLE "account_user_login_history" IS '用户登录信息表';

-- ----------------------------
-- Table structure for account_user_message
-- ----------------------------
DROP TABLE IF EXISTS "account_user_message";
CREATE TABLE "account_user_message" (
  "message_id" SERIAL8 NOT NULL,
  "message_parent_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 1,
  "user_nickname" varchar(50) NOT NULL DEFAULT '',
  "message_kind" int4 NOT NULL DEFAULT 1,
  "user_other_id" int8 NOT NULL DEFAULT 0,
  "user_other_nickname" varchar(50) NOT NULL DEFAULT '',
  "message_title" varchar(50) NOT NULL DEFAULT '',
  "message_content" varchar(1024) NOT NULL DEFAULT '',
  "message_time" numeric(20,0) NOT NULL DEFAULT 0,
  "message_is_read" bool NOT NULL DEFAULT false,
  "message_is_delete" bool NOT NULL DEFAULT false,
  "message_type" int4 NOT NULL DEFAULT 2,
  "message_cat" varchar(255) NOT NULL DEFAULT 'text',
  "message_data_type" int4 NOT NULL DEFAULT 0,
  "message_data_id" varchar(50) NOT NULL DEFAULT '',
  "message_length" int4 NOT NULL DEFAULT 0,
  "message_w" int8 NOT NULL DEFAULT 0,
  "message_h"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_message"."message_id" IS '消息编号';
COMMENT ON COLUMN "account_user_message"."message_parent_id" IS '上级编号';
COMMENT ON COLUMN "account_user_message"."user_id" IS '所属用户:发送者或者接收者，如果message_kind=1则为当前用户发送的消息。';
COMMENT ON COLUMN "account_user_message"."user_nickname" IS '用户昵称';
COMMENT ON COLUMN "account_user_message"."message_kind" IS '消息种类(ENUM):1-发送消息;2-接收消息';
COMMENT ON COLUMN "account_user_message"."user_other_id" IS '相关用户:发送者或者接收者';
COMMENT ON COLUMN "account_user_message"."user_other_nickname" IS '相关昵称:发送者或者接收者';
COMMENT ON COLUMN "account_user_message"."message_title" IS '消息标题';
COMMENT ON COLUMN "account_user_message"."message_content" IS '消息内容';
COMMENT ON COLUMN "account_user_message"."message_time" IS '发送时间';
COMMENT ON COLUMN "account_user_message"."message_is_read" IS '是否读取(BOOL):0-未读;1-已读';
COMMENT ON COLUMN "account_user_message"."message_is_delete" IS '是否删除(BOOL):0-正常状态;1-删除状态';
COMMENT ON COLUMN "account_user_message"."message_type" IS '消息类型(ENUM):1-系统消息;2-用户消息';
COMMENT ON COLUMN "account_user_message"."message_cat" IS '消息类型(ENUM):text-文本消息;img-图片消息;video-视频消息;file:文件;location:位置;redpack:红包';
COMMENT ON COLUMN "account_user_message"."message_data_type" IS '消息分类(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息';
COMMENT ON COLUMN "account_user_message"."message_data_id" IS '消息数据:商品编号|订单编号';
COMMENT ON COLUMN "account_user_message"."message_length" IS '消息长度';
COMMENT ON COLUMN "account_user_message"."message_w" IS '图片宽度';
COMMENT ON COLUMN "account_user_message"."message_h" IS '图片高度';
COMMENT ON TABLE "account_user_message" IS '短消息-聊天记录';

-- ----------------------------
-- Table structure for account_user_sns
-- ----------------------------
DROP TABLE IF EXISTS "account_user_sns";
CREATE TABLE "account_user_sns" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_blog" int8 NOT NULL DEFAULT 0,
  "user_friend" int8 NOT NULL DEFAULT 0,
  "user_fans" int8 NOT NULL DEFAULT 0,
  "user_growth" int8 NOT NULL DEFAULT 0,
  "user_report" bool NOT NULL DEFAULT true,
  "user_buy" bool NOT NULL DEFAULT true,
  "user_comment" bool NOT NULL DEFAULT true,
  "user_fans_store" int8 NOT NULL DEFAULT 0,
  "user_story" int8 NOT NULL DEFAULT 0,
  "user_story_comment" int8 NOT NULL DEFAULT 0,
  "user_favorites_store" int8 NOT NULL DEFAULT 0,
  "user_favorites_item" int8 NOT NULL DEFAULT 0,
  "user_favorites_brand" int8 NOT NULL DEFAULT 0,
  "user_story_collection" int8 NOT NULL DEFAULT 0,
  "user_story_like" int8 NOT NULL DEFAULT 0,
  "user_story_forward" int8 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_sns"."user_id" IS '用户编号';
COMMENT ON COLUMN "account_user_sns"."user_blog" IS '微博数量';
COMMENT ON COLUMN "account_user_sns"."user_friend" IS '好友数量';
COMMENT ON COLUMN "account_user_sns"."user_fans" IS '粉丝数量';
COMMENT ON COLUMN "account_user_sns"."user_growth" IS '成长值';
COMMENT ON COLUMN "account_user_sns"."user_report" IS '是否可以举报(BOOL):0-不可以;1-可以';
COMMENT ON COLUMN "account_user_sns"."user_buy" IS '是否可以购买商品(BOOL):0-不可以;1-可以';
COMMENT ON COLUMN "account_user_sns"."user_comment" IS '是否允许发表言论(BOOL):0-不可以;1-可以';
COMMENT ON COLUMN "account_user_sns"."user_fans_store" IS '推广店铺数量';
COMMENT ON COLUMN "account_user_sns"."user_story" IS '帖子数量';
COMMENT ON COLUMN "account_user_sns"."user_story_comment" IS '评论数量';
COMMENT ON COLUMN "account_user_sns"."user_favorites_store" IS '收藏店铺';
COMMENT ON COLUMN "account_user_sns"."user_favorites_item" IS '收藏商品';
COMMENT ON COLUMN "account_user_sns"."user_favorites_brand" IS '收藏品牌';
COMMENT ON COLUMN "account_user_sns"."user_story_collection" IS '收藏帖子';
COMMENT ON COLUMN "account_user_sns"."user_story_like" IS '帖子点赞';
COMMENT ON COLUMN "account_user_sns"."user_story_forward" IS '帖子转发';
COMMENT ON COLUMN "account_user_sns"."version" IS '乐观锁';
COMMENT ON TABLE "account_user_sns" IS '用户SNS信息表';

-- ----------------------------
-- Table structure for account_user_tag_base
-- ----------------------------
DROP TABLE IF EXISTS "account_user_tag_base";
DROP SEQUENCE IF EXISTS account_user_tag_base_tag_id_seq;
CREATE SEQUENCE account_user_tag_base_tag_id_seq START WITH 45 INCREMENT BY 1;
CREATE TABLE "account_user_tag_base" (
  "tag_id" int8 NOT NULL DEFAULT nextval('account_user_tag_base_tag_id_seq'),
  "tag_title" varchar(50) NOT NULL DEFAULT '',
  "tag_group_id" int8 NOT NULL DEFAULT 0,
  "tag_sort" int4 NOT NULL DEFAULT 255,
  "tag_enable" bool NOT NULL DEFAULT false,
  "tag_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "account_user_tag_base"."tag_id" IS '标签编码';
COMMENT ON COLUMN "account_user_tag_base"."tag_title" IS '标签标题';
COMMENT ON COLUMN "account_user_tag_base"."tag_group_id" IS '所属分类';
COMMENT ON COLUMN "account_user_tag_base"."tag_sort" IS '配置排序:从小到大';
COMMENT ON COLUMN "account_user_tag_base"."tag_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "account_user_tag_base"."tag_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON TABLE "account_user_tag_base" IS '用户标签表';
-- ----------------------------
-- Records of account_user_tag_base
-- ----------------------------
BEGIN;
INSERT INTO "account_user_tag_base" ("tag_id", "tag_title", "tag_group_id", "tag_sort", "tag_enable", "tag_buildin") VALUES (31, '新客户', 22, 10, 'f', 'f'), (32, '重点客户', 22, 20, 'f', 'f'), (33, '内部员工', 22, 50, 'f', 'f'), (34, '待召回', 22, 255, 'f', 'f'), (35, '华东', 23, 255, 'f', 'f'), (36, '华中', 23, 255, 'f', 'f'), (37, '华南', 23, 255, 'f', 'f'), (38, '华北', 23, 255, 'f', 'f'), (39, '电子数码', 24, 255, 'f', 'f'), (40, '美妆达人', 24, 255, 'f', 'f'), (42, '大客户', 22, 1, 'f', 'f'), (44, '不活跃用户', 22, 0, 'f', 'f');
COMMIT;

-- ----------------------------
-- Table structure for account_user_tag_group
-- ----------------------------
DROP TABLE IF EXISTS "account_user_tag_group";
DROP SEQUENCE IF EXISTS account_user_tag_group_tag_group_id_seq;
CREATE SEQUENCE account_user_tag_group_tag_group_id_seq START WITH 25 INCREMENT BY 1;
CREATE TABLE "account_user_tag_group" (
  "tag_group_id" int8 NOT NULL DEFAULT nextval('account_user_tag_group_tag_group_id_seq'),
  "tag_group_name" varchar(30) NOT NULL DEFAULT '',
  "tag_group_sort" int4 NOT NULL DEFAULT 255,
  "tag_group_enable" bool NOT NULL DEFAULT true,
  "tag_group_buildin" bool NOT NULL DEFAULT false,
  "update_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "create_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "account_user_tag_group"."tag_group_id" IS '分组编号';
COMMENT ON COLUMN "account_user_tag_group"."tag_group_name" IS '分组名称';
COMMENT ON COLUMN "account_user_tag_group"."tag_group_sort" IS '分组排序:从小到大';
COMMENT ON COLUMN "account_user_tag_group"."tag_group_enable" IS '是否有效(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "account_user_tag_group"."tag_group_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON COLUMN "account_user_tag_group"."update_time" IS '更新时间';
COMMENT ON COLUMN "account_user_tag_group"."create_time" IS '添加时间';
COMMENT ON TABLE "account_user_tag_group" IS '标签分组表';
-- ----------------------------
-- Records of account_user_tag_group
-- ----------------------------
BEGIN;
INSERT INTO "account_user_tag_group" ("tag_group_id", "tag_group_name", "tag_group_sort", "tag_group_enable", "tag_group_buildin", "update_time", "create_time") VALUES (22, '客户级别', 10, 'f', 'f', '2024-01-01 00:00:00', '2024-01-01 00:00:00'), (23, '客户地区', 20, 'f', 'f', '2024-01-01 00:00:00', '2024-01-01 00:00:00'), (24, '购买类型', 30, 'f', 'f', '2024-01-01 00:00:00', '2024-01-01 00:00:00');
COMMIT;

-- ----------------------------
-- Table structure for account_user_zone
-- ----------------------------
DROP TABLE IF EXISTS "account_user_zone";
CREATE TABLE "account_user_zone" (
  "zone_id" SERIAL8 NOT NULL,
  "zone_name" varchar(30) NOT NULL DEFAULT '',
  "zone_type" int2 NOT NULL DEFAULT 0,
  "zone_permission" int2 NOT NULL DEFAULT 0,
  "zone_declared" varchar(50) NOT NULL DEFAULT '',
  "user_id" int8 NOT NULL DEFAULT 0,
  "zone_bind_id" varchar(32) NOT NULL DEFAULT '',
  "zone_user_num"int8 NOT NULL DEFAULT 2
)
;
COMMENT ON COLUMN "account_user_zone"."zone_id" IS '好友组编号';
COMMENT ON COLUMN "account_user_zone"."zone_name" IS '群组名称';
COMMENT ON COLUMN "account_user_zone"."zone_type" IS '群组类型(ENUM):0-临时组上限100人;  1-普通组上限300人; 2-VIP组 上限500人';
COMMENT ON COLUMN "account_user_zone"."zone_permission" IS '申请加入模式(ENUM): 0-默认直接加入; 1-需要身份验证; 2-私有群组';
COMMENT ON COLUMN "account_user_zone"."zone_declared" IS '群组公告';
COMMENT ON COLUMN "account_user_zone"."user_id" IS '管理员';
COMMENT ON COLUMN "account_user_zone"."zone_bind_id" IS '第三方群组编号';
COMMENT ON COLUMN "account_user_zone"."zone_user_num" IS '人数';
COMMENT ON TABLE "account_user_zone" IS '群组';

-- ----------------------------
-- Table structure for account_user_zone_message
-- ----------------------------
DROP TABLE IF EXISTS "account_user_zone_message";
CREATE TABLE "account_user_zone_message" (
  "zone_message_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "zone_id" int8 NOT NULL DEFAULT 0,
  "zone_message_content" varchar(255) NOT NULL DEFAULT '',
  "zone_message_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "zone_message_is_delete" int2 NOT NULL DEFAULT 0,
  "zone_message_type"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_zone_message"."zone_message_id" IS '短消息索引编号';
COMMENT ON COLUMN "account_user_zone_message"."user_id" IS '发送用户';
COMMENT ON COLUMN "account_user_zone_message"."zone_id" IS '群组编号';
COMMENT ON COLUMN "account_user_zone_message"."zone_message_content" IS '短消息内容';
COMMENT ON COLUMN "account_user_zone_message"."zone_message_time" IS '短消息发送时间';
COMMENT ON COLUMN "account_user_zone_message"."zone_message_is_delete" IS '短消息状态(BOOL):0-正常状态;1-删除状态';
COMMENT ON COLUMN "account_user_zone_message"."zone_message_type" IS '消息类型(ENUM):1-系统消息;2-用户消息;3-私信';
COMMENT ON TABLE "account_user_zone_message" IS '群组消息-聊天记录';

-- ----------------------------
-- Table structure for account_user_zone_rel
-- ----------------------------
DROP TABLE IF EXISTS "account_user_zone_rel";
CREATE TABLE "account_user_zone_rel" (
  "zone_rel_id" SERIAL8 NOT NULL,
  "zone_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "zone_rel_permission"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "account_user_zone_rel"."zone_rel_id" IS '关系编号';
COMMENT ON COLUMN "account_user_zone_rel"."zone_id" IS '群组编号';
COMMENT ON COLUMN "account_user_zone_rel"."user_id" IS '用户';
COMMENT ON COLUMN "account_user_zone_rel"."zone_rel_permission" IS '申请加入模式(ENUM): 0-加入; 1-待验证;';
COMMENT ON TABLE "account_user_zone_rel" IS '群组用户关系表';

-- ----------------------------
-- Table structure for admin_menu_base
-- ----------------------------
DROP TABLE IF EXISTS "admin_menu_base";
DROP SEQUENCE IF EXISTS admin_menu_base_menu_id_seq;
CREATE SEQUENCE admin_menu_base_menu_id_seq START WITH 5355 INCREMENT BY 1;
CREATE TABLE "admin_menu_base" (
  "menu_id" int8 NOT NULL DEFAULT nextval('admin_menu_base_menu_id_seq'),
  "menu_parent_id" int8 NOT NULL DEFAULT 0,
  "menu_title" varchar(20) NOT NULL DEFAULT '',
  "menu_url" varchar(100) NOT NULL DEFAULT '',
  "menu_name" varchar(50) NOT NULL DEFAULT '',
  "menu_path" varchar(150) NOT NULL DEFAULT '',
  "menu_component" varchar(50) NOT NULL DEFAULT 'Layout',
  "menu_redirect" varchar(50) NOT NULL DEFAULT '',
  "menu_close" bool NOT NULL DEFAULT true,
  "menu_hidden" bool NOT NULL DEFAULT false,
  "menu_enable" bool NOT NULL DEFAULT true,
  "menu_class" varchar(255) NOT NULL DEFAULT '',
  "menu_icon" varchar(30) NOT NULL DEFAULT '',
  "menu_dot" bool NOT NULL DEFAULT false,
  "menu_bubble" varchar(255) NOT NULL DEFAULT '',
  "menu_sort" int2 NOT NULL DEFAULT 50,
  "menu_type" int2 NOT NULL DEFAULT 1,
  "menu_note" varchar(5000) NOT NULL DEFAULT '',
  "menu_func" varchar(255) NOT NULL DEFAULT '',
  "menu_role" int2 NOT NULL DEFAULT 1,
  "menu_param" varchar(250) NOT NULL DEFAULT '',
  "menu_permission" varchar(150) NOT NULL DEFAULT '',
  "menu_buildin" bool NOT NULL DEFAULT false,
  "menu_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "admin_menu_base"."menu_id" IS '菜单编号';
COMMENT ON COLUMN "admin_menu_base"."menu_parent_id" IS '菜单父编号';
COMMENT ON COLUMN "admin_menu_base"."menu_title" IS '菜单名称';
COMMENT ON COLUMN "admin_menu_base"."menu_url" IS '页面网址';
COMMENT ON COLUMN "admin_menu_base"."menu_name" IS '组件名称';
COMMENT ON COLUMN "admin_menu_base"."menu_path" IS '组件路由';
COMMENT ON COLUMN "admin_menu_base"."menu_component" IS '组件路径';
COMMENT ON COLUMN "admin_menu_base"."menu_redirect" IS '重定向';
COMMENT ON COLUMN "admin_menu_base"."menu_close" IS '允许关闭(BOOL):0-禁止;1-允许';
COMMENT ON COLUMN "admin_menu_base"."menu_hidden" IS '是否隐藏(BOOL):0-展示;1-隐藏';
COMMENT ON COLUMN "admin_menu_base"."menu_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "admin_menu_base"."menu_class" IS '样式class';
COMMENT ON COLUMN "admin_menu_base"."menu_icon" IS '图标设置';
COMMENT ON COLUMN "admin_menu_base"."menu_dot" IS '是否红点(BOOL):0-隐藏;1-显示';
COMMENT ON COLUMN "admin_menu_base"."menu_bubble" IS '菜单标签';
COMMENT ON COLUMN "admin_menu_base"."menu_sort" IS '菜单排序';
COMMENT ON COLUMN "admin_menu_base"."menu_type" IS '菜单类型(LIST):0-按钮;1-菜单';
COMMENT ON COLUMN "admin_menu_base"."menu_note" IS '备注';
COMMENT ON COLUMN "admin_menu_base"."menu_func" IS '功能开启:设置config_key';
COMMENT ON COLUMN "admin_menu_base"."menu_role" IS '角色类型(LIST):1-平台;2-商户;3-门店';
COMMENT ON COLUMN "admin_menu_base"."menu_param" IS 'url参数';
COMMENT ON COLUMN "admin_menu_base"."menu_permission" IS '权限标识:后端地址';
COMMENT ON COLUMN "admin_menu_base"."menu_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON COLUMN "admin_menu_base"."menu_time" IS '最后更新时间';
COMMENT ON TABLE "admin_menu_base" IS '系统菜单表';
-- ----------------------------
-- Records of admin_menu_base
-- ----------------------------
BEGIN;
INSERT INTO "admin_menu_base" ("menu_id", "menu_parent_id", "menu_title", "menu_url", "menu_name", "menu_path", "menu_component", "menu_redirect", "menu_close", "menu_hidden", "menu_enable", "menu_class", "menu_icon", "menu_dot", "menu_bubble", "menu_sort", "menu_type", "menu_note", "menu_func", "menu_role", "menu_param", "menu_permission", "menu_buildin", "menu_time") VALUES (1, 0, '运营统计', '', 'Root', '/', 'Layout', '', 't', 'f', 't', '', 'home-3-line', 'f', '12', 1, 1, '', '', 1, '', '/manage/analytics/index/list', 'f', '2023-12-07 17:45:41'), (2, 0, '系统管理', '', 'SysSetting', '/sys', 'Layout', '', 't', 'f', 't', '', 'settings-line', 'f', '', 20, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (101, 1, '运营首页', '', 'Index', '/index', '@/views/index/index', '', 't', 'f', 't', '', 'dashboard-line', 'f', '', 1, 1, '', '', 1, '', '/manage/analytics/index/list', 'f', '2023-12-07 17:45:41'), (310, 0, '商城设置', '', 'StoreSetting', '/settings', 'Layout', '', 't', 'f', 't', '', 'settings-4-line', 'f', '', 19, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (360, 310, '站点设置', '', 'Site', '/site/1001', '@/views/sys/config/site', '', 't', 'f', 't', '', 'settings-4-line', 'f', '', 1, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-12-07 17:45:41'), (4013, 2, '字典管理', '', 'Dict', '/dict', '@/views/sys/dict/index', '', 't', 'f', 't', '', 'article-line', 'f', '', 2, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4023, 2, '素材窗口', '', 'MaterialGalleryDialog', '/md', '@/views/sys/gallery/dialog', '', 't', 'f', 't', '', 'gallery-line', 'f', '', 249, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4029, 0, '用户管理', '', 'MenberManager', '/member', 'Layout', '', 't', 'f', 't', '', 'account-circle-line', 'f', '', 6, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4030, 4029, '用户管理', '', 'UserInfo', '/userInfo', '@/views/account/userInfo/index', '', 't', 'f', 't', '', 'user-3-line', 'f', '', 0, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4031, 4029, '会员等级', '', 'UserLevel', '/userLevel', '@/views/account/userLevel/index', '', 't', 'f', 't', '', 'vip-diamond-line', 'f', '', 0, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4033, 4052, '积分记录', '', 'userPointsHistory', '/userPointsHistory', '@/views/pay/userPointsHistory/index', '', 't', 'f', 't', '', 'gift-2-line', 'f', '', 0, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4039, 0, '订单管理', '', 'OrderManager', '/order', 'Layout', '', 't', 'f', 't', '', 'list-unordered', 'f', '', 4, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4040, 4043, '商品问答', '', 'productAskBase', '/productAskBase', '@/views/pt/productAskBase/index', '', 't', 'f', 't', '', 'customer-service-2-fill', 'f', '', 99, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4041, 4039, '在线订单', '', 'orderBase', '/orderBase', '@/views/trade/orderBase/index', '', 't', 'f', 't', '', 'list-unordered', 'f', '', 1, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4042, 4052, '发票管理', '', 'orderInvoice', '/orderInvoice', '@/views/trade/orderInvoice/index', '', 't', 'f', 't', '', 'ticket-2-line', 'f', '', 0, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4043, 0, '商品管理', '', 'PtManager', '/pt', 'Layout', '', 't', 'f', 't', '', 'product-hunt-line', 'f', '', 3, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4047, 4043, '商品评价', '', 'productComment', '/productComment', '@/views/pt/productComment/index', '', 't', 'f', 't', '', 'kakao-talk-line', 'f', '', 90, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4048, 0, '店铺管理', '', 'StoreManager', '/store', 'Layout', '', 't', 'f', 't', '', 'store-2-line', 'f', '', 5, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4049, 4048, '发货地址', '', 'storeShippingAddress', '/storeShippingAddress', '@/views/shop/storeShippingAddress/index', '', 't', 'f', 't', '', 'pin-distance-line', 'f', '', 30, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4051, 0, '营销管理', '', 'MarketingActivities', '/market', 'Layout', '', 't', 'f', 't', '', 'broadcast-line', 'f', '', 8, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4052, 0, '财务管理', '', 'FinanceManager', '/finance', 'Layout', '', 't', 'f', 't', '', 'secure-payment-line', 'f', '', 10, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4053, 0, '报表管理', '', 'ReportsManager', '/reports', 'Layout', '', 't', 'f', 't', '', 'bar-chart-box-line', 'f', '', 12, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4056, 4048, '物流工具', '', 'storeTransportType', '/storeTransportType', '@/views/shop/storeTransportType/index', '', 't', 'f', 't', '', 'tools-fill', 'f', '', 50, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4057, 4361, '手机装修', '', 'DiyMobile', '/diy-mobile', '@/views/sys/page/mobile', '', 't', 'f', 't', '', 'brush-2-line', 'f', '', 20, 1, '', '', 1, '', '/manage/sys/pageBase/list', 'f', '2023-12-07 17:45:41'), (4058, 0, '资讯管理', '', 'CmsManager', '/cms', 'Layout', '', 't', 'f', 't', '', 'newspaper-line', 'f', '', 18, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4059, 4058, '文章分类', '', 'articleCategory', '/articleCategory', '@/views/cms/articleCategory/index', '', 't', 'f', 't', '', 'bar-chart-horizontal-line', 'f', '', 0, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4062, 1, '用户统计', '', 'AnalyticsUser', '/analytics/user', '@/views/analytics/user', '', 't', 'f', 't', '', 'user-search-line', 'f', '', 20, 1, '', '', 1, '', '/manage/analytics/index/list', 'f', '2023-12-07 17:45:41'), (4065, 4030, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/account/userInfo/list', 'f', '2023-12-07 17:45:41'), (4066, 4030, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/account/userInfo/add', 'f', '2023-12-07 17:45:41'), (4067, 4030, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/account/userInfo/edit', 'f', '2023-12-07 17:45:41'), (4068, 4030, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/account/userInfo/remove', 'f', '2023-12-07 17:45:41'), (4070, 4030, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/account/userInfo/editState', 'f', '2023-12-07 17:45:41'), (4072, 4031, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/account/userLevel/list', 'f', '2023-12-07 17:45:41'), (4073, 4031, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/account/userLevel/add', 'f', '2023-12-07 17:45:41'), (4074, 4031, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/account/userLevel/edit', 'f', '2023-12-07 17:45:41'), (4075, 4031, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/account/userLevel/remove', 'f', '2023-12-07 17:45:41'), (4095, 2, '角色管理', '', 'UserRole', '/userRole', '@/views/admin/userRole/index', '', 't', 'f', 't', '', 'user-3-line', 'f', '', 90, 1, '', '', 1, '', '/manage/admin/userRole/list', 'f', '2023-12-07 17:45:41'), (4096, 4095, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/admin/userRole/list', 'f', '2023-12-07 17:45:41'), (4097, 4095, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/admin/userRole/add', 'f', '2023-12-07 17:45:41'), (4098, 4095, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/admin/userRole/edit', 'f', '2023-12-07 17:45:41'), (4099, 4095, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/admin/userRole/remove', 'f', '2023-12-07 17:45:41'), (4109, 4013, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/dict/list', 'f', '2023-12-07 17:45:41'), (4110, 4013, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/dict/add', 'f', '2023-12-07 17:45:41'), (4111, 4013, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/dict/edit', 'f', '2023-12-07 17:45:41'), (4112, 4013, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/dict/remove', 'f', '2023-12-07 17:45:41'), (4117, 4013, '查询项目', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/dict/listItem', 'f', '2023-12-07 17:45:41'), (4118, 4013, '添加项目', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/dict/addItem', 'f', '2023-12-07 17:45:41'), (4119, 4013, '修改项目', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/dict/editItem', 'f', '2023-12-07 17:45:41'), (4120, 4013, '删除项目', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/dict/removeItem', 'f', '2023-12-07 17:45:41'), (4126, 4043, '商品分类', '', 'ProductCategory', '/productCategory', '@/views/pt/productCategory/index', '', 't', 'f', 't', '', 'list-check-2', 'f', '', 20, 1, '', '', 1, '', '/manage/pt/productCategory/list', 'f', '2023-12-07 17:45:41'), (4127, 4126, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pt/productCategory/list', 'f', '2023-12-07 17:45:41'), (4128, 4126, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/pt/productCategory/add', 'f', '2023-12-07 17:45:41'), (4129, 4126, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/pt/productCategory/edit', 'f', '2023-12-07 17:45:41'), (4130, 4126, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/pt/productCategory/remove', 'f', '2023-12-07 17:45:41'), (4132, 4126, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/pt/productCategory/editState', 'f', '2023-12-07 17:45:41'), (4134, 4043, ' 商品类型	', '', 'ProductType', '/productType', '@/views/pt/productType/index', '', 't', 'f', 't', '', 'list-check', 'f', '', 30, 1, '', '', 1, '', '/manage/pt/productType/list', 'f', '2023-12-07 17:45:41'), (4135, 4134, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pt/productType/list', 'f', '2023-12-07 17:45:41'), (4136, 4134, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/pt/productType/add', 'f', '2023-12-07 17:45:41'), (4137, 4134, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/pt/productType/edit', 'f', '2023-12-07 17:45:41'), (4138, 4134, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/pt/productType/remove', 'f', '2023-12-07 17:45:41'), (4142, 4043, '商品品牌', '', 'ProductBrand', '/productBrand', '@/views/pt/productBrand/index', '', 't', 'f', 't', '', 'menu-line', 'f', '', 50, 1, '', '', 1, '', '/manage/pt/productBrand/list', 'f', '2023-12-07 17:45:41'), (4143, 4142, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pt/productBrand/list', 'f', '2023-12-07 17:45:41'), (4144, 4142, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/pt/productBrand/add', 'f', '2023-12-07 17:45:41'), (4145, 4142, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/pt/productBrand/edit', 'f', '2023-12-07 17:45:41'), (4146, 4142, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/pt/productBrand/remove', 'f', '2023-12-07 17:45:41'), (4148, 4142, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/pt/productBrand/editState', 'f', '2023-12-07 17:45:41'), (4150, 4043, '标签管理', '', 'ProductTag', '/productTag', '@/views/pt/productTag/index', '', 't', 'f', 't', '', 'hashtag', 'f', '', 60, 1, '', '', 1, '', '/manage/pt/productTag/list', 'f', '2023-12-07 17:45:41'), (4151, 4150, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pt/productTag/list', 'f', '2023-12-07 17:45:41'), (4152, 4150, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/pt/productTag/add', 'f', '2023-12-07 17:45:41'), (4153, 4150, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/pt/productTag/edit', 'f', '2023-12-07 17:45:41'), (4154, 4150, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/pt/productTag/remove', 'f', '2023-12-07 17:45:41'), (4158, 4043, '商品列表', '', 'ProductBase', '/productBase', '@/views/pt/productBase/index', '', 't', 'f', 't', '', 'shopping-basket-line', 'f', '', 10, 1, '', '', 1, '', '/manage/pt/productBase/list', 'f', '2023-12-07 17:45:41'), (4159, 4158, '查询', '', '', '/productBase', 'Layout', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pt/productBase/list', 'f', '2023-12-07 17:45:41'), (4161, 4158, '增改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/pt/productBase/edit', 'f', '2023-12-07 17:45:41'), (4162, 4158, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/pt/productBase/remove', 'f', '2023-12-07 17:45:41'), (4166, 4043, '规格管理', '', 'ProductSpec', '/productSpec', '@/views/pt/productSpec/index', '', 't', 'f', 't', '', 'grid-line', 'f', '', 50, 1, '', '', 1, '', '/manage/pt/productSpec/list', 'f', '2023-12-07 17:45:41'), (4167, 4166, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pt/productSpec/list', 'f', '2023-12-07 17:45:41'), (4168, 4166, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/pt/productSpec/add', 'f', '2023-12-07 17:45:41'), (4169, 4166, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/pt/productSpec/edit', 'f', '2023-12-07 17:45:41'), (4170, 4166, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/pt/productSpec/remove', 'f', '2023-12-07 17:45:41'), (4172, 4166, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/pt/productSpec/editState', 'f', '2023-12-07 17:45:41'), (4174, 4043, '添加商品', '', 'SelectCategory', '/add', '@/views/pt/productBase/add', '', 't', 'f', 't', '', 'add-box-line', 'f', '', 0, 1, '', '', 1, '', '/manage/pt/productBase/add', 'f', '2023-12-07 17:45:41'), (4175, 4058, '文章管理', '', 'ArticleBase', '/articleBase', '@/views/cms/articleBase/index', '', 't', 'f', 't', '', 'article-line', 'f', '', 20, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4176, 4058, '标签管理', '', 'ArticleTag', '/articleTag', '@/views/cms/articleTag/index', '', 't', 'f', 't', '', 'hashtag', 'f', '', 40, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4177, 4058, '文章评论', '', 'ArticleComment', '/articleComment', '@/views/cms/articleComment/index', '', 't', 'f', 't', '', 'message-fill', 'f', '', 50, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4178, 4052, '支付会员', '', 'userResource', '/userResource', '@/views/pay/userResource/index', '', 't', 'f', 't', '', 'account-circle-line', 'f', '', 50, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4180, 4059, '添加', '', '', '/articleCategory', 'Layout', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/cms/articleCategory/add', 'f', '2023-12-07 17:45:41'), (4181, 4059, '修改', '', '', '/articleCategory', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/cms/articleCategory/edit', 'f', '2023-12-07 17:45:41'), (4182, 4059, '删除', '', '', '/articleCategory', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/cms/articleCategory/remove', 'f', '2023-12-07 17:45:41'), (4186, 4177, '添加', '', '', '/articleComment', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/cms/articleComment/add', 'f', '2023-12-07 17:45:41'), (4187, 4177, '修改', '', '', '/articleComment', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/cms/articleComment/edit', 'f', '2023-12-07 17:45:41'), (4190, 4049, '编辑', '', '', '/storeShippingAddress', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/shop/storeShippingAddress/edit', 'f', '2023-12-07 17:45:41'), (4191, 4049, '删除', '', '', '/storeShippingAddress', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/shop/storeShippingAddress/remove', 'f', '2023-12-07 17:45:41'), (4192, 4178, '列表', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/pay/userResource/list', 'f', '2023-12-07 17:45:41'), (4194, 4178, '编辑', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/pay/userResource/edit', 'f', '2023-12-07 17:45:41'), (4196, 4177, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/cms/articleComment/list', 'f', '2023-12-07 17:45:41'), (4197, 4177, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/cms/articleComment/remove', 'f', '2023-12-07 17:45:41'), (4199, 4177, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/cms/articleComment/editState', 'f', '2023-12-07 17:45:41'), (4200, 4177, '批量删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 30, 0, '', '', 1, '', '/manage/cms/articleComment/removeBatch', 'f', '2023-12-07 17:45:41'), (4201, 4176, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/cms/articleTag/list', 'f', '2023-12-07 17:45:41'), (4202, 4176, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/cms/articleTag/add', 'f', '2023-12-07 17:45:41'), (4203, 4176, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/cms/articleTag/edit', 'f', '2023-12-07 17:45:41'), (4204, 4176, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/cms/articleTag/remove', 'f', '2023-12-07 17:45:41'), (4207, 4176, '批量删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 30, 0, '', '', 1, '', '/manage/cms/articleTag/removeBatch', 'f', '2023-12-07 17:45:41'), (4208, 4059, '查询', '', '', '/articleCategory', 'Layout', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/cms/articleCategory/list', 'f', '2023-12-07 17:45:41'), (4212, 4175, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/cms/articleBase/list', 'f', '2023-12-07 17:45:41'), (4213, 4175, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/cms/articleBase/add', 'f', '2023-12-07 17:45:41'), (4214, 4175, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/cms/articleBase/edit', 'f', '2023-12-07 17:45:41'), (4215, 4175, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/cms/articleBase/remove', 'f', '2023-12-07 17:45:41'), (4217, 4175, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/cms/articleBase/editState', 'f', '2023-12-07 17:45:41'), (4218, 4175, '批量删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 30, 0, '', '', 1, '', '/manage/cms/articleBase/removeBatch', 'f', '2023-12-07 17:45:41'), (4219, 2, '菜单设置', '', 'Menu', '/menu', '@/views/admin/menu/index', '', 't', 'f', 't', '', 'list-unordered', 'f', '', 93, 1, '', '', 1, '', '/manage/admin/menu/list', 'f', '2023-12-07 17:45:41'), (4220, 4219, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/admin/menu/list', 'f', '2023-12-07 17:45:41'), (4221, 4219, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/admin/menu/add', 'f', '2023-12-07 17:45:41'), (4222, 4219, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/admin/menu/edit', 'f', '2023-12-07 17:45:41'), (4223, 4219, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/admin/menu/remove', 'f', '2023-12-07 17:45:41'), (4225, 4219, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/admin/menu/editState', 'f', '2023-12-07 17:45:41'), (4227, 2, '素材管理', '', 'Gallery', '/gallery', '@/views/sys/gallery/index', '', 't', 'f', 't', '', 'gallery-line', 'f', '', 30, 1, '', '', 1, '', '/manage/sys/material/list', 'f', '2023-12-07 17:45:41'), (4228, 4227, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/material/list', 'f', '2023-12-07 17:45:41'), (4229, 4227, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/material/add', 'f', '2023-12-07 17:45:41'), (4230, 4227, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/material/edit', 'f', '2023-12-07 17:45:41'), (4231, 4227, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/material/remove', 'f', '2023-12-07 17:45:41'), (4234, 4227, '批量删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 30, 0, '', '', 1, '', '/manage/sys/material/removeBatch', 'f', '2023-12-07 17:45:41'), (4235, 2, '配置管理', '', 'Config', '/config', '@/views/sys/config/index', '', 't', 'f', 't', '', 'command-fill', 'f', '', 1, 1, '', '', 1, '', '/manage/sys/config/list', 'f', '2023-12-07 17:45:41'), (4236, 4235, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/config/list', 'f', '2023-05-30 11:55:54'), (4237, 4235, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/config/add', 'f', '2023-05-30 11:55:54'), (4238, 4235, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/config/edit', 'f', '2023-05-30 11:55:54'), (4239, 4235, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/config/remove', 'f', '2023-05-30 11:55:54'), (4243, 4048, '物流管理', '', 'storeExpressLogistics', '/storeExpressLogistics', '@/views/shop/storeExpressLogistics/index', '', 't', 'f', 't', '', 'list-check', 'f', '', 20, 1, '', '', 1, '', '', 'f', '2023-05-20 21:55:38'), (4244, 4048, ' 快递公司', '', 'ExpressBase', '/expressBase', '@/views/sys/expressBase/index', '', 't', 'f', 't', '', 'truck-line', 'f', '', 10, 1, '', '', 1, '', '/manage/sys/expressBase/list', 'f', '2023-05-20 21:55:38'), (4245, 4244, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/expressBase/list', 'f', '2023-05-30 11:55:54'), (4246, 4244, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/expressBase/add', 'f', '2023-05-30 11:55:54'), (4247, 4244, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/expressBase/edit', 'f', '2023-05-30 11:55:54'), (4248, 4244, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/expressBase/remove', 'f', '2023-05-30 11:55:54'), (4250, 4244, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/sys/expressBase/editState', 'f', '2023-11-02 10:53:31'), (4252, 4049, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/shop/storeShippingAddress/list', 'f', '2023-05-30 11:55:54'), (4253, 4049, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/shop/storeShippingAddress/add', 'f', '2023-05-30 11:55:54'), (4257, 4056, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/shop/storeTransportType/list', 'f', '2023-05-30 11:55:55'), (4258, 4056, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/shop/storeTransportType/add', 'f', '2023-05-30 11:55:55'), (4259, 4056, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/shop/storeTransportType/edit', 'f', '2023-05-30 11:55:55'), (4260, 4056, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/shop/storeTransportType/remove', 'f', '2023-05-30 11:55:55'), (4264, 4243, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/shop/storeExpressLogistics/list', 'f', '2023-05-30 11:55:55'), (4265, 4243, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/shop/storeExpressLogistics/add', 'f', '2023-05-30 11:55:55'), (4266, 4243, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/shop/storeExpressLogistics/edit', 'f', '2023-05-30 11:55:55'), (4267, 4243, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/shop/storeExpressLogistics/remove', 'f', '2023-05-30 11:55:55'), (4269, 4243, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/shop/storeExpressLogistics/editState', 'f', '2023-11-02 10:53:31'), (4271, 2, '地区管理', '', 'DistrictBase', '/districtBase', '@/views/sys/districtBase/index', '', 't', 'f', 't', '', 'luggage-deposit-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/districtBase/list', 'f', '2023-05-20 21:50:16'), (4272, 4271, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/districtBase/list', 'f', '2023-05-30 11:55:55'), (4273, 4271, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/districtBase/add', 'f', '2023-05-30 11:55:55'), (4274, 4271, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/districtBase/edit', 'f', '2023-05-30 11:55:55'), (4275, 4271, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/districtBase/remove', 'f', '2023-05-30 11:55:55'), (4277, 4271, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/sys/districtBase/editState', 'f', '2023-11-02 10:53:32'), (4279, 4042, '添加', '', '', '', '', '0', 'f', 'f', 'f', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/trade/orderInvoice/add', 'f', '2023-05-21 11:07:49'), (4284, 4042, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/trade/orderInvoice/list', 'f', '2023-05-29 18:06:25'), (4285, 4042, '编辑', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 3, 0, '', '', 1, '', '/manage/trade/orderInvoice/edit', 'f', '2023-05-29 18:06:25'), (4286, 4042, '更改状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 4, 0, '', '', 1, '', '/manage/trade/orderInvoice/editState', 'f', '2023-11-02 14:15:21'), (4287, 4040, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 0, 0, '', '', 1, '', '/manage/pt/productAskBase/add', 'f', '2023-05-29 18:06:25'), (4289, 4040, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/pt/productAskBase/list', 'f', '2023-05-29 18:06:25'), (4290, 4040, '编辑', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 4, 0, '', '', 1, '', '/manage/pt/productAskBase/edit', 'f', '2023-05-29 18:06:25'), (4291, 4040, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/pt/productAskBase/remove', 'f', '2023-05-29 18:06:25'), (4309, 4029, '用户标签', '', 'userTag', '/userTag', '@/views/account/userTag/index', '', 't', 'f', 't', '', 'price-tag-3-line', 'f', '', 50, 1, '', '', 1, '', '', 'f', '2023-05-27 12:32:12'), (4315, 4309, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 0, 0, '', '', 1, '', '/manage/account/userTagBase/add', 'f', '2023-05-29 18:06:25'), (4317, 4309, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/account/userTagBase/list', 'f', '2023-05-29 18:06:25'), (4318, 4309, '编辑', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 4, 0, '', '', 1, '', '/manage/account/userTagBase/edit', 'f', '2023-11-02 14:34:54'), (4319, 4309, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/account/userTagBase/remove', 'f', '2023-05-29 18:06:25'), (4325, 310, '协议设置', '', 'Site5', '/site/1005', '@/views/sys/config/site', '', 't', 'f', 't', '', 'sticky-note-line', 'f', '', 15, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-12-07 17:45:41'), (4326, 310, '支付设置', '', 'Site4', '/site/1004', '@/views/sys/config/site', '', 't', 'f', 't', '', 'alipay-line', 'f', '', 13, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-12-07 17:45:41'), (4327, 310, '上传设置', '', 'Site2', '/site/1002', '@/views/sys/config/site', '', 't', 'f', 't', '', 'arrow-up-circle-line', 'f', '', 2, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-12-07 17:45:41'), (4328, 310, '保障服务', '', 'ContractType', '/contractType', '@/views/sys/contractType/index', '', 't', 'f', 't', '', 'service-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/contractType/list', 'f', '2023-12-07 17:45:41'), (4329, 4328, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/contractType/list', 'f', '2023-05-30 11:55:56'), (4330, 4328, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/contractType/add', 'f', '2023-05-30 11:55:56'), (4331, 4328, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/contractType/edit', 'f', '2023-05-30 11:55:56'), (4332, 4328, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/contractType/remove', 'f', '2023-05-30 11:55:56'), (4334, 4328, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/sys/contractType/editState', 'f', '2023-11-02 10:53:32'), (4336, 310, '运营设置', '', 'Site3', '/site/1003', '@/views/sys/config/site', '', 't', 'f', 't', '', 'command-line', 'f', '', 14, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-12-07 17:45:41'), (4337, 4361, '用户反馈', '', 'FeedbackBase', '/feedbackBase', '@/views/sys/feedbackBase/index', '', 't', 'f', 't', '', 'feedback-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/feedbackBase/list', 'f', '2023-12-07 17:45:41'), (4345, 310, '反馈分类', '', 'FeedbackCategory', '/feedbackCategory', '@/views/sys/feedbackCategory/index', '', 't', 'f', 't', '', 'list-settings-line', 'f', '', 61, 1, '', '', 1, '', '/manage/sys/feedbackCategory/list', 'f', '2023-05-30 12:03:58'), (4346, 4345, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/feedbackCategory/list', 'f', '2023-05-30 11:55:57'), (4347, 4345, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/feedbackCategory/add', 'f', '2023-05-30 11:55:57'), (4348, 4345, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/feedbackCategory/edit', 'f', '2023-05-30 11:55:57'), (4349, 4345, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/feedbackCategory/remove', 'f', '2023-05-30 11:55:57'), (4351, 4345, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/sys/feedbackCategory/editState', 'f', '2023-11-02 10:53:32'), (4353, 310, '反馈类型', '', 'FeedbackType', '/feedbackType', '@/views/sys/feedbackType/index', '', 't', 'f', 't', '', 'feedback-line', 'f', '', 60, 1, '', '', 1, '', '/manage/sys/feedbackType/list', 'f', '2023-05-30 12:01:55'), (4354, 4353, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/feedbackType/list', 'f', '2023-05-30 11:55:57'), (4355, 4353, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/feedbackType/add', 'f', '2023-05-30 11:55:57'), (4356, 4353, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/feedbackType/edit', 'f', '2023-05-30 11:55:57'), (4357, 4353, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/feedbackType/remove', 'f', '2023-05-30 11:55:57'), (4359, 4353, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/sys/feedbackType/editState', 'f', '2023-11-02 10:53:32'), (4361, 0, '运营管理', '', 'OperManager', '/oper', 'Layout', '', 't', 'f', 't', '', 'opera-line', 'f', '', 2, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4362, 0, '推广管理', '', 'FxManager', '/fx', 'Layout', '', 't', 'f', 't', '', 'node-tree', 'f', '', 15, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4363, 2, '个人中心', '', 'Personal', '/personal', '@/views/account/userInfo/personal', '', 't', 'f', 't', '', 'gallery-line', 'f', '', 255, 1, '', '', 1, '', '', 'f', '2023-12-07 17:45:41'), (4364, 4361, 'PC装修', '', 'DiyPc', '/diy-pc', '@/views/sys/page/pc', '', 't', 'f', 't', '', 'brush-2-line', 'f', '', 20, 1, '', '', 1, '', '/manage/sys/pageBase/list', 'f', '2023-12-07 17:45:41'), (4365, 310, '消息模板', '', 'MessageTemplate', '/messageTemplate', '@/views/sys/messageTemplate/index', '', 't', 'f', 't', '', 'message-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/messageTemplate/list', 'f', '2023-05-30 12:01:27'), (4366, 4365, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/messageTemplate/list', 'f', '2023-05-30 11:55:57'), (4367, 4365, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/sys/messageTemplate/add', 'f', '2023-05-30 11:55:57'), (4368, 4365, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/messageTemplate/edit', 'f', '2023-05-30 11:55:57'), (4369, 4365, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/sys/messageTemplate/remove', 'f', '2023-05-30 11:55:57'), (4371, 4365, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/sys/messageTemplate/editState', 'f', '2023-11-02 10:53:32'), (4373, 4029, '用户消息', '', 'UserMessage', '/userMessage', '@/views/account/userMessage/index', '', 't', 'f', 't', '', 'chat-3-line', 'f', '', 50, 1, '', '', 1, '', '/manage/account/userMessage/list', 'f', '2023-05-30 12:07:01'), (4374, 4373, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/account/userMessage/list', 'f', '2023-05-30 12:05:55'), (4375, 4373, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/account/userMessage/add', 'f', '2023-05-30 12:05:55'), (4663, 1, ' 交易统计	', '', 'AnalyticsOrder', '/analytics/order', '@/views/analytics/order', '', 't', 'f', 't', '', 'money-cny-circle-line', 'f', '', 30, 1, '', '', 1, '', '/manage/analytics/index/list', 'f', '2023-12-07 17:45:41'), (4664, 1, '交易统计', '', 'AnalyticsTrade', '/analytics/trade', '@/views/analytics/trade', '', 't', 'f', 't', '', 'product-hunt-line', 'f', '', 40, 1, '', '', 1, '', '/manage/analytics/index/list', 'f', '2023-11-02 12:05:25'), (5008, 4051, '优惠券', '', 'Voucher', '/activityBase/voucher', '@views/marketing/activityBase/voucher', '', 't', 'f', 't', '', 'file-paper-line', 'f', '', 1, 1, '', '', 1, '', '/manage/marketing/activityBase/list', 'f', '2023-08-15 15:46:28'), (5028, 2, '操作日志', '', 'LogAction', '/logAction', '@/views/sys/logAction/index', '', 't', 'f', 't', '', 'history-line', 'f', '', 100, 1, '', '', 1, '', '/manage/sys/logAction/list', 'f', '2023-05-30 14:24:10'), (5036, 2, '错误日志', '', 'LogError', '/logError', '@/views/sys/logError/index', '', 't', 'f', 't', '', 'error-warning-line', 'f', '', 101, 1, '', '', 1, '', '/manage/sys/logError/list', 'f', '2023-05-30 14:23:01'), (5044, 2, '计划任务', '', 'CrontabBase', '/crontabBase', '@/views/sys/crontabBase/index', '', 't', 'f', 't', '', 'task-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/crontabBase/list', 'f', '2023-05-30 18:18:15'), (5045, 5044, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/crontabBase/list', 'f', '2023-05-30 18:14:44'), (5047, 5044, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/sys/crontabBase/edit', 'f', '2023-05-30 18:14:44'), (5050, 5044, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/sys/crontabBase/editState', 'f', '2023-11-02 10:51:50'), (5052, 4041, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/trade/orderBase/list', 'f', '2023-06-10 16:48:27'), (5053, 4041, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/trade/orderBase/add', 'f', '2023-06-10 16:48:27'), (5054, 4041, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/trade/orderBase/edit', 'f', '2023-06-10 16:48:27'), (5055, 4041, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/trade/orderBase/remove', 'f', '2023-06-10 16:48:27'), (5057, 4041, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/trade/orderBase/editState', 'f', '2023-11-02 10:53:32'), (5059, 310, '订单流程', '', 'Site50', '/site/5001', '@/views/sys/config/site', '', 't', 'f', 't', '', 'list-settings-line', 'f', '', 49, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-11-02 11:08:25'), (5060, 4039, '售后服务', '', 'OrderReturn', '/orderReturn', '@/views/trade/orderReturn/index', '', 't', 'f', 't', '', 'customer-service-2-fill', 'f', '', 12, 1, '', '', 1, '', '/manage/trade/orderReturn/list', 'f', '2023-12-07 17:45:41'), (5061, 5060, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/trade/orderReturn/list', 'f', '2023-06-19 15:41:28'), (5063, 5060, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/trade/orderReturn/edit', 'f', '2023-06-19 15:41:28'), (5070, 4033, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/pay/userPointsHistory/list', 'f', '2023-06-29 14:04:16'), (5073, 5008, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 0, 0, '', '', 1, '', '/manage/marketing/activityBase/add', 'f', '2023-12-07 17:45:41'), (5074, 5008, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/marketing/activityBase/list', 'f', '2023-12-07 17:45:41'), (5075, 5008, '领取查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/shop/userVoucher/list', 'f', '2023-12-07 17:45:41'), (5076, 5008, '编辑', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 3, 0, '', '', 1, '', '/manage/marketing/activityBase/edit', 'f', '2023-12-07 17:45:41'), (5077, 5008, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 4, 0, '', '', 1, '', '/manage/marketing/activityBase/remove', 'f', '2023-12-07 17:45:41'), (5078, 4052, '收支明细', '', 'ConsumeRecord', '/consumeRecord', '@/views/pay/consumeRecord/index', '', 't', 'f', 't', '', 'money-cny-circle-line', 'f', '', 50, 1, '', '', 1, '', '/manage/pay/consumeRecord/list', 'f', '2023-10-19 17:12:32'), (5079, 5078, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pay/consumeRecord/list', 'f', '2023-06-30 11:40:09'), (5086, 4052, '充值记录', '', 'ConsumeDeposit', '/consumeDeposit', '@/views/pay/consumeDeposit/index', '', 't', 'f', 't', '', 'user-3-line', 'f', '', 50, 1, '', '', 1, '', '/manage/pay/consumeDeposit/list', 'f', '2023-06-30 11:44:00'), (5087, 5086, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pay/consumeDeposit/list', 'f', '2023-06-30 11:40:37'), (5092, 5086, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/pay/consumeDeposit/editState', 'f', '2023-11-02 10:53:32'), (5094, 4052, '交易订单', '', 'ConsumeTrade', '/consumeTrade', '@/views/pay/consumeTrade/index', '', 't', 'f', 't', '', 'user-3-line', 'f', '', 50, 1, '', '', 1, '', '/manage/pay/consumeTrade/list', 'f', '2023-10-19 17:13:28'), (5095, 5094, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pay/consumeTrade/list', 'f', '2023-06-30 11:41:17'), (5102, 1, '商品统计', '', 'AnalyticsProduct', '/analytics/product', '@/views/analytics/product', '', 't', 'f', 't', '', 'product-hunt-line', 'f', '', 10, 1, '', '', 1, '', '/manage/analytics/index/list', 'f', '2023-12-07 17:45:41'), (5108, 2, '服务配置', '', 'Site60', '/site/6001', '@/views/sys/config/site', '', 't', 'f', 't', '', 'list-settings-line', 'f', '', 72, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-12-07 17:45:41'), (5109, 310, '短信配置', '', 'Site70', '/site/7001', '@/views/sys/config/site', '', 't', 'f', 't', '', 'list-settings-line', 'f', '', 46, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-11-02 11:08:25'), (5110, 4047, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 0, 0, '', '', 1, '', '/manage/pt/productComment/list', 'f', '2023-07-20 14:42:37'), (5111, 310, '微信设置', '', 'Site80', '/site/8001', '@/views/sys/config/site', '', 't', 'f', 't', '', 'wechat-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-11-02 11:08:25'), (5119, 2, '授权代码', '', 'ReleaseWeb', '/release/web', '@/views/sys/release/web', '', 't', 'f', 't', '', 'folder-download-line', 'f', '', 75, 1, '', '', 1, '', '/manage/sys/release/download', 'f', '2023-11-02 11:57:21'), (5125, 4043, '辅助属性', '', 'ProductAssist', '/productAssist', '@/views/pt/productAssist/index', '', 't', 'f', 't', '', 'filter-2-line', 'f', '', 50, 1, '', '', 1, '', '/manage/pt/productAssist/list', 'f', '2023-09-07 11:03:22'), (5126, 5125, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/pt/productAssist/list', 'f', '2023-09-07 10:45:04'), (5127, 5125, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 5, 0, '', '', 1, '', '/manage/pt/productAssist/add', 'f', '2023-09-07 10:45:04'), (5128, 5125, '修改', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 10, 0, '', '', 1, '', '/manage/pt/productAssist/edit', 'f', '2023-09-07 10:45:04'), (5129, 5125, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 15, 0, '', '', 1, '', '/manage/pt/productAssist/remove', 'f', '2023-09-07 10:45:04'), (5131, 5125, '设置状态', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/pt/productAssist/editState', 'f', '2023-11-02 10:53:32'), (5158, 4361, '页面导航', '', 'PagePcNav', '/pagePcNav', '@/views/sys/page/pagePcNav', '', 't', 'f', 't', '', 'guide-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/pagePcNav/list', 'f', '2023-12-07 17:45:41'), (5166, 4361, '移动首页分类', '', 'PageMobileNav', '/pageMobileNav', '@/views/sys/pageMobileNav/index', '', 't', 'f', 't', '', 'user-3-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/pageMobileNav/list', 'f', '2023-11-03 11:12:47'), (5167, 5166, '装修', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/sys/diy/index', 'f', '2023-11-03 11:12:22'), (5174, 4361, '帮助导航', '', 'PcHelp', '/page/help', '@/views/sys/page/pcHelp', '', 't', 'f', 't', '', 'questionnaire-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/diy/index', 'f', '2023-12-07 17:45:41'), (5175, 4361, '分类导航', '', 'PageCategoryNav', '/page/categoryNav', '@/views/sys/page/pageCategoryNav', '', 't', 'f', 't', '', 'navigation-line', 'f', '', 50, 1, '', '', 1, '', '/manage/sys/diy/index', 'f', '2023-12-07 17:45:41'), (5176, 2, '清理缓存', '', 'cache', '/cache', '@/views/sys/cache/index', '', 't', 'f', 't', '', 'rocket-2-line', 'f', '', 73, 1, '', '', 1, '', '/manage/sys/cache/clean', 'f', '2023-12-07 17:45:41'), (5177, 4337, '回复', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/sys/feedbackBase/edit', 'f', '2023-10-23 10:01:29'), (5178, 310, '推广设置', '', 'Promotion', '/promotion', '@/views/sys/config/promotion', '', 't', 'f', 't', '', 'team-line', 'f', '', 14, 1, '', '', 1, '', '/manage/sys/config/editSite', 'f', '2023-11-02 11:08:17'), (5179, 310, '退货原因', '', 'OrderReturnReason', '/orderReturnReason', '@/views/trade/orderReturnReason/index', '', 't', 'f', 't', '', 'list-ordered', 'f', '', 62, 1, '', '', 1, '', '', 'f', '2023-10-30 14:21:23'), (5180, 5179, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 0, 0, '', '', 1, '', '/manage/trade/orderReturnReason/list', 'f', '2023-10-30 14:22:01'), (5181, 5179, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/trade/orderReturnReason/add', 'f', '2023-10-30 14:22:28'), (5182, 5179, '编辑', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/trade/orderReturnReason/edit', 'f', '2023-10-30 14:23:14'), (5183, 5179, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 3, 0, '', '', 1, '', '/manage/trade/orderReturnReason/remove', 'f', '2023-10-30 14:23:40'), (5184, 2, '系统用户', '', 'UserAdmin', '/userAdmin', '@/views/admin/userAdmin/index', '', 't', 'f', 't', '', 'admin-fill', 'f', '', 90, 1, '', '', 1, '', '', 'f', '2023-11-02 10:33:01'), (5185, 5184, '添加', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 1, 0, '', '', 1, '', '/manage/admin/userAdmin/add', 'f', '2023-11-02 10:42:43'), (5186, 5184, '编辑', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/admin/userAdmin/edit', 'f', '2023-11-02 10:42:44'), (5187, 5184, '删除', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 3, 0, '', '', 1, '', '/manage/admin/userAdmin/remove', 'f', '2023-11-02 10:42:45'), (5188, 5184, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 0, 0, '', '', 1, '', '/manage/admin/userAdmin/list', 'f', '2023-11-02 10:42:52'), (5199, 4030, '优惠券查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/shop/userVoucher/list', 'f', '2023-12-07 17:45:41'), (5200, 4030, '订单查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/pay/consumeTrade/list', 'f', '2023-12-07 17:45:41'), (5201, 4030, '积分查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/pay/userPointsHistory/list', 'f', '2023-12-07 17:45:41'), (5202, 4030, '流水查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/pay/consumeRecord/list', 'f', '2023-12-07 17:45:41'), (5203, 4041, '取消', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/trade/orderBase/cancel', 'f', '2023-11-02 10:53:32'), (5204, 4041, '审核', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/trade/orderBase/review', 'f', '2023-11-02 10:53:32'), (5205, 4041, '财务', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/trade/orderBase/finance', 'f', '2023-11-03 10:01:47'), (5206, 4041, '出库', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/trade/orderBase/picking', 'f', '2023-11-03 10:00:44'), (5207, 4041, '发货', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/trade/orderBase/shipping', 'f', '2023-11-03 10:00:47'), (5208, 4041, '收货', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 25, 0, '', '', 1, '', '/manage/trade/orderBase/receive', 'f', '2023-11-03 10:01:43'), (5209, 4057, '装修', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/sys/diy/index', 'f', '2023-11-03 10:36:18'), (5210, 4364, '装修', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/sys/diy/index', 'f', '2023-11-03 10:37:24'), (5212, 4337, '查询', '', '', '', '', '', 't', 'f', 't', '', '', 'f', '', 50, 0, '', '', 1, '', '/manage/sys/feedbackBase/list', 'f', '2023-11-03 11:46:59'), (5354, 4047, '删除', '', '', '/productComment', '', '', 't', 'f', 't', '', '', 'f', '', 2, 0, '', '', 1, '', '/manage/pt/productComment/remove', 'f', '2024-06-29 15:10:31');
COMMIT;

-- ----------------------------
-- Table structure for admin_user_admin
-- ----------------------------
DROP TABLE IF EXISTS "admin_user_admin";
CREATE TABLE "admin_user_admin" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_role_id" int8 NOT NULL DEFAULT 0,
  "user_admin_ctime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_admin_utime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_is_superadmin" bool NOT NULL DEFAULT false,
  "role_id" int2 NOT NULL DEFAULT 9,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "store_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "admin_user_admin"."user_id" IS '用户编号';
COMMENT ON COLUMN "admin_user_admin"."user_role_id" IS '权限角色';
COMMENT ON COLUMN "admin_user_admin"."user_admin_ctime" IS '创建时间';
COMMENT ON COLUMN "admin_user_admin"."user_admin_utime" IS '更新时间';
COMMENT ON COLUMN "admin_user_admin"."user_is_superadmin" IS '是否超管';
COMMENT ON COLUMN "admin_user_admin"."role_id" IS '角色编号(ENUM):0-用户;2-商家;3-门店;9-平台;';
COMMENT ON COLUMN "admin_user_admin"."chain_id" IS '所属门店';
COMMENT ON COLUMN "admin_user_admin"."store_id" IS '店铺编号';
COMMENT ON TABLE "admin_user_admin" IS '管理员表';

-- ----------------------------
-- Records of admin_user_admin
-- ----------------------------
BEGIN;
INSERT INTO "admin_user_admin" ("user_id", "user_role_id", "user_admin_ctime", "user_admin_utime", "user_is_superadmin", "role_id", "chain_id", "store_id") VALUES (10001, 1001, '2024-01-01 00:00:00', '2024-01-01 00:00:00', 't', 9, 0, 0);
COMMIT;

-- ----------------------------
-- Table structure for admin_user_role
-- ----------------------------
DROP TABLE IF EXISTS "admin_user_role";
DROP SEQUENCE IF EXISTS admin_user_role_user_role_id_seq;
CREATE SEQUENCE admin_user_role_user_role_id_seq START WITH 1005 INCREMENT BY 1;
CREATE TABLE "admin_user_role" (
  "user_role_id" int8 NOT NULL DEFAULT nextval('admin_user_role_user_role_id_seq'),
  "user_role_name" varchar(50) NOT NULL DEFAULT '',
  "user_role_code" varchar(50) NOT NULL DEFAULT '',
  "menu_ids" varchar(5120) NOT NULL DEFAULT '',
  "user_role_ctime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_role_utime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_role_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "admin_user_role"."user_role_id" IS '角色编号';
COMMENT ON COLUMN "admin_user_role"."user_role_name" IS '角色名称';
COMMENT ON COLUMN "admin_user_role"."user_role_code" IS '角色标识';
COMMENT ON COLUMN "admin_user_role"."menu_ids" IS '请求列表(DOT)';
COMMENT ON COLUMN "admin_user_role"."user_role_ctime" IS '创建时间';
COMMENT ON COLUMN "admin_user_role"."user_role_utime" IS '更新时间';
COMMENT ON COLUMN "admin_user_role"."user_role_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON TABLE "admin_user_role" IS '权限组表';

-- ----------------------------
-- Records of admin_user_role
-- ----------------------------
BEGIN;
INSERT INTO "admin_user_role" ("user_role_id", "user_role_name", "user_role_code", "menu_ids", "user_role_ctime", "user_role_utime", "user_role_buildin") VALUES (1001, '管理员', 'admin', '1,101,5102,4062,4663,4361,4057,5209,4364,5210,4337,5177,5212,5158,5166,5167,5174,5175,4043,4174,4158,4159,4161,4162,4126,4127,4128,4129,4130,4132,4134,4135,4136,4137,4138,4142,4143,4144,4145,4146,4148,4166,4167,4168,4169,4170,4172,5125,5126,5127,5128,5129,5131,4150,4151,4152,4153,4154,4047,5110,5354,4040,4287,4289,4290,4291,4039,4041,5052,5053,5054,5055,5057,5203,5204,5205,5206,5207,5208,5245,5246,5247,5060,5061,5063,4048,4244,4245,4246,4247,4248,4250,4243,4264,4265,4266,4267,4269,4049,4252,4253,4190,4191,4056,4257,4258,4259,4260,4029,4030,4065,4066,4067,4068,4070,5199,5200,5201,5202,4031,4072,4073,4074,4075,4309,4315,4317,4318,4319,4373,4374,4375,4051,5008,5073,5074,5075,5076,5077,5124,5189,5190,5191,5192,5001,5002,5214,5215,5217,5218,5003,5004,5005,5006,5193,5194,5195,5196,5007,5009,5010,5011,5012,5014,5015,5016,5017,5018,5019,4052,4033,5070,4042,4279,4284,4285,4286,5248,4178,4192,4194,5078,5079,5086,5087,5092,5094,5095,5112,5113,5120,5121,5122,5123,5114,5115,5116,5117,5118,5219,5220,5271,5272,5273,5274,5225,5263,5264,5265,5266,5227,5279,5280,5281,5282,5228,5287,5288,5289,5290,5229,5295,5296,5297,5298,5230,5303,5304,5305,5306,5241,5311,5312,5313,5314,5242,5319,5320,5321,5322,5133,5134,5135,5136,5137,5142,5143,5150,5151,5153,4058,4059,4180,4208,4181,4182,4175,4212,4213,4214,4215,4217,4218,4176,4201,4202,4203,4204,4207,4177,4186,4196,4187,4197,4199,4200,310,360,4327,4326,4336,5178,4325,5109,5059,4328,4329,4330,4331,4332,4334,4365,4366,4367,4368,4369,4371,5111,4353,4354,4355,4356,4357,4359,4345,4346,4347,4348,4349,4351,5179,5180,5181,5182,5183,2,4235,4236,4237,4238,4239,4013,4109,4117,4110,4118,4111,4119,4112,4120,4227,4228,4229,4230,4231,4234,4271,4272,4273,4274,4275,4277,5044,5045,5047,5050,5108,5176,5119,4095,4096,4097,4098,4099,5184,5188,5185,5186,5187,4219,4220,4221,4222,4223,4225,5028,5036,5261,4023,4363', '2022-12-22 17:16:48', '2024-07-01 16:58:03', 'f'), (1002, '知识付费', 'edu', '1,101,5102,4062,4663,4361,4057,5209,4364,5210,4337,5177,5212,5158,5166,5167,5174,5175,4043,4174,4158,4159,4161,4162,4126,4127,4128,4129,4130,4132,4134,4135,4136,4137,4138,4142,4143,4144,4145,4146,4148,4166,4167,4168,4169,4170,4172,5125,5126,5127,5128,5129,5131,4150,4151,4152,4153,4154,4047,5110,5354,4040,4287,4289,4290,4291,4039,4041,5052,5053,5054,5055,5057,5203,5204,5205,5206,5207,5208,5245,5246,5247,5060,5061,5063,4048,4244,4245,4246,4247,4248,4250,4243,4264,4265,4266,4267,4269,4049,4252,4253,4190,4191,4056,4257,4258,4259,4260,4029,4030,4065,4066,4067,4068,4070,5199,5200,5201,5202,4031,4072,4073,4074,4075,4309,4315,4317,4318,4319,4373,4374,4375,4051,5008,5073,5074,5075,5076,5077,5124,5189,5190,5191,5192,5001,5002,5214,5215,5217,5218,5003,5004,5005,5006,5193,5194,5195,5196,5007,5009,5010,5011,5012,5014,5015,5016,5017,5018,5019,4052,4033,5070,4042,4279,4284,4285,4286,5248,4178,4192,4194,5078,5079,5086,5087,5092,5094,5095,5112,5113,5120,5121,5122,5123,5114,5115,5116,5117,5118,5219,5220,5271,5272,5273,5274,5225,5263,5264,5265,5266,5227,5279,5280,5281,5282,5228,5287,5288,5289,5290,5229,5295,5296,5297,5298,5230,5303,5304,5305,5306,5241,5311,5312,5313,5314,5242,5319,5320,5321,5322,5133,5134,5135,5136,5137,5142,5143,5150,5151,5153,4058,4059,4180,4208,4181,4182,4175,4212,4213,4214,4215,4217,4218,4176,4201,4202,4203,4204,4207,4177,4186,4196,4187,4197,4199,4200,310,360,4327,4326,4336,5178,4325,5109,5059,4328,4329,4330,4331,4332,4334,4365,4366,4367,4368,4369,4371,5111,4353,4354,4355,4356,4357,4359,4345,4346,4347,4348,4349,4351,5179,5180,5181,5182,5183,2,4235,4236,4237,4238,4239,4013,4109,4117,4110,4118,4111,4119,4112,4120,4227,4228,4229,4230,4231,4234,4271,4272,4273,4274,4275,4277,5044,5045,5047,5050,5108,5176,5119,4095,4096,4097,4098,4099,5184,5188,5185,5186,5187,4219,4220,4221,4222,4223,4225,5028,5036,5261,4023,4363', '2024-01-26 11:24:19', '2024-07-01 17:00:59', 'f'), (1003, '门店', 'chain', '1,101,5102,4062,4663,4361,4057,5209,4364,5210,4337,5177,5212,5158,5166,5167,5174,5175,4043,4174,4158,4159,4161,4162,4126,4127,4128,4129,4130,4132,4134,4135,4136,4137,4138,4142,4143,4144,4145,4146,4148,4166,4167,4168,4169,4170,4172,5125,5126,5127,5128,5129,5131,4150,4151,4152,4153,4154,4047,5110,5354,4040,4287,4289,4290,4291,4039,4041,5052,5053,5054,5055,5057,5203,5204,5205,5206,5207,5208,5245,5246,5247,5060,5061,5063,4048,4244,4245,4246,4247,4248,4250,4243,4264,4265,4266,4267,4269,4049,4252,4253,4190,4191,4056,4257,4258,4259,4260,4029,4030,4065,4066,4067,4068,4070,5199,5200,5201,5202,4031,4072,4073,4074,4075,4309,4315,4317,4318,4319,4373,4374,4375,4051,5008,5073,5074,5075,5076,5077,5124,5189,5190,5191,5192,5001,5002,5214,5215,5217,5218,5003,5004,5005,5006,5193,5194,5195,5196,5007,5009,5010,5011,5012,5014,5015,5016,5017,5018,5019,4052,4033,5070,4042,4279,4284,4285,4286,5248,4178,4192,4194,5078,5079,5086,5087,5092,5094,5095,5112,5113,5120,5121,5122,5123,5114,5115,5116,5117,5118,5219,5220,5271,5272,5273,5274,5225,5263,5264,5265,5266,5227,5279,5280,5281,5282,5228,5287,5288,5289,5290,5229,5295,5296,5297,5298,5230,5303,5304,5305,5306,5241,5311,5312,5313,5314,5242,5319,5320,5321,5322,5133,5134,5135,5136,5137,5142,5143,5150,5151,5153,4058,4059,4180,4208,4181,4182,4175,4212,4213,4214,4215,4217,4218,4176,4201,4202,4203,4204,4207,4177,4186,4196,4187,4197,4199,4200,310,360,4327,4326,4336,5178,4325,5109,5059,4328,4329,4330,4331,4332,4334,4365,4366,4367,4368,4369,4371,5111,4353,4354,4355,4356,4357,4359,4345,4346,4347,4348,4349,4351,5179,5180,5181,5182,5183,2,4235,4236,4237,4238,4239,4013,4109,4117,4110,4118,4111,4119,4112,4120,4227,4228,4229,4230,4231,4234,4271,4272,4273,4274,4275,4277,5044,5045,5047,5050,5108,5176,5119,4095,4096,4097,4098,4099,5184,5188,5185,5186,5187,4219,4220,4221,4222,4223,4225,5028,5036,5261,4023,4363', '2024-05-15 23:16:47', '2024-07-01 17:00:59', 'f'), (1004, '财务', 'finance', '1,101,5102,4062,4663,4361,4057,5209,4364,5210,4337,5177,5212,5158,5166,5167,5174,5175,4043,4174,4158,4159,4161,4162,4126,4127,4128,4129,4130,4132,4134,4135,4136,4137,4138,4142,4143,4144,4145,4146,4148,4166,4167,4168,4169,4170,4172,5125,5126,5127,5128,5129,5131,4150,4151,4152,4153,4154,4047,5110,5354,4040,4287,4289,4290,4291,4039,4041,5052,5053,5054,5055,5057,5203,5204,5205,5206,5207,5208,5245,5246,5247,5060,5061,5063,4048,4244,4245,4246,4247,4248,4250,4243,4264,4265,4266,4267,4269,4049,4252,4253,4190,4191,4056,4257,4258,4259,4260,4029,4030,4065,4066,4067,4068,4070,5199,5200,5201,5202,4031,4072,4073,4074,4075,4309,4315,4317,4318,4319,4373,4374,4375,4051,5008,5073,5074,5075,5076,5077,5124,5189,5190,5191,5192,5001,5002,5214,5215,5217,5218,5003,5004,5005,5006,5193,5194,5195,5196,5007,5009,5010,5011,5012,5014,5015,5016,5017,5018,5019,4052,4033,5070,4042,4279,4284,4285,4286,5248,4178,4192,4194,5078,5079,5086,5087,5092,5094,5095,5112,5113,5120,5121,5122,5123,5114,5115,5116,5117,5118,5219,5220,5271,5272,5273,5274,5225,5263,5264,5265,5266,5227,5279,5280,5281,5282,5228,5287,5288,5289,5290,5229,5295,5296,5297,5298,5230,5303,5304,5305,5306,5241,5311,5312,5313,5314,5242,5319,5320,5321,5322,5133,5134,5135,5136,5137,5142,5143,5150,5151,5153,4058,4059,4180,4208,4181,4182,4175,4212,4213,4214,4215,4217,4218,4176,4201,4202,4203,4204,4207,4177,4186,4196,4187,4197,4199,4200,310,360,4327,4326,4336,5178,4325,5109,5059,4328,4329,4330,4331,4332,4334,4365,4366,4367,4368,4369,4371,5111,4353,4354,4355,4356,4357,4359,4345,4346,4347,4348,4349,4351,5179,5180,5181,5182,5183,2,4235,4236,4237,4238,4239,4013,4109,4117,4110,4118,4111,4119,4112,4120,4227,4228,4229,4230,4231,4234,4271,4272,4273,4274,4275,4277,5044,5045,5047,5050,5108,5176,5119,4095,4096,4097,4098,4099,5184,5188,5185,5186,5187,4219,4220,4221,4222,4223,4225,5028,5036,5261,4023,4363', '2024-07-01 16:56:46', '2024-07-01 17:00:59', 'f');
COMMIT;

-- ----------------------------
-- Table structure for cms_article_analytics
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_analytics";
CREATE TABLE "cms_article_analytics" (
  "article_id" SERIAL8 NOT NULL,
  "article_clicked" int4 NOT NULL DEFAULT 0,
  "article_praise" int4 NOT NULL DEFAULT 0,
  "article_comment_count"int4 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "cms_article_analytics"."article_clicked" IS '点击';
COMMENT ON COLUMN "cms_article_analytics"."article_praise" IS '点赞';
COMMENT ON COLUMN "cms_article_analytics"."article_comment_count" IS '文章评论数目';
COMMENT ON TABLE "cms_article_analytics" IS '新闻点赞数据';

-- ----------------------------
-- Table structure for cms_article_attachment
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_attachment";
CREATE TABLE "cms_article_attachment" (
  "attachment_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "attachment_time" int8 NOT NULL DEFAULT 0,
  "attachment_content" text NOT NULL DEFAULT '',
  "attachment_title" text NOT NULL DEFAULT '',
  "attachment_remark" text NOT NULL DEFAULT '',
  "attachment_password" varchar(20) NOT NULL DEFAULT '',
  "attachment_name" varchar(200) NOT NULL DEFAULT '',
  "attachment_link" varchar(200) NOT NULL DEFAULT '',
  "attachment_url" varchar(255) NOT NULL DEFAULT '',
  "attachment_mime_type" varchar(100) NOT NULL DEFAULT '',
  "attachment_file" varchar(100) NOT NULL DEFAULT '',
  "attachment_metadata" text NOT NULL DEFAULT '',
  "attachment_alt" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "cms_article_attachment"."attachment_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_attachment"."user_id" IS '文章作者编号';
COMMENT ON COLUMN "cms_article_attachment"."attachment_time" IS '文章日期';
COMMENT ON COLUMN "cms_article_attachment"."attachment_content" IS '文章内容';
COMMENT ON COLUMN "cms_article_attachment"."attachment_title" IS '文章标题';
COMMENT ON COLUMN "cms_article_attachment"."attachment_remark" IS '文章摘要';
COMMENT ON COLUMN "cms_article_attachment"."attachment_password" IS '文章浏览密码';
COMMENT ON COLUMN "cms_article_attachment"."attachment_name" IS '文章别名';
COMMENT ON COLUMN "cms_article_attachment"."attachment_link" IS '文章的url，链接地址';
COMMENT ON COLUMN "cms_article_attachment"."attachment_url" IS '附件path';
COMMENT ON COLUMN "cms_article_attachment"."attachment_mime_type" IS '上传的附件类型';
COMMENT ON COLUMN "cms_article_attachment"."attachment_file" IS '附件';
COMMENT ON COLUMN "cms_article_attachment"."attachment_alt" IS '文章第一次添加';
COMMENT ON TABLE "cms_article_attachment" IS '附件信息表';

-- ----------------------------
-- Table structure for cms_article_base
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_base";
CREATE TABLE "cms_article_base" (
  "article_id" SERIAL8 NOT NULL,
  "article_title" varchar(50) NOT NULL DEFAULT '',
  "article_name" varchar(255) NOT NULL DEFAULT '',
  "article_excerpt" varchar(255) NOT NULL DEFAULT '',
  "article_content" text NOT NULL DEFAULT '',
  "article_url" varchar(100) NOT NULL DEFAULT '',
  "category_id" int4 NOT NULL DEFAULT 0,
  "article_template" varchar(50) NOT NULL DEFAULT '',
  "article_seo_title" varchar(200) NOT NULL DEFAULT '',
  "article_seo_keywords" varchar(200) NOT NULL DEFAULT '',
  "article_seo_description" varchar(200) NOT NULL DEFAULT '',
  "article_reply_flag" bool NOT NULL DEFAULT true,
  "article_lang" varchar(5) NOT NULL DEFAULT '',
  "article_type" int2 NOT NULL DEFAULT 1,
  "article_sort" int2 NOT NULL DEFAULT 0,
  "article_status" bool NOT NULL DEFAULT false,
  "article_add_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "article_image" varchar(255) NOT NULL DEFAULT '',
  "user_id" int8 NOT NULL DEFAULT 0,
  "article_tags" varchar(255) NOT NULL DEFAULT '',
  "article_is_popular" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "cms_article_base"."article_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_base"."article_title" IS '文章标题';
COMMENT ON COLUMN "cms_article_base"."article_name" IS '文章别名';
COMMENT ON COLUMN "cms_article_base"."article_excerpt" IS '文章摘要';
COMMENT ON COLUMN "cms_article_base"."article_content" IS '文章内容(HTML)';
COMMENT ON COLUMN "cms_article_base"."article_url" IS '调用网址:默认为本页面构造的网址';
COMMENT ON COLUMN "cms_article_base"."category_id" IS '所属分类';
COMMENT ON COLUMN "cms_article_base"."article_template" IS '文章模板';
COMMENT ON COLUMN "cms_article_base"."article_seo_title" IS 'SEO标题';
COMMENT ON COLUMN "cms_article_base"."article_seo_keywords" IS 'SEO关键字';
COMMENT ON COLUMN "cms_article_base"."article_seo_description" IS 'SEO描述';
COMMENT ON COLUMN "cms_article_base"."article_reply_flag" IS '启用问答(BOOL):0-否;1-是';
COMMENT ON COLUMN "cms_article_base"."article_lang" IS '文章语言';
COMMENT ON COLUMN "cms_article_base"."article_type" IS '文章类型(ENUM):1-文章;2-公告';
COMMENT ON COLUMN "cms_article_base"."article_sort" IS '文章排序';
COMMENT ON COLUMN "cms_article_base"."article_status" IS '文章状态(BOOL):0-关闭;1-启用';
COMMENT ON COLUMN "cms_article_base"."article_add_time" IS '添加时间';
COMMENT ON COLUMN "cms_article_base"."article_image" IS '文章图片';
COMMENT ON COLUMN "cms_article_base"."user_id" IS '文章作者';
COMMENT ON COLUMN "cms_article_base"."article_tags" IS '文章标签(DOT):文章标签';
COMMENT ON COLUMN "cms_article_base"."article_is_popular" IS '是否热门(BOOL):0-否;1-是';
COMMENT ON TABLE "cms_article_base" IS '文章内容';

-- ----------------------------
-- Table structure for cms_article_category
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_category";
CREATE TABLE "cms_article_category" (
  "category_id" SERIAL8 NOT NULL,
  "category_name" varchar(50) NOT NULL DEFAULT '',
  "category_parent_id" int8 NOT NULL DEFAULT 0,
  "category_image_url" varchar(512) NOT NULL DEFAULT '',
  "category_keywords" varchar(100) NOT NULL DEFAULT '',
  "category_desc" varchar(5120) NOT NULL DEFAULT '',
  "category_count" int4 NOT NULL DEFAULT 0,
  "category_template" varchar(255) NOT NULL DEFAULT '',
  "category_alias" varchar(50) NOT NULL DEFAULT '',
  "category_order" int2 NOT NULL DEFAULT 50,
  "category_buildin" bool NOT NULL DEFAULT false,
  "category_is_leaf" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "cms_article_category"."category_id" IS '分类编号';
COMMENT ON COLUMN "cms_article_category"."category_name" IS '分类名称';
COMMENT ON COLUMN "cms_article_category"."category_parent_id" IS '上级编号';
COMMENT ON COLUMN "cms_article_category"."category_image_url" IS '分类图标';
COMMENT ON COLUMN "cms_article_category"."category_keywords" IS '分类关键词';
COMMENT ON COLUMN "cms_article_category"."category_desc" IS '分类描述';
COMMENT ON COLUMN "cms_article_category"."category_count" IS '内容数量';
COMMENT ON COLUMN "cms_article_category"."category_template" IS '分类模板';
COMMENT ON COLUMN "cms_article_category"."category_alias" IS '分类别名';
COMMENT ON COLUMN "cms_article_category"."category_order" IS '分类排序';
COMMENT ON COLUMN "cms_article_category"."category_buildin" IS '系统内置(BOOL):0-非内置;1-内置;';
COMMENT ON COLUMN "cms_article_category"."category_is_leaf" IS '叶节点(BOOL):0-否;1-是;';
COMMENT ON TABLE "cms_article_category" IS '文章分类';

-- ----------------------------
-- Table structure for cms_article_category_relationship
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_category_relationship";
CREATE TABLE "cms_article_category_relationship" (
  "category_relationship_id" SERIAL8 NOT NULL,
  "article_id" int4 NOT NULL DEFAULT 0,
  "category_id" int4 NOT NULL DEFAULT 0,
  "category_relationship_order" int4 NOT NULL DEFAULT 0,
  "article_status" varchar(255) DEFAULT 'publish',
  "article_publish_time" int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "cms_article_category_relationship"."article_status" IS '文章状态[ ''draft'' | ''publish'' | ''pending''| ''future'' | ''private'' ]  ， 冗余字段，为了检索高效';
COMMENT ON COLUMN "cms_article_category_relationship"."article_publish_time" IS '文章发布时间|冗余字段 ->可以不加，通过后台程序更改';
COMMENT ON TABLE "cms_article_category_relationship" IS '文章关系表';

-- ----------------------------
-- Table structure for cms_article_comment
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_comment";
CREATE TABLE "cms_article_comment" (
  "comment_id" SERIAL8 NOT NULL,
  "article_id" int8 NOT NULL DEFAULT 0,
  "comment_user_ip" varchar(100) NOT NULL DEFAULT '',
  "comment_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "comment_content" text NOT NULL DEFAULT '',
  "comment_karma" int8 NOT NULL DEFAULT 0,
  "comment_approved" varchar(20) NOT NULL DEFAULT '1',
  "comment_agent" varchar(255) NOT NULL DEFAULT '',
  "comment_type" varchar(20) NOT NULL DEFAULT '',
  "comment_parent_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "comment_helpful_num" int8 NOT NULL DEFAULT 0,
  "comment_is_show" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "cms_article_comment"."comment_id" IS '评论编号';
COMMENT ON COLUMN "cms_article_comment"."article_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_comment"."comment_user_ip" IS '评论IP';
COMMENT ON COLUMN "cms_article_comment"."comment_time" IS '评论时间';
COMMENT ON COLUMN "cms_article_comment"."comment_content" IS '评论内容 ';
COMMENT ON COLUMN "cms_article_comment"."comment_karma" IS '评论karma值 ';
COMMENT ON COLUMN "cms_article_comment"."comment_approved" IS '评论许可(ENUM):0-0;1-1;spam-spam'' ';
COMMENT ON COLUMN "cms_article_comment"."comment_agent" IS '评论代理:（浏览器，操作系统等） ';
COMMENT ON COLUMN "cms_article_comment"."comment_type" IS '评论类型:（pingback|trackback)';
COMMENT ON COLUMN "cms_article_comment"."comment_parent_id" IS '上级编号';
COMMENT ON COLUMN "cms_article_comment"."user_id" IS '评论者编号';
COMMENT ON COLUMN "cms_article_comment"."comment_helpful_num" IS '有帮助数';
COMMENT ON COLUMN "cms_article_comment"."comment_is_show" IS '是否显示(BOOL):1-显示;0-不显示';
COMMENT ON TABLE "cms_article_comment" IS '文章评论表';

-- ----------------------------
-- Table structure for cms_article_comment_helpful
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_comment_helpful";
CREATE TABLE "cms_article_comment_helpful" (
  "comment_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "article_id" int8 NOT NULL DEFAULT 0,
  "comment_helpful_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "cms_article_comment_helpful"."comment_id" IS '评论编号';
COMMENT ON COLUMN "cms_article_comment_helpful"."user_id" IS '点击用户编号';
COMMENT ON COLUMN "cms_article_comment_helpful"."article_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_comment_helpful"."comment_helpful_time" IS '评价时间';
COMMENT ON TABLE "cms_article_comment_helpful" IS '商品评价有用投票表';

-- ----------------------------
-- Table structure for cms_article_comment_reply
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_comment_reply";
CREATE TABLE "cms_article_comment_reply" (
  "comment_reply_id" SERIAL8 NOT NULL,
  "comment_id" int8 NOT NULL DEFAULT 0,
  "comment_reply_parent_id" int8 NOT NULL DEFAULT 0,
  "article_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_name" varchar(50) NOT NULL DEFAULT '',
  "user_id_to" int8 NOT NULL DEFAULT 0,
  "comment_reply_content" varchar(255) NOT NULL DEFAULT '',
  "comment_reply_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "comment_reply_show_flag" int2 NOT NULL DEFAULT 1,
  "comment_reply_islook" int2 NOT NULL DEFAULT 0,
  "comment_reply_helpful_num"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "cms_article_comment_reply"."comment_reply_id" IS '评论回复编号';
COMMENT ON COLUMN "cms_article_comment_reply"."comment_id" IS '评论编号';
COMMENT ON COLUMN "cms_article_comment_reply"."comment_reply_parent_id" IS '回复父编号';
COMMENT ON COLUMN "cms_article_comment_reply"."article_id" IS '所属文章编号';
COMMENT ON COLUMN "cms_article_comment_reply"."user_id" IS '评论回复编号';
COMMENT ON COLUMN "cms_article_comment_reply"."user_name" IS '评论回复姓名';
COMMENT ON COLUMN "cms_article_comment_reply"."user_id_to" IS '评论回复用户编号';
COMMENT ON COLUMN "cms_article_comment_reply"."comment_reply_content" IS '评论回复内容';
COMMENT ON COLUMN "cms_article_comment_reply"."comment_reply_time" IS '评论回复时间';
COMMENT ON COLUMN "cms_article_comment_reply"."comment_reply_show_flag" IS '问答是否显示';
COMMENT ON COLUMN "cms_article_comment_reply"."comment_reply_islook" IS '是否已读(BOOL):1-已读;2-未读';
COMMENT ON COLUMN "cms_article_comment_reply"."comment_reply_helpful_num" IS '有帮助数';
COMMENT ON TABLE "cms_article_comment_reply" IS '问答回复表';

-- ----------------------------
-- Table structure for cms_article_comment_reply_helpful
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_comment_reply_helpful";
CREATE TABLE "cms_article_comment_reply_helpful" (
  "comment_reply_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "article_id" int8 NOT NULL DEFAULT 0,
  "comment_helpful_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "cms_article_comment_reply_helpful"."comment_reply_id" IS '评论编号';
COMMENT ON COLUMN "cms_article_comment_reply_helpful"."user_id" IS '点击用户编号';
COMMENT ON COLUMN "cms_article_comment_reply_helpful"."article_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_comment_reply_helpful"."comment_helpful_time" IS '评价时间';
COMMENT ON TABLE "cms_article_comment_reply_helpful" IS '商品评价有用投票表';

-- ----------------------------
-- Table structure for cms_article_group
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_group";
CREATE TABLE "cms_article_group" (
  "article_group_id" SERIAL8 NOT NULL,
  "article_group_title" varchar(60) NOT NULL DEFAULT '',
  "article_group_lang" varchar(5) NOT NULL DEFAULT '',
  "article_group_sort" int4 NOT NULL DEFAULT 0,
  "article_group_logo" varchar(100) NOT NULL DEFAULT '',
  "article_group_parent_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "cms_article_group"."article_group_id" IS '编号';
COMMENT ON COLUMN "cms_article_group"."article_group_title" IS '标题';
COMMENT ON COLUMN "cms_article_group"."article_group_lang" IS '语言';
COMMENT ON COLUMN "cms_article_group"."article_group_sort" IS '排序';
COMMENT ON COLUMN "cms_article_group"."article_group_logo" IS 'logo';
COMMENT ON COLUMN "cms_article_group"."article_group_parent_id" IS '上级分类编号';
COMMENT ON TABLE "cms_article_group" IS '网站初始化内容分组表';

-- ----------------------------
-- Table structure for cms_article_id_number
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_id_number";
CREATE TABLE "cms_article_id_number" (
  "article_id" SERIAL8 NOT NULL,
  "article_time" int8 NOT NULL DEFAULT 0,
  "article_order"int4 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "cms_article_id_number"."article_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_id_number"."article_time" IS '文章日期';
COMMENT ON COLUMN "cms_article_id_number"."article_order" IS '文章的页面序号，不使用的话一般为0';
COMMENT ON TABLE "cms_article_id_number" IS '文章序号表-暂时不用，为了优化高效，使用redis等';

-- ----------------------------
-- Table structure for cms_article_read
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_read";
CREATE TABLE "cms_article_read" (
  "read_id" SERIAL8 NOT NULL,
  "article_id" int4 NOT NULL DEFAULT 0,
  "read_ip" varchar(20) NOT NULL DEFAULT '',
  "read_time" date NOT NULL DEFAULT CURRENT_DATE
)
;
COMMENT ON COLUMN "cms_article_read"."read_id" IS '阅读编号';
COMMENT ON COLUMN "cms_article_read"."article_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_read"."read_ip" IS '阅读者ip';
COMMENT ON COLUMN "cms_article_read"."read_time" IS '阅读时间';
COMMENT ON TABLE "cms_article_read" IS '文章访问记录表';

-- ----------------------------
-- Table structure for cms_article_recommend
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_recommend";
CREATE TABLE "cms_article_recommend" (
  "recommend_id" SERIAL8 NOT NULL,
  "article_id" int4 NOT NULL DEFAULT 0,
  "recommend_type" varchar(255) NOT NULL DEFAULT 'slider',
  "recommend_image_url" varchar(100) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "cms_article_recommend"."recommend_id" IS '推荐编号';
COMMENT ON COLUMN "cms_article_recommend"."article_id" IS '文章编号';
COMMENT ON COLUMN "cms_article_recommend"."recommend_type" IS '推荐类型';
COMMENT ON COLUMN "cms_article_recommend"."recommend_image_url" IS '推荐图片地址';
COMMENT ON TABLE "cms_article_recommend" IS '推荐表';

-- ----------------------------
-- Table structure for cms_article_reply
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_reply";
CREATE TABLE "cms_article_reply" (
  "article_reply_id" SERIAL8 NOT NULL,
  "article_reply_parent_id" int8 NOT NULL DEFAULT 0,
  "article_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_name" varchar(50) NOT NULL DEFAULT '',
  "user_id_to" int8 NOT NULL DEFAULT 0,
  "user_name_to" varchar(50) NOT NULL DEFAULT '',
  "article_reply_content" varchar(255) NOT NULL DEFAULT '',
  "article_reply_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "article_reply_show_flag" int2 NOT NULL DEFAULT 1,
  "article_reply_islook"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "cms_article_reply"."article_reply_id" IS '评论回复编号';
COMMENT ON COLUMN "cms_article_reply"."article_reply_parent_id" IS '回复父编号';
COMMENT ON COLUMN "cms_article_reply"."article_id" IS '所属文章编号';
COMMENT ON COLUMN "cms_article_reply"."user_id" IS '评论回复编号';
COMMENT ON COLUMN "cms_article_reply"."user_name" IS '评论回复姓名';
COMMENT ON COLUMN "cms_article_reply"."user_id_to" IS '评论回复用户编号';
COMMENT ON COLUMN "cms_article_reply"."user_name_to" IS '评论回复用户名称';
COMMENT ON COLUMN "cms_article_reply"."article_reply_content" IS '评论回复内容';
COMMENT ON COLUMN "cms_article_reply"."article_reply_time" IS '评论回复时间';
COMMENT ON COLUMN "cms_article_reply"."article_reply_show_flag" IS '问答是否显示';
COMMENT ON COLUMN "cms_article_reply"."article_reply_islook" IS '是否已读(BOOL):1-已读;2-未读';
COMMENT ON TABLE "cms_article_reply" IS '问答回复表';

-- ----------------------------
-- Table structure for cms_article_tag
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_tag";
CREATE TABLE "cms_article_tag" (
  "tag_id" SERIAL8 NOT NULL,
  "tag_name" varchar(50) NOT NULL DEFAULT '',
  "tag_count" int4 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "cms_article_tag"."tag_id" IS '标签编号';
COMMENT ON COLUMN "cms_article_tag"."tag_name" IS '标签名称';
COMMENT ON COLUMN "cms_article_tag"."tag_count" IS '内容数量';
COMMENT ON COLUMN "cms_article_tag"."user_id" IS '用户编号';
COMMENT ON COLUMN "cms_article_tag"."version" IS '版本';
COMMENT ON TABLE "cms_article_tag" IS '文章标签表';

-- ----------------------------
-- Table structure for cms_article_tag_relationship
-- ----------------------------
DROP TABLE IF EXISTS "cms_article_tag_relationship";
CREATE TABLE "cms_article_tag_relationship" (
  "tag_relationship_id" SERIAL8 NOT NULL,
  "article_id" int4 NOT NULL DEFAULT 0,
  "tag_id" int4 NOT NULL DEFAULT 0,
  "tag_relationship_order"int4 NOT NULL DEFAULT 0
)
;
COMMENT ON TABLE "cms_article_tag_relationship" IS '文章标签关系表';

-- ----------------------------
-- Table structure for invoicing_stock_bill
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_stock_bill";
CREATE TABLE "invoicing_stock_bill" (
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "stock_bill_checked" bool NOT NULL DEFAULT false,
  "stock_bill_date" date NOT NULL DEFAULT CURRENT_DATE,
  "stock_bill_modify_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "stock_bill_time" numeric(20,0) NOT NULL DEFAULT 0,
  "bill_type_id" int4 NOT NULL DEFAULT 0,
  "stock_transport_type_id" int4 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "warehouse_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "stock_bill_remark" varchar(255) NOT NULL DEFAULT '',
  "employee_id" int8 NOT NULL DEFAULT 0,
  "admin_id" int8 NOT NULL DEFAULT 0,
  "stock_bill_other_money" numeric(20,6) NOT NULL DEFAULT 0,
  "stock_bill_amount" numeric(20,6) NOT NULL DEFAULT 0,
  "stock_bill_enable" bool NOT NULL DEFAULT true,
  "stock_bill_src_id" varchar(50) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_id" IS '购货(退货)单编号';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_checked" IS '是否审核(BOOL):1-已审核;  0-未审核';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_date" IS '单据日期';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_modify_time" IS '更新时间';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_time" IS '创建时间';
COMMENT ON COLUMN "invoicing_stock_bill"."bill_type_id" IS '业务类别purchase_type_id, sale_type_id(ENUM):2750-入库;2700-出库;2855-采购订单;2850-销售订单';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_transport_type_id" IS '库存类型(ENUM)';
COMMENT ON COLUMN "invoicing_stock_bill"."store_id" IS '所属店铺';
COMMENT ON COLUMN "invoicing_stock_bill"."warehouse_id" IS '所属仓库';
COMMENT ON COLUMN "invoicing_stock_bill"."order_id" IS '源单号码:一个订单一个出入库记录可以拆单';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_remark" IS '备注';
COMMENT ON COLUMN "invoicing_stock_bill"."employee_id" IS '经办人';
COMMENT ON COLUMN "invoicing_stock_bill"."admin_id" IS '制单人';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_other_money" IS '其它金额';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_amount" IS '单据金额';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_enable" IS '是否有效(BOOL):1-有效; 0-无效';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_src_id" IS '关联编号';
COMMENT ON TABLE "invoicing_stock_bill" IS '商品出入库单据表';

-- ----------------------------
-- Table structure for invoicing_stock_bill_item
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_stock_bill_item";
CREATE TABLE "invoicing_stock_bill_item" (
  "stock_bill_item_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_item_id" int8 NOT NULL DEFAULT 0,
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "product_id" int8 NOT NULL DEFAULT 0,
  "product_name" varchar(255) NOT NULL DEFAULT '',
  "item_id" int8 NOT NULL DEFAULT 0,
  "item_name" varchar(100) NOT NULL DEFAULT '',
  "bill_item_quantity" int8 NOT NULL DEFAULT 1,
  "bill_item_unit_price" numeric(10,2) NOT NULL DEFAULT 0,
  "bill_item_subtotal" numeric(16,2) NOT NULL DEFAULT 0,
  "unit_id" int4 NOT NULL DEFAULT 0,
  "warehouse_item_quantity" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "warehouse_id" int8 NOT NULL DEFAULT 0,
  "stock_transport_type_id" int4 NOT NULL DEFAULT 0,
  "bill_item_remark" varchar(255) NOT NULL DEFAULT '',
  "bill_type_id"int4 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "invoicing_stock_bill_item"."stock_bill_item_id" IS '编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."order_id" IS '源单号码';
COMMENT ON COLUMN "invoicing_stock_bill_item"."order_item_id" IS '订单商品表编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."stock_bill_id" IS '订单编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."product_name" IS '商品名称';
COMMENT ON COLUMN "invoicing_stock_bill_item"."item_id" IS '货品编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."item_name" IS '商品名称';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_quantity" IS '商品数量';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_unit_price" IS '单价';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_subtotal" IS '小计';
COMMENT ON COLUMN "invoicing_stock_bill_item"."unit_id" IS '单位编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."warehouse_item_quantity" IS '库存量';
COMMENT ON COLUMN "invoicing_stock_bill_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."warehouse_id" IS '所属仓库';
COMMENT ON COLUMN "invoicing_stock_bill_item"."stock_transport_type_id" IS '库存类型(ENUM)';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_remark" IS '备注';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_type_id" IS '业务类别(ENUM):2750-入库;2700-出库';
COMMENT ON TABLE "invoicing_stock_bill_item" IS '出入库单据item表';

-- ----------------------------
-- Table structure for invoicing_warehouse_base
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_warehouse_base";
CREATE TABLE "invoicing_warehouse_base" (
  "warehouse_id" SERIAL8 NOT NULL,
  "warehouse_number" varchar(60) NOT NULL DEFAULT '',
  "warehouse_name" varchar(120) NOT NULL DEFAULT '',
  "warehouse_address" varchar(255) NOT NULL DEFAULT '',
  "warehouse_type_id" int4 NOT NULL DEFAULT 0,
  "warehouse_enable" int2 NOT NULL DEFAULT 1,
  "warehouse_is_default" int2 NOT NULL DEFAULT 1,
  "warehouse_contact" varchar(20) NOT NULL DEFAULT '',
  "warehouse_phone" int4 NOT NULL DEFAULT 0,
  "warehouse_delivery_type" int2 NOT NULL DEFAULT 1,
  "warehouse_delivery_ids" varchar(255) NOT NULL DEFAULT '',
  "store_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_id" IS '仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_number" IS '仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_name" IS '仓库名称';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_address" IS '仓库地址';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_type_id" IS '仓库类型编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_enable" IS '仓库是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_is_default" IS '仓库是否默认(BOOL):0-非默认;1-默认仓库';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_contact" IS '仓库联系人';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_phone" IS '仓库联系方式';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_delivery_type" IS '发货属性(ENUM):1-发货仓库; 0-备货仓库';
COMMENT ON COLUMN "invoicing_warehouse_base"."warehouse_delivery_ids" IS '备货仓库编号(DOT)如果为发货仓库绑定的备货仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."store_id" IS '所属店铺';
COMMENT ON TABLE "invoicing_warehouse_base" IS '仓库仓库表 ';

-- ----------------------------
-- Table structure for invoicing_warehouse_item
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_warehouse_item";
CREATE TABLE "invoicing_warehouse_item" (
  "warehouse_item_id" SERIAL8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "unit_id" int4 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "category_id" int8 NOT NULL DEFAULT 0,
  "warehouse_id" int4 NOT NULL DEFAULT 0,
  "warehouse_item_cost" numeric(20,6) NOT NULL DEFAULT 0,
  "warehouse_item_quantity" int8 NOT NULL DEFAULT 0,
  "warehouse_item_lock_quantity" int8 NOT NULL DEFAULT 0,
  "warehouse_item_quantity_min" int4 NOT NULL DEFAULT 0,
  "warehouse_item_quantity_max" int4 NOT NULL DEFAULT 0,
  "store_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_item_id" IS '仓库商品编号';
COMMENT ON COLUMN "invoicing_warehouse_item"."product_id" IS '商品编号（冗余）';
COMMENT ON COLUMN "invoicing_warehouse_item"."unit_id" IS '商品单位id（冗余）';
COMMENT ON COLUMN "invoicing_warehouse_item"."item_id" IS 'SKU';
COMMENT ON COLUMN "invoicing_warehouse_item"."category_id" IS '所属分类';
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_id" IS '仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_item_cost" IS '成本';
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_item_quantity" IS '数量';
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_item_lock_quantity" IS '锁定库存:实际库存-锁定库存=可售库存	';
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_item_quantity_min" IS '最小库存';
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_item_quantity_max" IS '最大库存';
COMMENT ON COLUMN "invoicing_warehouse_item"."store_id" IS '所属店铺';
COMMENT ON TABLE "invoicing_warehouse_item" IS '商品SKU存放详情表';

-- ----------------------------
-- Table structure for live_user_apply
-- ----------------------------
DROP TABLE IF EXISTS "live_user_apply";
CREATE TABLE "live_user_apply" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "wechat_code" varchar(255) NOT NULL DEFAULT '',
  "apply_state" int2 NOT NULL DEFAULT 1,
  "apply_time" numeric(20,0) NOT NULL DEFAULT 0,
  "apply_verify_time" numeric(20,0) NOT NULL DEFAULT 0,
  "apply_verify_remark" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "live_user_apply"."user_id" IS '用户编号';
COMMENT ON COLUMN "live_user_apply"."wechat_code" IS '微信号';
COMMENT ON COLUMN "live_user_apply"."apply_state" IS '审核状态(ENUM):1-提交；2-已审核通过；3-审核拒绝；';
COMMENT ON COLUMN "live_user_apply"."apply_time" IS '申请时间';
COMMENT ON COLUMN "live_user_apply"."apply_verify_time" IS '审核时间';
COMMENT ON COLUMN "live_user_apply"."apply_verify_remark" IS '审核文字';
COMMENT ON TABLE "live_user_apply" IS '主播申请管理';

-- ----------------------------
-- Table structure for live_user_room
-- ----------------------------
DROP TABLE IF EXISTS "live_user_room";
CREATE TABLE "live_user_room" (
  "room_id" SERIAL8 NOT NULL,
  "room_name" varchar(255) NOT NULL DEFAULT '',
  "room_slogan" varchar(255) NOT NULL DEFAULT '',
  "room_pwd" varchar(255) NOT NULL DEFAULT '',
  "room_is_microphone" bool NOT NULL DEFAULT false,
  "room_pattern" int2 NOT NULL DEFAULT 0,
  "room_logo" varchar(255) NOT NULL DEFAULT '',
  "room_poster" varchar(255) NOT NULL DEFAULT '',
  "user_id" int8 NOT NULL DEFAULT 0,
  "room_state" bool NOT NULL DEFAULT false,
  "room_enable" bool NOT NULL DEFAULT true,
  "room_stime" int8 NOT NULL DEFAULT 0,
  "room_etime" int8 NOT NULL DEFAULT 0,
  "room_video" varchar(255) NOT NULL DEFAULT '',
  "item_ids" varchar(1024) NOT NULL DEFAULT '',
  "item_id" int8 NOT NULL DEFAULT 0,
  "live_tag_name" varchar(1024) NOT NULL DEFAULT '',
  "live_virtual_click_num" int4 NOT NULL DEFAULT 0,
  "live_virtual_like_num" int4 NOT NULL DEFAULT 0,
  "live_click_num" int4 NOT NULL DEFAULT 0,
  "live_like_num" int4 NOT NULL DEFAULT 0,
  "room_recommend" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "live_user_room"."room_id" IS '房间编号';
COMMENT ON COLUMN "live_user_room"."room_name" IS '房间名称';
COMMENT ON COLUMN "live_user_room"."room_slogan" IS '口号';
COMMENT ON COLUMN "live_user_room"."room_pwd" IS '房间密码';
COMMENT ON COLUMN "live_user_room"."room_is_microphone" IS '连麦权限(BOOL):0-无;1-有权限';
COMMENT ON COLUMN "live_user_room"."room_pattern" IS '直播模式(ENUM):1-视频模式;2-纯音模式';
COMMENT ON COLUMN "live_user_room"."room_logo" IS '房间LOGO';
COMMENT ON COLUMN "live_user_room"."room_poster" IS '房间封面';
COMMENT ON COLUMN "live_user_room"."user_id" IS '用户编号';
COMMENT ON COLUMN "live_user_room"."room_state" IS '直播状态(BOOL):0-离线;1-直播中';
COMMENT ON COLUMN "live_user_room"."room_enable" IS '禁止状态(BOOL):0-禁止;1-允许';
COMMENT ON COLUMN "live_user_room"."room_stime" IS '直播时间';
COMMENT ON COLUMN "live_user_room"."room_etime" IS '结束时间';
COMMENT ON COLUMN "live_user_room"."room_video" IS '房间视频';
COMMENT ON COLUMN "live_user_room"."item_ids" IS '关联商品(DOT)';
COMMENT ON COLUMN "live_user_room"."item_id" IS '重点商品';
COMMENT ON COLUMN "live_user_room"."live_tag_name" IS '直播便签(DOT)';
COMMENT ON COLUMN "live_user_room"."live_virtual_click_num" IS '虚拟观看数';
COMMENT ON COLUMN "live_user_room"."live_virtual_like_num" IS '虚拟人气数';
COMMENT ON COLUMN "live_user_room"."live_click_num" IS '观看数';
COMMENT ON COLUMN "live_user_room"."live_like_num" IS '人气数';
COMMENT ON COLUMN "live_user_room"."room_recommend" IS '是否推荐(ENUM):1-是; 0-否';
COMMENT ON TABLE "live_user_room" IS '主播管理';

-- ----------------------------
-- Table structure for marketing_activity_base
-- ----------------------------
DROP TABLE IF EXISTS "marketing_activity_base";
CREATE TABLE "marketing_activity_base" (
  "act_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "act_name" varchar(200) NOT NULL DEFAULT '',
  "act_state" int2 NOT NULL DEFAULT 1,
  "act_type_id" int4[] NOT NULL DEFAULT '{}',
  "act_rule" JSON NOT NULL DEFAULT '{}',
  "act_validity_type" varchar(50) NOT NULL DEFAULT 'Forever',
  "act_validity_rule" JSON NOT NULL DEFAULT '{}',
  "act_start_at" timestamp(6) NOT NULL,
  "act_end_at" timestamp(6) NOT NULL,
  "act_receive_type" varchar(50) NOT NULL DEFAULT 'GetIt',
  "act_receive_rule" JSON NOT NULL DEFAULT '{}',
  "act_receive_limit" int2 NOT NULL DEFAULT -1,
  "act_overdue_disposal" varchar(50) NOT NULL DEFAULT '',
  "act_back_color" varchar(50) NOT NULL DEFAULT '',
  "act_back_image" text NOT NULL DEFAULT '',
  "act_remark" text NOT NULL DEFAULT '',
  "act_setting" JSON NOT NULL DEFAULT '{}',
  "act_protocol_confirm" bool NOT NULL DEFAULT false,
  "custom_srv_phone" varchar(255) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "marketing_activity_base"."act_id" IS '权益卡编号';
COMMENT ON COLUMN "marketing_activity_base"."store_id" IS '发放人店铺编号';
COMMENT ON COLUMN "marketing_activity_base"."user_id" IS '发放人';
COMMENT ON COLUMN "marketing_activity_base"."act_name" IS '活动名称';
COMMENT ON COLUMN "marketing_activity_base"."act_back_color" IS '活动背景色';
COMMENT ON COLUMN "marketing_activity_base"."act_back_image" IS '活动背图片';
COMMENT ON COLUMN "marketing_activity_base"."act_remark" IS '活动须知';
COMMENT ON COLUMN "marketing_activity_base"."act_state" IS '活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭';
COMMENT ON COLUMN "marketing_activity_base"."act_type_id" IS '权益类型: 1001 会员价；1002 打折；1003 包邮';
COMMENT ON COLUMN "marketing_activity_base"."act_rule" IS '活动规则(JSON):不检索';
COMMENT ON COLUMN "marketing_activity_base"."act_validity_type" IS '卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；';
COMMENT ON COLUMN "marketing_activity_base"."act_validity_rule" IS '卡有效期规则';
COMMENT ON COLUMN "marketing_activity_base"."act_start_at" IS '活动开始时间，用于检索';
COMMENT ON COLUMN "marketing_activity_base"."act_end_at" IS '活动结束时间，用于检索';
COMMENT ON COLUMN "marketing_activity_base"."act_receive_type" IS '领取类型：GetIt 直接领取；Pay 付费领取；Condition 满足条件领取';
COMMENT ON COLUMN "marketing_activity_base"."act_receive_rule" IS '领取规则：{}';
COMMENT ON COLUMN "marketing_activity_base"."act_receive_limit" IS '领取限制，用于检索：-1 不限次数，>0 限制次数';
COMMENT ON COLUMN "marketing_activity_base"."act_overdue_disposal" IS '过期处置：NoEnjoy 无法享受该权益卡；';
COMMENT ON COLUMN "marketing_activity_base"."act_setting" IS '激活设置';
COMMENT ON COLUMN "marketing_activity_base"."act_protocol_confirm" IS '协议确认';
COMMENT ON COLUMN "marketing_activity_base"."custom_srv_phone" IS '客服电话';
COMMENT ON TABLE "marketing_activity_base" IS '权益表';
-- ----------------------------
-- Primary Key structure for table marketing_activity_base
-- ----------------------------
ALTER TABLE "marketing_activity_base" ADD CONSTRAINT "marketing_activity_base_pkey" PRIMARY KEY ("act_id");

-- ----------------------------
-- Table structure for marketing_activity_item
-- ----------------------------
DROP TABLE IF EXISTS "marketing_activity_item";
CREATE TABLE "marketing_activity_item" (
  "act_item_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "user_id" int8 NOT NULL,
  "product_id" int8 NOT NULL,
  "item_id" int8 NOT NULL,
  "act_id" int8 NOT NULL,
  "act_type_id" int4 NOT NULL,
  "act_type_key" varchar(50) NOT NULL,
  "act_type_value" numeric(20,0) NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "marketing_activity_item"."act_item_id" IS '商品表编号';
COMMENT ON COLUMN "marketing_activity_item"."store_id" IS '发放人店铺编号';
COMMENT ON COLUMN "marketing_activity_item"."user_id" IS '发放人';
COMMENT ON COLUMN "marketing_activity_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "marketing_activity_item"."item_id" IS '商品编号';
COMMENT ON COLUMN "marketing_activity_item"."act_id" IS '权益卡编号';
COMMENT ON COLUMN "marketing_activity_item"."act_type_id" IS '活动类型编号';
COMMENT ON COLUMN "marketing_activity_item"."act_type_key" IS '权益子类型：SetPrice 指定价格；Discount 打折；Reduce 减价';
COMMENT ON COLUMN "marketing_activity_item"."act_type_value" IS '权益子类型值';
COMMENT ON TABLE "marketing_activity_item" IS '参与活动商品表';

-- ----------------------------
-- Primary Key structure for table marketing_activity_item
-- ----------------------------
ALTER TABLE "marketing_activity_item" ADD CONSTRAINT "marketing_activity_item_pkey" PRIMARY KEY ("act_item_id");

-- ----------------------------
-- Table structure for marketing_activity_item
-- ----------------------------
DROP TABLE IF EXISTS "marketing_activity_record";
CREATE TABLE "marketing_activity_record" (
  "act_record_id" SERIAL8 NOT NULL,
  "act_id" int8 NOT NULL DEFAULT 0,
  "act_name" varchar(200) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "buyer_id" int8 NOT NULL DEFAULT 0,
  "state" int8 NOT NULL DEFAULT 1,
  "act_validity_type" varchar(50) NOT NULL DEFAULT 'Forever',
  "act_end_at" timestamp(6) NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "marketing_activity_record"."act_record_id" IS '领卡记录编号';
COMMENT ON COLUMN "marketing_activity_record"."act_id" IS '权益卡编号';
COMMENT ON COLUMN "marketing_activity_record"."act_name" IS '权益卡名称';
COMMENT ON COLUMN "marketing_activity_record"."store_id" IS '发放人店铺编号';
COMMENT ON COLUMN "marketing_activity_record"."user_id" IS '发放人';
COMMENT ON COLUMN "marketing_activity_record"."buyer_store_id" IS '申请人店铺编号';
COMMENT ON COLUMN "marketing_activity_record"."buyer_id" IS '申请人';
COMMENT ON COLUMN "marketing_activity_record"."state" IS '活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭';
COMMENT ON COLUMN "marketing_activity_record"."act_validity_type" IS '卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；';
COMMENT ON COLUMN "marketing_activity_record"."act_end_at" IS '活动结束时间，用于检索';
COMMENT ON TABLE "marketing_activity_record" IS '领卡记录';

-- ----------------------------
-- Primary Key structure for table marketing_activity_item
-- ----------------------------
ALTER TABLE "marketing_activity_record" ADD CONSTRAINT "marketing_activity_record_pkey" PRIMARY KEY ("act_record_id");

-- ----------------------------
-- Table structure for marketing_activity_type
-- ----------------------------
DROP TABLE IF EXISTS "marketing_activity_type";
CREATE TABLE "marketing_activity_type" (
  "activity_type_id" SERIAL8 NOT NULL,
  "activity_type_name" varchar(50) NOT NULL DEFAULT '',
  "activity_type_title" varchar(50) NOT NULL DEFAULT '',
  "activity_type_icon" varchar(50) NOT NULL DEFAULT '',
  "activity_type_introduce" varchar(100) NOT NULL DEFAULT '',
  "activity_type_prize" varchar(5000) NOT NULL DEFAULT '',
  "activity_type_sort" int4 NOT NULL DEFAULT 0,
  "activity_type_enable" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "marketing_activity_type"."activity_type_id" IS '类型编号';
COMMENT ON COLUMN "marketing_activity_type"."activity_type_name" IS '类型名称';
COMMENT ON COLUMN "marketing_activity_type"."activity_type_title" IS '类型标题';
COMMENT ON COLUMN "marketing_activity_type"."activity_type_icon" IS '类型图标';
COMMENT ON COLUMN "marketing_activity_type"."activity_type_introduce" IS '活动介绍';
COMMENT ON COLUMN "marketing_activity_type"."activity_type_prize" IS '活动奖励(JSON):待扩展';
COMMENT ON COLUMN "marketing_activity_type"."activity_type_sort" IS '活动排序';
COMMENT ON COLUMN "marketing_activity_type"."activity_type_enable" IS '是否启用(BOOL):0-不启用;1-启用';
COMMENT ON TABLE "marketing_activity_type" IS '活动类型表';

-- ----------------------------
-- Table structure for o2o_chain_base
-- ----------------------------
DROP TABLE IF EXISTS "o2o_chain_base";
CREATE TABLE "o2o_chain_base" (
  "chain_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0,
  "chain_name" varchar(20) NOT NULL DEFAULT '',
  "chain_intl" varchar(6) NOT NULL DEFAULT '+86',
  "chain_mobile" numeric(20,0) NOT NULL DEFAULT 0,
  "chain_telephone" varchar(30) NOT NULL DEFAULT '',
  "chain_contacter" varchar(20) NOT NULL DEFAULT '',
  "chain_lng" float8 NOT NULL,
  "chain_lat" float8 NOT NULL,
  "chain_district_info" varchar(255) NOT NULL DEFAULT '',
  "chain_district_id" varchar(255) NOT NULL DEFAULT '',
  "chain_address" varchar(255) NOT NULL DEFAULT '',
  "chain_opening_hours" varchar(255) NOT NULL DEFAULT '',
  "chain_close_hours" varchar(255) NOT NULL DEFAULT '',
  "chain_traffic_line" varchar(255) NOT NULL DEFAULT '',
  "chain_img" varchar(255) NOT NULL DEFAULT '',
  "chain_time" numeric(20,0) NOT NULL DEFAULT 0,
  "chain_category_id"int4 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "o2o_chain_base"."chain_id" IS '门店编号';
COMMENT ON COLUMN "o2o_chain_base"."store_id" IS '所属店铺';
COMMENT ON COLUMN "o2o_chain_base"."chain_name" IS '门店名称';
COMMENT ON COLUMN "o2o_chain_base"."chain_intl" IS '国家编码';
COMMENT ON COLUMN "o2o_chain_base"."chain_mobile" IS '手机号码';
COMMENT ON COLUMN "o2o_chain_base"."chain_telephone" IS '联系电话';
COMMENT ON COLUMN "o2o_chain_base"."chain_contacter" IS '联系人';
COMMENT ON COLUMN "o2o_chain_base"."chain_lng" IS '经度';
COMMENT ON COLUMN "o2o_chain_base"."chain_lat" IS '纬度';
COMMENT ON COLUMN "o2o_chain_base"."chain_district_info" IS '地区';
COMMENT ON COLUMN "o2o_chain_base"."chain_district_id" IS '地区编号';
COMMENT ON COLUMN "o2o_chain_base"."chain_address" IS '实体店铺详细地址';
COMMENT ON COLUMN "o2o_chain_base"."chain_opening_hours" IS '营业时间';
COMMENT ON COLUMN "o2o_chain_base"."chain_close_hours" IS '打烊时间';
COMMENT ON COLUMN "o2o_chain_base"."chain_traffic_line" IS '交通路线';
COMMENT ON COLUMN "o2o_chain_base"."chain_img" IS '门店图片';
COMMENT ON COLUMN "o2o_chain_base"."chain_time" IS '添加时间';
COMMENT ON COLUMN "o2o_chain_base"."chain_category_id" IS '门店类型';
COMMENT ON TABLE "o2o_chain_base" IS '门店表';

-- ----------------------------
-- Table structure for o2o_chain_category
-- ----------------------------
DROP TABLE IF EXISTS "o2o_chain_category";
CREATE TABLE "o2o_chain_category" (
  "chain_category_id" SERIAL8 NOT NULL,
  "store_id" int4 NOT NULL DEFAULT 0,
  "chain_category_name" varchar(255) NOT NULL DEFAULT '',
  "chain_category_pid" int4 NOT NULL DEFAULT 0,
  "chain_category_sort" int2 NOT NULL DEFAULT 0,
  "chain_category_enable" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "o2o_chain_category"."chain_category_id" IS '主键编号';
COMMENT ON COLUMN "o2o_chain_category"."store_id" IS '店铺编号';
COMMENT ON COLUMN "o2o_chain_category"."chain_category_name" IS '门店分类名称';
COMMENT ON COLUMN "o2o_chain_category"."chain_category_pid" IS '子级分类';
COMMENT ON COLUMN "o2o_chain_category"."chain_category_sort" IS '排序';
COMMENT ON COLUMN "o2o_chain_category"."chain_category_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON TABLE "o2o_chain_category" IS '门店分类';

-- ----------------------------
-- Table structure for o2o_chain_item
-- ----------------------------
DROP TABLE IF EXISTS "o2o_chain_item";
CREATE TABLE "o2o_chain_item" (
  "chain_item_id" SERIAL8 NOT NULL,
  "chain_id" int4 NOT NULL DEFAULT 0,
  "store_id" int4 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "chain_item_quantity" int8 NOT NULL DEFAULT 0,
  "chain_item_unit_price" numeric(10,2) NOT NULL DEFAULT 0,
  "category_id" int4 NOT NULL DEFAULT 0,
  "store_category_ids" varchar(50) NOT NULL DEFAULT '',
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "o2o_chain_item"."chain_item_id" IS '商品编号';
COMMENT ON COLUMN "o2o_chain_item"."chain_id" IS '门店编号';
COMMENT ON COLUMN "o2o_chain_item"."store_id" IS '商店编号';
COMMENT ON COLUMN "o2o_chain_item"."item_id" IS '商品编号';
COMMENT ON COLUMN "o2o_chain_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "o2o_chain_item"."chain_item_quantity" IS '商品库存';
COMMENT ON COLUMN "o2o_chain_item"."chain_item_unit_price" IS '门店单价';
COMMENT ON COLUMN "o2o_chain_item"."category_id" IS '商品分类';
COMMENT ON COLUMN "o2o_chain_item"."store_category_ids" IS '分类编号(DOT)';
COMMENT ON COLUMN "o2o_chain_item"."version" IS '版本';
COMMENT ON TABLE "o2o_chain_item" IS '门店商品表';

-- ----------------------------
-- Table structure for o2o_chain_user
-- ----------------------------
DROP TABLE IF EXISTS "o2o_chain_user";
CREATE TABLE "o2o_chain_user" (
  "chain_user_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "rights_group_id" varchar(100) NOT NULL DEFAULT '',
  "chain_user_is_admin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "o2o_chain_user"."chain_user_id" IS '门店用户编号';
COMMENT ON COLUMN "o2o_chain_user"."user_id" IS '会员编号';
COMMENT ON COLUMN "o2o_chain_user"."chain_id" IS '所属门店';
COMMENT ON COLUMN "o2o_chain_user"."store_id" IS '店铺编号';
COMMENT ON COLUMN "o2o_chain_user"."rights_group_id" IS '组编号(DOT)';
COMMENT ON COLUMN "o2o_chain_user"."chain_user_is_admin" IS '是否管理员(BOOL):0-普通员工; 1-管理员';
COMMENT ON TABLE "o2o_chain_user" IS '门店用户表';

-- ----------------------------
-- Table structure for pay_base_bank
-- ----------------------------
DROP TABLE IF EXISTS "pay_base_bank";
CREATE TABLE "pay_base_bank" (
  "bank_id" SERIAL8 NOT NULL,
  "bank_name" varchar(120) NOT NULL DEFAULT '',
  "bank_remark" varchar(255) NOT NULL DEFAULT '',
  "bank_order" int2 NOT NULL DEFAULT 0,
  "bank_enable" int2 NOT NULL DEFAULT 0,
  "settlement_account_type_id"int4 NOT NULL DEFAULT 1004
)
;
COMMENT ON COLUMN "pay_base_bank"."bank_id" IS '银行编号';
COMMENT ON COLUMN "pay_base_bank"."bank_name" IS '银行名称';
COMMENT ON COLUMN "pay_base_bank"."bank_remark" IS '备注';
COMMENT ON COLUMN "pay_base_bank"."bank_order" IS '排序';
COMMENT ON COLUMN "pay_base_bank"."bank_enable" IS '是否启用(BOOL):1-启用;0-禁用';
COMMENT ON COLUMN "pay_base_bank"."settlement_account_type_id" IS '账户类别(ENUM):1001-微信;1002-支付宝;1003-现金;1004-银行';
COMMENT ON TABLE "pay_base_bank" IS '结算银行记录表';

-- ----------------------------
-- Table structure for pay_card_history
-- ----------------------------
DROP TABLE IF EXISTS "pay_card_history";
CREATE TABLE "pay_card_history" (
  "card_history_id" SERIAL8 NOT NULL,
  "card_code" varchar(50) NOT NULL DEFAULT '',
  "card_type_id" int4 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "card_history_value" numeric(20,6) NOT NULL DEFAULT 0,
  "user_recharge_card" numeric(20,6) NOT NULL DEFAULT 0,
  "card_history_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "card_history_remark" varchar(255) NOT NULL DEFAULT '',
  "card_write_code" varchar(50) NOT NULL DEFAULT '',
  "card_is_use" bool NOT NULL DEFAULT false,
  "operation_user_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_card_history"."card_history_id" IS '卡片使用记录';
COMMENT ON COLUMN "pay_card_history"."card_code" IS '卡号';
COMMENT ON COLUMN "pay_card_history"."card_type_id" IS '卡片编号';
COMMENT ON COLUMN "pay_card_history"."user_id" IS '用户编号';
COMMENT ON COLUMN "pay_card_history"."card_history_value" IS '改变额度';
COMMENT ON COLUMN "pay_card_history"."user_recharge_card" IS '当前额度';
COMMENT ON COLUMN "pay_card_history"."card_history_time" IS '卡牌生成时间';
COMMENT ON COLUMN "pay_card_history"."order_id" IS '所属订单编号';
COMMENT ON COLUMN "pay_card_history"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_card_history"."card_history_remark" IS '备注';
COMMENT ON COLUMN "pay_card_history"."card_write_code" IS '卡号';
COMMENT ON COLUMN "pay_card_history"."card_is_use" IS '是否已经使用(BOOL):0-未使用;1-已使用';
COMMENT ON COLUMN "pay_card_history"."operation_user_id" IS '操作人员';
COMMENT ON TABLE "pay_card_history" IS '卡片使用记录表';

-- ----------------------------
-- Table structure for pay_card_info
-- ----------------------------
DROP TABLE IF EXISTS "pay_card_info";
CREATE TABLE "pay_card_info" (
  "card_code" varchar(50) NOT NULL DEFAULT '',
  "card_password" varchar(20) NOT NULL DEFAULT '',
  "card_type_id" int4 NOT NULL DEFAULT 0,
  "card_fetch_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "card_media_id" int4 NOT NULL DEFAULT 0,
  "server_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_account" varchar(100) NOT NULL DEFAULT '',
  "card_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "store_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "card_write_code" varchar(1024) NOT NULL DEFAULT '',
  "card_type_image" varchar(255) NOT NULL DEFAULT '',
  "order_is_paid" int4 NOT NULL DEFAULT 3010,
  "card_rule" varchar(10240) NOT NULL DEFAULT '',
  "card_type_name" varchar(100) NOT NULL DEFAULT '',
  "card_type_prize" varchar(1024) NOT NULL DEFAULT '',
  "card_is_effective" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "pay_card_info"."card_code" IS '卡片激活码';
COMMENT ON COLUMN "pay_card_info"."card_password" IS '卡片密码';
COMMENT ON COLUMN "pay_card_info"."card_type_id" IS '卡片编号';
COMMENT ON COLUMN "pay_card_info"."card_fetch_time" IS '领奖时间';
COMMENT ON COLUMN "pay_card_info"."card_media_id" IS '媒体编号';
COMMENT ON COLUMN "pay_card_info"."server_id" IS '领卡人的服务编号';
COMMENT ON COLUMN "pay_card_info"."user_id" IS '用户编号';
COMMENT ON COLUMN "pay_card_info"."user_account" IS '领卡人账号';
COMMENT ON COLUMN "pay_card_info"."card_time" IS '卡牌生成时间';
COMMENT ON COLUMN "pay_card_info"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_card_info"."order_id" IS '订单编号';
COMMENT ON COLUMN "pay_card_info"."card_write_code" IS '核销码';
COMMENT ON COLUMN "pay_card_info"."card_type_image" IS '卡片Logo';
COMMENT ON COLUMN "pay_card_info"."order_is_paid" IS '付款状态(ENUM):3010-未付款;3013-已付款';
COMMENT ON COLUMN "pay_card_info"."card_rule" IS '卡片简介';
COMMENT ON COLUMN "pay_card_info"."card_type_name" IS '类型名称';
COMMENT ON COLUMN "pay_card_info"."card_type_prize" IS '类型奖品';
COMMENT ON COLUMN "pay_card_info"."card_is_effective" IS '是否有效(BOOL):0-无效;1-有效';
COMMENT ON TABLE "pay_card_info" IS '卡片信息表';

-- ----------------------------
-- Table structure for pay_card_type
-- ----------------------------
DROP TABLE IF EXISTS "pay_card_type";
CREATE TABLE "pay_card_type" (
  "card_type_id" SERIAL8 NOT NULL,
  "card_type_name" varchar(100) NOT NULL DEFAULT '',
  "card_type_prize" varchar(1024) NOT NULL DEFAULT '',
  "card_type_desc" varchar(255) NOT NULL DEFAULT '',
  "card_type_starttime" numeric(20,0) NOT NULL DEFAULT 0,
  "card_type_endtime" numeric(20,0) NOT NULL DEFAULT 0,
  "card_type_image" varchar(255) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "item_id" varchar(255) NOT NULL DEFAULT '',
  "card_use_num" int8 NOT NULL DEFAULT 0,
  "card_state" int2 NOT NULL DEFAULT 1,
  "pay_type"int8 NOT NULL DEFAULT 1
)
;
COMMENT ON COLUMN "pay_card_type"."card_type_id" IS '卡片类型编号';
COMMENT ON COLUMN "pay_card_type"."card_type_name" IS '类型名称';
COMMENT ON COLUMN "pay_card_type"."card_type_prize" IS '类型奖品';
COMMENT ON COLUMN "pay_card_type"."card_type_desc" IS '类型描述';
COMMENT ON COLUMN "pay_card_type"."card_type_starttime" IS '有效开始时间';
COMMENT ON COLUMN "pay_card_type"."card_type_endtime" IS '有效结束时间';
COMMENT ON COLUMN "pay_card_type"."card_type_image" IS '卡片Logo';
COMMENT ON COLUMN "pay_card_type"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_card_type"."item_id" IS '次卡可使用的商品(DOT)';
COMMENT ON COLUMN "pay_card_type"."card_use_num" IS '使用次数或数量';
COMMENT ON COLUMN "pay_card_type"."card_state" IS '活动状态(ENUM):0-未开启;1-正常;2-已结束;3-管理员关闭;4-商家关闭';
COMMENT ON COLUMN "pay_card_type"."pay_type" IS '卡片类型(1:充值卡,2次卡,3券码,4权益包)';
COMMENT ON TABLE "pay_card_type" IS '卡片基础信息表';

-- ----------------------------
-- Table structure for pay_consume_combine
-- ----------------------------
DROP TABLE IF EXISTS "pay_consume_combine";
CREATE TABLE "pay_consume_combine"
(
  "ctc_id"     varchar(35)   NOT NULL DEFAULT '',
  "order_ids"  varchar(1024) NOT NULL DEFAULT '',
  "ext_param" varchar(1024) NOT NULL DEFAULT '',
  "created_at" timestamp     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "pay_consume_combine"."ctc_id" IS '交易编号-每次支付重新生成';
COMMENT ON COLUMN "pay_consume_combine"."order_ids" IS '订单编号(DOT),最多支32 个';
COMMENT ON COLUMN "pay_consume_combine"."ext_param" IS '预留字段，扩展参数';
COMMENT ON COLUMN "pay_consume_combine"."created_at" IS '创建时间';
COMMENT ON COLUMN "pay_consume_combine"."updated_at" IS '更新时间';
COMMENT ON TABLE "pay_consume_combine" IS '合并支付表-每次支付重新生成';

-- ----------------------------
-- Table structure for pay_yop_history
-- ----------------------------
DROP TABLE IF EXISTS "pay_yop_history";
CREATE TABLE "pay_yop_history"
(
  "pid"        SERIAL8       NOT NULL,
  "method"     varchar(20)   NOT NULL DEFAULT '',
  "url"        varchar(1024) NOT NULL DEFAULT '',
  "req_body"   text          NOT NULL DEFAULT '',
  "res_body"   text          NOT NULL DEFAULT '',
  "call_type"  varchar(20)   NOT NULL DEFAULT '',
  "created_at" timestamp     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (pid)
)
;
COMMENT ON COLUMN "pay_yop_history"."pid" IS '自增 id';
COMMENT ON COLUMN "pay_yop_history"."method" IS '请求方法';
COMMENT ON COLUMN "pay_yop_history"."url" IS '请求 url';
COMMENT ON COLUMN "pay_yop_history"."req_body" IS '请求 body';
COMMENT ON COLUMN "pay_yop_history"."res_body" IS '响应 body';
COMMENT ON COLUMN "pay_yop_history"."call_type" IS '请求类型，request、notify';
COMMENT ON COLUMN "pay_yop_history"."created_at" IS '创建时间';
COMMENT ON TABLE "pay_yop_history" IS '与易宝交互历史';

-- ----------------------------
-- Table structure for pay_consume_deposit
-- ----------------------------
DROP TABLE IF EXISTS "pay_consume_deposit";
CREATE TABLE "pay_consume_deposit" (
  "deposit_id" SERIAL8 NOT NULL,
  "deposit_no" varchar(50) NOT NULL DEFAULT '',
  "deposit_trade_no" varchar(50) NOT NULL DEFAULT '',
  "deposit_other_trade_no" varchar(50) NOT NULL DEFAULT '',
  "order_id" varchar(1024) NOT NULL DEFAULT '',
  "payment_channel_id" int4 NOT NULL DEFAULT 0,
  "deposit_subject" varchar(300) NOT NULL DEFAULT '',
  "deposit_payment_type" int4 NOT NULL DEFAULT 0,
  "deposit_trade_status" varchar(30) NOT NULL DEFAULT '',
  "deposit_seller_id" varchar(30) NOT NULL DEFAULT '',
  "deposit_seller_email" varchar(100) NOT NULL DEFAULT '',
  "deposit_buyer_id" varchar(30) NOT NULL DEFAULT '',
  "deposit_buyer_email" varchar(100) NOT NULL DEFAULT '',
  "currency_id" int8 NOT NULL DEFAULT 0,
  "currency_symbol_left" varchar(12) NOT NULL DEFAULT '￥',
  "deposit_total_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "deposit_quantity" int8 NOT NULL DEFAULT 1,
  "deposit_price" numeric(10,2) NOT NULL DEFAULT 0,
  "deposit_body" varchar(100) NOT NULL DEFAULT '',
  "deposit_is_total_fee_adjust" int2 NOT NULL DEFAULT 0,
  "deposit_use_coupon" int2 NOT NULL DEFAULT 0,
  "deposit_discount" numeric(6,3) NOT NULL DEFAULT 0,
  "deposit_notify_time" varchar(50) NOT NULL DEFAULT '',
  "deposit_notify_type" varchar(100) NOT NULL DEFAULT '',
  "deposit_notify_context" text NOT NULL DEFAULT '',
  "deposit_sign_type" varchar(100) NOT NULL DEFAULT '',
  "deposit_sign" varchar(200) NOT NULL DEFAULT '',
  "deposit_extra_param" varchar(5120) NOT NULL DEFAULT '',
  "deposit_service" varchar(20) NOT NULL DEFAULT '',
  "deposit_state" int2 NOT NULL DEFAULT 0,
  "deposit_async" bool NOT NULL DEFAULT false,
  "deposit_review" bool NOT NULL DEFAULT false,
  "deposit_enable" bool NOT NULL DEFAULT true,
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "deposit_time" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_consume_deposit"."deposit_id" IS '支付流水号';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_no" IS '商城支付编号';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_trade_no" IS '交易订单号:支付宝订单，微信订单号';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_other_trade_no" IS '其他支付号：易宝订单号';
COMMENT ON COLUMN "pay_consume_deposit"."order_id" IS '商户网站唯一订单号(DOT):合并支付则为多个订单号, 没有创建联合支付交易号';
COMMENT ON COLUMN "pay_consume_deposit"."payment_channel_id" IS '支付渠道';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_subject" IS '商品名称';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_payment_type" IS '支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付; ';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_trade_status" IS '交易状态';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_seller_id" IS '卖家户号:支付宝etc';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_seller_email" IS '卖家支付账号';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_buyer_id" IS '买家支付用户号';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_buyer_email" IS '买家支付账号';
COMMENT ON COLUMN "pay_consume_deposit"."currency_id" IS '货币编号';
COMMENT ON COLUMN "pay_consume_deposit"."currency_symbol_left" IS '左符号';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_total_fee" IS '交易金额';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_quantity" IS '购买数量';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_price" IS '商品单价';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_body" IS '商品描述';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_is_total_fee_adjust" IS '是否调整总价';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_use_coupon" IS '是否使用红包买家';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_discount" IS '折扣';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_notify_time" IS '通知时间';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_notify_type" IS '通知类型，yop 易宝通知';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_notify_context" IS '通知内容-解密后的';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_sign_type" IS '签名方式';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_sign" IS '签名';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_extra_param" IS '额外参数';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_service" IS '交易类型 扫码支付等';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_state" IS '支付状态:0-默认; 1-接收正确数据处理完逻辑; 9-异常订单';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_async" IS '是否同步(BOOL):0-同步; 1-异步回调使用';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_review" IS '收款确认(BOOL):0-未确认;1-已确认';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_enable" IS '是否作废(BOOL):1-正常; 2-作废';
COMMENT ON COLUMN "pay_consume_deposit"."store_id" IS '所属店铺:直接交易起作用';
COMMENT ON COLUMN "pay_consume_deposit"."user_id" IS '所属用户';
COMMENT ON COLUMN "pay_consume_deposit"."chain_id" IS '所属门店:直接交易起作用';
COMMENT ON COLUMN "pay_consume_deposit"."subsite_id" IS '所属分站:直接交易起作用';
COMMENT ON COLUMN "pay_consume_deposit"."deposit_time" IS '支付时间';
COMMENT ON TABLE "pay_consume_deposit" IS '支付表-支付回调callback使用-确认付款';

-- ----------------------------
-- Table structure for pay_consume_record
-- ----------------------------
DROP TABLE IF EXISTS "pay_consume_record";
CREATE TABLE "pay_consume_record" (
  "consume_record_id" SERIAL8 NOT NULL,
  "order_id" varchar(255) NOT NULL DEFAULT '',
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_nickname" varchar(50) NOT NULL DEFAULT '',
  "currency_id" int8 NOT NULL DEFAULT 86,
  "currency_symbol_left" varchar(12) NOT NULL DEFAULT '￥',
  "record_total" numeric(10,2) NOT NULL DEFAULT 0,
  "record_money" numeric(10,2) NOT NULL DEFAULT 0,
  "record_commission_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "record_distribution_commission_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "record_date" date NOT NULL DEFAULT CURRENT_DATE,
  "record_year" int4 NOT NULL DEFAULT 0,
  "record_month" int2 NOT NULL DEFAULT 0,
  "record_day" int2 NOT NULL DEFAULT 0,
  "record_title" varchar(255) NOT NULL DEFAULT '',
  "record_desc" varchar(255) NOT NULL DEFAULT '',
  "record_time" int8 NOT NULL DEFAULT 0,
  "trade_type_id" int4 NOT NULL DEFAULT 0,
  "payment_type_id" int4 NOT NULL DEFAULT 1,
  "payment_channel_id" int4 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "payment_met_id" int4 NOT NULL DEFAULT 0,
  "record_enable" bool NOT NULL DEFAULT true,
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_consume_record"."consume_record_id" IS '支付流水号';
COMMENT ON COLUMN "pay_consume_record"."order_id" IS '商户订单编号';
COMMENT ON COLUMN "pay_consume_record"."user_id" IS '所属用编号';
COMMENT ON COLUMN "pay_consume_record"."user_nickname" IS '昵称';
COMMENT ON COLUMN "pay_consume_record"."currency_id" IS '货币编号';
COMMENT ON COLUMN "pay_consume_record"."currency_symbol_left" IS '左符号';
COMMENT ON COLUMN "pay_consume_record"."record_total" IS '金额';
COMMENT ON COLUMN "pay_consume_record"."record_money" IS '金额:record_total-佣金';
COMMENT ON COLUMN "pay_consume_record"."record_commission_fee" IS '佣金:平台佣金针对销售收款';
COMMENT ON COLUMN "pay_consume_record"."record_distribution_commission_fee" IS '分销佣金:针对销售收款';
COMMENT ON COLUMN "pay_consume_record"."record_date" IS '年-月-日';
COMMENT ON COLUMN "pay_consume_record"."record_year" IS '年';
COMMENT ON COLUMN "pay_consume_record"."record_month" IS '月';
COMMENT ON COLUMN "pay_consume_record"."record_day" IS '日';
COMMENT ON COLUMN "pay_consume_record"."record_title" IS '标题';
COMMENT ON COLUMN "pay_consume_record"."record_desc" IS '描述';
COMMENT ON COLUMN "pay_consume_record"."record_time" IS '支付时间';
COMMENT ON COLUMN "pay_consume_record"."trade_type_id" IS '交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金; 1207-退货付款;1208-退货收款;1209-转账收款';
COMMENT ON COLUMN "pay_consume_record"."payment_type_id" IS '支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付; ';
COMMENT ON COLUMN "pay_consume_record"."payment_channel_id" IS '支付渠道';
COMMENT ON COLUMN "pay_consume_record"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_consume_record"."chain_id" IS '所属门店';
COMMENT ON COLUMN "pay_consume_record"."payment_met_id" IS '消费类型(ENUM):1-余额支付; 2-充值卡支付; 3-积分支付; 4-信用支付; 5-红包支付';
COMMENT ON COLUMN "pay_consume_record"."record_enable" IS '状态(BOOL):1-已收款;0-作废';
COMMENT ON COLUMN "pay_consume_record"."subsite_id" IS '所属分站:0-总站';
COMMENT ON COLUMN "pay_consume_record"."version" IS '版本';
COMMENT ON TABLE "pay_consume_record" IS '交易明细表-账户收支明细-资金流水表-账户金额变化流水';

-- ----------------------------
-- Table structure for pay_consume_trade
-- ----------------------------
DROP TABLE IF EXISTS "pay_consume_trade";
CREATE TABLE "pay_consume_trade" (
  "consume_trade_id" SERIAL8 NOT NULL,
  "trade_title" varchar(200) NOT NULL DEFAULT '',
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "buyer_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "seller_id" int8 NOT NULL DEFAULT 0,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "trade_is_paid" int4 NOT NULL DEFAULT 0,
  "trade_type_id" int4 NOT NULL DEFAULT 0,
  "payment_channel_id" int4 NOT NULL DEFAULT 0,
  "trade_mode_id" int4 NOT NULL DEFAULT 1,
  "recharge_level_id" int8 NOT NULL DEFAULT 0,
  "currency_id" int8 NOT NULL DEFAULT 86,
  "currency_symbol_left" varchar(12) NOT NULL DEFAULT '',
  "order_payment_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_commission_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_money" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_recharge_card" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_points" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_sp" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_credit" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_redpack" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_discount" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_desc" varchar(255) NOT NULL DEFAULT '',
  "trade_remark" varchar(255) NOT NULL DEFAULT '',
  "trade_create_time" numeric(20,0) NOT NULL DEFAULT 0,
  "trade_paid_time" int8 NOT NULL DEFAULT 0,
  "trade_delete" int2 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_consume_trade"."consume_trade_id" IS '交易订单编号';
COMMENT ON COLUMN "pay_consume_trade"."trade_title" IS '标题';
COMMENT ON COLUMN "pay_consume_trade"."order_id" IS '商户订单编号';
COMMENT ON COLUMN "pay_consume_trade"."buyer_id" IS '买家编号';
COMMENT ON COLUMN "pay_consume_trade"."buyer_store_id" IS '买家是否有店铺';
COMMENT ON COLUMN "pay_consume_trade"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pay_consume_trade"."subsite_id" IS '所属分站:0-总站';
COMMENT ON COLUMN "pay_consume_trade"."seller_id" IS '卖家编号';
COMMENT ON COLUMN "pay_consume_trade"."chain_id" IS '门店编号';
COMMENT ON COLUMN "pay_consume_trade"."trade_is_paid" IS '支付状态';
COMMENT ON COLUMN "pay_consume_trade"."trade_type_id" IS '交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金;';
COMMENT ON COLUMN "pay_consume_trade"."payment_channel_id" IS '支付渠道';
COMMENT ON COLUMN "pay_consume_trade"."trade_mode_id" IS '交易模式(ENUM):1-担保交易;  2-直接交易';
COMMENT ON COLUMN "pay_consume_trade"."recharge_level_id" IS '充值编号';
COMMENT ON COLUMN "pay_consume_trade"."currency_id" IS '货币编号';
COMMENT ON COLUMN "pay_consume_trade"."currency_symbol_left" IS '左符号';
COMMENT ON COLUMN "pay_consume_trade"."order_payment_amount" IS '总付款额度: trade_payment_amount + trade_payment_money + trade_payment_recharge_card + trade_payment_points';
COMMENT ON COLUMN "pay_consume_trade"."order_commission_fee" IS '平台交易佣金';
COMMENT ON COLUMN "pay_consume_trade"."trade_payment_amount" IS '实付金额:在线支付金额,此为订单默认需要支付额度。';
COMMENT ON COLUMN "pay_consume_trade"."trade_payment_money" IS '余额支付';
COMMENT ON COLUMN "pay_consume_trade"."trade_payment_recharge_card" IS '充值卡余额支付';
COMMENT ON COLUMN "pay_consume_trade"."trade_payment_points" IS '积分支付';
COMMENT ON COLUMN "pay_consume_trade"."trade_payment_sp" IS '众宝支付';
COMMENT ON COLUMN "pay_consume_trade"."trade_payment_credit" IS '信用支付';
COMMENT ON COLUMN "pay_consume_trade"."trade_payment_redpack" IS '红包支付';
COMMENT ON COLUMN "pay_consume_trade"."trade_discount" IS '折扣优惠';
COMMENT ON COLUMN "pay_consume_trade"."trade_amount" IS '总额虚拟:trade_order_amount + trade_discount';
COMMENT ON COLUMN "pay_consume_trade"."trade_desc" IS '描述';
COMMENT ON COLUMN "pay_consume_trade"."trade_remark" IS '备注';
COMMENT ON COLUMN "pay_consume_trade"."trade_create_time" IS '创建时间';
COMMENT ON COLUMN "pay_consume_trade"."trade_paid_time" IS '付款时间';
COMMENT ON COLUMN "pay_consume_trade"."trade_delete" IS '是否删除';
COMMENT ON COLUMN "pay_consume_trade"."version" IS '版本';
COMMENT ON TABLE "pay_consume_trade" IS '交易订单表-强调唯一订单-充值则先创建充值订单';

-- ----------------------------
-- Table structure for pay_consume_withdraw
-- ----------------------------
DROP TABLE IF EXISTS "pay_consume_withdraw";
CREATE TABLE "pay_consume_withdraw" (
  "withdraw_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "order_id" text NOT NULL DEFAULT '',
  "return_id" text NOT NULL DEFAULT '',
  "withdraw_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "withdraw_state" int2 NOT NULL DEFAULT 0,
  "withdraw_desc" varchar(255) NOT NULL DEFAULT '',
  "withdraw_bank" varchar(50) NOT NULL DEFAULT '',
  "withdraw_account_no" varchar(32) NOT NULL DEFAULT '',
  "withdraw_account_name" varchar(50) NOT NULL DEFAULT '',
  "withdraw_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "withdraw_time" numeric(20,0) NOT NULL DEFAULT 0,
  "withdraw_bankflow" varchar(50) NOT NULL DEFAULT '',
  "withdraw_user_id" int8 NOT NULL DEFAULT 0,
  "withdraw_opertime" numeric(20,0) NOT NULL DEFAULT 0,
  "withdraw_mobile" varchar(255) NOT NULL DEFAULT '',
  "withdraw_trans_state" varchar(255) DEFAULT '',
  "withdraw_mode" int2 NOT NULL DEFAULT 0,
  "withdraw_invoice_no" varchar(30) NOT NULL DEFAULT '',
  "subsite_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_id" IS '编号';
COMMENT ON COLUMN "pay_consume_withdraw"."user_id" IS '用户编号';
COMMENT ON COLUMN "pay_consume_withdraw"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_consume_withdraw"."order_id" IS '所属订单(DOT)';
COMMENT ON COLUMN "pay_consume_withdraw"."return_id" IS '退款单号(DOT)';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_amount" IS '提现额度';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_state" IS '提现状态(ENUM):0-申请中;1-提现通过;2-驳回;3-打款完成';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_desc" IS '描述';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_bank" IS '银行';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_account_no" IS '银行账户';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_account_name" IS '开户名称';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_fee" IS '提现手续费';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_time" IS '创建时间';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_bankflow" IS '银行流水账号';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_user_id" IS '操作管理员';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_opertime" IS '操作时间';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_mobile" IS '联系手机';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_mode" IS '提现方式(ENUM):0-余额提现;1-佣金提现';
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_invoice_no" IS '绑定对应的发票号';
COMMENT ON COLUMN "pay_consume_withdraw"."subsite_id" IS '所属分站:0-总站';
COMMENT ON TABLE "pay_consume_withdraw" IS '提现申请表';

-- ----------------------------
-- Table structure for pay_distribution_commission
-- ----------------------------
DROP TABLE IF EXISTS "pay_distribution_commission";
CREATE TABLE "pay_distribution_commission" (
  "user_id" SERIAL8 NOT NULL,
  "commission_amount" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_amount_0" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_amount_1" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_amount_2" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_amount_0" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_amount_1" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_amount_2" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_click_amount_0" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_click_amount_1" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_click_amount_2" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_reg_amount_0" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_reg_amount_1" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_reg_amount_2" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_settled" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_settled" numeric(15,0) NOT NULL DEFAULT 0,
  "commission_buy_settled" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_da" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_ca" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_da" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_ca" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_trade_0" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_trade_1" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_trade_2" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_da_trade" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_buy_ca_trade" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_trade_0" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_trade_1" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_trade_2" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_da_trade" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_directseller_ca_trade" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_partner_buy_trade" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_partner_directseller_trade" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_partner_deposit_trade" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_distributor_amount" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_salesperson_amount" numeric(15,6) NOT NULL DEFAULT 0,
  "commission_refund_amount" numeric(15,6) NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_distribution_commission"."user_id" IS '店铺编号';
COMMENT ON COLUMN "pay_distribution_commission"."commission_amount" IS '佣金总额:历史总额度';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_amount_0" IS '销售员佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_amount_1" IS '二级销售员';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_amount_2" IS '三级销售员';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_amount_0" IS '推广消费佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_amount_1" IS '消费佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_amount_2" IS '消费佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_click_amount_0" IS '本店流量佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_click_amount_1" IS '一级流量佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_click_amount_2" IS '二级流量佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_reg_amount_0" IS '本店注册佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_reg_amount_1" IS '一级注册佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_reg_amount_2" IS '二级注册佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_settled" IS '已经结算佣金';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_settled" IS '销售员已经结算';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_settled" IS '推广员已经结算';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_da" IS '区代理收益';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_ca" IS '市代理收益';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_da" IS '区代理收益';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_ca" IS '市代理收益';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_trade_0" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_trade_1" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_trade_2" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_da_trade" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_buy_ca_trade" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_trade_0" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_trade_1" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_trade_2" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_da_trade" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_directseller_ca_trade" IS '交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_partner_buy_trade" IS '合伙人交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_partner_directseller_trade" IS '合伙人交易总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_partner_deposit_trade" IS '合伙人充值总额';
COMMENT ON COLUMN "pay_distribution_commission"."commission_distributor_amount" IS '分销商收益';
COMMENT ON COLUMN "pay_distribution_commission"."commission_salesperson_amount" IS '销售员收益';
COMMENT ON COLUMN "pay_distribution_commission"."commission_refund_amount" IS '退款总佣金';
COMMENT ON COLUMN "pay_distribution_commission"."version" IS '版本';
COMMENT ON TABLE "pay_distribution_commission" IS '推广员及收益表-用户赚取汇总';

-- ----------------------------
-- Table structure for pay_distribution_withdraw
-- ----------------------------
DROP TABLE IF EXISTS "pay_distribution_withdraw";
CREATE TABLE "pay_distribution_withdraw" (
  "duw_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "duw_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "duw_state" int2 NOT NULL DEFAULT 0,
  "duw_user_id" int8 NOT NULL DEFAULT 0,
  "duw_time" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_distribution_withdraw"."duw_id" IS '编号';
COMMENT ON COLUMN "pay_distribution_withdraw"."user_id" IS '会员支付编号';
COMMENT ON COLUMN "pay_distribution_withdraw"."duw_amount" IS '提现额度';
COMMENT ON COLUMN "pay_distribution_withdraw"."duw_state" IS '是否成功(BOOL):0-申请中;1-提现通过';
COMMENT ON COLUMN "pay_distribution_withdraw"."duw_user_id" IS '操作管理员';
COMMENT ON COLUMN "pay_distribution_withdraw"."duw_time" IS '创建时间';
COMMENT ON TABLE "pay_distribution_withdraw" IS '佣金划转到余额申请表';

-- ----------------------------
-- Table structure for pay_payment_type
-- ----------------------------
DROP TABLE IF EXISTS "pay_payment_type";
CREATE TABLE "pay_payment_type" (
  "payment_type_id" SERIAL8 NOT NULL,
  "payment_type_code" varchar(20) NOT NULL DEFAULT '',
  "payment_type_name" varchar(100) NOT NULL DEFAULT '',
  "payment_type_order" int2 NOT NULL DEFAULT 50,
  "payment_type_remark" varchar(255) NOT NULL DEFAULT '',
  "payment_type_enable" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "pay_payment_type"."payment_type_id" IS '编号';
COMMENT ON COLUMN "pay_payment_type"."payment_type_code" IS '代码名称';
COMMENT ON COLUMN "pay_payment_type"."payment_type_name" IS '支付名称';
COMMENT ON COLUMN "pay_payment_type"."payment_type_order" IS '排序';
COMMENT ON COLUMN "pay_payment_type"."payment_type_remark" IS '备注';
COMMENT ON COLUMN "pay_payment_type"."payment_type_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON TABLE "pay_payment_type" IS '支付方式表';

-- ----------------------------
-- Table structure for pay_recharge_level
-- ----------------------------
DROP TABLE IF EXISTS "public"."pay_recharge_level";
DROP SEQUENCE IF EXISTS pay_recharge_level_recharge_level_id_seq;
CREATE SEQUENCE pay_recharge_level_recharge_level_id_seq START WITH 7 INCREMENT BY 1;
CREATE TABLE "public"."pay_recharge_level" (
   "recharge_level_id" int8 NOT NULL DEFAULT nextval('pay_recharge_level_recharge_level_id_seq'::regclass),
   "recharge_level_name" varchar(50) COLLATE "pg_catalog"."default" NOT NULL DEFAULT ''::character varying,
   "recharge_level_img" varchar(255) COLLATE "pg_catalog"."default" NOT NULL DEFAULT ''::character varying,
   "recharge_level_value" int8 NOT NULL DEFAULT 0,
   "recharge_level_gift" numeric(14,2) NOT NULL DEFAULT 0,
   "recharge_level_validity" int8 NOT NULL DEFAULT 0,
   "recharge_level_rate" numeric(6,2) NOT NULL DEFAULT 0,
   "recharge_level_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   "recharge_level_repeat" int2 NOT NULL DEFAULT 0,
   "recharge_level_description" varchar(255) COLLATE "pg_catalog"."default" NOT NULL DEFAULT ''::character varying,
   "recharge_level_duration" numeric(6,2) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_id" IS '编号';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_name" IS '额度名称';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_img" IS '图片';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_value" IS '充值额度';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_gift" IS '额外赠送';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_validity" IS '有效期:按天计算';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_rate" IS '每日本金利息百分比';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_time" IS '修改时间';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_repeat" IS '重复购买(BOOL):0-购买一次;1-不限制';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_description" IS '描述';
COMMENT ON COLUMN "public"."pay_recharge_level"."recharge_level_duration" IS '有效时长单位为年';
COMMENT ON TABLE "public"."pay_recharge_level" IS '定额充值表';

-- ----------------------------
-- Records of pay_recharge_level
-- ----------------------------
BEGIN;
INSERT INTO "public"."pay_recharge_level" ("recharge_level_id", "recharge_level_name", "recharge_level_img", "recharge_level_value", "recharge_level_gift", "recharge_level_validity", "recharge_level_rate", "recharge_level_time", "recharge_level_repeat", "recharge_level_description", "recharge_level_duration") VALUES (1, '定值500', '', 500, 0.00, 0, 0.00, '2024-09-15 08:22:15.824734', 1, '', 99.00);
INSERT INTO "public"."pay_recharge_level" ("recharge_level_id", "recharge_level_name", "recharge_level_img", "recharge_level_value", "recharge_level_gift", "recharge_level_validity", "recharge_level_rate", "recharge_level_time", "recharge_level_repeat", "recharge_level_description", "recharge_level_duration") VALUES (2, '定值1000', '', 1000, 0.00, 0, 0.00, '2024-09-15 08:22:43.324586', 1, '', 99.00);
INSERT INTO "public"."pay_recharge_level" ("recharge_level_id", "recharge_level_name", "recharge_level_img", "recharge_level_value", "recharge_level_gift", "recharge_level_validity", "recharge_level_rate", "recharge_level_time", "recharge_level_repeat", "recharge_level_description", "recharge_level_duration") VALUES (3, '定值2000', '', 2000, 0.00, 0, 0.00, '2024-09-15 08:22:54.5745', 1, '', 99.00);
INSERT INTO "public"."pay_recharge_level" ("recharge_level_id", "recharge_level_name", "recharge_level_img", "recharge_level_value", "recharge_level_gift", "recharge_level_validity", "recharge_level_rate", "recharge_level_time", "recharge_level_repeat", "recharge_level_description", "recharge_level_duration") VALUES (4, '定值3000', '', 3000, 0.00, 0, 0.00, '2024-09-15 08:23:10.07673', 1, '', 99.00);
INSERT INTO "public"."pay_recharge_level" ("recharge_level_id", "recharge_level_name", "recharge_level_img", "recharge_level_value", "recharge_level_gift", "recharge_level_validity", "recharge_level_rate", "recharge_level_time", "recharge_level_repeat", "recharge_level_description", "recharge_level_duration") VALUES (5, '定值5000', '', 5000, 0.00, 0, 0.00, '2024-09-15 08:23:19.074071', 1, '', 99.00);
INSERT INTO "public"."pay_recharge_level" ("recharge_level_id", "recharge_level_name", "recharge_level_img", "recharge_level_value", "recharge_level_gift", "recharge_level_validity", "recharge_level_rate", "recharge_level_time", "recharge_level_repeat", "recharge_level_description", "recharge_level_duration") VALUES (6, '定值10000', '', 10000, 0.00, 0, 0.00, '2024-09-15 08:23:42.824846', 1, '', 99.00);
COMMIT;

-- ----------------------------
-- Table structure for pay_trade_type
-- ----------------------------
DROP TABLE IF EXISTS "pay_trade_type";
CREATE TABLE "pay_trade_type" (
  "trade_type_id" SERIAL8 NOT NULL,
  "trade_type_name" varchar(50) NOT NULL DEFAULT '',
  "trade_type_text" varchar(20) NOT NULL DEFAULT '',
  "trade_type_remark" varchar(200) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pay_trade_type"."trade_type_id" IS '状态编号';
COMMENT ON COLUMN "pay_trade_type"."trade_type_name" IS '订单状态';
COMMENT ON COLUMN "pay_trade_type"."trade_type_text" IS '名称';
COMMENT ON COLUMN "pay_trade_type"."trade_type_remark" IS '备注';
COMMENT ON TABLE "pay_trade_type" IS '交易类型表';

-- ----------------------------
-- Table structure for pay_user_bank_card
-- ----------------------------
DROP TABLE IF EXISTS "pay_user_bank_card";
CREATE TABLE "pay_user_bank_card" (
  "user_bank_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "bank_id" int8 NOT NULL DEFAULT 0,
  "bank_name" varchar(20) NOT NULL DEFAULT '',
  "settlement_account_type_id" int4 NOT NULL DEFAULT 0,
  "user_bank_card_name" varchar(50) NOT NULL DEFAULT '',
  "user_bank_card_code" varchar(50) NOT NULL DEFAULT '',
  "user_bank_card_address" varchar(30) NOT NULL DEFAULT '',
  "user_bank_card_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_bank_card_mobile" varchar(20) NOT NULL DEFAULT '',
  "province_id" varchar(50) NOT NULL DEFAULT '0',
  "city_id" varchar(50) NOT NULL DEFAULT '0',
  "type_id" int8 NOT NULL DEFAULT 0,
  "user_bank_default" int2 NOT NULL DEFAULT 0,
  "user_bank_enable" int2 NOT NULL DEFAULT 0,
  "user_bank_begin_date" int8 NOT NULL DEFAULT 1,
  "user_bank_amount_money" numeric(16,6) NOT NULL DEFAULT 0,
  "user_intl" varchar(10) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_id" IS '卡编号';
COMMENT ON COLUMN "pay_user_bank_card"."user_id" IS '用户编号';
COMMENT ON COLUMN "pay_user_bank_card"."bank_id" IS '银行编号';
COMMENT ON COLUMN "pay_user_bank_card"."bank_name" IS '银行名称';
COMMENT ON COLUMN "pay_user_bank_card"."settlement_account_type_id" IS '账户类别(ENUM):1001-微信;1002-支付宝;1003-现金;1004-银行';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_card_name" IS '卡号账户名称';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_card_code" IS '银行卡卡号';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_card_address" IS '开户支行名称';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_card_time" IS '银行卡添加时间';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_card_mobile" IS '银行预留手机号';
COMMENT ON COLUMN "pay_user_bank_card"."province_id" IS '开户省份编号';
COMMENT ON COLUMN "pay_user_bank_card"."city_id" IS '开户城市编号';
COMMENT ON COLUMN "pay_user_bank_card"."type_id" IS '卡的类型编号';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_default" IS '用户当前所选默认提现卡';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_enable" IS '是否可用(BOOL):1-启用;0-禁用';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_begin_date" IS '余额日期';
COMMENT ON COLUMN "pay_user_bank_card"."user_bank_amount_money" IS '账户余额';
COMMENT ON COLUMN "pay_user_bank_card"."user_intl" IS '国家区号';
COMMENT ON TABLE "pay_user_bank_card" IS '结算账户表';

-- ----------------------------
-- Table structure for pay_user_exp_history
-- ----------------------------
DROP TABLE IF EXISTS "pay_user_exp_history";
CREATE TABLE "pay_user_exp_history" (
  "exp_log_id" SERIAL8 NOT NULL,
  "exp_kind_id" int4 NOT NULL DEFAULT 1,
  "exp_type_id" int4 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "exp_log_value" int8 NOT NULL DEFAULT 0,
  "user_exp" int8 NOT NULL DEFAULT 0,
  "exp_log_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "exp_log_desc" varchar(100) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "exp_log_date" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "pay_user_exp_history"."exp_kind_id" IS '类型(ENUM):1-获取;2-消耗';
COMMENT ON COLUMN "pay_user_exp_history"."exp_type_id" IS '积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券';
COMMENT ON COLUMN "pay_user_exp_history"."user_id" IS '会员编号';
COMMENT ON COLUMN "pay_user_exp_history"."exp_log_value" IS '可用经验';
COMMENT ON COLUMN "pay_user_exp_history"."user_exp" IS '当前经验';
COMMENT ON COLUMN "pay_user_exp_history"."exp_log_time" IS '创建时间';
COMMENT ON COLUMN "pay_user_exp_history"."exp_log_desc" IS '描述';
COMMENT ON COLUMN "pay_user_exp_history"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_user_exp_history"."exp_log_date" IS '获得经验的日期';
COMMENT ON TABLE "pay_user_exp_history" IS '会员经验日志表';

-- ----------------------------
-- Table structure for pay_user_pay
-- ----------------------------
DROP TABLE IF EXISTS "pay_user_pay";
CREATE TABLE "pay_user_pay" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_pay_passwd" varchar(100) NOT NULL DEFAULT '',
  "user_pay_salt" varchar(100) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pay_user_pay"."user_id" IS '用户编号';
COMMENT ON COLUMN "pay_user_pay"."user_pay_passwd" IS '支付确认密码';
COMMENT ON COLUMN "pay_user_pay"."user_pay_salt" IS 'salt';
COMMENT ON TABLE "pay_user_pay" IS '用户基础信息表';

-- ----------------------------
-- Table structure for pay_store_pay
-- ----------------------------
DROP TABLE IF EXISTS "pay_store_pay";
CREATE TABLE "pay_store_pay" (
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_pay_passwd" varchar(100) NOT NULL DEFAULT '',
  "user_pay_salt" varchar(100) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pay_store_pay"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pay_store_pay"."user_pay_passwd" IS '支付确认密码';
COMMENT ON COLUMN "pay_store_pay"."user_pay_salt" IS 'salt';
COMMENT ON TABLE "pay_store_pay" IS '店铺支付密码表';

-- ----------------------------
-- Table structure for pay_user_points_api_history
-- ----------------------------
DROP TABLE IF EXISTS "pay_user_points_api_history";
CREATE TABLE "pay_user_points_api_history" (
  "id" varchar(100) NOT NULL DEFAULT '',
  "offline_order_id" varchar(100) NOT NULL DEFAULT '',
  "out_order_no" varchar(100) NOT NULL DEFAULT '',
  "order_status" varchar(100) NOT NULL DEFAULT '',
  "money" numeric(8,2) NOT NULL DEFAULT 0,
  "seller_id" varchar(255) NOT NULL DEFAULT '',
  "buyer_id" varchar(255) NOT NULL DEFAULT '',
  "payment_channel" varchar(255) NOT NULL DEFAULT '',
  "subject" varchar(255) NOT NULL DEFAULT '',
  "processed" int2 NOT NULL DEFAULT 0,
  "points_log_id" int8 NOT NULL DEFAULT 0,
  "payment_way" varchar(255) NOT NULL DEFAULT '',
  "time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "total_amount" varchar(255) NOT NULL DEFAULT '',
  "discount_amount" varchar(255) NOT NULL DEFAULT '',
  "pay_time"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_user_points_api_history"."id" IS '支付单编号';
COMMENT ON COLUMN "pay_user_points_api_history"."offline_order_id" IS '调用方自己生成的订单号';
COMMENT ON COLUMN "pay_user_points_api_history"."out_order_no" IS '微信或支付宝产生的订单号';
COMMENT ON COLUMN "pay_user_points_api_history"."order_status" IS '订单状态，详情参照：订单状态详解';
COMMENT ON COLUMN "pay_user_points_api_history"."money" IS '支付金额';
COMMENT ON COLUMN "pay_user_points_api_history"."seller_id" IS '支付商户编号';
COMMENT ON COLUMN "pay_user_points_api_history"."buyer_id" IS '消费者编号';
COMMENT ON COLUMN "pay_user_points_api_history"."payment_channel" IS '支付渠道, 详情参照：支付渠道详解';
COMMENT ON COLUMN "pay_user_points_api_history"."subject" IS '订单简介';
COMMENT ON COLUMN "pay_user_points_api_history"."processed" IS '处理状态(BOOL):1-已处理; 0-未处理';
COMMENT ON COLUMN "pay_user_points_api_history"."points_log_id" IS '对应日志记录';
COMMENT ON COLUMN "pay_user_points_api_history"."payment_way" IS '支付方式，详情参照：支付方式详解';
COMMENT ON COLUMN "pay_user_points_api_history"."time" IS '时间';
COMMENT ON COLUMN "pay_user_points_api_history"."total_amount" IS '订单总额';
COMMENT ON COLUMN "pay_user_points_api_history"."discount_amount" IS '优惠金额';
COMMENT ON COLUMN "pay_user_points_api_history"."pay_time" IS '支付时间';
COMMENT ON TABLE "pay_user_points_api_history" IS '会员积分日志表';

-- ----------------------------
-- Table structure for pay_user_points_history
-- ----------------------------
DROP TABLE IF EXISTS "pay_user_points_history";
CREATE TABLE "pay_user_points_history" (
  "points_log_id" SERIAL8 NOT NULL,
  "points_kind_id" int4 NOT NULL DEFAULT 1,
  "points_type_id" int4 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "points_log_points" numeric(16,6) NOT NULL DEFAULT 0,
  "user_points" numeric(16,6) NOT NULL DEFAULT 0,
  "points_log_time" int8 NOT NULL DEFAULT 0,
  "points_log_desc" varchar(100) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "points_log_date" date NOT NULL DEFAULT CURRENT_DATE,
  "user_id_other" int8 NOT NULL DEFAULT 0,
  "points_log_state" bool NOT NULL DEFAULT true,
  "ext_id" varchar(50) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pay_user_points_history"."points_log_id" IS '记录编号';
COMMENT ON COLUMN "pay_user_points_history"."points_kind_id" IS '类型(ENUM):1-获取积分;2-消费积分;';
COMMENT ON COLUMN "pay_user_points_history"."points_type_id" IS '积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券';
COMMENT ON COLUMN "pay_user_points_history"."user_id" IS '会员编号';
COMMENT ON COLUMN "pay_user_points_history"."points_log_points" IS '可用积分';
COMMENT ON COLUMN "pay_user_points_history"."user_points" IS '当前积分';
COMMENT ON COLUMN "pay_user_points_history"."points_log_time" IS '创建时间';
COMMENT ON COLUMN "pay_user_points_history"."points_log_desc" IS '描述';
COMMENT ON COLUMN "pay_user_points_history"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_user_points_history"."points_log_date" IS '积分日期';
COMMENT ON COLUMN "pay_user_points_history"."user_id_other" IS '交互会员';
COMMENT ON COLUMN "pay_user_points_history"."points_log_state" IS '领取状态(BOOL):0-未领取;1-已领取';
COMMENT ON COLUMN "pay_user_points_history"."ext_id" IS '关联单号';
COMMENT ON TABLE "pay_user_points_history" IS '会员积分日志表';

-- ----------------------------
-- Table structure for pay_user_resource
-- ----------------------------
DROP TABLE IF EXISTS "pay_user_resource";
CREATE TABLE "pay_user_resource" (
  "user_id" int8 NOT NULL DEFAULT 0,
  "currency_id" int8 NOT NULL DEFAULT 86,
  "currency_symbol_left" varchar(12) NOT NULL DEFAULT '￥',
  "user_money" numeric(16,6) NOT NULL DEFAULT 0,
  "user_money_frozen" numeric(16,6) NOT NULL DEFAULT 0,
  "user_recharge_card" numeric(16,6) NOT NULL DEFAULT 0,
  "user_recharge_card_frozen" numeric(16,6) NOT NULL DEFAULT 0,
  "user_points" numeric(16,6) NOT NULL DEFAULT 0,
  "user_points_frozen" numeric(16,6) NOT NULL DEFAULT 0,
  "user_exp" numeric(20,0) NOT NULL DEFAULT 0,
  "user_credit" numeric(16,6) NOT NULL DEFAULT 0,
  "user_credit_frozen" numeric(16,6) NOT NULL DEFAULT 0,
  "user_credit_used" numeric(16,6) NOT NULL DEFAULT 0,
  "user_credit_total" numeric(16,6) NOT NULL DEFAULT 0,
  "user_margin" numeric(16,6) NOT NULL DEFAULT 0,
  "user_redpack" numeric(16,6) NOT NULL DEFAULT 0,
  "user_redpack_frozen" numeric(16,6) NOT NULL DEFAULT 0,
  "user_sp" numeric(16,6) NOT NULL DEFAULT 0,
  "user_sp_frozen" numeric(16,6) NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pay_user_resource"."user_id" IS '用户编号';
COMMENT ON COLUMN "pay_user_resource"."currency_id" IS '货币编号';
COMMENT ON COLUMN "pay_user_resource"."currency_symbol_left" IS '左符号';
COMMENT ON COLUMN "pay_user_resource"."user_money" IS '用户资金';
COMMENT ON COLUMN "pay_user_resource"."user_money_frozen" IS '冻结资金:待结算余额';
COMMENT ON COLUMN "pay_user_resource"."user_recharge_card" IS '充值卡余额';
COMMENT ON COLUMN "pay_user_resource"."user_recharge_card_frozen" IS '冻结充值卡:待结算';
COMMENT ON COLUMN "pay_user_resource"."user_points" IS '积分';
COMMENT ON COLUMN "pay_user_resource"."user_points_frozen" IS '冻结积分';
COMMENT ON COLUMN "pay_user_resource"."user_exp" IS '平台总经验';
COMMENT ON COLUMN "pay_user_resource"."user_credit" IS '可用信用';
COMMENT ON COLUMN "pay_user_resource"."user_credit_frozen" IS '冻结额度';
COMMENT ON COLUMN "pay_user_resource"."user_credit_used" IS '使用信用';
COMMENT ON COLUMN "pay_user_resource"."user_credit_total" IS '信用额度';
COMMENT ON COLUMN "pay_user_resource"."user_margin" IS '保证金';
COMMENT ON COLUMN "pay_user_resource"."user_redpack" IS '红包额度';
COMMENT ON COLUMN "pay_user_resource"."user_redpack_frozen" IS '红包冻结额度';
COMMENT ON COLUMN "pay_user_resource"."user_sp" IS '积分2';
COMMENT ON COLUMN "pay_user_resource"."user_sp_frozen" IS '冻结积分2';
COMMENT ON COLUMN "pay_user_resource"."version" IS '乐观锁';
COMMENT ON TABLE "pay_user_resource" IS '用户资源表-资金账户表';

-- ----------------------------
-- Records of pay_user_resource
-- ----------------------------
BEGIN;
INSERT INTO "pay_user_resource" ("user_id", "currency_id", "currency_symbol_left", "user_money", "user_money_frozen", "user_recharge_card", "user_recharge_card_frozen", "user_points", "user_points_frozen", "user_exp", "user_credit", "user_credit_frozen", "user_credit_used", "user_credit_total", "user_margin", "user_redpack", "user_redpack_frozen", "user_sp", "user_sp_frozen", "version") VALUES (10001, 86, '￥', 0.000000, 0.000000, 0.000000, 0.000000, 0.000000, 0.000000, 0, 0.000000, 0.000000, 0.000000, 0.000000, 0.000000, 0.000000, 0.000000, 0.000000, 0.000000, 0);
COMMIT;

-- ----------------------------
-- Table structure for pay_store_resource
-- ----------------------------
DROP TABLE IF EXISTS "pay_store_resource";
CREATE TABLE "pay_store_resource" (
    "store_id" int8 NOT NULL DEFAULT 0,
    "currency_id" int8 NOT NULL DEFAULT 86,
    "currency_symbol_left" varchar(12) NOT NULL DEFAULT '￥',
    "user_money" numeric(16,6) NOT NULL DEFAULT 0,
    "user_money_frozen" numeric(16,6) NOT NULL DEFAULT 0,
    "user_recharge_card" numeric(16,6) NOT NULL DEFAULT 0,
    "user_recharge_card_frozen" numeric(16,6) NOT NULL DEFAULT 0,
    "user_points" numeric(16,6) NOT NULL DEFAULT 0,
    "user_points_frozen" numeric(16,6) NOT NULL DEFAULT 0,
    "user_exp" numeric(20,0) NOT NULL DEFAULT 0,
    "user_credit" numeric(16,6) NOT NULL DEFAULT 0,
    "user_credit_frozen" numeric(16,6) NOT NULL DEFAULT 0,
    "user_credit_used" numeric(16,6) NOT NULL DEFAULT 0,
    "user_credit_total" numeric(16,6) NOT NULL DEFAULT 0,
    "user_margin" numeric(16,6) NOT NULL DEFAULT 0,
    "user_redpack" numeric(16,6) NOT NULL DEFAULT 0,
    "user_redpack_frozen" numeric(16,6) NOT NULL DEFAULT 0,
    "user_sp" numeric(16,6) NOT NULL DEFAULT 0,
    "user_sp_frozen" numeric(16,6) NOT NULL DEFAULT 0,
    "version"int8 NOT NULL DEFAULT 0
    )
;
COMMENT ON COLUMN "pay_store_resource"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pay_store_resource"."currency_id" IS '货币编号';
COMMENT ON COLUMN "pay_store_resource"."currency_symbol_left" IS '左符号';
COMMENT ON COLUMN "pay_store_resource"."user_money" IS '用户资金';
COMMENT ON COLUMN "pay_store_resource"."user_money_frozen" IS '冻结资金:待结算余额';
COMMENT ON COLUMN "pay_store_resource"."user_recharge_card" IS '充值卡余额';
COMMENT ON COLUMN "pay_store_resource"."user_recharge_card_frozen" IS '冻结充值卡:待结算';
COMMENT ON COLUMN "pay_store_resource"."user_points" IS '积分';
COMMENT ON COLUMN "pay_store_resource"."user_points_frozen" IS '冻结积分';
COMMENT ON COLUMN "pay_store_resource"."user_exp" IS '平台总经验';
COMMENT ON COLUMN "pay_store_resource"."user_credit" IS '可用信用';
COMMENT ON COLUMN "pay_store_resource"."user_credit_frozen" IS '冻结额度';
COMMENT ON COLUMN "pay_store_resource"."user_credit_used" IS '使用信用';
COMMENT ON COLUMN "pay_store_resource"."user_credit_total" IS '信用额度';
COMMENT ON COLUMN "pay_store_resource"."user_margin" IS '保证金';
COMMENT ON COLUMN "pay_store_resource"."user_redpack" IS '红包额度';
COMMENT ON COLUMN "pay_store_resource"."user_redpack_frozen" IS '红包冻结额度';
COMMENT ON COLUMN "pay_store_resource"."user_sp" IS '积分2';
COMMENT ON COLUMN "pay_store_resource"."user_sp_frozen" IS '冻结积分2';
COMMENT ON COLUMN "pay_store_resource"."version" IS '乐观锁';
COMMENT ON TABLE "pay_store_resource" IS '用户资源表-资金账户表';

-- ----------------------------
-- Table structure for pt_product_ask_base
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_ask_base";
CREATE TABLE "pt_product_ask_base" (
  "ask_id" SERIAL8 NOT NULL,
  "ask_type_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_nickname" varchar(50) NOT NULL DEFAULT '',
  "ask_question" varchar(255) NOT NULL DEFAULT '',
  "ask_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "ask_answer" varchar(255) NOT NULL DEFAULT '',
  "ask_answer_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "ask_answer_user_id" int8 NOT NULL DEFAULT 0,
  "ask_answer_user_nickname" varchar(50) NOT NULL DEFAULT '',
  "ask_status" int2 NOT NULL DEFAULT 0,
  "ask_enable" int2 NOT NULL DEFAULT 0,
  "ask_helpful"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_ask_base"."ask_id" IS '咨询编号';
COMMENT ON COLUMN "pt_product_ask_base"."ask_type_id" IS '咨询类别编号';
COMMENT ON COLUMN "pt_product_ask_base"."product_id" IS '商品编号';
COMMENT ON COLUMN "pt_product_ask_base"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_ask_base"."user_id" IS '用户编号';
COMMENT ON COLUMN "pt_product_ask_base"."user_nickname" IS '用户名称';
COMMENT ON COLUMN "pt_product_ask_base"."ask_question" IS '咨询内容';
COMMENT ON COLUMN "pt_product_ask_base"."ask_time" IS '提问时间';
COMMENT ON COLUMN "pt_product_ask_base"."ask_answer" IS '答案';
COMMENT ON COLUMN "pt_product_ask_base"."ask_answer_time" IS '回答时间';
COMMENT ON COLUMN "pt_product_ask_base"."ask_answer_user_id" IS '回复用户';
COMMENT ON COLUMN "pt_product_ask_base"."ask_answer_user_nickname" IS '回复昵称';
COMMENT ON COLUMN "pt_product_ask_base"."ask_status" IS '是否回复(BOOL):0-未回复;1-已回复';
COMMENT ON COLUMN "pt_product_ask_base"."ask_enable" IS '是否现实(BOOL):0-不公开;1-公开';
COMMENT ON COLUMN "pt_product_ask_base"."ask_helpful" IS '点赞数量';
COMMENT ON TABLE "pt_product_ask_base" IS '商品咨询';

-- ----------------------------
-- Table structure for pt_product_assist
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_assist";
CREATE TABLE "pt_product_assist" (
  "assist_id" SERIAL8 NOT NULL,
  "assist_name" varchar(20) NOT NULL DEFAULT '',
  "type_id" int4 NOT NULL DEFAULT 0,
  "category_id" int4 NOT NULL DEFAULT 0,
  "assist_item" varchar(2048) NOT NULL DEFAULT '',
  "assist_format" varchar(255) NOT NULL DEFAULT 'checkbox',
  "assist_is_search" bool NOT NULL DEFAULT false,
  "assist_sort" int2 NOT NULL DEFAULT 50
)
;
COMMENT ON COLUMN "pt_product_assist"."assist_id" IS '辅助属性编号';
COMMENT ON COLUMN "pt_product_assist"."assist_name" IS '辅助属性名称';
COMMENT ON COLUMN "pt_product_assist"."type_id" IS '所属类型编号';
COMMENT ON COLUMN "pt_product_assist"."category_id" IS '分类编号:只在后台快捷定位中起作用';
COMMENT ON COLUMN "pt_product_assist"."assist_item" IS '辅助属性选项(DOT)';
COMMENT ON COLUMN "pt_product_assist"."assist_format" IS '显示类型(LIST):select-select;checkbox-checkbox;radio-radio;text-text;';
COMMENT ON COLUMN "pt_product_assist"."assist_is_search" IS '是否被搜索(BOOL):0-不搜索; 1-搜索';
COMMENT ON COLUMN "pt_product_assist"."assist_sort" IS '辅助属性排序';
COMMENT ON TABLE "pt_product_assist" IS '商品辅助属性表';

-- ----------------------------
-- Table structure for pt_product_assist_index
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_assist_index";
CREATE TABLE "pt_product_assist_index" (
  "product_assist_index_id" varchar(50) NOT NULL DEFAULT '',
  "product_id" int8 NOT NULL DEFAULT 0,
  "assist_id" int4 NOT NULL DEFAULT 0,
  "assist_item_id" varchar(100) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pt_product_assist_index"."product_assist_index_id" IS 'product_id-assist_id';
COMMENT ON COLUMN "pt_product_assist_index"."product_id" IS '商品公共表编号';
COMMENT ON COLUMN "pt_product_assist_index"."assist_id" IS '属性编号';
COMMENT ON COLUMN "pt_product_assist_index"."assist_item_id" IS '属性值(DOT)';
COMMENT ON TABLE "pt_product_assist_index" IS '商品与属性对应表';

-- ----------------------------
-- Table structure for pt_product_assist_item
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_assist_item";
CREATE TABLE "pt_product_assist_item" (
  "assist_item_id" SERIAL8 NOT NULL,
  "assist_item_name" varchar(100) NOT NULL DEFAULT '',
  "assist_id" int4 NOT NULL DEFAULT 0,
  "assist_item_sort"int2 NOT NULL DEFAULT 50
)
;
COMMENT ON COLUMN "pt_product_assist_item"."assist_item_id" IS '选项编号';
COMMENT ON COLUMN "pt_product_assist_item"."assist_item_name" IS '选项名称';
COMMENT ON COLUMN "pt_product_assist_item"."assist_id" IS '属性编号';
COMMENT ON COLUMN "pt_product_assist_item"."assist_item_sort" IS '选项排序';
COMMENT ON TABLE "pt_product_assist_item" IS '商品辅助属性值表';

-- ----------------------------
-- Table structure for pt_product_base
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_base";
DROP SEQUENCE IF EXISTS pt_product_base_product_id_seq;
CREATE SEQUENCE pt_product_base_product_id_seq START WITH 100001 INCREMENT BY 1;
CREATE TABLE "pt_product_base" (
  "product_id" int8 NOT NULL DEFAULT nextval('pt_product_base_product_id_seq'),
  "product_number" varchar(50) NOT NULL DEFAULT '',
  "product_name" varchar(100) NOT NULL DEFAULT '',
  "product_tips" varchar(250) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "product_image" varchar(255) NOT NULL DEFAULT '',
  "product_video" varchar(600) NOT NULL DEFAULT '',
  "transport_type_id" int4 NOT NULL DEFAULT 0,
  "product_buy_limit" int8 NOT NULL DEFAULT 0,
  "product_commission_rate" numeric(6,2) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_base"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_base"."product_number" IS 'SPU货号:货号';
COMMENT ON COLUMN "pt_product_base"."product_name" IS '产品名称';
COMMENT ON COLUMN "pt_product_base"."product_tips" IS '商品卖点:商品广告词';
COMMENT ON COLUMN "pt_product_base"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_base"."product_image" IS '商品主图';
COMMENT ON COLUMN "pt_product_base"."product_video" IS '产品视频 ';
COMMENT ON COLUMN "pt_product_base"."transport_type_id" IS '选择售卖区域:完成售卖区域及运费设置';
COMMENT ON COLUMN "pt_product_base"."product_buy_limit" IS '每人限购';
COMMENT ON COLUMN "pt_product_base"."product_commission_rate" IS '平台佣金比率';
COMMENT ON TABLE "pt_product_base" IS '商品基础表-SPU表';

-- ----------------------------
-- Table structure for pt_product_brand
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_brand";
CREATE TABLE "pt_product_brand" (
  "brand_id" SERIAL8 NOT NULL,
  "brand_name" varchar(60) NOT NULL DEFAULT '',
  "brand_code" varchar(255) NOT NULL DEFAULT '',
  "brand_initial" varchar(2) NOT NULL DEFAULT '',
  "brand_desc" varchar(255) NOT NULL DEFAULT '',
  "category_id" int4 NOT NULL DEFAULT 0,
  "brand_show_type" int2 NOT NULL DEFAULT 1,
  "brand_image" varchar(255) NOT NULL DEFAULT '',
  "brand_recommend" bool NOT NULL DEFAULT false,
  "brand_enable" bool NOT NULL DEFAULT true,
  "store_id" int8 NOT NULL DEFAULT 0,
  "brand_apply" int2 NOT NULL DEFAULT 1,
  "brand_bg" varchar(255) NOT NULL DEFAULT '',
  "brand_sort"int4 NOT NULL DEFAULT 50
)
;
COMMENT ON COLUMN "pt_product_brand"."brand_id" IS '品牌编号';
COMMENT ON COLUMN "pt_product_brand"."brand_name" IS '品牌名称';
COMMENT ON COLUMN "pt_product_brand"."brand_code" IS '品牌拼音';
COMMENT ON COLUMN "pt_product_brand"."brand_initial" IS '首字母';
COMMENT ON COLUMN "pt_product_brand"."brand_desc" IS '品牌描述';
COMMENT ON COLUMN "pt_product_brand"."category_id" IS '所属分类:一级分类即可';
COMMENT ON COLUMN "pt_product_brand"."brand_show_type" IS '展示方式(ENUM):1-图片; 2-文字  | 在“全部品牌”页面的展示方式，如果设置为“图片”则显示该品牌的“品牌图片标识”，如果设置为“文字”则显示该品牌的“品牌名”';
COMMENT ON COLUMN "pt_product_brand"."brand_image" IS '品牌LOGO';
COMMENT ON COLUMN "pt_product_brand"."brand_recommend" IS '是否推荐(BOOL):1-是; 0-否';
COMMENT ON COLUMN "pt_product_brand"."brand_enable" IS '是否启用(BOOL):1-启用; 0-禁用';
COMMENT ON COLUMN "pt_product_brand"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_brand"."brand_apply" IS '品牌申请(ENUM):0-申请中; 1-通过 | 申请功能是会员使用，系统后台默认为1';
COMMENT ON COLUMN "pt_product_brand"."brand_bg" IS '背景图';
COMMENT ON COLUMN "pt_product_brand"."brand_sort" IS '排序';
COMMENT ON TABLE "pt_product_brand" IS '品牌表';

-- ----------------------------
-- Table structure for pt_product_category
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_category";
DROP SEQUENCE IF EXISTS pt_product_category_category_id_seq;
CREATE SEQUENCE pt_product_category_category_id_seq START WITH 1002 INCREMENT BY 1;
CREATE TABLE "pt_product_category" (
  "category_id" int8 NOT NULL DEFAULT nextval('pt_product_category_category_id_seq'),
  "category_parent_id" int4 NOT NULL DEFAULT 0,
  "category_name" varchar(50) NOT NULL DEFAULT '',
  "category_image" varchar(255) NOT NULL DEFAULT '',
  "type_id" int4 NOT NULL DEFAULT 1001,
  "category_commission_rate" numeric(6,2) NOT NULL DEFAULT 0,
  "category_sort" int4 NOT NULL DEFAULT 50,
  "category_is_enable" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "pt_product_category"."category_id" IS '分类编号';
COMMENT ON COLUMN "pt_product_category"."category_parent_id" IS '分类父编号';
COMMENT ON COLUMN "pt_product_category"."category_name" IS '分类名称';
COMMENT ON COLUMN "pt_product_category"."category_image" IS '分类图片';
COMMENT ON COLUMN "pt_product_category"."type_id" IS '类型编号';
COMMENT ON COLUMN "pt_product_category"."category_commission_rate" IS '分佣比例';
COMMENT ON COLUMN "pt_product_category"."category_sort" IS '排序';
COMMENT ON COLUMN "pt_product_category"."category_is_enable" IS '是否启用(BOOL):0-不显示;1-显示';
COMMENT ON TABLE "pt_product_category" IS '商品分类表';

-- ----------------------------
-- Table structure for pt_product_group
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_group";
CREATE TABLE "pt_product_group" (
  "group_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "group_parent_id" int4 NOT NULL DEFAULT 0,
  "group_name" varchar(50) NOT NULL DEFAULT '',
  "group_image" varchar(255) NOT NULL DEFAULT '',
  "group_sort" int4 NOT NULL DEFAULT 50,
  "group_is_enable" bool NOT NULL DEFAULT true,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   PRIMARY KEY ("group_id")
)
;
COMMENT ON COLUMN "pt_product_group"."group_id" IS '分类编号';
COMMENT ON COLUMN "pt_product_group"."group_parent_id" IS '分类父编号';
COMMENT ON COLUMN "pt_product_group"."group_name" IS '分类名称';
COMMENT ON COLUMN "pt_product_group"."group_image" IS '分类图片';
COMMENT ON COLUMN "pt_product_group"."group_sort" IS '排序';
COMMENT ON COLUMN "pt_product_group"."group_is_enable" IS '是否启用(BOOL):0-不显示;1-显示';
COMMENT ON TABLE "pt_product_group" IS '商品分组表';

-- ----------------------------
-- Table structure for pt_product_comment
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_comment";
CREATE TABLE "pt_product_comment" (
  "comment_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "item_name" varchar(100) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "store_name" varchar(50) NOT NULL DEFAULT '',
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_name" varchar(50) NOT NULL DEFAULT '',
  "comment_tags" int4[] NOT NULL DEFAULT '{}',
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_name" varchar(50) NOT NULL DEFAULT '',
  "comment_points" numeric(10,2) NOT NULL DEFAULT 0,
  "comment_scores" int2 NOT NULL DEFAULT 3,
  "comment_content" varchar(255) NOT NULL DEFAULT '',
  "comment_image" varchar(2048) NOT NULL DEFAULT '',
  "comment_helpful" int8 NOT NULL DEFAULT 0,
  "comment_nohelpful" int8 NOT NULL DEFAULT 0,
  "comment_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "comment_is_anonymous" int2 NOT NULL DEFAULT 0,
  "comment_enable" int2 NOT NULL DEFAULT 1,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "subsite_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_comment"."comment_id" IS '评价编号';
COMMENT ON COLUMN "pt_product_comment"."order_id" IS '订单编号';
COMMENT ON COLUMN "pt_product_comment"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_comment"."item_id" IS '商品编号';
COMMENT ON COLUMN "pt_product_comment"."item_name" IS '商品规格';
COMMENT ON COLUMN "pt_product_comment"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_comment"."store_name" IS '店铺名称';
COMMENT ON COLUMN "pt_product_comment"."buyer_store_id" IS '买家店铺编号';
COMMENT ON COLUMN "pt_product_comment"."buyer_store_name" IS '买家店铺名称';
COMMENT ON COLUMN "pt_product_comment"."comment_tags" IS '评论标签';
COMMENT ON COLUMN "pt_product_comment"."user_id" IS '买家编号';
COMMENT ON COLUMN "pt_product_comment"."user_name" IS '买家姓名:user_nickname';
COMMENT ON COLUMN "pt_product_comment"."comment_points" IS '获得积分:冗余，独立表记录';
COMMENT ON COLUMN "pt_product_comment"."comment_scores" IS '评价星级:1-5积分';
COMMENT ON COLUMN "pt_product_comment"."comment_content" IS '评价内容';
COMMENT ON COLUMN "pt_product_comment"."comment_image" IS '评论上传的图片(DOT)';
COMMENT ON COLUMN "pt_product_comment"."comment_helpful" IS '有帮助';
COMMENT ON COLUMN "pt_product_comment"."comment_nohelpful" IS '无帮助';
COMMENT ON COLUMN "pt_product_comment"."comment_time" IS '评价时间';
COMMENT ON COLUMN "pt_product_comment"."comment_is_anonymous" IS '匿名评价';
COMMENT ON COLUMN "pt_product_comment"."comment_enable" IS '评价信息的状态(BOOL): 1-正常显示; 0-禁止显示';
COMMENT ON COLUMN "pt_product_comment"."chain_id" IS '门店编号';
COMMENT ON COLUMN "pt_product_comment"."subsite_id" IS '所属分站:0-总站';
COMMENT ON TABLE "pt_product_comment" IS '商品评价表';

-- ----------------------------
-- Table structure for pt_product_comment_helpful
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_comment_helpful";
CREATE TABLE "pt_product_comment_helpful" (
  "comment_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "comment_helpful_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "pt_product_comment_helpful"."comment_id" IS '评论编号';
COMMENT ON COLUMN "pt_product_comment_helpful"."user_id" IS '点击用户编号';
COMMENT ON COLUMN "pt_product_comment_helpful"."comment_helpful_time" IS '评价时间';
COMMENT ON TABLE "pt_product_comment_helpful" IS '商品评价有用投票表';


-- ----------------------------
-- Table structure for pt_product_comment_tag
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_comment_tag";
DROP SEQUENCE IF EXISTS pt_product_comment_tag_id_seq;
CREATE SEQUENCE pt_product_comment_tag_id_seq START WITH 4 INCREMENT BY 1;
CREATE TABLE "pt_product_comment_tag" (
    "tag_id" int4 NOT NULL DEFAULT nextval('pt_product_comment_tag_id_seq'),
    "tag_title" varchar(50) NOT NULL DEFAULT '',
    "tag_sort" int4 NOT NULL DEFAULT 50,
    "tag_enable" bool NOT NULL DEFAULT false,
    "tag_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "pt_product_comment_tag"."tag_id" IS '标签编码';
COMMENT ON COLUMN "pt_product_comment_tag"."tag_title" IS '标签标题';
COMMENT ON COLUMN "pt_product_comment_tag"."tag_sort" IS '配置排序:从小到大';
COMMENT ON COLUMN "pt_product_comment_tag"."tag_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "pt_product_comment_tag"."tag_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON TABLE "pt_product_comment_tag" IS '商品评论标签表';
ALTER TABLE "pt_product_comment_tag" ADD CONSTRAINT "pt_product_comment_tag_pkey" PRIMARY KEY ("tag_id");

BEGIN;
INSERT INTO "pt_product_comment_tag" ("tag_id", "tag_title", "tag_sort", "tag_enable", "tag_buildin") VALUES (1, '质量不好', 1, 't', 't');
INSERT INTO "pt_product_comment_tag" ("tag_id", "tag_title", "tag_sort", "tag_enable", "tag_buildin") VALUES (2, '数量不对', 2, 't', 't');
INSERT INTO "pt_product_comment_tag" ("tag_id", "tag_title", "tag_sort", "tag_enable", "tag_buildin") VALUES (3, '不准时', 3, 't', 't');
COMMIT;
-- ----------------------------
-- Table structure for pt_product_comment_reply
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_comment_reply";
CREATE TABLE "pt_product_comment_reply" (
  "comment_reply_id" SERIAL8 NOT NULL,
  "comment_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_name" varchar(50) NOT NULL DEFAULT '',
  "user_id_to" int8 NOT NULL DEFAULT 0,
  "user_name_to" varchar(50) NOT NULL DEFAULT '',
  "comment_reply_content" varchar(255) NOT NULL DEFAULT '',
  "comment_reply_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "comment_reply_enable" int2 NOT NULL DEFAULT 1,
  "comment_reply_isadmin"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_comment_reply"."comment_reply_id" IS '评论回复编号';
COMMENT ON COLUMN "pt_product_comment_reply"."comment_id" IS '评论编号';
COMMENT ON COLUMN "pt_product_comment_reply"."user_id" IS '评论编号';
COMMENT ON COLUMN "pt_product_comment_reply"."user_name" IS '买家评论者姓名';
COMMENT ON COLUMN "pt_product_comment_reply"."user_id_to" IS '回复用户';
COMMENT ON COLUMN "pt_product_comment_reply"."user_name_to" IS '回复用户名称';
COMMENT ON COLUMN "pt_product_comment_reply"."comment_reply_content" IS '评论回复内容';
COMMENT ON COLUMN "pt_product_comment_reply"."comment_reply_time" IS '评论回复时间';
COMMENT ON COLUMN "pt_product_comment_reply"."comment_reply_enable" IS '允许显示';
COMMENT ON COLUMN "pt_product_comment_reply"."comment_reply_isadmin" IS '管理员评价';
COMMENT ON TABLE "pt_product_comment_reply" IS '商品评价回复表';

-- ----------------------------
-- Table structure for pt_product_image
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_image";
CREATE TABLE "pt_product_image" (
  "product_image_id" SERIAL8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "color_id" int8 NOT NULL DEFAULT 0,
  "color_name" varchar(50) NOT NULL DEFAULT '',
  "item_image_default" varchar(255) NOT NULL DEFAULT '',
  "item_image_other" varchar(800) NOT NULL DEFAULT '',
  "item_video" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pt_product_image"."product_image_id" IS '商品图片编号';
COMMENT ON COLUMN "pt_product_image"."product_id" IS '产品编号:product_id-color_id';
COMMENT ON COLUMN "pt_product_image"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_image"."color_id" IS '系统默认颜色规格Id/spec_item_id, 如果没有则一条记录为0';
COMMENT ON COLUMN "pt_product_image"."color_name" IS '规格值';
COMMENT ON COLUMN "pt_product_image"."item_image_default" IS '商品主图';
COMMENT ON COLUMN "pt_product_image"."item_image_other" IS '副图(DOT)';
COMMENT ON COLUMN "pt_product_image"."item_video" IS '视频地址';
COMMENT ON TABLE "pt_product_image" IS '产品图片表，按照颜色规格';

-- ----------------------------
-- Table structure for pt_product_index
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_index";
CREATE TABLE "pt_product_index" (
  "product_id" int8 NOT NULL DEFAULT 0,
  "product_number" varchar(50) NOT NULL DEFAULT '',
  "product_name" varchar(100) NOT NULL DEFAULT '',
  "product_name_index" varchar(255) NOT NULL DEFAULT '',
  "product_tips" varchar(250) NOT NULL DEFAULT '',
  "product_image" varchar(255) NOT NULL DEFAULT '',
  "product_video" varchar(600) NOT NULL DEFAULT '',
  "transport_type_id" int4 NOT NULL DEFAULT 0,
  "product_buy_limit" int8 NOT NULL DEFAULT 0,
  "product_commission_rate" numeric(6,2) NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "store_is_open" bool NOT NULL DEFAULT true,
  "store_type" int2 NOT NULL DEFAULT 1,
  "store_category_ids" varchar(50) NOT NULL DEFAULT '0',
  "category_id" int4 NOT NULL DEFAULT 0,
  "course_category_id" int4 NOT NULL DEFAULT 0,
  "type_id" int4 NOT NULL DEFAULT 0,
  "product_quantity" int8 NOT NULL DEFAULT 0,
  "product_warn_quantity" int8 NOT NULL DEFAULT 0,
  "brand_id" int4 NOT NULL DEFAULT 0,
  "product_service_type_ids" varchar(50) NOT NULL DEFAULT '',
  "product_state_id" int4 NOT NULL DEFAULT 1,
  "product_sale_district_ids" varchar(5120) NOT NULL DEFAULT '',
  "product_verify_id" int4 NOT NULL DEFAULT 10,
  "product_is_invoices" bool NOT NULL DEFAULT false,
  "product_is_return" bool NOT NULL DEFAULT true,
  "product_is_recommend" bool NOT NULL DEFAULT false,
  "product_stock_status" int2 NOT NULL DEFAULT 1,
  "kind_id" int4 NOT NULL DEFAULT 0,
  "contract_type_ids" varchar(50) NOT NULL DEFAULT '',
  "product_assist_data" varchar(255) NOT NULL DEFAULT '',
  "product_unit_price_min" numeric(10,2) NOT NULL DEFAULT 0,
  "product_unit_price_max" numeric(10,2) NOT NULL DEFAULT 0,
  "product_unit_points_min" numeric(10,2) NOT NULL DEFAULT 0,
  "product_unit_points_max" numeric(10,2) NOT NULL DEFAULT 0,
  "product_sale_num" int8 NOT NULL DEFAULT 0,
  "product_favorite_num" int8 NOT NULL DEFAULT 0,
  "product_click" int8 NOT NULL DEFAULT 0,
  "product_evaluation_num" int4 NOT NULL DEFAULT 0,
  "product_region_district_ids" varchar(1024) NOT NULL DEFAULT '',
  "product_freight" numeric(6,2) NOT NULL DEFAULT 0,
  "product_tags" varchar(255) NOT NULL DEFAULT '',
  "store_is_selfsupport" bool NOT NULL DEFAULT false,
  "product_sp_enable" bool NOT NULL DEFAULT true,
  "product_dist_enable" bool NOT NULL DEFAULT true,
  "product_add_time" numeric(20,0) NOT NULL DEFAULT 0,
  "product_sale_time" numeric(20,0) NOT NULL DEFAULT 0,
  "product_order" int2 NOT NULL DEFAULT 0,
  "product_src_id" int8 NOT NULL DEFAULT 0,
  "market_category_id" varchar(1024) NOT NULL DEFAULT '',
  "store_latitude" float8 NOT NULL DEFAULT 0,
  "store_longitude" float8 NOT NULL DEFAULT 0,
  "product_is_video" int2 NOT NULL DEFAULT 0,
  "product_transport_id" varchar(100) NOT NULL DEFAULT '',
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "product_is_lock" bool NOT NULL DEFAULT false,
  "product_inventory_lock" int4 NOT NULL DEFAULT 1002,
  "product_from" int4 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "pt_product_index"."product_id" IS '产品编号:定为SPU编号';
COMMENT ON COLUMN "pt_product_index"."product_number" IS 'SPU商家编码:货号';
COMMENT ON COLUMN "pt_product_index"."product_name" IS '产品名称';
COMMENT ON COLUMN "pt_product_index"."product_name_index" IS '名称索引关键字(DOT)';
COMMENT ON COLUMN "pt_product_index"."product_tips" IS '商品卖点:商品广告词';
COMMENT ON COLUMN "pt_product_index"."product_image" IS '商品主图';
COMMENT ON COLUMN "pt_product_index"."product_video" IS '产品视频 ';
COMMENT ON COLUMN "pt_product_index"."transport_type_id" IS '选择售卖区域:完成售卖区域及运费设置';
COMMENT ON COLUMN "pt_product_index"."product_buy_limit" IS '每人限购';
COMMENT ON COLUMN "pt_product_index"."product_commission_rate" IS '平台佣金比率';
COMMENT ON COLUMN "pt_product_index"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_index"."store_is_open" IS '店铺状态(BOOL):0-关闭;1-运营中';
COMMENT ON COLUMN "pt_product_index"."store_type" IS '店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺';
COMMENT ON COLUMN "pt_product_index"."store_category_ids" IS '店铺分类(DOT)';
COMMENT ON COLUMN "pt_product_index"."category_id" IS '商品分类';
COMMENT ON COLUMN "pt_product_index"."course_category_id" IS '课程分类';
COMMENT ON COLUMN "pt_product_index"."type_id" IS '类型编号:冗余检索';
COMMENT ON COLUMN "pt_product_index"."product_quantity" IS '商品库存:冗余计算';
COMMENT ON COLUMN "pt_product_index"."product_warn_quantity" IS '预警数量';
COMMENT ON COLUMN "pt_product_index"."brand_id" IS '品牌编号';
COMMENT ON COLUMN "pt_product_index"."product_service_type_ids" IS '售后服务(DOT)';
COMMENT ON COLUMN "pt_product_index"."product_state_id" IS '商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售';
COMMENT ON COLUMN "pt_product_index"."product_sale_district_ids" IS '销售区域(DOT): district_id=1000全部区域';
COMMENT ON COLUMN "pt_product_index"."product_verify_id" IS '商品审核(ENUM):3001-审核通过;3002-审核中;3000-审核未通过';
COMMENT ON COLUMN "pt_product_index"."product_is_invoices" IS '是否开票(BOOL): 1-是; 0-否';
COMMENT ON COLUMN "pt_product_index"."product_is_return" IS '允许退换货(BOOL): 1-是; 0-否';
COMMENT ON COLUMN "pt_product_index"."product_is_recommend" IS '商品推荐(BOOL):1-是; 0-否';
COMMENT ON COLUMN "pt_product_index"."product_stock_status" IS '缺货状态(ENUM):1-有现货;2-预售商品;3-缺货;4-2至3天';
COMMENT ON COLUMN "pt_product_index"."kind_id" IS '商品种类:1201-实物;1202-虚拟';
COMMENT ON COLUMN "pt_product_index"."contract_type_ids" IS '消费者保障(DOT):由店铺映射到商品';
COMMENT ON COLUMN "pt_product_index"."product_assist_data" IS '辅助属性值列(DOT):assist_item_id每个都不用 , setFilter(tagid, array(2,3,4));是表示含有标签值2,3,4中的任意一个即符合筛选，这里是or关系。 setFilter(‘tagid’, array(2)); setFilter(‘tagid’, array(3)); 形成and关系| msyql where FIND_IN_SET(''1'', product_assist_data) ';
COMMENT ON COLUMN "pt_product_index"."product_unit_price_min" IS '最低单价';
COMMENT ON COLUMN "pt_product_index"."product_unit_price_max" IS '最高单价';
COMMENT ON COLUMN "pt_product_index"."product_unit_points_min" IS '商品积分';
COMMENT ON COLUMN "pt_product_index"."product_unit_points_max" IS '商品积分';
COMMENT ON COLUMN "pt_product_index"."product_sale_num" IS '销售数量';
COMMENT ON COLUMN "pt_product_index"."product_favorite_num" IS '收藏数量';
COMMENT ON COLUMN "pt_product_index"."product_click" IS '点击数量';
COMMENT ON COLUMN "pt_product_index"."product_evaluation_num" IS '评价次数';
COMMENT ON COLUMN "pt_product_index"."product_region_district_ids" IS '所属区域(DOT)';
COMMENT ON COLUMN "pt_product_index"."product_freight" IS '运费:包邮为0';
COMMENT ON COLUMN "pt_product_index"."product_tags" IS '商品标签(DOT)';
COMMENT ON COLUMN "pt_product_index"."store_is_selfsupport" IS '是否自营(BOOL):1-自营;0-非自营';
COMMENT ON COLUMN "pt_product_index"."product_sp_enable" IS '允许分销(BOOL):1-启用分销;0-禁用分销';
COMMENT ON COLUMN "pt_product_index"."product_dist_enable" IS '三级分销允许分销(BOOL):1-启用分销;0-禁用分销';
COMMENT ON COLUMN "pt_product_index"."product_add_time" IS '添加时间';
COMMENT ON COLUMN "pt_product_index"."product_sale_time" IS '上架时间:预设上架时间,可以动态修正状态';
COMMENT ON COLUMN "pt_product_index"."product_order" IS '排序:越小越靠前';
COMMENT ON COLUMN "pt_product_index"."product_src_id" IS '产品来源编号';
COMMENT ON COLUMN "pt_product_index"."market_category_id" IS '所属商圈(DOT)';
COMMENT ON COLUMN "pt_product_index"."store_latitude" IS '纬度';
COMMENT ON COLUMN "pt_product_index"."store_longitude" IS '经度';
COMMENT ON COLUMN "pt_product_index"."product_is_video" IS '是否视频(BOOL):1-有视频;0-无视频';
COMMENT ON COLUMN "pt_product_index"."product_transport_id" IS '配送服务(ENUM):1001-快递发货;1002-到店自提;1003-上门服务';
COMMENT ON COLUMN "pt_product_index"."subsite_id" IS '所属分站:0-总站';
COMMENT ON COLUMN "pt_product_index"."product_is_lock" IS '是否锁定(BOOL):0-未锁定; 1-锁定,参加团购的商品不予许修改';
COMMENT ON COLUMN "pt_product_index"."product_inventory_lock" IS '库存锁定(ENUM):1001-下单锁定;1002-支付锁定;';
COMMENT ON COLUMN "pt_product_index"."product_from" IS '商品来源(ENUM):1000-发布;1001-天猫;1002-淘宝;1003-阿里巴巴;1004-京东;';
COMMENT ON COLUMN "pt_product_index"."version" IS '乐观锁';
COMMENT ON TABLE "pt_product_index" IS '产品索引表-不读取数据只读主键';

-- ----------------------------
-- Table structure for pt_product_info
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_info";
CREATE TABLE "pt_product_info" (
  "product_id" int8 NOT NULL DEFAULT 0,
  "product_assist" varchar(2048) NOT NULL DEFAULT '',
  "product_spec" varchar(2048) NOT NULL DEFAULT '',
  "product_uniqid" text NOT NULL DEFAULT '',
  "product_detail" text NOT NULL DEFAULT '',
  "product_meta_title" varchar(50) NOT NULL DEFAULT '',
  "product_meta_description" varchar(100) NOT NULL DEFAULT '',
  "product_meta_keyword" varchar(100) NOT NULL DEFAULT '',
  "spec_ids" varchar(256) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pt_product_info"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_info"."product_assist" IS '属性(JSON) - 辅助属性及VAL';
COMMENT ON COLUMN "pt_product_info"."product_spec" IS '规格(JSON)-规格、规格值、goods_id  规格不需要全选就可以添加对应数据[{''id'' : spec_id, ''name'' : spec_name, ''item'':[{''id'' : spec_item_id, ''name'' : spec_item_name}, {''id'' : spec_item_id, ''name'' : spec_item_name}]},{''id'' : spec_id, ''name'' : spec_name, ''item'':[{''id'' : spec_item_id, ''name'' : spec_item_name}, {''id'' : spec_item_id, ''name'' : spec_item_name}]}]';
COMMENT ON COLUMN "pt_product_info"."product_uniqid" IS '商品SKU(JSON):{''uniq_id'':[item_id, price, url]}';
COMMENT ON COLUMN "pt_product_info"."product_detail" IS '商品描述';
COMMENT ON COLUMN "pt_product_info"."product_meta_title" IS 'Meta Tag 标题';
COMMENT ON COLUMN "pt_product_info"."product_meta_description" IS 'Meta Tag 描述';
COMMENT ON COLUMN "pt_product_info"."product_meta_keyword" IS 'Meta Tag 关键字';
COMMENT ON COLUMN "pt_product_info"."spec_ids" IS '规格类别编号';
COMMENT ON TABLE "pt_product_info" IS '商品信息表';

-- ----------------------------
-- Table structure for pt_product_item
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_item";
DROP SEQUENCE IF EXISTS pt_product_item_item_id_seq;
CREATE SEQUENCE pt_product_item_item_id_seq START WITH 1001 INCREMENT BY 1;
CREATE TABLE "pt_product_item" (
  "item_id" int8 NOT NULL DEFAULT nextval('pt_product_item_item_id_seq'),
  "item_name" varchar(255) NOT NULL DEFAULT '',
  "item_index" varchar(255) NOT NULL DEFAULT '',
  "item_image" varchar(255) NOT NULL DEFAULT '',
  "product_id" int8 NOT NULL DEFAULT 0,
  "color_id" int8 NOT NULL DEFAULT 0,
  "item_is_default" bool NOT NULL DEFAULT false,
  "item_number" varchar(50) NOT NULL DEFAULT '',
  "item_barcode" varchar(20) NOT NULL DEFAULT '',
  "item_cost_price" numeric(10,2) NOT NULL DEFAULT 0,
  "item_unit_price" numeric(10,2) NOT NULL DEFAULT 0,
  "item_market_price" numeric(10,2) NOT NULL DEFAULT 0,
  "item_unit_points" numeric(10,2) NOT NULL DEFAULT 0,
  "item_quantity" int8 NOT NULL DEFAULT 0,
  "item_quantity_frozen" int8 NOT NULL DEFAULT 0,
  "item_warn_quantity" int8 NOT NULL DEFAULT 0,
  "item_spec" varchar(2048) NOT NULL DEFAULT '[]',
  "spec_item_ids" varchar(256) NOT NULL DEFAULT '',
  "item_enable" int4 NOT NULL DEFAULT 1002,
  "item_is_change" bool NOT NULL DEFAULT false,
  "item_is_mem_discount" bool NOT NULL DEFAULT true,
  "item_weight" numeric(20,6) NOT NULL DEFAULT 0,
  "item_volume" numeric(20,2) NOT NULL DEFAULT 0,
  "item_fx_commission" numeric(10,2) NOT NULL DEFAULT 0,
  "item_rebate" numeric(10,2) NOT NULL DEFAULT 0,
  "item_src_id" int8 NOT NULL DEFAULT 0,
  "category_id" int4 NOT NULL DEFAULT 0,
  "group_id" int4 NOT NULL DEFAULT 0,
  "course_category_id" int4 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "sale_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "pt_product_item"."item_id" IS '商品编号-SKU编号';
COMMENT ON COLUMN "pt_product_item"."item_name" IS '副标题(DOT):SKU名称';
COMMENT ON COLUMN "pt_product_item"."item_index" IS '索引(DOT)';
COMMENT ON COLUMN "pt_product_item"."item_image" IS '产品图片';
COMMENT ON COLUMN "pt_product_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_item"."color_id" IS '颜色SKU，规格值';
COMMENT ON COLUMN "pt_product_item"."item_is_default" IS '是否为默认展示的商品，必须为item_enable';
COMMENT ON COLUMN "pt_product_item"."item_number" IS 'SKU商家编码:SKU商家编码为非必填项，若不填写，系统会自动生成一个SKU商家编码。';
COMMENT ON COLUMN "pt_product_item"."item_barcode" IS '条形码';
COMMENT ON COLUMN "pt_product_item"."item_cost_price" IS '成本价';
COMMENT ON COLUMN "pt_product_item"."item_unit_price" IS '商品价格';
COMMENT ON COLUMN "pt_product_item"."item_market_price" IS '市场价';
COMMENT ON COLUMN "pt_product_item"."item_unit_points" IS '积分价格';
COMMENT ON COLUMN "pt_product_item"."item_quantity" IS '商品库存';
COMMENT ON COLUMN "pt_product_item"."item_quantity_frozen" IS '商品冻结库存';
COMMENT ON COLUMN "pt_product_item"."item_warn_quantity" IS '库存预警值';
COMMENT ON COLUMN "pt_product_item"."item_spec" IS '商品规格序列化(JSON):{spec_id:spec_item_id, spec_id:spec_item_id, spec_id:spec_item_id}';
COMMENT ON COLUMN "pt_product_item"."spec_item_ids" IS '商品规格值编号';
COMMENT ON COLUMN "pt_product_item"."item_enable" IS '是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售';
COMMENT ON COLUMN "pt_product_item"."item_is_change" IS '被改动(BOOL):0-未改动;1-已改动分销使用';
COMMENT ON COLUMN "pt_product_item"."item_is_mem_discount" IS '否参与会员这款(BOOL):true-参与;false-不参与';
COMMENT ON COLUMN "pt_product_item"."item_weight" IS '商品重量:KG';
COMMENT ON COLUMN "pt_product_item"."item_volume" IS '商品体积:立方米';
COMMENT ON COLUMN "pt_product_item"."item_fx_commission" IS '微小店分销佣金';
COMMENT ON COLUMN "pt_product_item"."item_rebate" IS '返利额度';
COMMENT ON COLUMN "pt_product_item"."item_src_id" IS '供应商SKU编号';
COMMENT ON COLUMN "pt_product_item"."category_id" IS '商品分类';
COMMENT ON COLUMN "pt_product_item"."course_category_id" IS '课程分类';
COMMENT ON COLUMN "pt_product_item"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pt_product_item"."version" IS '版本';
COMMENT ON COLUMN "pt_product_item"."sale_at" IS '销售时间';
COMMENT ON TABLE "pt_product_item" IS '商品SKU表';

-- ----------------------------
-- Table structure for pt_product_item_seq
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_item_seq";
CREATE TABLE "pt_product_item_seq" (
  "product_item_seq_id" varchar(32) NOT NULL DEFAULT '',
  "product_item_seq_val" varchar(255) NOT NULL DEFAULT '',
  "item_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_item_seq"."product_item_seq_id" IS '编号:md5product_item_seq_val';
COMMENT ON COLUMN "pt_product_item_seq"."product_item_seq_val" IS '编号值';
COMMENT ON COLUMN "pt_product_item_seq"."item_id" IS '商品编号-SKU编号';
COMMENT ON COLUMN "pt_product_item_seq"."product_id" IS '产品编号';
COMMENT ON TABLE "pt_product_item_seq" IS 'ITEM_ID/SKU唯一编号表。';

-- ----------------------------
-- Table structure for pt_product_kind
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_kind";
CREATE TABLE "pt_product_kind" (
  "kind_id" SERIAL8 NOT NULL,
  "kind_name" varchar(20) NOT NULL DEFAULT '',
  "kind_remark" varchar(50) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pt_product_kind"."kind_id" IS '商品种类编号';
COMMENT ON COLUMN "pt_product_kind"."kind_name" IS '商品种类名称';
COMMENT ON COLUMN "pt_product_kind"."kind_remark" IS '商品种类备注';
COMMENT ON TABLE "pt_product_kind" IS '商品种类表-发布后不能修改  实物商品 （物流发货）  虚拟商品 （无需物流） ';

-- ----------------------------
-- Table structure for pt_product_log
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_log";
CREATE TABLE "pt_product_log" (
  "product_id" int8 NOT NULL DEFAULT 0,
  "product_state_id" int4 NOT NULL DEFAULT 1,
  "product_state_pre_id" int4 NOT NULL DEFAULT 1,
  "product_remark" varchar(255) NOT NULL DEFAULT '',
  "operate_user_id" int8 NOT NULL DEFAULT 0,
  "create_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "pt_product_log"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_log"."product_state_id" IS '商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售';
COMMENT ON COLUMN "pt_product_log"."product_state_pre_id" IS '商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售';
COMMENT ON COLUMN "pt_product_log"."product_remark" IS '操作备注';
COMMENT ON COLUMN "pt_product_log"."operate_user_id" IS '操作人';
COMMENT ON COLUMN "pt_product_log"."create_time" IS '编辑时间';
COMMENT ON TABLE "pt_product_log" IS '商品日志表';

-- ----------------------------
-- Table structure for pt_product_meta
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_meta";
CREATE TABLE "pt_product_meta" (
  "meta_id" varchar(50) NOT NULL DEFAULT '',
  "data_id" int8 NOT NULL DEFAULT 0,
  "meta_key" varchar(255) NOT NULL DEFAULT '',
  "meta_value" varchar(4096) NOT NULL DEFAULT '',
  "meta_datatype" varchar(255) NOT NULL DEFAULT 'string'
)
;
COMMENT ON COLUMN "pt_product_meta"."meta_id" IS 'Meta id:data_id-meta_key';
COMMENT ON COLUMN "pt_product_meta"."data_id" IS 'product_id';
COMMENT ON COLUMN "pt_product_meta"."meta_key" IS '键';
COMMENT ON COLUMN "pt_product_meta"."meta_value" IS '值';
COMMENT ON COLUMN "pt_product_meta"."meta_datatype" IS '数据类型';
COMMENT ON TABLE "pt_product_meta" IS '产品数据扩展表-要求买家留言可以在此处';

-- ----------------------------
-- Table structure for pt_product_pricing_policy
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_pricing_policy";
CREATE TABLE "pt_product_pricing_policy" (
  "policy_id" SERIAL8 NOT NULL,
  "item_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "customer_id" int8 NOT NULL DEFAULT 0,
  "policy_price" numeric(20,6) NOT NULL DEFAULT 0,
  "policy_discountrate" numeric(8,6) NOT NULL DEFAULT 0,
  "policy_quantity_min" int8 NOT NULL DEFAULT 0,
  "policy_quantity_max"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_pricing_policy"."item_id" IS '商品';
COMMENT ON COLUMN "pt_product_pricing_policy"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pt_product_pricing_policy"."customer_id" IS '客户';
COMMENT ON COLUMN "pt_product_pricing_policy"."policy_price" IS '策略价格';
COMMENT ON COLUMN "pt_product_pricing_policy"."policy_discountrate" IS '真实折扣率:policy_price/item_unit_price';
COMMENT ON COLUMN "pt_product_pricing_policy"."policy_quantity_min" IS '起订量';
COMMENT ON COLUMN "pt_product_pricing_policy"."policy_quantity_max" IS '限订量';
COMMENT ON TABLE "pt_product_pricing_policy" IS '价格策略表-按客户定价';

-- ----------------------------
-- Table structure for pt_product_pricing_policy_level
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_pricing_policy_level";
CREATE TABLE "pt_product_pricing_policy_level" (
  "policy_level_id" SERIAL8 NOT NULL,
  "item_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "customer_level_id" int4 NOT NULL DEFAULT 0,
  "policy_level_price" numeric(20,6) NOT NULL DEFAULT 0,
  "policy_level_discountrate" numeric(10,6) NOT NULL DEFAULT 0,
  "policy_level_quantity_min" int8 NOT NULL DEFAULT 0,
  "policy_level_quantity_max"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_pricing_policy_level"."policy_level_id" IS '策略编号';
COMMENT ON COLUMN "pt_product_pricing_policy_level"."item_id" IS '商品SKU';
COMMENT ON COLUMN "pt_product_pricing_policy_level"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pt_product_pricing_policy_level"."customer_level_id" IS '客户等级编号:决定默认折扣率';
COMMENT ON COLUMN "pt_product_pricing_policy_level"."policy_level_price" IS '策略价格';
COMMENT ON COLUMN "pt_product_pricing_policy_level"."policy_level_discountrate" IS '真实折扣率:由policy_level_price决定';
COMMENT ON COLUMN "pt_product_pricing_policy_level"."policy_level_quantity_min" IS '起订量';
COMMENT ON COLUMN "pt_product_pricing_policy_level"."policy_level_quantity_max" IS '限订量';
COMMENT ON TABLE "pt_product_pricing_policy_level" IS '价格策略表-按客户等级定价';

-- ----------------------------
-- Table structure for pt_product_pricing_policy_wholesale
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_pricing_policy_wholesale";
CREATE TABLE "pt_product_pricing_policy_wholesale" (
  "policy_wholesale_id" SERIAL8 NOT NULL,
  "item_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "item_quantity" int8 NOT NULL DEFAULT 0,
  "policy_wholesale_price" numeric(10,2) NOT NULL DEFAULT 0,
  "policy_wholesale_group_price" numeric(10,2) NOT NULL DEFAULT 0,
  "policy_wholesale_discountrate" numeric(10,6) NOT NULL DEFAULT 0,
  "policy_wholesale_enable"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."policy_wholesale_id" IS '策略编号';
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."item_id" IS '商品SKU';
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."item_quantity" IS '最大数量';
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."policy_wholesale_price" IS '阶梯价格';
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."policy_wholesale_group_price" IS '团购价格';
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."policy_wholesale_discountrate" IS '折扣率:policy_wholesale_price决定';
COMMENT ON COLUMN "pt_product_pricing_policy_wholesale"."policy_wholesale_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON TABLE "pt_product_pricing_policy_wholesale" IS '价格策略表-阶梯价';

-- ----------------------------
-- Table structure for pt_product_spec
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_spec";
DROP SEQUENCE IF EXISTS pt_product_spec_spec_id_seq;
CREATE SEQUENCE pt_product_spec_spec_id_seq START WITH 1002 INCREMENT BY 1;
CREATE TABLE "pt_product_spec" (
  "spec_id" int8 NOT NULL DEFAULT nextval('pt_product_spec_spec_id_seq'),
  "spec_name" varchar(20) NOT NULL DEFAULT '',
  "spec_remark" varchar(50) NOT NULL DEFAULT '',
  "spec_format" varchar(255) NOT NULL DEFAULT 'text',
  "spec_sort" int4 NOT NULL DEFAULT 50,
  "category_id" int4 NOT NULL DEFAULT 0,
  "spec_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "pt_product_spec"."spec_id" IS '规格编号';
COMMENT ON COLUMN "pt_product_spec"."spec_name" IS '规格名称';
COMMENT ON COLUMN "pt_product_spec"."spec_remark" IS '规格注释';
COMMENT ON COLUMN "pt_product_spec"."spec_format" IS '显示类型(ENUM): text-文字; image-图片';
COMMENT ON COLUMN "pt_product_spec"."spec_sort" IS '排序:越小越靠前';
COMMENT ON COLUMN "pt_product_spec"."category_id" IS '分类编号:只在后台快捷定位中起作用';
COMMENT ON COLUMN "pt_product_spec"."spec_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON TABLE "pt_product_spec" IS '商品规格表';
-- ----------------------------
-- Records of pt_product_spec
-- ----------------------------
BEGIN;
INSERT INTO "pt_product_spec" ("spec_id", "spec_name", "spec_remark", "spec_format", "spec_sort", "category_id", "spec_buildin") VALUES (1001, '颜色', '', 'image', 0, 1001, 'f');
COMMIT;

-- ----------------------------
-- Table structure for pt_product_spec_item
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_spec_item";
CREATE TABLE "pt_product_spec_item" (
  "spec_item_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0,
  "category_id" int8 NOT NULL DEFAULT 0,
  "spec_id" int4 NOT NULL DEFAULT 0,
  "spec_item_name" varchar(255) NOT NULL DEFAULT '',
  "spec_item_sort" int4 NOT NULL DEFAULT 50,
  "spec_item_enable" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "pt_product_spec_item"."spec_item_id" IS '规格值编号';
COMMENT ON COLUMN "pt_product_spec_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_spec_item"."category_id" IS '商品分类编号';
COMMENT ON COLUMN "pt_product_spec_item"."spec_id" IS '规格编号';
COMMENT ON COLUMN "pt_product_spec_item"."spec_item_name" IS '规格值名称';
COMMENT ON COLUMN "pt_product_spec_item"."spec_item_sort" IS '排序:越小越靠前';
COMMENT ON COLUMN "pt_product_spec_item"."spec_item_enable" IS '是否启用(BOOL):0-不显示;1-显示';
COMMENT ON TABLE "pt_product_spec_item" IS '商品规格值表';

-- ----------------------------
-- Table structure for pt_product_state
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_state";
DROP SEQUENCE IF EXISTS pt_product_state_product_state_id_seq;
CREATE SEQUENCE pt_product_state_product_state_id_seq START WITH 1003 INCREMENT BY 1;
CREATE TABLE "pt_product_state" (
  "product_state_id" int8 NOT NULL DEFAULT nextval('pt_product_state_product_state_id_seq'),
  "product_state_name" varchar(50) NOT NULL DEFAULT '',
  "product_state_text_1" varchar(255) NOT NULL DEFAULT '',
  "product_state_text_2" varchar(255) NOT NULL DEFAULT '',
  "product_state_remark" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pt_product_state"."product_state_id" IS '商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售';
COMMENT ON COLUMN "pt_product_state"."product_state_name" IS '产品状态状态';
COMMENT ON COLUMN "pt_product_state"."product_state_text_1" IS '产品状态';
COMMENT ON COLUMN "pt_product_state"."product_state_text_2" IS '产品状态';
COMMENT ON COLUMN "pt_product_state"."product_state_remark" IS '备注';
COMMENT ON TABLE "pt_product_state" IS '产品状态表';
-- ----------------------------
-- Records of pt_product_state
-- ----------------------------
BEGIN;
INSERT INTO "pt_product_state" ("product_state_id", "product_state_name", "product_state_text_1", "product_state_text_2", "product_state_remark") VALUES (1000, 'PRODUCT_ILLEGAL', '违规下架禁售', '违规下架禁售', ''), (1001, 'PRODUCT_NORMAL', '正常', '正常', '//时间控制的上下架状态，由后台守护进程修改上下架状态'), (1002, 'PRODUCT_OFF_THE_SHELF', '下架', '卖家下架、无库存', '');
COMMIT;

-- ----------------------------
-- Table structure for pt_product_tag
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_tag";
CREATE TABLE "pt_product_tag" (
  "product_tag_id" SERIAL8 NOT NULL,
  "product_tag_name" varchar(255) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "create_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "product_tag_sort" int4 NOT NULL DEFAULT 50
)
;
COMMENT ON COLUMN "pt_product_tag"."product_tag_id" IS '标签编号';
COMMENT ON COLUMN "pt_product_tag"."product_tag_name" IS '标签名称';
COMMENT ON COLUMN "pt_product_tag"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_tag"."create_time" IS '创建时间';
COMMENT ON COLUMN "pt_product_tag"."product_tag_sort" IS '排序';
COMMENT ON TABLE "pt_product_tag" IS '商品标签表';

-- ----------------------------
-- Table structure for pt_product_type
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_type";
DROP SEQUENCE IF EXISTS pt_product_type_type_id_seq;
CREATE SEQUENCE pt_product_type_type_id_seq START WITH 1002 INCREMENT BY 1;
CREATE TABLE "pt_product_type" (
  "type_id" int8 NOT NULL DEFAULT nextval('pt_product_type_type_id_seq'),
  "type_name" varchar(20) NOT NULL DEFAULT '',
  "type_remark" varchar(50) NOT NULL DEFAULT '',
  "category_id" int4 NOT NULL DEFAULT 0,
  "spec_ids" varchar(255) NOT NULL DEFAULT '',
  "brand_ids" varchar(255) NOT NULL DEFAULT '',
  "assist_ids" varchar(255) NOT NULL DEFAULT '',
  "type_is_draft" bool NOT NULL DEFAULT true,
  "type_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "pt_product_type"."type_id" IS '编号';
COMMENT ON COLUMN "pt_product_type"."type_name" IS '类型名称';
COMMENT ON COLUMN "pt_product_type"."type_remark" IS '备注';
COMMENT ON COLUMN "pt_product_type"."category_id" IS '分类编号-快捷定位功能';
COMMENT ON COLUMN "pt_product_type"."spec_ids" IS '规格编号(DOT)';
COMMENT ON COLUMN "pt_product_type"."brand_ids" IS '品牌编号(DOT)';
COMMENT ON COLUMN "pt_product_type"."assist_ids" IS '辅助属性(DOT)';
COMMENT ON COLUMN "pt_product_type"."type_is_draft" IS '是否草稿(ENUM):1-草稿;0-发布';
COMMENT ON COLUMN "pt_product_type"."type_buildin" IS '系统内置(BOOL):1-内置; 0-非内置';
COMMENT ON TABLE "pt_product_type" IS '商品类型表';

-- ----------------------------
-- Records of pt_product_type
-- ----------------------------
BEGIN;
INSERT INTO "pt_product_type" ("type_id", "type_name", "type_remark", "category_id", "spec_ids", "brand_ids", "assist_ids", "type_is_draft", "type_buildin") VALUES (1001, '默认通用', '', 1001, '', '', '', 'f', 'f');
COMMIT;

-- ----------------------------
-- Table structure for pt_product_unit
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_unit";
CREATE TABLE "pt_product_unit" (
  "unit_id" SERIAL8 NOT NULL,
  "parent_unit_id" int4 NOT NULL DEFAULT 0,
  "unit_name" varchar(20) NOT NULL DEFAULT '',
  "unit_remark" varchar(50) NOT NULL DEFAULT '',
  "unit_rate" varchar(20) NOT NULL DEFAULT '0',
  "unit_guid" varchar(11) NOT NULL DEFAULT '',
  "unit_is_base" int2 NOT NULL DEFAULT 0,
  "unit_type_id" int4 NOT NULL DEFAULT 0,
  "unit_is_buildin"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_unit"."unit_id" IS '商品计量单位编号';
COMMENT ON COLUMN "pt_product_unit"."parent_unit_id" IS '商品计量单位父编号';
COMMENT ON COLUMN "pt_product_unit"."unit_name" IS '商品计量单位名称';
COMMENT ON COLUMN "pt_product_unit"."unit_remark" IS '商品计量单位注释';
COMMENT ON COLUMN "pt_product_unit"."unit_rate" IS '换算关系';
COMMENT ON COLUMN "pt_product_unit"."unit_guid" IS 'gu编号';
COMMENT ON COLUMN "pt_product_unit"."unit_is_base" IS '基本单位';
COMMENT ON COLUMN "pt_product_unit"."unit_type_id" IS '商品计量单位分类编号';
COMMENT ON COLUMN "pt_product_unit"."unit_is_buildin" IS '系统内置(ENUM):0-非内置; 1-系统内置 | 重量和长度单位，系统内置';
COMMENT ON TABLE "pt_product_unit" IS '商品计量单位表-提供修改新增类别功能 - 530';

-- ----------------------------
-- Table structure for pt_product_unit_type
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_unit_type";
CREATE TABLE "pt_product_unit_type" (
  "unit_type_id" SERIAL8 NOT NULL,
  "parent_unit_type_id" int4 NOT NULL DEFAULT 0,
  "unit_type_name" varchar(255) NOT NULL DEFAULT '',
  "unit_type_remark" varchar(50) NOT NULL DEFAULT '',
  "unit_type_is_buildin"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "pt_product_unit_type"."unit_type_id" IS '商品计量单位分类编号';
COMMENT ON COLUMN "pt_product_unit_type"."parent_unit_type_id" IS '商品计量单位分类父编号';
COMMENT ON COLUMN "pt_product_unit_type"."unit_type_name" IS '商品计量单位分类名称';
COMMENT ON COLUMN "pt_product_unit_type"."unit_type_remark" IS '商品计量单位分类注释';
COMMENT ON COLUMN "pt_product_unit_type"."unit_type_is_buildin" IS '系统内置(ENUM):0-非内置; 1-系统内置 | 重量和长度单位，系统内置';
COMMENT ON TABLE "pt_product_unit_type" IS '商品计量单位类别表';

-- ----------------------------
-- Table structure for pt_product_valid_period
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_valid_period";
CREATE TABLE "pt_product_valid_period" (
  "product_id" int8 NOT NULL DEFAULT 0,
  "product_valid_period" int4 NOT NULL DEFAULT 0,
  "product_validity_start" numeric(20,0) NOT NULL DEFAULT 0,
  "product_validity_end" numeric(20,0) NOT NULL DEFAULT 0,
  "product_validity_duration" int8 NOT NULL DEFAULT 0,
  "product_valid_type" int4 NOT NULL DEFAULT 1001,
  "product_service_date_flag" bool NOT NULL DEFAULT false,
  "product_service_contactor_flag" bool NOT NULL DEFAULT false,
  "product_valid_refund_flag" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "pt_product_valid_period"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_valid_period"."product_valid_period" IS '有效期:1001-长期有效;1002-自定义有效期;1003-购买起有效时长年单位';
COMMENT ON COLUMN "pt_product_valid_period"."product_validity_start" IS '开始时间';
COMMENT ON COLUMN "pt_product_valid_period"."product_validity_end" IS '失效时间';
COMMENT ON COLUMN "pt_product_valid_period"."product_validity_duration" IS '有效时长单位为天';
COMMENT ON COLUMN "pt_product_valid_period"."product_valid_type" IS '服务类型(ENUM):1001-到店服务;1002-上门服务';
COMMENT ON COLUMN "pt_product_valid_period"."product_service_date_flag" IS '填写预约日期(BOOL):0-否;1-是';
COMMENT ON COLUMN "pt_product_valid_period"."product_service_contactor_flag" IS '填写联系人(BOOL):0-否;1-是';
COMMENT ON COLUMN "pt_product_valid_period"."product_valid_refund_flag" IS '支持过期退款(BOOL):0-否;1-是';
COMMENT ON TABLE "pt_product_valid_period" IS '虚拟商品信息表';

-- ----------------------------
-- Table structure for pt_product_verify
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_verify";
DROP SEQUENCE IF EXISTS pt_product_verify_product_verify_id_seq;
CREATE SEQUENCE pt_product_verify_product_verify_id_seq START WITH 3003 INCREMENT BY 1;
CREATE TABLE "pt_product_verify" (
  "product_verify_id" int8 NOT NULL DEFAULT nextval('pt_product_verify_product_verify_id_seq'),
  "product_verify_name" varchar(50) NOT NULL DEFAULT '',
  "product_verify_text_1" varchar(255) NOT NULL DEFAULT '',
  "product_verify_text_2" varchar(255) NOT NULL DEFAULT '',
  "product_verify_remark" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "pt_product_verify"."product_verify_id" IS '审核状态编号';
COMMENT ON COLUMN "pt_product_verify"."product_verify_name" IS '审核状态状态';
COMMENT ON COLUMN "pt_product_verify"."product_verify_text_1" IS '审核状态';
COMMENT ON COLUMN "pt_product_verify"."product_verify_text_2" IS '审核状态';
COMMENT ON COLUMN "pt_product_verify"."product_verify_remark" IS '备注';
COMMENT ON TABLE "pt_product_verify" IS '产品审核信息表';
-- ----------------------------
-- Records of pt_product_verify
-- ----------------------------
BEGIN;
INSERT INTO "pt_product_verify" ("product_verify_id", "product_verify_name", "product_verify_text_1", "product_verify_text_2", "product_verify_remark") VALUES (3000, 'PRODUCT_VERIFY_REFUSED', '审核未通过', '审核未通过', ''), (3001, 'PRODUCT_VERIFY_PASSED', '审核通过', '审核通过', '//审核通过'), (3002, 'PRODUCT_VERIFY_WAITING', '审核中', '审核中', '');
COMMIT;

-- ----------------------------
-- Table structure for shop_store_analytics
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_analytics";
CREATE TABLE "shop_store_analytics" (
  "store_id" int8 NOT NULL DEFAULT 0,
  "store_click_num" int8 NOT NULL DEFAULT 0,
  "store_favorite_num" int8 NOT NULL DEFAULT 0,
  "store_product_new_num" int8 NOT NULL DEFAULT 0,
  "store_product_num" int8 NOT NULL DEFAULT 0,
  "store_product_normal_num" int8 NOT NULL DEFAULT 0,
  "store_sales_num" int8 NOT NULL DEFAULT 0,
  "store_evaluation_num" int8 NOT NULL DEFAULT 0,
  "store_evaluation_rate" numeric(10,2) NOT NULL DEFAULT 0,
  "store_desccredit" numeric(10,2) NOT NULL DEFAULT 0,
  "store_servicecredit" numeric(10,2) NOT NULL DEFAULT 0,
  "store_deliverycredit" numeric(10,2) NOT NULL DEFAULT 0,
  "store_trade_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_store_analytics"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_analytics"."store_click_num" IS '店铺访问量';
COMMENT ON COLUMN "shop_store_analytics"."store_favorite_num" IS '收藏数量';
COMMENT ON COLUMN "shop_store_analytics"."store_product_new_num" IS '最新商品';
COMMENT ON COLUMN "shop_store_analytics"."store_product_num" IS '产品数量';
COMMENT ON COLUMN "shop_store_analytics"."store_product_normal_num" IS '在售数量';
COMMENT ON COLUMN "shop_store_analytics"."store_sales_num" IS '店铺销量';
COMMENT ON COLUMN "shop_store_analytics"."store_evaluation_num" IS '评价次数';
COMMENT ON COLUMN "shop_store_analytics"."store_evaluation_rate" IS '好评率:store_servicecredit/store_evaluation_num/5,使用综合选项服务评价';
COMMENT ON COLUMN "shop_store_analytics"."store_desccredit" IS '描述相符';
COMMENT ON COLUMN "shop_store_analytics"."store_servicecredit" IS '服务评价';
COMMENT ON COLUMN "shop_store_analytics"."store_deliverycredit" IS '物流评价';
COMMENT ON COLUMN "shop_store_analytics"."store_trade_amount" IS '店铺成交总营业额:确认收货';
COMMENT ON COLUMN "shop_store_analytics"."version" IS '版本';
COMMENT ON TABLE "shop_store_analytics" IS '店铺统计表';

-- ----------------------------
-- Table structure for shop_store_base
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_base";
DROP SEQUENCE IF EXISTS shop_store_base_store_id_seq;
CREATE SEQUENCE shop_store_base_store_id_seq START WITH 1001 INCREMENT BY 1;
CREATE TABLE "shop_store_base" (
  "store_id" int8 NOT NULL DEFAULT nextval('shop_store_base_store_id_seq'),
  "store_name" varchar(50) NOT NULL DEFAULT '',
  "store_grade_id" int8 NOT NULL DEFAULT 0,
  "store_logo" varchar(255) NOT NULL DEFAULT '',
  "store_is_selfsupport" bool NOT NULL DEFAULT false,
  "store_type" int2 NOT NULL DEFAULT 1,
  "store_is_open" bool NOT NULL DEFAULT false,
  "store_category_id" int8 NOT NULL DEFAULT 0,
  "store_latitude" float8 NOT NULL DEFAULT 0,
  "store_longitude" float8 NOT NULL DEFAULT 0,
  "store_deliver_district_id" int4[] NOT NULL DEFAULT '{}',
  "store_circle" varchar(50) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_store_base"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_base"."store_name" IS '店铺名称';
COMMENT ON COLUMN "shop_store_base"."store_grade_id" IS '店铺等级';
COMMENT ON COLUMN "shop_store_base"."store_logo" IS '店铺logo';
COMMENT ON COLUMN "shop_store_base"."store_latitude" IS '纬度';
COMMENT ON COLUMN "shop_store_base"."store_longitude" IS '经度';
COMMENT ON COLUMN "shop_store_base"."store_deliver_district_id" IS '配送区域(DOT)';
COMMENT ON COLUMN "shop_store_base"."store_is_selfsupport" IS '是否自营(ENUM): 1-自营;0-非自营';
COMMENT ON COLUMN "shop_store_base"."store_type" IS '店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺';
COMMENT ON COLUMN "shop_store_base"."store_is_open" IS '店铺状态(BOOL):0-关闭;  1-运营中';
COMMENT ON COLUMN "shop_store_base"."store_category_id" IS '店铺分类编号';
COMMENT ON COLUMN "shop_store_base"."store_circle" IS '所属商圈(DOT)';
COMMENT ON TABLE "shop_store_base" IS '店铺基础信息表';
-- ----------------------------
-- Primary Key structure for table shop_store_base
-- ----------------------------
ALTER TABLE "shop_store_base" ADD CONSTRAINT "shop_store_base_pkey" PRIMARY KEY ("store_id");
-- ----------------------------
-- Table structure for shop_store_info
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_info";
CREATE TABLE "shop_store_info" (
  "store_id" int8 NOT NULL DEFAULT 0,
  "store_slogan" varchar(255) NOT NULL DEFAULT '',
  "store_banner" varchar(255) NOT NULL DEFAULT '',
  "store_tel" varchar(12) NOT NULL DEFAULT '',
  "store_free_shipping" int8 NOT NULL DEFAULT 0,
  "store_template" varchar(20) NOT NULL DEFAULT 'shop1',
  "store_state_id" int4 NOT NULL DEFAULT 3220,
  "store_payment_state" int2 NOT NULL DEFAULT 0,
  "store_start_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "store_end_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "store_close_reason" varchar(255) NOT NULL DEFAULT '',
  "store_notice" varchar(255) NOT NULL DEFAULT '',
  "store_opening_hours" varchar(255) NOT NULL DEFAULT '',
  "store_close_hours" varchar(255) NOT NULL DEFAULT '',
  "store_province_id" int8 NOT NULL DEFAULT 0,
  "store_province" varchar(50) NOT NULL DEFAULT '',
  "store_city_id" int8 NOT NULL DEFAULT 0,
  "store_city" varchar(50) NOT NULL DEFAULT '',
  "store_county_id" int8 NOT NULL DEFAULT 0,
  "store_county" varchar(50) NOT NULL DEFAULT '',
  "store_address" varchar(50) NOT NULL DEFAULT '',
  "company_contacter" varchar(50) NOT NULL DEFAULT '',
  "company_phone" varchar(50) NOT NULL DEFAULT '',
  "company_intl" varchar(20) NOT NULL DEFAULT '',
  "company_legal_person" varchar(50) NOT NULL DEFAULT '',
  "company_idcard" varchar(50) NOT NULL DEFAULT '',
  "company_doorhead_photo" varchar(255) NOT NULL DEFAULT '',
  "company_business_license" varchar(255) NOT NULL DEFAULT '',
  "company_nature" varchar(50) NOT NULL DEFAULT '',
  "company_type" varchar(50) NOT NULL DEFAULT '',
  "company_exp_info" json NOT NULL DEFAULT '{}',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_store_info"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_info"."store_slogan" IS '店铺口号';
COMMENT ON COLUMN "shop_store_info"."store_banner" IS '店铺banner';
COMMENT ON COLUMN "shop_store_info"."store_tel" IS '卖家电话';
COMMENT ON COLUMN "shop_store_info"."store_free_shipping" IS '免运费额度';
COMMENT ON COLUMN "shop_store_info"."store_template" IS '店铺绑定模板';
COMMENT ON COLUMN "shop_store_info"."store_state_id" IS '店铺资料信息状态(ENUM):3210-待完善资料;   3220-等待审核 ;  3230-资料审核没有通过;     3240-资料审核通过';
COMMENT ON COLUMN "shop_store_info"."store_payment_state" IS '付款状态(ENUM):0-未付款;   1-已付款待审核;   2-审核通过  ';
COMMENT ON COLUMN "shop_store_info"."store_start_time" IS '本次开始时间';
COMMENT ON COLUMN "shop_store_info"."store_end_time" IS '有效期截止时间';
COMMENT ON COLUMN "shop_store_info"."store_close_reason" IS '关闭原因';
COMMENT ON COLUMN "shop_store_info"."store_notice" IS '购买须知';
COMMENT ON COLUMN "shop_store_info"."store_opening_hours" IS '营业时间';
COMMENT ON COLUMN "shop_store_info"."store_close_hours" IS '打烊时间';
COMMENT ON COLUMN "shop_store_info"."store_province_id" IS '省份';
COMMENT ON COLUMN "shop_store_info"."store_province" IS '省份';
COMMENT ON COLUMN "shop_store_info"."store_city_id" IS '市';
COMMENT ON COLUMN "shop_store_info"."store_city" IS '市';
COMMENT ON COLUMN "shop_store_info"."store_county_id" IS '县区';
COMMENT ON COLUMN "shop_store_info"."store_county" IS '县区';
COMMENT ON COLUMN "shop_store_info"."store_address" IS '店铺详细地址';
COMMENT ON COLUMN "shop_store_info"."company_contacter" IS '联系人';
COMMENT ON COLUMN "shop_store_info"."company_phone" IS '店铺电话';
COMMENT ON COLUMN "shop_store_info"."company_intl" IS '电话国家码';
COMMENT ON COLUMN "shop_store_info"."company_legal_person" IS '公司法人';
COMMENT ON COLUMN "shop_store_info"."company_idcard" IS '公司法人省份证';
COMMENT ON COLUMN "shop_store_info"."company_doorhead_photo" IS '门头照';
COMMENT ON COLUMN "shop_store_info"."company_business_license" IS '营业执照';
COMMENT ON COLUMN "shop_store_info"."company_nature" IS '公司性质:1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他';
COMMENT ON COLUMN "shop_store_info"."company_type" IS '供应商公司类型: 10 企业商户;20 小微商户';
COMMENT ON COLUMN "shop_store_info"."company_exp_info" IS '扩展信息';
COMMENT ON TABLE "shop_store_info" IS '店铺表-用户可以多店铺-需要分表';

-- ----------------------------
-- Primary Key structure for table shop_store_info
-- ----------------------------
ALTER TABLE "shop_store_info" ADD CONSTRAINT "shop_store_info_pkey" PRIMARY KEY ("store_id");


-- ----------------------------
-- Table structure for shop_store_group
-- ----------------------------
DROP TABLE IF EXISTS "public"."shop_store_group";
CREATE TABLE "public"."shop_store_group" (
  "store_group_id" SERIAL8 NOT NULL,
  "store_group_name" varchar(50) NOT NULL,
  "p_group_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."shop_store_group"."store_group_id" IS '集团组织编码';
COMMENT ON COLUMN "public"."shop_store_group"."store_group_name" IS '集团组织名称';
COMMENT ON COLUMN "public"."shop_store_group"."p_group_id" IS '集团组织父编码';
COMMENT ON COLUMN "public"."shop_store_group"."store_id" IS '店铺编号';
COMMENT ON COLUMN "public"."shop_store_group"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."shop_store_group"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."shop_store_group" IS '集团组织架构表';

-- ----------------------------
-- Primary Key structure for table account_user_role_company
-- ----------------------------
ALTER TABLE "public"."shop_store_group" ADD CONSTRAINT "shop_store_group_pkey" PRIMARY KEY ("store_group_id");

-- ----------------------------
-- Table structure for shop_store_company
-- ----------------------------
DROP TABLE IF EXISTS "public"."shop_store_company";
CREATE TABLE "public"."shop_store_company" (
  "company_assoc_id" SERIAL8 NOT NULL,
  "company_store_id" int8 NOT NULL,
  "store_group_id" int8 NOT NULL,
  "store_id" int8 NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."shop_store_company"."store_group_id" IS '店铺归属集团编码';
COMMENT ON COLUMN "public"."shop_store_company"."company_store_id" IS '集团编码';
COMMENT ON COLUMN "public"."shop_store_company"."store_group_id" IS '集团组织编码';
COMMENT ON COLUMN "public"."shop_store_company"."store_id" IS '店铺编号';
COMMENT ON COLUMN "public"."shop_store_company"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."shop_store_company"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."shop_store_company" IS '店铺归属集团表';

-- ----------------------------
-- Primary Key structure for table account_user_role_company
-- ----------------------------
ALTER TABLE "public"."shop_store_company" ADD CONSTRAINT "shop_store_company_pkey" PRIMARY KEY ("company_assoc_id");

-- ----------------------------
-- Table structure for shop_store_category
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_category";
CREATE TABLE "shop_store_category" (
  "store_category_id" SERIAL8 NOT NULL,
  "store_category_name" varchar(50) NOT NULL DEFAULT '',
  "store_category_deposit" numeric(10,2) NOT NULL DEFAULT 0,
  "store_category_parent_id" int4 NOT NULL DEFAULT 0,
  "store_category_sort" int2 NOT NULL DEFAULT 50,
  "store_category_image" varchar(255) NOT NULL DEFAULT '',
  "store_category_is_enable" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "shop_store_category"."store_category_id" IS '店铺分类编号';
COMMENT ON COLUMN "shop_store_category"."store_category_name" IS '店铺分类名称';
COMMENT ON COLUMN "shop_store_category"."store_category_deposit" IS '保证金数额(元)';
COMMENT ON COLUMN "shop_store_category"."store_category_parent_id" IS '店铺分类父编号';
COMMENT ON COLUMN "shop_store_category"."store_category_sort" IS '排序';
COMMENT ON COLUMN "shop_store_category"."store_category_image" IS '分类图片';
COMMENT ON COLUMN "shop_store_category"."store_category_is_enable" IS '是否启用(BOOL):0-不显示;1-显示';
COMMENT ON TABLE "shop_store_category" IS '市场分类表';

-- ----------------------------
-- Table structure for account_user_role_company
-- ----------------------------
DROP TABLE IF EXISTS "public"."shop_store_role";
DROP SEQUENCE IF EXISTS shop_store_role_seq;
CREATE SEQUENCE shop_store_role_seq START WITH 2000 INCREMENT BY 1;
CREATE TABLE "public"."shop_store_role" (
  "role_id" int8 NOT NULL DEFAULT nextval('shop_store_role_seq'),
  "role_name" varchar(50) NOT NULL,
  "role_key" varchar(50) NOT NULL,
  "store_id" int8 NOT NULL,
  "resource" json NOT NULL DEFAULT '{}',
  "buildin" bool NOT NULL DEFAULT false,
  "role_sort" int2 NOT NULL DEFAULT 10,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."shop_store_role"."role_id" IS '角色';
COMMENT ON COLUMN "public"."shop_store_role"."role_name" IS '用户';
COMMENT ON COLUMN "public"."shop_store_role"."role_key" IS '用户key';
COMMENT ON COLUMN "public"."shop_store_role"."store_id" IS '店铺编号';
COMMENT ON COLUMN "public"."shop_store_role"."resource" IS '角色资源';
COMMENT ON COLUMN "public"."shop_store_role"."buildin" IS '是否内置';
COMMENT ON COLUMN "public"."shop_store_role"."role_sort" IS '排序字段';
COMMENT ON COLUMN "public"."shop_store_role"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."shop_store_role"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."shop_store_role" IS '店铺角色表';

-- ----------------------------
-- Primary Key structure for table account_user_role_company
-- ----------------------------
ALTER TABLE "public"."shop_store_role" ADD CONSTRAINT "shop_store_role_pkey" PRIMARY KEY ("role_id");


-- ----------------------------
-- Table structure for account_user_role_company
-- ----------------------------
DROP TABLE IF EXISTS "public"."account_user_role_company";
CREATE TABLE "public"."account_user_role_company" (
  "id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "store_group_id" int8 NOT NULL DEFAULT 0,
  "user_id" int4 NOT NULL,
  "role_id" int4 NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."account_user_role_company"."store_id" IS '店铺编号';
COMMENT ON COLUMN "public"."account_user_role_company"."store_group_id" IS '集团组织价';
COMMENT ON COLUMN "public"."account_user_role_company"."user_id" IS '用户';
COMMENT ON COLUMN "public"."account_user_role_company"."role_id" IS '角色';
COMMENT ON COLUMN "public"."account_user_role_company"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."account_user_role_company"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."account_user_role_company" IS '用户角色企业关联表';

-- ----------------------------
-- Indexes structure for table account_user_role_company
-- ----------------------------
CREATE UNIQUE INDEX "account_user_role_company_company_id_user_id_role_id_idx" ON "public"."account_user_role_company" USING btree (
    "store_id" "pg_catalog"."int8_ops" ASC NULLS LAST,
    "user_id" "pg_catalog"."int4_ops" ASC NULLS LAST,
    "role_id" "pg_catalog"."int4_ops" ASC NULLS LAST
    );

-- ----------------------------
-- Primary Key structure for table account_user_role_company
-- ----------------------------
ALTER TABLE "public"."account_user_role_company" ADD CONSTRAINT "account_user_role_company_pkey" PRIMARY KEY ("id");

-- ----------------------------
-- Table structure for shop_store_employee
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_employee";
CREATE TABLE "shop_store_employee" (
  "employee_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,  
  "user_id" int8 NOT NULL,
  "store_group_id" int8 NOT NULL,
  "employee_no" varchar(100) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_store_employee"."employee_id" IS '卖家编号';
COMMENT ON COLUMN "shop_store_employee"."store_id" IS '店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺';
COMMENT ON COLUMN "shop_store_employee"."user_id" IS '员工编号';
COMMENT ON COLUMN "shop_store_employee"."store_group_id" IS '集团组织编码';
COMMENT ON COLUMN "shop_store_employee"."employee_no" IS '员工编码';
COMMENT ON TABLE "shop_store_employee" IS '店铺员工表';
-- ----------------------------
-- Indexes structure for table shop_store_employee
-- ----------------------------

CREATE UNIQUE INDEX "store_employee_user_id" ON "shop_store_employee" USING btree (
  "user_id" ASC NULLS LAST,
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_store_employee
-- ----------------------------
ALTER TABLE "shop_store_employee" ADD CONSTRAINT "shop_store_employee_pkey" PRIMARY KEY ("employee_id");


-- ----------------------------
-- Table structure for shop_store_share_code
-- ----------------------------
DROP TABLE IF EXISTS "public"."shop_store_share_code";
CREATE TABLE "public"."shop_store_share_code" (
  "share_code_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "user_id" int8 NOT NULL,
  "code" varchar(100) NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."shop_store_share_code"."share_code_id" IS '店铺分享链接编码';
COMMENT ON COLUMN "public"."shop_store_share_code"."store_id" IS '店铺编号';
COMMENT ON COLUMN "public"."shop_store_share_code"."user_id" IS '用户编号';
COMMENT ON COLUMN "public"."shop_store_share_code"."code" IS '分享码';
COMMENT ON COLUMN "public"."shop_store_share_code"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."shop_store_share_code"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."shop_store_share_code" IS '供应商分享码';

-- ----------------------------
-- Primary Key structure for table shop_store_share_code
-- ----------------------------
ALTER TABLE "public"."shop_store_share_code" ADD CONSTRAINT "shop_store_share_code_pkey" PRIMARY KEY ("share_code_id");


-- ----------------------------
-- Table structure for shop_store_share_record
-- ----------------------------
DROP TABLE IF EXISTS "public"."shop_store_share_record";
CREATE TABLE "public"."shop_store_share_record" (
  "share_record_id" SERIAL8 NOT NULL,
  "code" varchar(100) NOT NULL,
  "store_id" int8 NOT NULL,
  "user_id" int8 NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."shop_store_share_record"."share_record_id" IS '店铺分享编码';
COMMENT ON COLUMN "public"."shop_store_share_record"."store_id" IS '店铺编号';
COMMENT ON COLUMN "public"."shop_store_share_record"."user_id" IS '用户编号';
COMMENT ON COLUMN "public"."shop_store_share_record"."code" IS '分享码';
COMMENT ON COLUMN "public"."shop_store_share_record"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."shop_store_share_record"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."shop_store_share_record" IS '供应商分享访问记录';

-- ----------------------------
-- Primary Key structure for table shop_store_share_record
-- ----------------------------
ALTER TABLE "public"."shop_store_share_record" ADD CONSTRAINT "shop_store_share_record_pkey" PRIMARY KEY ("share_record_id");

-- ----------------------------
-- Table structure for shop_store_customer
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_customer";
CREATE TABLE "shop_store_customer" (
    "customer_id" SERIAL8 NOT NULL,
    "customer_store_id" int8 NOT NULL,
    "store_id" int8 NOT NULL,
    "customer_source" varchar(30) NOT NULL,
    "share_code" varchar(100) NOT NULL DEFAULT '',
    "share_user_id" int8 NOT NULL DEFAULT 0,
    "created_user_id" int8 NOT NULL DEFAULT 0,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("customer_id")
)
;
COMMENT ON COLUMN "shop_store_customer"."customer_id" IS '客户编号';
COMMENT ON COLUMN "shop_store_customer"."customer_store_id" IS '用户店铺编号';
COMMENT ON COLUMN "shop_store_customer"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_customer"."customer_source" IS '客户来源：ShareCode 分享码；Create 创建;GroupEffect 集团关联';
COMMENT ON COLUMN "shop_store_customer"."created_user_id" IS '客户创建者';
COMMENT ON COLUMN "shop_store_customer"."share_code" IS '分享码';
COMMENT ON COLUMN "shop_store_customer"."share_user_id" IS '用户编号';
COMMENT ON COLUMN "shop_store_customer"."created_at" IS '创建时间';
COMMENT ON COLUMN "shop_store_customer"."updated_at" IS '跟新时间';
COMMENT ON TABLE "shop_store_customer" IS '供应商店铺客户关系表';

-- ----------------------------
-- Table structure for shop_store_express_logistics
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_express_logistics";
CREATE TABLE "shop_store_express_logistics" (
  "logistics_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "logistics_name" varchar(30) NOT NULL DEFAULT '',
  "logistics_pinyin" varchar(30) NOT NULL DEFAULT '',
  "logistics_number" int8 NOT NULL DEFAULT 0,
  "logistics_state" bool NOT NULL DEFAULT false,
  "express_id" int4 NOT NULL DEFAULT 0,
  "express_name" varchar(30) NOT NULL DEFAULT '',
  "logistics_is_default" bool NOT NULL DEFAULT false,
  "logistics_intl" varchar(6) NOT NULL DEFAULT '+86',
  "logistics_mobile" varchar(20) NOT NULL DEFAULT '',
  "logistics_contacter" varchar(100) NOT NULL DEFAULT '',
  "logistics_address" varchar(100) NOT NULL DEFAULT '',
  "logistics_fee" text NOT NULL DEFAULT '',
  "logistics_is_enable" bool NOT NULL DEFAULT true,
  "create_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_id" IS '物流编号';
COMMENT ON COLUMN "shop_store_express_logistics"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_express_logistics"."chain_id" IS '门店编号';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_name" IS '物流名称';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_pinyin" IS '物流拼音';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_number" IS '公司编号';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_state" IS '面单状态(BOOL):1-启用;0-禁用';
COMMENT ON COLUMN "shop_store_express_logistics"."express_id" IS '快递编号';
COMMENT ON COLUMN "shop_store_express_logistics"."express_name" IS '快递名称';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_is_default" IS '是否为默认(BOOL):1-默认;0-非默认';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_intl" IS '国家编码';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_mobile" IS '联系手机';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_contacter" IS '联系人';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_address" IS '联系地址';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_fee" IS '物流运费';
COMMENT ON COLUMN "shop_store_express_logistics"."logistics_is_enable" IS '是否启用(BOOL):1-启用;0-禁用';
COMMENT ON COLUMN "shop_store_express_logistics"."create_time" IS '创建时间';
COMMENT ON TABLE "shop_store_express_logistics" IS '物流 = shop_store_express';


-- ----------------------------
-- Table structure for shop_store_invoice
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_invoice";
CREATE TABLE "shop_store_invoice" (
  "invoice_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "invoice_title" varchar(50) NOT NULL DEFAULT '',
  "invoice_company_code" varchar(100) NOT NULL DEFAULT '',
  "invoice_content" varchar(50) NOT NULL DEFAULT '',
  "invoice_is_company" bool NOT NULL DEFAULT true,
  "invoice_is_electronic" bool NOT NULL DEFAULT true,
  "invoice_type" int4 NOT NULL DEFAULT 0,
  "invoice_address" varchar(255) NOT NULL DEFAULT '',
  "invoice_phone" varchar(255) NOT NULL DEFAULT '',
  "invoice_bankname" varchar(255) NOT NULL DEFAULT '',
  "invoice_bankaccount" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_mobile" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_email" varchar(255) NOT NULL DEFAULT '',
  "invoice_is_default" int2 NOT NULL DEFAULT 0,
  "invoice_contact_name" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_area" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_address" varchar(255) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_store_invoice"."invoice_id" IS '发票编号';
COMMENT ON COLUMN "shop_store_invoice"."user_id" IS '创建者';
COMMENT ON COLUMN "shop_store_invoice"."store_id" IS '所属店铺';
COMMENT ON COLUMN "shop_store_invoice"."invoice_title" IS '发票抬头';
COMMENT ON COLUMN "shop_store_invoice"."invoice_company_code" IS '纳税人识别号';
COMMENT ON COLUMN "shop_store_invoice"."invoice_content" IS '发票内容';
COMMENT ON COLUMN "shop_store_invoice"."invoice_is_company" IS '公司开票(BOOL):0-个人;1-公司';
COMMENT ON COLUMN "shop_store_invoice"."invoice_is_electronic" IS '电子发票(ENUM):0-纸质发票;1-电子发票';
COMMENT ON COLUMN "shop_store_invoice"."invoice_type" IS '发票类型(ENUM):1-普通发票;2-增值税专用发票';
COMMENT ON COLUMN "shop_store_invoice"."created_at" IS '添加时间';
COMMENT ON COLUMN "shop_store_invoice"."updated_at" IS '更新时间';
COMMENT ON COLUMN "shop_store_invoice"."invoice_address" IS '单位地址';
COMMENT ON COLUMN "shop_store_invoice"."invoice_phone" IS '单位电话';
COMMENT ON COLUMN "shop_store_invoice"."invoice_bankname" IS '开户银行';
COMMENT ON COLUMN "shop_store_invoice"."invoice_bankaccount" IS '银行账号';
COMMENT ON COLUMN "shop_store_invoice"."invoice_contact_mobile" IS '收票人手机';
COMMENT ON COLUMN "shop_store_invoice"."invoice_contact_email" IS '收票人邮箱';
COMMENT ON COLUMN "shop_store_invoice"."invoice_is_default" IS '是否默认';
COMMENT ON COLUMN "shop_store_invoice"."invoice_contact_name" IS '收票人';
COMMENT ON COLUMN "shop_store_invoice"."invoice_contact_area" IS '收票人地区';
COMMENT ON COLUMN "shop_store_invoice"."invoice_contact_address" IS '收票详细地址';
COMMENT ON TABLE "shop_store_invoice" IS '店铺发票管理表';


-- ----------------------------
-- Indexes structure for table shop_store_invoice
-- ----------------------------
CREATE INDEX "shop_store_invoice_store_id" ON "shop_store_invoice" USING btree (
    "store_id" ASC NULLS LAST
    );

-- ----------------------------
-- Primary Key structure for table shop_store_invoice
-- ----------------------------
ALTER TABLE "shop_store_invoice" ADD CONSTRAINT "shop_store_invoice_pkey" PRIMARY KEY ("invoice_id");

-- ----------------------------
-- Table structure for shop_store_grade
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_grade";
CREATE TABLE "shop_store_grade" (
  "store_grade_id" SERIAL8 NOT NULL,
  "store_grade_name" varchar(50) NOT NULL DEFAULT '',
  "store_grade_fee" numeric(6,2) NOT NULL DEFAULT 0,
  "store_grade_desc" varchar(255) NOT NULL DEFAULT '',
  "store_grade_product_limit" int4 NOT NULL DEFAULT 0,
  "store_grade_album_limit" int4 NOT NULL DEFAULT 0,
  "store_grade_template" varchar(50) NOT NULL DEFAULT '',
  "store_grade_function_id" varchar(50) NOT NULL DEFAULT '',
  "store_grade_sort" int4 NOT NULL DEFAULT 50
)
;
COMMENT ON COLUMN "shop_store_grade"."store_grade_id" IS '店铺等级编号';
COMMENT ON COLUMN "shop_store_grade"."store_grade_fee" IS '收费标准-收费标准，单：元/年，必须为数字，在会员开通或升级店铺时将显示在前台';
COMMENT ON COLUMN "shop_store_grade"."store_grade_desc" IS '申请说明';
COMMENT ON COLUMN "shop_store_grade"."store_grade_product_limit" IS '可发布商品数 0:无限制';
COMMENT ON COLUMN "shop_store_grade"."store_grade_album_limit" IS '可上传图片数';
COMMENT ON COLUMN "shop_store_grade"."store_grade_template" IS '店铺可选模板';
COMMENT ON COLUMN "shop_store_grade"."store_grade_function_id" IS '可用附加功能-function_editor_multimedia';
COMMENT ON COLUMN "shop_store_grade"."store_grade_sort" IS '级别-数值越大表明级别越高';
COMMENT ON TABLE "shop_store_grade" IS '店铺等级表';


-- ----------------------------
-- Table structure for shop_store_shipping_address
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_shipping_address";
CREATE TABLE "shop_store_shipping_address" (
  "ss_id" SERIAL8 NOT NULL,
  "store_id"int8 NOT NULL DEFAULT 0,
  "ss_type" int2 NOT NULL DEFAULT 1,
  "ss_name" varchar(100) NOT NULL DEFAULT '',
  "ss_intl" varchar(6) NOT NULL DEFAULT '+86',
  "ss_mobile" varchar(20) NOT NULL DEFAULT '',
  "ss_telephone" varchar(30) NOT NULL DEFAULT '',
  "ss_contacter" varchar(20) NOT NULL DEFAULT '',
  "ss_postalcode" varchar(30) NOT NULL DEFAULT '',
  "ss_province_id" int8 NOT NULL DEFAULT 0,
  "ss_province" varchar(50) NOT NULL DEFAULT '',
  "ss_city_id" int8 NOT NULL DEFAULT 0,
  "ss_city" varchar(50) NOT NULL DEFAULT '',
  "ss_county_id" int8 NOT NULL DEFAULT 0,
  "ss_county" varchar(50) NOT NULL DEFAULT '',
  "ss_address" varchar(255) NOT NULL DEFAULT '',
  "ss_tag_name" varchar(50) NOT NULL DEFAULT '',
  "ss_longitude" float8 NOT NULL DEFAULT 0,
  "ss_latitude" float8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "ss_is_default" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "shop_store_shipping_address"."ss_id" IS '地址编号';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_name" IS '联系人';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_intl" IS '国家编码';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_mobile" IS '手机号码';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_telephone" IS '联系电话';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_contacter" IS '联系人(未启用)';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_postalcode" IS '邮编';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_province_id" IS '省编号';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_province" IS '省份';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_city_id" IS '市编号';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_city" IS '市';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_county_id" IS '县';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_county" IS '县区';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_address" IS '详细地址:不必重复填写地区';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_tag_name" IS '地址标签(ENUM):1001-家里;1002-公司';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_longitude" IS '经度';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_latitude" IS '纬读';
COMMENT ON COLUMN "shop_store_shipping_address"."created_at" IS '添加时间';
COMMENT ON COLUMN "shop_store_shipping_address"."updated_at" IS '更新时间';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_is_default" IS '默认地址(ENUM):0-否;1-是';
COMMENT ON COLUMN "shop_store_shipping_address"."store_id" IS '所属店铺';
COMMENT ON COLUMN "shop_store_shipping_address"."ss_type" IS '地址类型(ENUM):2-发货地址;1-收获地址';
COMMENT ON TABLE "shop_store_shipping_address" IS '发货地址表';

-- ----------------------------
-- Table structure for shop_store_transport_item
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_transport_item";
CREATE TABLE "shop_store_transport_item" (
  "transport_item_id" SERIAL8 NOT NULL,
  "transport_type_id" int4 NOT NULL DEFAULT 0,
  "transport_item_default_num" int4 NOT NULL DEFAULT 0,
  "transport_item_default_price" numeric(6,2) NOT NULL DEFAULT 0,
  "transport_item_add_num" int4 NOT NULL DEFAULT 1,
  "transport_item_add_price" numeric(6,2) NOT NULL DEFAULT 0,
  "transport_item_city_ids" varchar(6000) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "shop_store_transport_item"."transport_item_id" IS '编号';
COMMENT ON COLUMN "shop_store_transport_item"."transport_type_id" IS '自定义物流模板编号';
COMMENT ON COLUMN "shop_store_transport_item"."transport_item_default_num" IS '默认数量';
COMMENT ON COLUMN "shop_store_transport_item"."transport_item_default_price" IS '默认运费';
COMMENT ON COLUMN "shop_store_transport_item"."transport_item_add_num" IS '增加数量';
COMMENT ON COLUMN "shop_store_transport_item"."transport_item_add_price" IS '增加运费';
COMMENT ON COLUMN "shop_store_transport_item"."transport_item_city_ids" IS '区域城市id(DOT):分区域全国都可售卖使用 * 代替id 价格需要根据重量等等计算物流费用';
COMMENT ON TABLE "shop_store_transport_item" IS '自定义物流模板内容表-只处理区域及运费。';

-- ----------------------------
-- Table structure for shop_store_transport_type
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_transport_type";
CREATE TABLE "shop_store_transport_type" (
  "transport_type_id" SERIAL8 NOT NULL,
  "transport_type_name" varchar(20) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "transport_type_pricing_method" int4 NOT NULL DEFAULT 1,
  "transport_type_freight_free" numeric(10,2) NOT NULL DEFAULT 0,
  "transport_type_buildin" bool NOT NULL DEFAULT false,
  "transport_type_free" bool NOT NULL DEFAULT false,
  "update_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_store_transport_type"."transport_type_id" IS '物流及售卖区域编号';
COMMENT ON COLUMN "shop_store_transport_type"."transport_type_name" IS '模板名称';
COMMENT ON COLUMN "shop_store_transport_type"."store_id" IS '所属店铺';
COMMENT ON COLUMN "shop_store_transport_type"."chain_id" IS '門店编号';
COMMENT ON COLUMN "shop_store_transport_type"."transport_type_pricing_method" IS '计费规则(ENUM):1-按件数;2-按重量;3-按体积';
COMMENT ON COLUMN "shop_store_transport_type"."transport_type_freight_free" IS '免运费额度';
COMMENT ON COLUMN "shop_store_transport_type"."transport_type_buildin" IS '系统内置(BOOL):0-非内置;1-内置';
COMMENT ON COLUMN "shop_store_transport_type"."transport_type_free" IS '全免运费(BOOL):0-不全免;1-全免（不限制地区且免运费）';
COMMENT ON COLUMN "shop_store_transport_type"."update_time" IS '编辑时间';
COMMENT ON TABLE "shop_store_transport_type" IS '自定义物流运费及售卖区域类型表';

-- ----------------------------
-- Records of shop_store_transport_type
-- ----------------------------
BEGIN;
INSERT INTO "shop_store_transport_type" ("transport_type_id", "transport_type_name", "store_id", "chain_id", "transport_type_pricing_method", "transport_type_freight_free", "transport_type_buildin", "transport_type_free", "update_time") VALUES (1001, '全免', 0, 0, 1, 50.00, 't', 't', '2024-06-21 10:03:21');
COMMIT;

-- ----------------------------
-- Table structure for shop_user_favorites_brand
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_favorites_brand";
CREATE TABLE "shop_user_favorites_brand" (
  "favorites_brand_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "brand_id" int8 NOT NULL DEFAULT 0,
  "favorites_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_user_favorites_brand"."user_id" IS '用户编号';
COMMENT ON COLUMN "shop_user_favorites_brand"."brand_id" IS '品牌编号';
COMMENT ON COLUMN "shop_user_favorites_brand"."favorites_time" IS '收藏时间';
COMMENT ON TABLE "shop_user_favorites_brand" IS '收藏品牌';

-- ----------------------------
-- Table structure for shop_user_favorites_item
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_favorites_item";
CREATE TABLE "shop_user_favorites_item" (
  "favorites_item_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "favorites_item_time" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_user_favorites_item"."favorites_item_id" IS '收藏编号';
COMMENT ON COLUMN "shop_user_favorites_item"."user_id" IS '用户编号';
COMMENT ON COLUMN "shop_user_favorites_item"."item_id" IS '商品编号';
COMMENT ON COLUMN "shop_user_favorites_item"."favorites_item_time" IS '收藏时间';
COMMENT ON TABLE "shop_user_favorites_item" IS '收藏的商品-根据SKU';

-- ----------------------------
-- Table structure for shop_user_favorites_store
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_favorites_store";
CREATE TABLE "shop_user_favorites_store" (
     "favorites_store_id" int8 NOT NULL,
     "store_id" int8 NOT NULL,
     "user_id" int8 NOT NULL,
     "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
     "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
     PRIMARY KEY ("store_id","favorites_store_id")
)
;
COMMENT ON COLUMN "shop_user_favorites_store"."favorites_store_id" IS '收藏的店铺编号';
COMMENT ON COLUMN "shop_user_favorites_store"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_user_favorites_store"."user_id" IS '用户编号';
COMMENT ON COLUMN "shop_user_favorites_store"."created_at" IS '创建时间';
COMMENT ON COLUMN "shop_user_favorites_store"."updated_at" IS '跟新时间';
COMMENT ON TABLE "shop_user_favorites_store" IS '收藏的店铺';
-- ----------------------------
-- Table structure for shop_store_favorites
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_favorites";
CREATE TABLE "shop_store_favorites" (
    "f_store_id" int8 NOT NULL,
    "f_store_type" int2 NOT NULL DEFAULT 1,
    "store_id" int8 NOT NULL,
    "store_type" int2 NOT NULL DEFAULT 1,
    "user_id" int8 NOT NULL,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("store_id","f_store_id")
)
;
COMMENT ON COLUMN "shop_store_favorites"."f_store_id" IS '收藏的店铺编号';
COMMENT ON COLUMN "shop_store_favorites"."f_store_type" IS '店铺类型(ENUM): 1-采购商; 2-供应商店铺';
COMMENT ON COLUMN "shop_store_favorites"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_favorites"."user_id" IS '用户编号';
COMMENT ON COLUMN "shop_store_favorites"."created_at" IS '创建时间';
COMMENT ON COLUMN "shop_store_favorites"."updated_at" IS '跟新时间';
COMMENT ON TABLE "shop_store_favorites" IS '收藏的店铺';

-- ----------------------------
-- Table structure for shop_user_product_browse
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_product_browse";
CREATE TABLE "shop_user_product_browse" (
  "product_browse_id" serial8 NOT NULL,
  "item_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "browse_user_id" int8 NOT NULL DEFAULT 0,
  "browse_store_id" int8 NOT NULL DEFAULT 0,
  "browse_date" date NOT NULL DEFAULT CURRENT_DATE,
  "browse_time" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "category_id"int4 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_user_product_browse"."product_browse_id" IS '浏览编号';
COMMENT ON COLUMN "shop_user_product_browse"."item_id" IS '商品编号';
COMMENT ON COLUMN "shop_user_product_browse"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_user_product_browse"."browse_user_id" IS '会员编号';
COMMENT ON COLUMN "shop_user_product_browse"."browse_store_id" IS '会员店铺编号';
COMMENT ON COLUMN "shop_user_product_browse"."browse_date" IS '浏览日期';
COMMENT ON COLUMN "shop_user_product_browse"."browse_time" IS '浏览时间';
COMMENT ON COLUMN "shop_user_product_browse"."category_id" IS '商品分类';
COMMENT ON TABLE "shop_user_product_browse" IS '商品浏览历史表-SPU-不应该直接存数据库';
-- ----------------------------
-- Indexes structure for table shop_user_product_browse
-- ----------------------------
CREATE INDEX "user_product_browse_user_id" ON "shop_user_product_browse" USING btree (
  "browse_user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_product_browse
-- ----------------------------
ALTER TABLE "shop_user_product_browse" ADD CONSTRAINT "shop_user_product_browse_pkey" PRIMARY KEY ("product_browse_id");

-- ----------------------------
-- Table structure for shop_user_product_buy
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_product_buy";
CREATE TABLE "shop_user_product_buy" (
  "product_buy_id" SERIAL8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "product_buy_num" int8 NOT NULL DEFAULT 0,
  "product_buy_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_user_product_buy"."product_buy_id" IS '编号';
COMMENT ON COLUMN "shop_user_product_buy"."product_id" IS '商品编号';
COMMENT ON COLUMN "shop_user_product_buy"."item_id" IS 'SKU';
COMMENT ON COLUMN "shop_user_product_buy"."user_id" IS '会员编号';
COMMENT ON COLUMN "shop_user_product_buy"."product_buy_num" IS '购买数量';
COMMENT ON COLUMN "shop_user_product_buy"."product_buy_time" IS '浏览时间';
COMMENT ON COLUMN "shop_user_product_buy"."version" IS '版本';
COMMENT ON TABLE "shop_user_product_buy" IS '用户商品购买数量历史表';

-- ----------------------------
-- Table structure for shop_user_product_stock
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_product_stock";
CREATE TABLE "shop_user_product_stock" (
  "ps_id" SERIAL8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "ps_num" int8 NOT NULL DEFAULT 0,
  "ps_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "shop_user_product_stock"."ps_id" IS '编号';
COMMENT ON COLUMN "shop_user_product_stock"."product_id" IS '商品编号';
COMMENT ON COLUMN "shop_user_product_stock"."item_id" IS 'SKU编号';
COMMENT ON COLUMN "shop_user_product_stock"."user_id" IS '会员编号';
COMMENT ON COLUMN "shop_user_product_stock"."ps_num" IS '购买数量';
COMMENT ON COLUMN "shop_user_product_stock"."ps_time" IS '浏览时间';
COMMENT ON TABLE "shop_user_product_stock" IS '用户商品存货表';

-- ----------------------------
-- Table structure for shop_user_product_stock_history
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_product_stock_history";
CREATE TABLE "shop_user_product_stock_history" (
  "upsh_id" SERIAL8 NOT NULL,
  "upsh_kind_id" int4 NOT NULL DEFAULT 1,
  "upsh_type_id" int4 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "upsh_num" numeric(16,6) NOT NULL DEFAULT 0,
  "ps_num" numeric(16,6) NOT NULL DEFAULT 0,
  "upsh_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "upsh_desc" varchar(100) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "upsh_date" date NOT NULL DEFAULT CURRENT_DATE,
  "user_id_other" int8 NOT NULL DEFAULT 0,
  "upsh_state"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_id" IS '编号';
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_kind_id" IS '类型(ENUM):1-获取;2-消费;';
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_type_id" IS '类型(ENUM):1-购买获得;2-赠送获得;3-送礼消耗;4-消费消耗;5-管理员操作;';
COMMENT ON COLUMN "shop_user_product_stock_history"."user_id" IS '会员编号';
COMMENT ON COLUMN "shop_user_product_stock_history"."product_id" IS 'SPU';
COMMENT ON COLUMN "shop_user_product_stock_history"."item_id" IS 'SKU';
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_num" IS '操作数量';
COMMENT ON COLUMN "shop_user_product_stock_history"."ps_num" IS '原先数量';
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_time" IS '创建时间';
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_desc" IS '描述';
COMMENT ON COLUMN "shop_user_product_stock_history"."store_id" IS '所属店铺';
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_date" IS '积分日期';
COMMENT ON COLUMN "shop_user_product_stock_history"."user_id_other" IS '交互会员';
COMMENT ON COLUMN "shop_user_product_stock_history"."upsh_state" IS '领取状态(BOOL):0-未领取;1-已领取';
COMMENT ON TABLE "shop_user_product_stock_history" IS '用户商品存货记录表';

-- ----------------------------
-- Table structure for shop_user_search_history
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_search_history";
CREATE TABLE "shop_user_search_history" (
  "search_id" varchar(32) NOT NULL DEFAULT '',
  "search_keyword" varchar(80) NOT NULL DEFAULT '',
  "search_char_index" varchar(80) NOT NULL DEFAULT '',
  "search_nums" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_user_search_history"."search_id" IS 'md5.userid.keyword';
COMMENT ON COLUMN "shop_user_search_history"."search_keyword" IS '搜索关键词';
COMMENT ON COLUMN "shop_user_search_history"."search_char_index" IS '拼音索引';
COMMENT ON COLUMN "shop_user_search_history"."search_nums" IS '搜索次数';
COMMENT ON COLUMN "shop_user_search_history"."user_id" IS '搜索用户';
COMMENT ON COLUMN "shop_user_search_history"."version" IS '乐观锁';
COMMENT ON TABLE "shop_user_search_history" IS '用户搜索历史记录表';

-- ----------------------------
-- Table structure for shop_user_sign
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_sign";
CREATE TABLE "shop_user_sign" (
  "sign_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "sign_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "sign_day"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_user_sign"."sign_id" IS '签到编号';
COMMENT ON COLUMN "shop_user_sign"."user_id" IS '用户编号';
COMMENT ON COLUMN "shop_user_sign"."sign_time" IS '签到时间';
COMMENT ON COLUMN "shop_user_sign"."sign_day" IS '签到天数';
COMMENT ON TABLE "shop_user_sign" IS '用户签到表';

-- ----------------------------
-- Table structure for shop_user_voucher
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_voucher";
CREATE TABLE "shop_user_voucher" (
  "user_voucher_id" SERIAL8 NOT NULL,
  "activity_id" int8 NOT NULL DEFAULT 0,
  "activity_name" varchar(50) NOT NULL DEFAULT '',
  "voucher_state_id" int4 NOT NULL DEFAULT 0,
  "user_voucher_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "user_voucher_activetime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "voucher_price" numeric(10,2) NOT NULL DEFAULT 0,
  "voucher_subtotal" numeric(10,2) NOT NULL DEFAULT 0,
  "voucher_start_date" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "voucher_end_date" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "store_id" int8 NOT NULL DEFAULT 0,
  "item_id" varchar(1024) NOT NULL DEFAULT '',
  "voucher_type" int4 NOT NULL DEFAULT 0,
  "writeoff_code" varchar(30) NOT NULL DEFAULT '',
  "activity_rule" varchar(10240) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "shop_user_voucher"."user_voucher_id" IS '代金券编号';
COMMENT ON COLUMN "shop_user_voucher"."activity_id" IS '代金券模版编号';
COMMENT ON COLUMN "shop_user_voucher"."activity_name" IS '代金券名称';
COMMENT ON COLUMN "shop_user_voucher"."voucher_state_id" IS '代金券状态(ENUM):1501-未用;1502-已用;1503-过期;1504-收回';
COMMENT ON COLUMN "shop_user_voucher"."user_voucher_time" IS '代金券发放日期';
COMMENT ON COLUMN "shop_user_voucher"."user_id" IS '所属用户';
COMMENT ON COLUMN "shop_user_voucher"."order_id" IS '订单编号';
COMMENT ON COLUMN "shop_user_voucher"."user_voucher_activetime" IS '使用时间';
COMMENT ON COLUMN "shop_user_voucher"."voucher_price" IS '优惠券可抵扣价格';
COMMENT ON COLUMN "shop_user_voucher"."voucher_subtotal" IS '使用优惠券的订单金额';
COMMENT ON COLUMN "shop_user_voucher"."voucher_start_date" IS '生效时间';
COMMENT ON COLUMN "shop_user_voucher"."voucher_end_date" IS '失效时间';
COMMENT ON COLUMN "shop_user_voucher"."store_id" IS '所属店铺编号';
COMMENT ON COLUMN "shop_user_voucher"."item_id" IS '单品优惠商品编号(DOT)';
COMMENT ON COLUMN "shop_user_voucher"."voucher_type" IS '优惠券类型(ENUM): 0-普通优惠券;1-免拼券';
COMMENT ON COLUMN "shop_user_voucher"."writeoff_code" IS '线下活动提货码';
COMMENT ON COLUMN "shop_user_voucher"."activity_rule" IS '活动规则(JSON):不检索{rule_id:{}, rule_id:{}},统一解析规则{"requirement":{"buy":{"item":[1,2,3],"subtotal":"通过计算修正满足的条件"}},"rule":[{"total":100,"max_num":1,"item":{"1":1,"1200":3}},{"total":200,"max_num":1,"item":{"1":1,"1200":3}}]}';
COMMENT ON TABLE "shop_user_voucher" IS '用户优惠券表';

-- ----------------------------
-- Table structure for shop_user_voucher_num
-- ----------------------------
DROP TABLE IF EXISTS "shop_user_voucher_num";
CREATE TABLE "shop_user_voucher_num" (
  "uvn_id" SERIAL8 NOT NULL,
  "activity_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "uvn_num" int8 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "shop_user_voucher_num"."uvn_id" IS '领取编号';
COMMENT ON COLUMN "shop_user_voucher_num"."activity_id" IS '活动编号';
COMMENT ON COLUMN "shop_user_voucher_num"."user_id" IS '所属用户';
COMMENT ON COLUMN "shop_user_voucher_num"."uvn_num" IS '领取数量';
COMMENT ON COLUMN "shop_user_voucher_num"."version" IS '乐观锁';
COMMENT ON TABLE "shop_user_voucher_num" IS '用户代金券领取数量表';
-- ----------------------------
-- Table structure for shop_store_cart_item
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_cart_item";
CREATE TABLE "shop_store_cart_item" (
    "item_id" int8 NOT NULL,
    "store_id" int8 NOT NULL,
    "product_id" int8 NOT NULL,
    "user_id" int8 NOT NULL,
    "cart_quantity" int8 NOT NULL DEFAULT 1,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("item_id", "store_id")
)
;

COMMENT ON COLUMN "shop_store_cart_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_cart_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "shop_store_cart_item"."item_id" IS '商品编号';
COMMENT ON COLUMN "shop_store_cart_item"."user_id" IS '创建者';
COMMENT ON COLUMN "shop_store_cart_item"."cart_quantity" IS '购买商品数量';
COMMENT ON COLUMN "shop_store_cart_item"."created_at" IS '创建时间';
COMMENT ON COLUMN "shop_store_cart_item"."updated_at" IS '跟新时间';
COMMENT ON TABLE "shop_store_cart_item" IS '采购清单详情';
-- ----------------------------
-- Table structure for shop_store_cart_tpl_item
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_cart_tpl_item";
CREATE TABLE "shop_store_cart_tpl_item" (
    "tpl_item_id" SERIAL8 NOT NULL,
    "tpl_id" int8 NOT NULL,
    "buyer_store_id" int8 NOT NULL,
    "buyer_id" int8 NOT NULL,
    "product_id" int8 NOT NULL,
    "item_id" int8 NOT NULL,
    "cart_quantity" int8 NOT NULL DEFAULT 1,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("tpl_item_id")
)
;

COMMENT ON COLUMN "shop_store_cart_tpl_item"."tpl_id" IS '采购模板编号';
COMMENT ON COLUMN "shop_store_cart_tpl_item"."buyer_store_id" IS '卖家店铺编号';
COMMENT ON COLUMN "shop_store_cart_tpl_item"."buyer_id" IS '卖家用户';
COMMENT ON COLUMN "shop_store_cart_tpl_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "shop_store_cart_tpl_item"."item_id" IS '商品编号';
COMMENT ON COLUMN "shop_store_cart_tpl_item"."cart_quantity" IS '购买商品数量';
COMMENT ON COLUMN "shop_store_cart_tpl_item"."created_at" IS '创建时间';
COMMENT ON COLUMN "shop_store_cart_tpl_item"."updated_at" IS '跟新时间';
COMMENT ON TABLE "shop_store_cart_tpl_item" IS '采购模板详情';

-- ----------------------------
-- Table structure for shop_store_cart_tpl
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_cart_tpl";
CREATE TABLE "shop_store_cart_tpl" (
   "tpl_id" SERIAL8 NOT NULL,
   "tpl_name" varchar(50) NOT NULL DEFAULT '',
   "buyer_store_id" int8 NOT NULL,
   "buyer_id" int8 NOT NULL,
   "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   PRIMARY KEY ("tpl_id")
)
;

COMMENT ON COLUMN "shop_store_cart_tpl"."tpl_id" IS '采购模板编号';
COMMENT ON COLUMN "shop_store_cart_tpl"."tpl_name" IS '采购模板名称';
COMMENT ON COLUMN "shop_store_cart_tpl"."buyer_store_id" IS '卖家店铺编号';
COMMENT ON COLUMN "shop_store_cart_tpl"."buyer_id" IS '卖家用户';
COMMENT ON COLUMN "shop_store_cart_tpl"."created_at" IS '创建时间';
COMMENT ON COLUMN "shop_store_cart_tpl"."updated_at" IS '跟新时间';
COMMENT ON TABLE "shop_store_cart_tpl" IS '采购模板';

-- ----------------------------
-- Table structure for sns_story_advertisement
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_advertisement";
CREATE TABLE "sns_story_advertisement" (
  "id" SERIAL8 NOT NULL,
  "adv_name" varchar(50) NOT NULL DEFAULT '',
  "adv_is_top" int2 NOT NULL DEFAULT 0,
  "adv_image" varchar(255) NOT NULL DEFAULT '',
  "adv_enable" int2 NOT NULL DEFAULT 0,
  "adv_link" varchar(255) NOT NULL DEFAULT '',
  "adv_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "adv_open_mode"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_advertisement"."id" IS '广告id';
COMMENT ON COLUMN "sns_story_advertisement"."adv_name" IS '标题';
COMMENT ON COLUMN "sns_story_advertisement"."adv_is_top" IS '置顶(BOOL):0-正常;1-置顶';
COMMENT ON COLUMN "sns_story_advertisement"."adv_image" IS '广告图片';
COMMENT ON COLUMN "sns_story_advertisement"."adv_enable" IS '是否显示:1-是; 0-否';
COMMENT ON COLUMN "sns_story_advertisement"."adv_link" IS '地址链接';
COMMENT ON COLUMN "sns_story_advertisement"."adv_time" IS '添加时间';
COMMENT ON COLUMN "sns_story_advertisement"."adv_open_mode" IS '打开方式:1-弹出打开; 0-窗内打开。';

-- ----------------------------
-- Table structure for sns_story_base
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_base";
CREATE TABLE "sns_story_base" (
  "story_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "story_index" varchar(255) NOT NULL DEFAULT '',
  "story_title" varchar(100) NOT NULL DEFAULT '',
  "story_content" text NOT NULL DEFAULT '',
  "story_file" varchar(2048) NOT NULL DEFAULT '',
  "story_video" varchar(255) NOT NULL DEFAULT '',
  "story_type" int2 NOT NULL DEFAULT 1,
  "story_src_id" int8 NOT NULL DEFAULT 0,
  "story_time" numeric(20,0) NOT NULL DEFAULT 0,
  "story_status" int2 NOT NULL DEFAULT 0,
  "story_enable" int2 NOT NULL DEFAULT 1,
  "story_privacy" int2 NOT NULL DEFAULT 0,
  "story_comment_count" int8 NOT NULL DEFAULT 0,
  "story_forward_count" int8 NOT NULL DEFAULT 0,
  "story_like_count" int8 NOT NULL DEFAULT 0,
  "story_collection_count" int8 NOT NULL DEFAULT 0,
  "story_forward" int2 NOT NULL DEFAULT 1,
  "story_is_top" int2 NOT NULL DEFAULT 0,
  "story_brower_count" int2 NOT NULL DEFAULT 0,
  "item_id" varchar(100) NOT NULL DEFAULT '',
  "story_category_id" int4 NOT NULL DEFAULT 0,
  "story_tags" varchar(255) NOT NULL DEFAULT '',
  "story_source" int4 NOT NULL DEFAULT 1001,
  "product_id" int8 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_base"."story_id" IS '编号';
COMMENT ON COLUMN "sns_story_base"."user_id" IS '会员编号';
COMMENT ON COLUMN "sns_story_base"."story_index" IS '搜索索引:检索使用';
COMMENT ON COLUMN "sns_story_base"."story_title" IS '标题';
COMMENT ON COLUMN "sns_story_base"."story_content" IS '内容(HTMl)';
COMMENT ON COLUMN "sns_story_base"."story_file" IS '图片(DOT)';
COMMENT ON COLUMN "sns_story_base"."story_video" IS '视频地址';
COMMENT ON COLUMN "sns_story_base"."story_type" IS '类型(ENUM): 1-文字; 2-图片; 3-音乐; 4-视频; 5-商品';
COMMENT ON COLUMN "sns_story_base"."story_src_id" IS '转发源';
COMMENT ON COLUMN "sns_story_base"."story_time" IS '添加时间';
COMMENT ON COLUMN "sns_story_base"."story_status" IS '状态(ENUM):0-草稿;1-发布';
COMMENT ON COLUMN "sns_story_base"."story_enable" IS '是否删除(BOOL):0-删除;1-有效';
COMMENT ON COLUMN "sns_story_base"."story_privacy" IS '隐私可见度(ENUM):0-所有人可见; 1-好友可见; 2-仅自己可见';
COMMENT ON COLUMN "sns_story_base"."story_comment_count" IS '评论数';
COMMENT ON COLUMN "sns_story_base"."story_forward_count" IS '转发数';
COMMENT ON COLUMN "sns_story_base"."story_like_count" IS '点赞数';
COMMENT ON COLUMN "sns_story_base"."story_collection_count" IS '帖子收藏数';
COMMENT ON COLUMN "sns_story_base"."story_forward" IS '是否可以转发(BOOL):0-不可转发;1-可以转发';
COMMENT ON COLUMN "sns_story_base"."story_is_top" IS '置顶(BOOL):0-正常;1-置顶';
COMMENT ON COLUMN "sns_story_base"."story_brower_count" IS '访问数';
COMMENT ON COLUMN "sns_story_base"."item_id" IS '商品编号(DOT)';
COMMENT ON COLUMN "sns_story_base"."story_category_id" IS '分类编号';
COMMENT ON COLUMN "sns_story_base"."story_tags" IS '标签(DOT)';
COMMENT ON COLUMN "sns_story_base"."story_source" IS '数据源(ENUM): 1001-帖子; 1002-商品评论; 1003-商品问答';
COMMENT ON COLUMN "sns_story_base"."product_id" IS '商品编号';
COMMENT ON COLUMN "sns_story_base"."version" IS '版本';
COMMENT ON TABLE "sns_story_base" IS '动态信息表';

-- ----------------------------
-- Table structure for sns_story_category
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_category";
CREATE TABLE "sns_story_category" (
  "story_category_id" SERIAL8 NOT NULL,
  "story_category_name" varchar(50) NOT NULL DEFAULT '',
  "story_category_parent_id" int4 NOT NULL DEFAULT 0,
  "story_category_logo" varchar(255) NOT NULL DEFAULT '',
  "story_category_bg" varchar(255) NOT NULL DEFAULT '',
  "story_category_keywords" varchar(100) NOT NULL DEFAULT '',
  "story_category_desc" varchar(255) NOT NULL DEFAULT '',
  "story_category_count" int4 NOT NULL DEFAULT 0,
  "story_category_template" varchar(255) NOT NULL DEFAULT '',
  "story_category_alias" varchar(50) NOT NULL DEFAULT '',
  "story_category_order" int2 NOT NULL DEFAULT 50,
  "story_category_buildin" int2 NOT NULL DEFAULT 0,
  "story_category_link" varchar(255) NOT NULL DEFAULT '',
  "story_open_mode"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_category"."story_category_id" IS '版块编号';
COMMENT ON COLUMN "sns_story_category"."story_category_name" IS '版块名称';
COMMENT ON COLUMN "sns_story_category"."story_category_parent_id" IS '所属父类';
COMMENT ON COLUMN "sns_story_category"."story_category_logo" IS '版块图标';
COMMENT ON COLUMN "sns_story_category"."story_category_bg" IS '版块背景';
COMMENT ON COLUMN "sns_story_category"."story_category_keywords" IS '版块关键词';
COMMENT ON COLUMN "sns_story_category"."story_category_desc" IS '版块描述';
COMMENT ON COLUMN "sns_story_category"."story_category_count" IS '版块内容数量';
COMMENT ON COLUMN "sns_story_category"."story_category_template" IS '版块模板';
COMMENT ON COLUMN "sns_story_category"."story_category_alias" IS '版块别名';
COMMENT ON COLUMN "sns_story_category"."story_category_order" IS '版块排序';
COMMENT ON COLUMN "sns_story_category"."story_category_buildin" IS '系统内置(ENUM):0-非内置;1-内置;';
COMMENT ON COLUMN "sns_story_category"."story_category_link" IS '板块链接';
COMMENT ON COLUMN "sns_story_category"."story_open_mode" IS '打开方式:1-弹出打开; 0-窗内打开。';
COMMENT ON TABLE "sns_story_category" IS '版块';

-- ----------------------------
-- Table structure for sns_story_collection
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_collection";
CREATE TABLE "sns_story_collection" (
  "collection_id" SERIAL8 NOT NULL,
  "story_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "collection_time"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_collection"."collection_id" IS '编号';
COMMENT ON COLUMN "sns_story_collection"."story_id" IS '动态信息编号';
COMMENT ON COLUMN "sns_story_collection"."user_id" IS '会员编号';
COMMENT ON COLUMN "sns_story_collection"."collection_time" IS '收藏时间';
COMMENT ON TABLE "sns_story_collection" IS '收藏表';

-- ----------------------------
-- Table structure for sns_story_comment
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_comment";
CREATE TABLE "sns_story_comment" (
  "comment_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "story_id" int8 NOT NULL DEFAULT 0,
  "comment_content" varchar(255) NOT NULL DEFAULT '',
  "comment_state" int2 NOT NULL DEFAULT 0,
  "to_user_id" int8 NOT NULL DEFAULT 0,
  "comment_like_count" int8 NOT NULL DEFAULT 0,
  "comment_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "comment_is_show"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_comment"."comment_id" IS '评论编号';
COMMENT ON COLUMN "sns_story_comment"."user_id" IS '会员编号';
COMMENT ON COLUMN "sns_story_comment"."story_id" IS '原帖编号';
COMMENT ON COLUMN "sns_story_comment"."comment_content" IS '评论内容';
COMMENT ON COLUMN "sns_story_comment"."comment_state" IS '状态(BOOL): 0-正常; 1-屏蔽';
COMMENT ON COLUMN "sns_story_comment"."to_user_id" IS '回复用户编号';
COMMENT ON COLUMN "sns_story_comment"."comment_like_count" IS '点赞数量';
COMMENT ON COLUMN "sns_story_comment"."comment_time" IS '添加时间';
COMMENT ON COLUMN "sns_story_comment"."comment_is_show" IS '是否显示: 0-隐藏; 1-显示';
COMMENT ON TABLE "sns_story_comment" IS '评论表';

-- ----------------------------
-- Table structure for sns_story_comment_helpful
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_comment_helpful";
CREATE TABLE "sns_story_comment_helpful" (
  "comment_helpful_id" SERIAL8 NOT NULL,
  "comment_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "story_id" int8 NOT NULL DEFAULT 0,
  "comment_helpful_time"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_comment_helpful"."comment_helpful_id" IS '编号';
COMMENT ON COLUMN "sns_story_comment_helpful"."comment_id" IS '评论编号';
COMMENT ON COLUMN "sns_story_comment_helpful"."user_id" IS '点击用户编号';
COMMENT ON COLUMN "sns_story_comment_helpful"."story_id" IS '文章编号';
COMMENT ON COLUMN "sns_story_comment_helpful"."comment_helpful_time" IS '评价时间';
COMMENT ON TABLE "sns_story_comment_helpful" IS '评价有用投票表';

-- ----------------------------
-- Table structure for sns_story_comment_reply
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_comment_reply";
CREATE TABLE "sns_story_comment_reply" (
  "comment_reply_id" SERIAL8 NOT NULL,
  "comment_id" int8 NOT NULL DEFAULT 0,
  "comment_reply_parent_id" int8 NOT NULL DEFAULT 0,
  "story_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_nickname" varchar(50) NOT NULL DEFAULT '',
  "user_id_to" int8 NOT NULL DEFAULT 0,
  "comment_reply_content" varchar(255) NOT NULL DEFAULT '',
  "comment_reply_time" int8 NOT NULL DEFAULT 0,
  "comment_reply_show_flag" int2 NOT NULL DEFAULT 1,
  "comment_reply_islook" int2 NOT NULL DEFAULT 0,
  "comment_reply_helpful_num"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_comment_reply"."comment_reply_id" IS '评论回复编号';
COMMENT ON COLUMN "sns_story_comment_reply"."comment_id" IS '评论编号';
COMMENT ON COLUMN "sns_story_comment_reply"."comment_reply_parent_id" IS '回复父编号';
COMMENT ON COLUMN "sns_story_comment_reply"."story_id" IS '所属文章编号';
COMMENT ON COLUMN "sns_story_comment_reply"."user_id" IS '评论回复编号';
COMMENT ON COLUMN "sns_story_comment_reply"."user_nickname" IS '评论回复姓名';
COMMENT ON COLUMN "sns_story_comment_reply"."user_id_to" IS '评论回复用户编号';
COMMENT ON COLUMN "sns_story_comment_reply"."comment_reply_content" IS '评论回复内容';
COMMENT ON COLUMN "sns_story_comment_reply"."comment_reply_time" IS '评论回复时间';
COMMENT ON COLUMN "sns_story_comment_reply"."comment_reply_show_flag" IS '问答是否显示';
COMMENT ON COLUMN "sns_story_comment_reply"."comment_reply_islook" IS '是否已读(BOOL):1-已读;2-未读';
COMMENT ON COLUMN "sns_story_comment_reply"."comment_reply_helpful_num" IS '有帮助数';
COMMENT ON TABLE "sns_story_comment_reply" IS '问答回复表';

-- ----------------------------
-- Table structure for sns_story_comment_reply_helpful
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_comment_reply_helpful";
CREATE TABLE "sns_story_comment_reply_helpful" (
  "comment_reply_helpful_id" SERIAL8 NOT NULL,
  "comment_reply_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "story_id" int8 NOT NULL DEFAULT 0,
  "comment_reply_helpful_time"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_comment_reply_helpful"."comment_reply_helpful_id" IS '编号';
COMMENT ON COLUMN "sns_story_comment_reply_helpful"."comment_reply_id" IS '评论编号';
COMMENT ON COLUMN "sns_story_comment_reply_helpful"."user_id" IS '点击用户编号';
COMMENT ON COLUMN "sns_story_comment_reply_helpful"."story_id" IS '文章编号';
COMMENT ON COLUMN "sns_story_comment_reply_helpful"."comment_reply_helpful_time" IS '评价时间';
COMMENT ON TABLE "sns_story_comment_reply_helpful" IS '评价有用投票表';

-- ----------------------------
-- Table structure for sns_story_forward
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_forward";
CREATE TABLE "sns_story_forward" (
  "forward_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "story_new_id" int8 NOT NULL DEFAULT 0,
  "story_id" int8 NOT NULL DEFAULT 0,
  "forward_time"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_forward"."forward_id" IS '编号';
COMMENT ON COLUMN "sns_story_forward"."user_id" IS '被转发帖子编号';
COMMENT ON COLUMN "sns_story_forward"."story_new_id" IS '转发后的新帖编号';
COMMENT ON COLUMN "sns_story_forward"."story_id" IS '原始帖子编号';
COMMENT ON COLUMN "sns_story_forward"."forward_time" IS '添加时间';
COMMENT ON TABLE "sns_story_forward" IS '转播表';

-- ----------------------------
-- Table structure for sns_story_like
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_like";
CREATE TABLE "sns_story_like" (
  "like_id" SERIAL8 NOT NULL,
  "story_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "like_time"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sns_story_like"."like_id" IS '编号';
COMMENT ON COLUMN "sns_story_like"."story_id" IS '动态信息编号';
COMMENT ON COLUMN "sns_story_like"."user_id" IS '会员编号';
COMMENT ON COLUMN "sns_story_like"."like_time" IS '收藏时间';
COMMENT ON TABLE "sns_story_like" IS '点赞表';

-- ----------------------------
-- Table structure for sns_story_timeline
-- ----------------------------
DROP TABLE IF EXISTS "sns_story_timeline";
CREATE TABLE "sns_story_timeline" (
  "timeline_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "story_id" int8 NOT NULL DEFAULT 0,
  "timeline_time" int8 NOT NULL DEFAULT 0,
  "timeline_type"int2 NOT NULL DEFAULT 1
)
;
COMMENT ON COLUMN "sns_story_timeline"."timeline_id" IS '编号';
COMMENT ON COLUMN "sns_story_timeline"."user_id" IS '用户编号';
COMMENT ON COLUMN "sns_story_timeline"."story_id" IS 'story或者productcomment';
COMMENT ON COLUMN "sns_story_timeline"."timeline_time" IS '活动时间';
COMMENT ON COLUMN "sns_story_timeline"."timeline_type" IS '类型:1-story;2-商品评论';
COMMENT ON TABLE "sns_story_timeline" IS '用户消息时间轴表';

-- ----------------------------
-- Table structure for sys_access_history
-- ----------------------------
DROP TABLE IF EXISTS "sys_access_history";
CREATE TABLE "sys_access_history" (
  "access_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "access_client_id" char(32) NOT NULL DEFAULT '',
  "access_os" varchar(200) NOT NULL DEFAULT '',
  "access_browser_name" varchar(200) NOT NULL DEFAULT '',
  "access_browser_version" varchar(200) NOT NULL DEFAULT '0',
  "access_spider" varchar(200) NOT NULL DEFAULT '',
  "access_country" varchar(20) NOT NULL DEFAULT '',
  "access_province" varchar(20) NOT NULL DEFAULT '',
  "access_city" varchar(20) NOT NULL DEFAULT '',
  "access_county" varchar(20) NOT NULL DEFAULT '',
  "access_lang" varchar(20) NOT NULL DEFAULT '',
  "access_ip" varchar(15) NOT NULL DEFAULT '',
  "access_method" varchar(10) NOT NULL DEFAULT '',
  "access_url" varchar(255) NOT NULL DEFAULT '',
  "access_time" numeric(20,0) NOT NULL DEFAULT 0,
  "access_year" int4 NOT NULL DEFAULT 0,
  "access_month" int2 NOT NULL DEFAULT 0,
  "access_day" int2 NOT NULL DEFAULT 0,
  "access_hour" int2 NOT NULL DEFAULT 0,
  "access_date" date NOT NULL DEFAULT CURRENT_DATE,
  "access_datetime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "access_refer_domain" varchar(255) NOT NULL DEFAULT '',
  "access_refer_url" varchar(255) NOT NULL DEFAULT '',
  "access_mobile" bool NOT NULL DEFAULT false,
  "access_pad" bool NOT NULL DEFAULT false,
  "access_pc" bool NOT NULL DEFAULT false,
  "access_device" int4 NOT NULL DEFAULT 3,
  "access_type" int4 NOT NULL DEFAULT 2310,
  "access_from" int4 NOT NULL DEFAULT 2320,
  "access_data" varchar(2048) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_access_history"."access_id" IS '编号';
COMMENT ON COLUMN "sys_access_history"."user_id" IS '用户编号';
COMMENT ON COLUMN "sys_access_history"."item_id" IS 'SKU编号';
COMMENT ON COLUMN "sys_access_history"."access_client_id" IS '唯一客户编号';
COMMENT ON COLUMN "sys_access_history"."access_os" IS '操作系统';
COMMENT ON COLUMN "sys_access_history"."access_browser_name" IS '浏览器名称';
COMMENT ON COLUMN "sys_access_history"."access_browser_version" IS '浏览器版本';
COMMENT ON COLUMN "sys_access_history"."access_spider" IS '搜索引擎';
COMMENT ON COLUMN "sys_access_history"."access_country" IS '国家';
COMMENT ON COLUMN "sys_access_history"."access_province" IS '省份';
COMMENT ON COLUMN "sys_access_history"."access_city" IS '市';
COMMENT ON COLUMN "sys_access_history"."access_county" IS '区';
COMMENT ON COLUMN "sys_access_history"."access_lang" IS '语言';
COMMENT ON COLUMN "sys_access_history"."access_ip" IS '访问IP';
COMMENT ON COLUMN "sys_access_history"."access_method" IS '请求方法';
COMMENT ON COLUMN "sys_access_history"."access_url" IS '访问地址';
COMMENT ON COLUMN "sys_access_history"."access_time" IS '访问时间';
COMMENT ON COLUMN "sys_access_history"."access_year" IS '年';
COMMENT ON COLUMN "sys_access_history"."access_month" IS '月';
COMMENT ON COLUMN "sys_access_history"."access_day" IS '日';
COMMENT ON COLUMN "sys_access_history"."access_hour" IS '时';
COMMENT ON COLUMN "sys_access_history"."access_date" IS '年月日';
COMMENT ON COLUMN "sys_access_history"."access_datetime" IS '时间';
COMMENT ON COLUMN "sys_access_history"."access_refer_domain" IS '来源';
COMMENT ON COLUMN "sys_access_history"."access_refer_url" IS '来源';
COMMENT ON COLUMN "sys_access_history"."access_mobile" IS '是否手机';
COMMENT ON COLUMN "sys_access_history"."access_pad" IS '是否平板';
COMMENT ON COLUMN "sys_access_history"."access_pc" IS '是否PC';
COMMENT ON COLUMN "sys_access_history"."access_device" IS '终端(ENUM):1-Phone;2-Pad;3-Pc';
COMMENT ON COLUMN "sys_access_history"."access_type" IS '终端来源(ENUM):2310-其它;2311-pc;2312-H5;2313-APP;2314-小程序';
COMMENT ON COLUMN "sys_access_history"."access_from" IS '终端来源(ENUM):2320-其它;2321-微信;2322-百度;2323-支付宝;2324-头条';
COMMENT ON COLUMN "sys_access_history"."access_data" IS '请求数据';
COMMENT ON TABLE "sys_access_history" IS '访问日志表';

-- ----------------------------
-- Table structure for sys_config_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_config_base";
CREATE TABLE "sys_config_base" (
  "config_key" varchar(50) NOT NULL DEFAULT '',
  "config_title" varchar(50) NOT NULL DEFAULT '',
  "config_datatype" varchar(255) NOT NULL DEFAULT 'text',
  "config_options" varchar(255) NOT NULL DEFAULT '',
  "config_value" text NOT NULL DEFAULT '',
  "config_type_id" int8 NOT NULL DEFAULT 0,
  "config_note" varchar(255) NOT NULL DEFAULT '',
  "config_sort" int4 NOT NULL DEFAULT 255,
  "config_enable" bool NOT NULL DEFAULT true,
  "config_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "sys_config_base"."config_key" IS '配置编码';
COMMENT ON COLUMN "sys_config_base"."config_title" IS '配置标题';
COMMENT ON COLUMN "sys_config_base"."config_datatype" IS '配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择';
COMMENT ON COLUMN "sys_config_base"."config_options" IS '配置项';
COMMENT ON COLUMN "sys_config_base"."config_value" IS '配置值';
COMMENT ON COLUMN "sys_config_base"."config_type_id" IS '所属分类';
COMMENT ON COLUMN "sys_config_base"."config_note" IS '配置注释';
COMMENT ON COLUMN "sys_config_base"."config_sort" IS '配置排序:从小到大';
COMMENT ON COLUMN "sys_config_base"."config_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_config_base"."config_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON TABLE "sys_config_base" IS '系统参数设置表';

-- ----------------------------
-- Records of sys_config_base
-- ----------------------------
BEGIN;
INSERT INTO "sys_config_base" VALUES ('best_seller_topn', '热卖商品展示top', 'number', '', '10', 39, '', 3, 't', 'f');
INSERT INTO "sys_config_base" VALUES ('recommended_buyer_store', '采购商推荐', 'array', '', '', 39, '平台默认推荐的采购商', 2, 't', 'f');
INSERT INTO "sys_config_base" VALUES ('latest_premium_pt_time', '优品上新定义时间', 'number', '', '100', 39, '定义最近多少小时发布的商品算是优品上新，单位小时（h）', 1, 't', 'f');
INSERT INTO "sys_config_base" VALUES ('recommended_seller_store', '供应商推荐', 'array', '', '', 39, '平台默认推荐的采购商', 2, 't', 'f');

INSERT INTO "sys_config_base" ("config_key", "config_title", "config_datatype", "config_options", "config_value", "config_type_id", "config_note", "config_sort", "config_enable", "config_buildin") VALUES ('Access-Control-Allow-Headers', 'security', 'radio', '1:测试一
2:测试二
3:测试三', '1:测试一
2:测试二
3:测试三', 1425, '', 254, 'f', 'f'), ('Access-Control-Allow-Methods', 'security', 'text', '', '*', 1425, '', 255, 'f', 'f'), ('Access-Control-Allow-Origin', 'security', 'text', '', '*', 1425, '', 255, 'f', 'f'), ('advertisement_image', '轮播图片', 'images', '', 'https://test.suteshop.com/image.php/shop/data/upload/media/user/10001/image/20210127/1611672043573674.jpg,https://test.suteshop.com/image.php/shop/data/upload/media/user/10001/image/20210127/1611672039240769.jpg,http://mallsuite.oss-accelerate.aliyuncs.com/mall/images/media/plantform/20220622/1f0a50024ab444e9a89aade64c9ccc49.png', 6, '尺寸 ： 750 x 1334', 255, 'f', 'f'), ('advertisement_open', '是否开启', 'radio', '0:禁用|1:开启', '0', 6, '', 255, 'f', 'f'), ('adv_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('alipay_app_cert_path', '应用证书路径', 'text', '', '/upload/files/zfb/appCertPublicKey_2021004121611368.crt', 1401, '支付宝应用证书路径', 4, 'f', 'f'), ('alipay_app_id', '支付应用Appid', 'text', '', '2021004121611368', 1401, '', 1, 'f', 'f'), ('alipay_callback_url', 'connect', 'readonly', '', 'https://test.suteshop.com/account/api/connect/alipay.php', 11, '', 255, 'f', 'f'), ('alipay_cert_path', '支付宝证书路径', 'text', '', '/upload/files/zfb/alipayCertPublicKey_RSA2.crt', 1401, '支付宝证书路径', 5, 'f', 'f'), ('alipay_enable', '是否启用', 'radio', '0:禁用|1:启用', '1', 1401, '登录支付宝商家(地址：https://b.alipay.com，需要配置ip白名单以及回调地址回调地址：https://demo.yinglianai.com)', 0, 'f', 'f'), ('alipay_logo', '支付宝图标', 'image', '', 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20231017/fae091baa9ea40e0b79e76bc0273aa3e.png', 1401, '', 255, 'f', 'f'), ('alipay_root_cert_path', '支付宝证书根路径', 'text', '', '/upload/files/zfb/alipayRootCert.crt', 1401, '支付宝证书根路径', 6, 'f', 'f'), ('alipay_rsa_private_key', '支付私钥', 'text', '', 'MIIEvwIBADANBgkqhkiG9w0BAQEFAASCBKkwggSlAgEAAoIBAQC5qkmZfDfsdjRJodPnqQQZUfHVQpbPUUTH+e7al6Jm3DOueSvpCIwMF3N22cQeviaGtRM1xCEe6iHHtQJyvXZDgOu68pmn0hBXNbMk0sXNWrR2Atujxk6FlISuIy9Jf3XrU1JVFsCIntDhBNEUo6OH5PmgdUNIycjUNysrnVhZss3+DyUaB+7CxqH0Y17/AZue/OgTeGkGO6/CKHZMAxKgivDqVNt72f9UNzSaA2ZoaQxzqBxDvQxOHkxutl1hrEUhIhPkXrsnXkOGkDZdsMBIjxp/Px862AYAOlBd5i4yGsGz9a43J2KyRsOe78S7YwORmFg5JtH990JDYGIusWWNAgMBAAECggEAZWgX6OgK13E8X9cumUIcRgQW1QcYvcVCjwL4rZXSkuHErI/sJsyPSW9plkmcr7nl6v9trZkhCfSRXLWFz8uhk38Pwb0Npba7TBa9cOhaNy5KkIZBFrOSYa1bxozbIAapDk4lEuppYHV12uE5nU8/W1L58OT7Sf9EXHyBbMH05pAuxwUCCeo/WyPxSQ6PWRv/xt2+4Xu9ogWcAL6MsxsiE6QjlYo3QuViawKbEj9sUPBW3poyMrjTNpK64x0gdjK1lOcJY0gCQcJsKoa2+AMo1MXxCe8Su2MRC9Nb2SuhlTv6eoockaUylvsP3Na2N6HHCEEQyHNsU8hfb1CSKwDUQQKBgQDrupqIhpFFbV7xU6TdzyK/aIsh3swmibWtuszpLjQ2eV1B30zfwSyiAPzFZCFlXZyrOego73sjhDgTRD267Zm70Nk4KFqB1Qj6KLoDRs2Cfkp/mdUro49a1Ts0o1owDjYEpIPYxYZOGkX8NDtycCIkOvqqJa6aS3qOlIhR5wYRfQKBgQDJoZFtC6QUsbgELs1c/nEUkB4ZfLzNE4+2eWWYrR/5jHfnZuBikI4v/J6NaeqCvsxaQMIVSzXQ5+T/PooH6DPk5UnoV0IyqGLnes9F5pN6YYYYhOCo/KJMq+fNhQMNFqiZzE5fym2XuoNdkC0HnoIK173c7I4TPioljLN6frPhUQKBgQChLg956GEuUpFHe0TQcVA2BnqTpy5571EtP/vaOMB0utk8MD31BLXK89fh9AwtritwnICUdOMCruZUriVzSgEC/dN45Ya1HYAs5GoD0Ya1gjrYMswiMYzUs9XusP76uszOsdqA/tZNUwOlZeV74xZFJZq9elR/pbpgAUmQjuGEVQKBgQCldNrUY9ASVz/M1ucYn4cFu7mnao+3rYypzXaMUczCR/2Auw/4cezr/d3R549UGOOyUB+zv5L6ycBFn/k+wdILzAfZC/m7figjEckS8EInE+4pIqkEosNALXS7VqIJVIWoJ1pNCtzhvGDeH1iEPxMxeJZJuyhfLA0D4TDKnTxY8QKBgQDXXPoWCwV8Xm69kIF031agU+ZuzEPxFXPqFBaXvmJEckZtYZoBINPqHPpNUKRE4HpXSJcHubY6Se2XCa25L6CQLhtQQD+AT0bwPkmNPQE5jjf9+NgteVd+4/aeiwoLZtQ8LU4riJdjaHfipYizLUzZ/Lx/1tVaihW1I73aMP8KzA==', 1401, '支付私钥（开放平台助手生成，RSA2 PKCS1格式）', 3, 'f', 'f'), ('alipay_rsa_public_key', '支付公钥', 'text', '', 'MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAuapJmXw37HY0SaHT56kEGVHx1UKWz1FEx/nu2peiZtwzrnkr6QiMDBdzdtnEHr4mhrUTNcQhHuohx7UCcr12Q4DruvKZp9IQVzWzJNLFzVq0dgLbo8ZOhZSEriMvSX9161NSVRbAiJ7Q4QTRFKOjh+T5oHVDSMnI1DcrK51YWbLN/g8lGgfuwsah9GNe/wGbnvzoE3hpBjuvwih2TAMSoIrw6lTbe9n/VDc0mgNmaGkMc6gcQ70MTh5MbrZdYaxFISIT5F67J15DhpA2XbDASI8afz8fOtgGADpQXeYuMhrBs/WuNydiskbDnu/Eu2MDkZhYOSbR/fdCQ2BiLrFljQIDAQAB', 1401, '支付公钥（开放平台网站支付宝公钥，不是应用公钥，RSA2格式）', 2, 'f', 'f'), ('aliyun_access_key_id', '阿里云accessId', 'text', '', '', 35, '', 13, 'f', 'f'), ('aliyun_access_key_secret', '阿里云 accessSecret', 'text', '', '', 35, '', 13, 'f', 'f'), ('aliyun_bucket', '阿里云bucket', 'text', '', 'kuteshop', 35, '', 234, 'f', 'f'), ('aliyun_default_dir', '上传目录', 'readonly', '', 'modulithshop', 35, '上传目录', 255, 'f', 'f'), ('aliyun_endpoint', '阿里云endpoint', 'text', '', 'oss-accelerate.aliyuncs.com', 35, '', 14, 'f', 'f'), ('aliyun_live_app_name', 'live', 'text', '', 'yinglianailive', 16, '', 255, 'f', 'f'), ('aliyun_live_auth_key_live', 'live', 'text', '', 'qbd4qSBoc1', 16, '', 255, 'f', 'f'), ('aliyun_live_auth_key_push', 'live', 'text', '', 'ZrwNe4qMp8', 16, '', 255, 'f', 'f'), ('aliyun_live_callback', '阿里云直播回调', 'text', '', '/mobile/sns/Live/aliLiveCallback', 16, '', 255, 'f', 'f'), ('aliyun_live_live_domain', 'live', 'text', '', 'rtmp://live.yinglianai.com', 16, '', 255, 'f', 'f'), ('aliyun_live_oss_domain', '阿里云直播OSS', 'text', '', 'oss-accelerate.aliyuncs.com', 16, '', 255, 'f', 'f'), ('aliyun_live_push_domain', 'live', 'text', '', 'rtmp://push.yinglianai.com', 16, '', 255, 'f', 'f'), ('aliyun_record_callback', '阿里云直播回放', 'text', '', '/mobile/sns/Live/aliRecordCallback', 35, '', 255, 'f', 'f'), ('aliyun_regionid', '阿里云regionid', 'text', '', 'cn-shanghai', 35, '', 11, 'f', 'f'), ('apple_status', 'connect', 'text', '', '1', 11, '', 255, 'f', 'f'), ('app_android_last_note', 'app', 'text', '', '1、修复bug \n 2、机型适配', 0, '', 255, 'f', 'f'), ('app_android_last_url', 'app', 'text', '', 'https://p.yinglianai.com/zhongcaiedu/Android.apk', 0, '', 255, 'f', 'f'), ('app_android_last_version', 'app', 'text', '', '3.0.3', 0, '', 255, 'f', 'f'), ('app_ios_last_note', 'app', 'text', '', '', 0, '', 255, 'f', 'f'), ('app_ios_last_url', 'app', 'text', '', 'https://apps.apple.com/cn/app/%E9%9A%8F%E5%95%86%E4%B9%90%E8%B4%AD/id1512547393', 0, '', 255, 'f', 'f'), ('app_ios_last_version', 'app', 'text', '', '', 0, '', 255, 'f', 'f'), ('app_member_center', '', 'text', '', '{"page_type":3,"page_tpl":0,"Id":100,"PageTitle":"个人中心","AppId":8,"PageCode":"{\"type\":2,\"list\":[{\"id\":1,\"name\":\"我的拼团\",\"cat\":1,\"color\":\"#DB384C\",\"icon\":\"icon-gouwu\",\"url\":\"/activity/fightgroup/order\",\"isShow\":true,\"FeatureKey\":\"FightGrp\"},{\"id\":36,\"name\":\"售后服务\",\"cat\":1,\"color\":\"#44afa4\",\"icon\":\"zc zc-tuihuanhuo\",\"url\":\"/member/member/returnlist\",\"isShow\":true,\"FeatureKey\":\"service\"},{\"id\":4,\"name\":\"我的砍价\",\"cat\":1,\"color\":\"#ffc333\",\"icon\":\"icon-kanjia\",\"url\":\"/activity/cutprice/userlist\",\"isShow\":true,\"FeatureKey\":\"CutPrice\"},{\"id\":44,\"name\":\"签到\",\"cat\":1,\"color\":\"#ffc333\",\"icon\":\"icon-edit\",\"url\":\"/member/member/sign\",\"isShow\":true,\"FeatureKey\":\"MemSign\"},{\"id\":6,\"name\":\"会员中心\",\"cat\":1,\"color\":\"#ffc333\",\"icon\":\"icon-zuanshi\",\"url\":\"/member/member/task\",\"isShow\":true,\"FeatureKey\":\"MemGrade\"},{\"id\":107,\"name\":\"商品收藏\",\"cat\":1,\"color\":\"#56ABE4\",\"icon\":\"icon-liwu\",\"url\":\"/member/member/favorites\",\"isShow\":true,\"FeatureKey\":\"FavProd\"},{\"id\":108,\"name\":\"我的足迹\",\"cat\":1,\"color\":\"#56ABE4\",\"icon\":\"zc zc-zuji\",\"url\":\"/member/member/browse\",\"isShow\":true,\"FeatureKey\":\"FavProd\"},{\"id\":8,\"name\":\"收货地址\",\"cat\":1,\"color\":\"#1BC2A6\",\"icon\":\"icon-shouhuodizhi\",\"url\":\"/member/address/list\",\"isShow\":true,\"FeatureKey\":\"UserAddress\"},{\"id\":120,\"name\":\"开票信息\",\"cat\":1,\"color\":\"#1BC2A6\",\"icon\":\"zc-caiwukaipiao\",\"url\":\"/member/invoice/list\",\"isShow\":true,\"FeatureKey\":\"UserInvoice\"},{\"id\":120,\"name\":\"我的发票\",\"cat\":1,\"color\":\"#1BC2A6\",\"icon\":\"zc-kaipiao\",\"url\":\"/member/invoice/order\",\"isShow\":true,\"FeatureKey\":\"OrderInvoice\"},{\"id\":21,\"name\":\"推广中心\",\"cat\":1,\"color\":\"#327eac\",\"icon\":\"zc zc-fenxiao\",\"url\":\"/member/fans/index\",\"isShow\":false,\"FeatureKey\":\"fenxiao\"},{\"id\":32,\"name\":\"帮助\",\"cat\":1,\"color\":\"#ac8dd5\",\"icon\":\"zc zc-bangzhu\",\"url\":\"/pagesub/article/list\",\"isShow\":true,\"FeatureKey\":\"Help\"},{\"id\":11,\"name\":\"清除缓存\",\"cat\":1,\"color\":\"#DB384C\",\"icon\":\"zc zc-qingchuhuancun\",\"url\":\"\",\"isShow\":true,\"FeatureKey\":\"CleanCacheKey\"}],\"titleType\":1}"}', 0, '', 255, 'f', 'f'), ('article_content_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('article_content_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('article_content_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('article_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('article_keywords', 'seo', 'text', '', '{keyword}文章', 0, '', 255, 'f', 'f'), ('article_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('auto_translate_enable', 'translate', 'text', '', '2', 15, '', 255, 'f', 'f'), ('b2b_flag', 'B2B批量下单', 'radio', '0:否|1:是', '0', 40, '', 255, 'f', 'f'), ('baidu_app_id', 'ai', 'text', '', '18108099', 0, '', 255, 'f', 'f'), ('baidu_client_ak', '浏览器端访问应用（AK）', 'text', '', 'h7rkDvchP7iOJBnX1OccQNL66G5aZBh6', 1433, '', 4, 'f', 'f'), ('baidu_client_id', '浏览器端应用编号', 'text', '', '', 1433, '百度地图应用编号', 3, 'f', 'f'), ('baidu_secret_id', 'ai', 'text', '', 'su3NxVz3yaBd698vugM9Fmzv', 0, '', 255, 'f', 'f'), ('baidu_secret_key', 'ai', 'text', '', 'uaW4p1AXHqPQRLqOB3PnfrPcAA8uo7yT', 0, '', 255, 'f', 'f'), ('baidu_translate_app_id', 'translate', 'text', '', '20190419000289623', 15, '', 255, 'f', 'f'), ('baidu_translate_app_key', 'translate', 'text', '', 'bvtRqM1eG1a6x6tUhfeH', 15, '', 255, 'f', 'f'), ('brand_content_description', 'seo', 'text', '', 'n{name}', 0, '', 255, 'f', 'f'), ('brand_content_keywords', 'seo', 'text', '', '123123', 0, '', 255, 'f', 'f'), ('brand_content_title', 'seo', 'text', '', 'e{sitename}', 0, '', 255, 'f', 'f'), ('brand_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('brand_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('brand_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('cache_enable', '启用缓存', 'radio', '0:关闭|1:开启', '0', 1, '', 27, 'f', 'f'), ('cache_expire', '缓存时长', 'number', '', '0', 1, '配置全局缓存时间（秒），默认留空为永久缓存', 27, 'f', 'f'), ('cancellation_agreement', '注销协议', 'ueditor', '', '<p>平台注销协议</p>', 32, '', 0, 'f', 'f'), ('category_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('category_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('category_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('chain_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('chat_global', '默认连接', 'radio', '0:禁用|1:启用', '0', 1423, '', 255, 'f', 'f'), ('circle_used_protocols_description', 'protocols', 'text', '', '<p>&nbsp; &nbsp;请您仔细阅读本须知的全部内容（特别是以<strong>粗体下划线</strong>标注的内容）。如果您不同意本须知的任意内容，您应当停止使用本产品。</p>

<p>1、&ldquo;圈子&rdquo;是本公司开设的一个供商城用户（以下简称&ldquo;用户&rdquo;或&ldquo;您&rdquo;）交流购物体验等信息的网络社区。<strong>您使用&ldquo;圈子&rdquo;产品需遵守本须知，并遵守本公司公布的操作流程和规则。</strong></p>

<p>2、&ldquo;圈子&rdquo;产品的功能和产品提供方式由本公司自行决定，后续本公司可能调整产品名称和产品运行的域名等。<strong>本须知适用于&ldquo;圈子&rdquo;产品的调整、改进版本和附加功能。</strong></p>

<p>3、您可以通过本产品创建网络关系圈子，其他感兴趣的用户可以加入您创建的圈子。您应当遵守任何适用的法律之规定，并自觉尊重和维护其他参与者的合法权利。您不得以任何形式开展违法活动、侵犯他人合法权益、损害本公司或其他公司的合法利益，否则您需为此自行承担法律责任。<strong>您同意本公司无需为产品使用者的违法或侵权等行为承担任何责任。</strong></p>

<p>4、您同意并保证通过本产品上传、发布的文字、图片等全部信息素材符合相关法律的规定。您保证素材内容以及素材所含链接指向的内容的合法性和正当性，不侵犯他人的肖像权、名誉权、知识产权、隐私权等合法权益，也不会侵犯法人或其他团体的商业秘密等合法权益。</p>

<p>5、<strong>您使用本产品可能需要提供关于您的个人资料、肖像、联系方式等个人信息。您了解并同意，在使用本产品过程中关于您的个人信息可能会通过网络等渠道进行传播。</strong></p>

<p>6、您通过本产品上传、发布素材，即意味着<strong>您同意向本公司提供免费的、永久性的、不可撤销的权利和许可，使本公司可以在全球范围内复制、发行、展示、演绎和通过信息网络等渠道使用您上传的素材和信息</strong>，例如将您提供的图片发布于活动页面或平面媒体中。</p>

<p>7、本公司无法事先了解您上传素材的真实性和合法性。如您上传的素材被发现不适宜展示或遭受他人举报或投诉的，本公司有权立即删除或进行屏蔽从而停止该素材的继续传播。<strong>如果您违反本须知的内容、有关协议或规则等的，本公司有权删除相关素材并有权拒绝您继续使用产品，届时您无权要求本公司进行补偿或赔偿。</strong></p>

<p>8、您使用本产品应同时遵守《用户服务协议》、本公司公布的各项规则以及本公司发布的关于本产品的特别规则和制度。</p>

<p>9、第三方可能通过分公司其他产品或本产品知悉并使用您上传的素材、个人信息或进而侵犯您的合法权利。<strong>本公司提醒您注意和谨防网络诈骗以及其他可能对您不利的行动和信息，但本公司对第三方的侵权、违法等行为不承担赔偿等法律责任。</strong>您承诺合法使用并善待其他用户上传的素材和信息。</p>

<p>10、您应自行对上传的素材进行备份。本公司可能按照本须知删除或屏蔽素材，相关系统亦可能遭受网络攻击或网络故障，类似或其他情况均可能使您上传的素材丢失或故障，对此本公司将尽力避免但不做任何保证。</p>

<p>11、<strong>如您因使用本产品与本公司发生纠纷的，您同意由本公司住所地人民法院管辖审理。</strong></p>

<p>12、<strong>本公司有权更新、修改本须知以及有关规则、流程等相关文件的内容，本公司在法律允许的范围内负责对本须知进行说明和解释</strong>。如您对修改存有异议，您有权选择不再继续使用本产品，但您在此前的行为仍受本须知以及相关文件最新的修改版本的约束。</p>
', 0, '', 255, 'f', 'f'), ('client_cache', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('client_cache_expire', 'plantform', 'radio', '0:禁用|1:启用', '3600', 21, '', 255, 'f', 'f'), ('closed_reason', '关闭原因', 'textarea', '', '维护', 1, '', 240, 'f', 'f'), ('config_encryption', 'secure', 'text', '', '2WRZC8FkF8PT7376IX2snJNbuAmzcNCPVwSEYD0tYC14hbIvGIRFxPRwmCVckEaRZSztIE6yGz86gKUD1Q8VeqtHUJH9zVMad9EWUFxjspcPfJprrpiYHXrW7qb2wHSCsRH9RAAJT32QYwVuIbHs97ZUgRtK04eKsi9DzPr0HmfsAi2UPsvpEZy6oRfSTLlTpXeGrvUfbIqnNGSxjiQD6IjAJBxG9zlpB0onZzoYeIMdM5mMXntmc1yX3qs6NsvaNcBCCPo6Trp5jOuww2BKPWD6cNgiPCMlr8zw979THypkqy9acj3LBtjP1K2Q8DAdRUB7J2vqAs3IoiebWe1N7RYgyWhiBwQU0g61nYUvNF7HsaKA4uySjIQ5wB7ay7kQYmQs4cA29aKoDgbuJKdIhSrnsa64Aj5z1ciU0IqZgEE90fSXIRiXYP6daeJm4tNSi43fhGoVSMW3WP5RJ6ZRjxNVeiUO5bhdeaSmlGs6gh4m6aeVR8NiPkjR3sa8DPHP17XWl8S61S2HA2HWNKne3Plv38NvWBuFXewYqWrJFR2W1XJepwtNEOuTWt18pbDYROZ0HvyDMJInW1fdQeLmGlcFLlQJ5qnEMD42AlUap1Jfp4jI3JSllPvyl9yL2Slp0xNuLPhjghg2txJ5k9FECBnmLVuiigvWFCtXJxR6bvebgpbW2BMRapOjeFPeB4hPFbk5FS3aZXvZ4rqjHHtBfwBNBUmM70Y8h8Iwx52LpJGJgtXztdVpccITCy9PfTRT806rkX3aAOFPtsMGn3dRTpIJkygR0Nd7oC4wHQw8eOZ1OEeAjBu1ygUDcLfr1RyZAZFYWLiN3LjrnLSjJOITUnxGOVUspBHwspar9CghmX34CItEje3ziyApMu7dS3HsY67yUZItcJwsgD40dBSS8JxZCm1ZSaOHWMJcbyn2ud6hOyuRzXLIkJQa6opYnfCWUOcvrRZdZuV9ILD0P2YMtpmjmsfmtbFCjKZNy0LsdOVABCA5YrkvSVWTEPdkjYQK', 0, '', 255, 'f', 'f'), ('config_error_display', 'error_reporting', 'text', '', 'on', 0, '', 255, 'f', 'f'), ('config_error_filename', 'error_reporting', 'text', '', 'error.log', 0, '', 255, 'f', 'f'), ('config_error_log', 'error_reporting', 'text', '', 'on', 0, '', 255, 'f', 'f'), ('config_maintenance', 'secure', 'text', '', '0', 0, '', 255, 'f', 'f'), ('config_meta_description', 'meta', 'text', '', 'QianyiShop  中文专业版，成都光大网络科技有限公司出品，产品官方网站  ', 0, '', 255, 'f', 'f'), ('config_meta_keyword', 'meta', 'text', '', 'QianyiShop  中文专业版，成都光大网络科技有限公司出品，产品官方网站 ', 0, '', 255, 'f', 'f'), ('config_meta_title', 'meta', 'text', '', 'QianyiShop 中文专业版', 0, '', 255, 'f', 'f'), ('config_robots', 'secure', 'text', '', 'abot
dbot
ebot
hbot
kbot
lbot
mbot
nbot
obot
pbot
rbot
sbot
tbot
vbot
ybot
zbot
bot.
bot/
_bot
.bot
/bot
-bot
:bot
(bot
crawl
slurp
spider
seek
accoona
acoon
adressendeutschland
ah-ha.com
ahoy
altavista
ananzi
anthill
appie
arachnophilia
arale
araneo
aranha
architext
aretha
arks
asterias
atlocal
atn
atomz
augurfind
backrub
bannana_bot
baypup
bdfetch
big brother
biglotron
bjaaland
blackwidow
blaiz
blog
blo.
bloodhound
boitho
booch
bradley
butterfly
calif
cassandra
ccubee
cfetch
charlotte
churl
cienciaficcion
cmc
collective
comagent
combine
computingsite
csci
curl
cusco
daumoa
deepindex
delorie
depspid
deweb
die blinde kuh
digger
ditto
dmoz
docomo
download express
dtaagent
dwcp
ebiness
ebingbong
e-collector
ejupiter
emacs-w3 search engine
esther
evliya celebi
ezresult
falcon
felix ide
ferret
fetchrover
fido
findlinks
fireball
fish search
fouineur
funnelweb
gazz
gcreep
genieknows
getterroboplus
geturl
glx
goforit
golem
grabber
grapnel
gralon
griffon
gromit
grub
gulliver
hamahakki
harvest
havindex
helix
heritrix
hku www octopus
homerweb
htdig
html index
html_analyzer
htmlgobble
hubater
hyper-decontextualizer
ia_archiver
ibm_planetwide
ichiro
iconsurf
iltrovatore
image.kapsi.net
imagelock
incywincy
indexer
infobee
informant
ingrid
inktomisearch.com
inspector web
intelliagent
internet shinchakubin
ip3000
iron33
israeli-search
ivia
jack
jakarta
javabee
jetbot
jumpstation
katipo
kdd-explorer
kilroy
knowledge
kototoi
kretrieve
labelgrabber
lachesis
larbin
legs
libwww
linkalarm
link validator
linkscan
lockon
lwp
lycos
magpie
mantraagent
mapoftheinternet
marvin/
mattie
mediafox
mediapartners
mercator
merzscope
microsoft url control
minirank
miva
mj12
mnogosearch
moget
monster
moose
motor
multitext
muncher
muscatferret
mwd.search
myweb
najdi
nameprotect
nationaldirectory
nazilla
ncsa beta
nec-meshexplorer
nederland.zoek
netcarta webmap engine
netmechanic
netresearchserver
netscoop
newscan-online
nhse
nokia6682/
nomad
noyona
nutch
nzexplorer
objectssearch
occam
omni
open text
openfind
openintelligencedata
orb search
osis-project
pack rat
pageboy
pagebull
page_verifier
panscient
parasite
partnersite
patric
pear.
pegasus
peregrinator
pgp key agent
phantom
phpdig
picosearch
piltdownman
pimptrain
pinpoint
pioneer
piranha
plumtreewebaccessor
pogodak
poirot
pompos
poppelsdorf
poppi
popular iconoclast
psycheclone
publisher
python
rambler
raven search
roach
road runner
roadhouse
robbie
robofox
robozilla
rules
salty
sbider
scooter
scoutjet
scrubby
search.
searchprocess
semanticdiscovery
senrigan
sg-scout
shai''hulud
shark
shopwiki
sidewinder
sift
silk
simmany
site searcher
site valet
sitetech-rover
skymob.com
sleek
smartwit
sna-
snappy
snooper
sohu
speedfind
sphere
sphider
spinner
spyder
steeler/
suke
suntek
supersnooper
surfnomore
sven
sygol
szukacz
tach black widow
tarantula
templeton
/teoma
t-h-u-n-d-e-r-s-t-o-n-e
theophrastus
titan
titin
tkwww
toutatis
t-rex
tutorgig
twiceler
twisted
ucsd
udmsearch
url check
updated
vagabondo
valkyrie
verticrawl
victoria
vision-search
volcano
voyager/
voyager-hc
w3c_validator
w3m2
w3mir
walker
wallpaper
wanderer
wauuu
wavefire
web core
web hopper
web wombat
webbandit
webcatcher
webcopy
webfoot
weblayers
weblinker
weblog monitor
webmirror
webmonkey
webquest
webreaper
websitepulse
websnarf
webstolperer
webvac
webwalk
webwatch
webwombat
webzinger
whizbang
whowhere
wild ferret
worldlight
wwwc
wwwster
xenu
xget
xift
xirq
yandex
yanga
yeti
yodao
zao
zippp
zyborg', 0, '', 255, 'f', 'f'), ('config_secure', 'secure', 'text', '', '0', 0, '', 255, 'f', 'f'), ('Content-Security-Policy', 'security', 'text', '', '', 1425, '', 255, 'f', 'f'), ('copyright', '版权信息', 'text', '', '© Copyright 2012-2022 MallSuite版权所有', 1, '', 22, 'f', 'f'), ('credit_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('date_format', '日期格式', 'text', '', 'Y-m-d', 1, '', 100, 'f', 'f'), ('default_image', '默认图片', 'image', '1', 'http://mallsuite.oss-accelerate.aliyuncs.com/mall/images/media/store/1266/20220707/d88059d3cd4e4d158b53b0f61daff241.png', 1, '', 13, 'f', 'f'), ('default_shipping_district', '默认区域', 'area', '', '320000,321300,321302', 39, '消费者默认收货区域，商品详情页显示及O2O默认城市显示', 255, 'f', 'f'), ('delivery_time_enable', 'plantform', 'text', '', '0', 16, '', 255, 'f', 'f'), ('dinghuo_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('distribution_protocols_description', 'protocols', 'text', '', '<p>121212</p>', 0, '', 255, 'f', 'f'), ('distribution_user_auto_active', 'distribution', 'text', '', '1', 0, '', 255, 'f', 'f'), ('donwload_app_enable', 'frontend', 'text', '', 'true', 0, '', 255, 'f', 'f'), ('edu_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('email_addr', 'email', 'text', '', 'chy254228@163.com', 12, '', 255, 'f', 'f'), ('email_debug', 'email', 'text', '', '2', 12, '', 255, 'f', 'f'), ('email_fromname', 'email', 'text', '', '颖链', 12, '', 255, 'f', 'f'), ('email_host', 'email', 'text', '', 'smtp.163.com', 12, '', 255, 'f', 'f'), ('email_id', 'email', 'text', '', 'chy254228', 12, '', 255, 'f', 'f'), ('email_pass', 'email', 'text', '', 'RVIWCIHTKNTDKVAY', 12, '', 255, 'f', 'f'), ('email_port', 'email', 'text', '', '465', 12, '', 255, 'f', 'f'), ('email_secure', 'email', 'text', '', '2', 12, '', 255, 'f', 'f'), ('email_test', 'email', 'text', '', 'chenhaiyin25@163.com', 12, '', 255, 'f', 'f'), ('esearch_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('evaluation_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('exp_consume_max', '每单最多增加', 'number', '', '500', 1424, '', 255, 'f', 'f'), ('exp_consume_rate', '消费额与增加比例', 'number', '', '0.1', 1424, '消费额与赠送比例。 获得额度 = 消费额度 * 赠送比例。 如果填写100， 用户消费1元，则赠送100经验值！', 255, 'f', 'f'), ('exp_evaluate_good', '评论增加', 'number', '', '50', 1424, '', 255, 'f', 'f'), ('exp_login', '登录增加', 'number', '', '50', 1424, '', 255, 'f', 'f'), ('exp_reg', '注册增加', 'number', '', '0', 1424, '', 255, 'f', 'f'), ('facebook_app_id', 'connect', 'text', '', '1aaa', 11, '', 255, 'f', 'f'), ('facebook_app_key', 'connect', 'text', '', '1aa', 11, '', 255, 'f', 'f'), ('facebook_status', 'connect', 'text', '', '0', 11, '', 255, 'f', 'f'), ('fb_app_id', 'connect', 'text', '', 'afdfdaf', 11, '', 255, 'f', 'f'), ('fb_app_key', 'connect', 'text', '', 'fdfadf', 11, '', 255, 'f', 'f'), ('fb_callback_url', 'connect', 'text', '', '', 11, '', 255, 'f', 'f'), ('fb_status', 'connect', 'text', '', '2', 11, '', 255, 'f', 'f'), ('force_bind_mobile', '强制绑定手机', 'text', '', '0', 4, '', 255, 'f', 'f'), ('friendly_url_flag', '系统参数', 'text', '', '1', 0, '', 255, 'f', 'f'), ('frontend_enable', 'frontend', 'text', '', 'mp_alipay,mp_baidu,wechat,mp_weixin,app,h5', 0, '', 255, 'f', 'f'), ('fx_level_config', 'distribution', 'text', '', '[{"user_level_fans_store":0,"user_level_rate":100,"user_level_fans_user":0,"user_level_exp_reduction":0,"user_level_annual_fee":0,"user_level_time":"2021-07-30 17:57:16","user_level_spend":0,"user_level_is_buildin":0,"user_level_product_id":"0","user_level_name":"v1","user_level_logo":"https://test.yinglianai.com/account/static/src/default/images/user_level/vip_icon1.png","user_level_fans_vip":0,"user_level_fx_rate":100,"user_level_validity":0,"user_level_exp":1,"user_level_privilege":"","user_level_fans_team":0,"user_level_id":1001,"plantform_fx_cps_rate_1":"10","plantform_fx_cps_rate_2":"5","plantform_fx_cps_rate_3":"5"},{"user_level_fans_store":0,"user_level_rate":100,"user_level_fans_user":0,"user_level_exp_reduction":0,"user_level_annual_fee":0,"user_level_time":"2021-12-29 11:32:16","user_level_spend":0,"user_level_is_buildin":0,"user_level_product_id":"0","user_level_name":"v2","user_level_logo":"https://test.yinglianai.com/account/static/src/default/images/user_level/vip_icon2.png","user_level_fans_vip":0,"user_level_fx_rate":100,"user_level_validity":0,"user_level_exp":10,"user_level_privilege":"","user_level_fans_team":0,"user_level_id":1002,"plantform_fx_cps_rate_1":"10","plantform_fx_cps_rate_2":"5","plantform_fx_cps_rate_3":"5"},{"user_level_fans_store":0,"user_level_rate":90,"user_level_fans_user":0,"user_level_exp_reduction":0,"user_level_annual_fee":0,"user_level_time":"2021-07-30 18:37:29","user_level_spend":0,"user_level_is_buildin":0,"user_level_product_id":"0","user_level_name":"v3","user_level_logo":"https://test.yinglianai.com/account/static/src/default/images/user_level/vip_icon3.png","user_level_fans_vip":0,"user_level_fx_rate":100,"user_level_validity":0,"user_level_exp":110,"user_level_privilege":"","user_level_fans_team":0,"user_level_id":1003,"plantform_fx_cps_rate_1":"15","plantform_fx_cps_rate_2":"10","plantform_fx_cps_rate_3":"5"},{"user_level_fans_store":0,"user_level_rate":100,"user_level_fans_user":0,"user_level_exp_reduction":0,"user_level_annual_fee":0,"user_level_time":"2021-04-09 15:22:01","user_level_spend":0,"user_level_is_buildin":0,"user_level_product_id":"0","user_level_name":"v4","user_level_logo":"https://test.yinglianai.com/account/static/src/default/images/user_level/vip_icon4.png","user_level_fans_vip":0,"user_level_fx_rate":100,"user_level_validity":0,"user_level_exp":11110,"user_level_privilege":"","user_level_fans_team":0,"user_level_id":1004,"plantform_fx_cps_rate_1":"15","plantform_fx_cps_rate_2":"10","plantform_fx_cps_rate_3":"5"},{"user_level_fans_store":0,"user_level_rate":100,"user_level_fans_user":0,"user_level_exp_reduction":0,"user_level_annual_fee":0,"user_level_time":"2019-12-24 19:50:47","user_level_spend":0,"user_level_is_buildin":0,"user_level_product_id":"0","user_level_name":"v5","user_level_logo":"https://test.yinglianai.com/account/static/src/default/images/user_level/vip_icon5.png","user_level_fans_vip":0,"user_level_fx_rate":100,"user_level_validity":0,"user_level_exp":1111000,"user_level_privilege":"","user_level_fans_team":0,"user_level_id":1005,"plantform_fx_cps_rate_1":"15","plantform_fx_cps_rate_2":"10","plantform_fx_cps_rate_3":"5"},{"user_level_fans_store":0,"user_level_rate":100,"user_level_fans_user":100,"user_level_exp_reduction":0,"user_level_annual_fee":0,"user_level_time":"2022-04-24 12:24:44","user_level_spend":0,"user_level_is_buildin":0,"user_level_product_id":"0","user_level_name":"v6","user_level_logo":"https://test.yinglianai.com/account/static/src/default/images/user_level/vip_icon_un.png","user_level_fans_vip":0,"user_level_fx_rate":100,"user_level_validity":0,"user_level_exp":3333333,"user_level_privilege":"","user_level_fans_team":0,"user_level_id":1006,"plantform_fx_cps_rate_1":"20","plantform_fx_cps_rate_2":"15","plantform_fx_cps_rate_3":"10"}]', 0, '', 255, 'f', 'f'), ('fx_settle_type', '结算节点', 'radio', 'paid:支付完成|receive:确认收货', 'receive', 9, '', 255, 'f', 'f'), ('gb_content_description', 'seo', 'text', '', '团购{sitename}{name}', 0, '', 255, 'f', 'f'), ('gb_content_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('gb_content_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('gb_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('gb_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('gb_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('google_app_id', 'connect', 'text', '', '11', 11, '', 255, 'f', 'f'), ('google_app_key', 'connect', 'text', '', '11', 11, '', 255, 'f', 'f'), ('google_callback_url', 'connect', 'text', '', 'https://test.suteshop.com/account.php/Connect_Google/callback', 11, '', 255, 'f', 'f'), ('google_status', 'connect', 'text', '', '2', 11, '', 255, 'f', 'f'), ('gzipcompress', '系统参数', 'text', '', '1', 0, '', 255, 'f', 'f'), ('hall_b2b_enable', '供需大厅菜单', 'radio', '0:否|1:是', '0', 40, '', 255, 'f', 'f'), ('hall_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('huawei_access_key', '华为access_key', 'text', '', '', 37, '', 32, 'f', 'f'), ('huawei_bucket', '华为bucket', 'text', '', '', 37, '', 35, 'f', 'f'), ('huawei_domain', '华为domain', 'text', '', '', 37, '', 31, 'f', 'f'), ('huawei_endpoint', '华为endpoint', 'text', '', '', 37, '', 34, 'f', 'f'), ('huawei_secret_key', '华为secret_key', 'text', '', '', 37, '', 33, 'f', 'f'), ('icp_number', '备案号', 'text', '', '沪ICP备18022949号-1-1', 1, '', 20, 'f', 'f'), ('im_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 1423, '', 255, 'f', 'f'), ('im_offline_msg', 'im', 'text', '', '我不在线，欢迎留言！', 0, '', 255, 'f', 'f'), ('index_banner_pc_enable', 'pop', 'text', '', '1', 0, '', 255, 'f', 'f'), ('index_banner_pc_html', 'pop', 'text', '', '  <div id="login" style=" background: #090359;">
    <div class="login_img">
    <a>  <img src="http://mallsuite.oss-accelerate.aliyuncs.com/mall/images/media/plantform/20220727/98b4dc4a587a4fa6a95337d47bc9f064.jpg" alt="" /></a>

    </div>
  </div>', 0, '', 255, 'f', 'f'), ('index_pop_pc_enable', 'pop', 'text', '', '1', 0, '', 255, 'f', 'f'), ('index_pop_pc_img', 'pop', 'text', '', 'http://mallsuite.oss-accelerate.aliyuncs.com/mall/images/media/plantform/20220727/bf83063fe4bd45a2a1b8462e12af7dac.png', 0, '', 255, 'f', 'f'), ('index_pop_pc_index', 'pop', 'text', '', '10111', 0, '', 255, 'f', 'f'), ('index_pop_pc_url', 'pop', 'text', '', 'https://demo.mallsuite.cn/pc/#/index', 0, '', 255, 'f', 'f'), ('index_pop_wap_enable', 'pop', 'text', '', '1', 0, '', 255, 'f', 'f'), ('index_pop_wap_img', 'pop', 'text', '', 'https://test.suteshop.com/image.php/shop/data/upload/media/user/10001/image/20210122/1611305867399088.png', 0, '', 255, 'f', 'f'), ('index_pop_wap_url', 'pop', 'text', '', '/pagesub/diy-page/diy-page?id=1611141316254', 0, '', 255, 'f', 'f'), ('info_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('invoice_enable', '发票功能启用', 'radio', '0:禁用|1:开启', '', 8, '', 255, 'f', 'f'), ('invoice_special_enable', '专用发票功能开启|关闭', 'radio', '0:禁用|1:开启', '1,2,3,4,5,6,7', 8, '', 255, 'f', 'f'), ('invoice_tips', '发票提示', 'text', '', '1.订单支付后365日内可申请发票。  2.开票满200包邮，低于200需要自付邮费。  3.申请增值税普通发票预计1周内可寄出快递，若遇月底可能会延迟7个工作日左右。申请增值税专用发票1个月内可寄出快递。', 1427, 'pc提交订单页发票文字', 255, 'f', 'f'), ('invoicing_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('kefu_type_id', '小程序客服类型', 'radio', '0:内置客服|1:微信客服（公众号或小程序客服）', '1', 1423, '', 255, 'f', 'f'), ('kuaidi100_app_id', 'logistics', 'text', '', '15F0A847ADF70BC261A45019B5F3DAA7', 10, '', 255, 'f', 'f'), ('kuaidi100_app_key', 'logistics', 'text', '', 'sfhiJkEO8429', 10, '', 255, 'f', 'f'), ('kuaidiniao_app_key', 'logistics', 'text', '', 'fb39b19b-a139-43f5-820b-40fcd75279ae', 10, '', 255, 'f', 'f'), ('kuaidiniao_e_business_id', 'logistics', 'text', '', '1745287', 10, '', 255, 'f', 'f'), ('language_id', '默认语言', 'text', '', '1001', 1, '', 98, 'f', 'f'), ('licence_key', '授权证书', 'text', '', '2+WJU0eC2hmoby4Fx3PHTu1dT1IRV5wMIp24otk29WtRThXgdzWPSyHdl0oeNkFNATwI8m+EXBJPAsd0Bo/WpyVkPzFOz7WAh1AMmYmFN1tI7nMCTWC2UmyP+cBuZukq0AalVfbMyzb9ll+t5LGwGD44DKS3CdsEIhqJEr1JUFCsj/D92lK0XB2pyZgyJCnQxDj2dapPbgsNXzsePheIaqQ3v2YHGViQ11ypUJDCwqO57HcNQLLXW0P0v2tCdGzkY9oi3G4Z1mC2ob15cim4baKgnkHBjg5RgvHqkNd1PC+ePeiwHDdDN7nToM3rOFFzt84+G4twZcBI335Gjyu/yg==', 1425, '', 255, 'f', 'f'), ('live_enable', 'plantform', 'text', '', '1', 16, '', 255, 'f', 'f'), ('live_mode_aliyun', '阿里云直播', 'radio', '0:未开启|1:开启', '1', 16, '', 11, 'f', 'f'), ('site_description', 'seo', 'text', '', '{site_meta_description} 网上超市，最经济实惠的网上购物商城，用鼠标逛超市，不用排队，方便实惠送上门，网上购物新生活。', 0, '', 255, 'f', 'f'), ('live_mode_xcx', '小程序直播功能', 'radio', '0:未开启|1:开启', '0', 16, '请谨慎选择是否有开通小程序直播功能，否则将影响小程序的发布 可前往 <a href="https://doc.crmeb.com/pro/crmebprov2/1192" target="_blank">帮助文档</a> 查看如何开通直播功能', 1, 'f', 'f'), ('live_product_bind_num', 'live', 'text', '', '10', 16, '', 255, 'f', 'f'), ('live_push_mode', 'live', 'text', '', 'HD', 16, '', 255, 'f', 'f'), ('live_push_mode_SD', 'live', 'text', '', '2', 16, '', 255, 'f', 'f'), ('live_virtual_click_enable', 'live', 'text', '', '1', 16, '', 255, 'f', 'f'), ('live_virtual_like_enable', 'live', 'text', '', '1', 16, '', 255, 'f', 'f'), ('loadctrl', '系统参数', 'text', '', '80', 0, '', 255, 'f', 'f'), ('logistics_channel', 'logistics', 'text', '', '1', 10, '', 255, 'f', 'f'), ('minify', 'security', 'text', '', '0', 1425, '', 255, 'f', 'f'), ('mobile_status', 'connect', 'text', '', '1', 11, '', 255, 'f', 'f'), ('money_pay_enable', '是否启用', 'radio', '0:禁用|1:启用', '1', 1406, '余额支付请选择开启或关闭', 0, 'f', 'f'), ('money_pay_logo', '余额支付图标', 'image', '', '', 1406, '', 255, 'f', 'f'), ('mp_id', 'wechat', 'text', '', 'gh_8c3e1109ecfd', 4, '', 255, 'f', 'f'), ('multilang_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('multishop_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('multi_currency_enable', 'translate', 'text', '', '0', 15, '', 255, 'f', 'f'), ('o2o_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('offline_pay_enable', '是否启用', 'radio', '0:禁用|1:启用', '0', 1422, '线下支付请选择开启或关闭', 0, 'f', 'f'), ('offline_pay_logo', '线下支付图标', 'image', '', '', 1422, '', 255, 'f', 'f'), ('open_store_description', 'protocols', 'text', '', '<p>使用本公司服务所须遵守的条款和条件。<br />
<br />
1.用户资格<br />
本公司的服务仅向适用法律下能够签订具有法律约束力的合同的个人提供并仅由其使用。在不限制前述规定的前提下，本公司的服务不向18周岁以下或被临时或无限期中止的用户提供。如您不合资格，请勿使用本公司的服务。此外，您的账户（包括信用评价）和用户名不得向其他方转让或出售。另外，本公司保留根据其意愿中止或终止您的账户的权利。<br />
<br />
2.您的资料（包括但不限于所添加的任何商品）不得：<br />
*具有欺诈性、虚假、不准确或具误导性；<br />
*侵犯任何第三方著作权、专利权、商标权、商业秘密或其他专有权利或发表权或隐私权；<br />
*违反任何适用的法律或法规（包括但不限于有关出口管制、消费者保护、不正当竞争、刑法、反歧视或贸易惯例/公平贸易法律的法律或法规）；<br />
*有侮辱或者诽谤他人，侵害他人合法权益的内容；<br />
*有淫秽、色情、赌博、暴力、凶杀、恐怖或者教唆犯罪的内容；<br />
*包含可能破坏、改变、删除、不利影响、秘密截取、未经授权而接触或征用任何系统、数据或个人资料的任何病毒、特洛依木马、蠕虫、定时炸弹、删除蝇、复活节彩蛋、间谍软件或其他电脑程序；<br />
<br />
3.违约<br />
如发生以下情形，本公司可能限制您的活动、立即删除您的商品、向本公司社区发出有关您的行为的警告、发出警告通知、暂时中止、无限期地中止或终止您的用户资格及拒绝向您提供服务：<br />
(a)您违反本协议或纳入本协议的文件；<br />
(b)本公司无法核证或验证您向本公司提供的任何资料；<br />
(c)本公司相信您的行为可能对您、本公司用户或本公司造成损失或法律责任。<br />
<br />
4.责任限制<br />
本公司、本公司的关联公司和相关实体或本公司的供应商在任何情况下均不就因本公司的网站、本公司的服务或本协议而产生或与之有关的利润损失或任何特别、间接或后果性的损害（无论以何种方式产生，包括疏忽）承担任何责任。您同意您就您自身行为之合法性单独承担责任。您同意，本公司和本公司的所有关联公司和相关实体对本公司用户的行为的合法性及产生的任何结果不承担责任。<br />
<br />
5.无代理关系<br />
用户和本公司是独立的合同方，本协议无意建立也没有创立任何代理、合伙、合营、雇员与雇主或特许经营关系。本公司也不对任何用户及其网上交易行为做出明示或默许的推荐、承诺或担保。<br />
<br />
6.一般规定<br />
本协议在所有方面均受中华人民共和国法律管辖。本协议的规定是可分割的，如本协议任何规定被裁定为无效或不可执行，该规定可被删除而其余条款应予以执行。</p>
', 0, '', 255, 'f', 'f'), ('order_autocancel_time', '订单取消时长', 'text', '', '10', 40, '消费者下单后，超过时长未支付，则订单自动取消。单位(小时),0为不设置自动取消', 30, 'f', 'f'), ('order_autofinish_time', '自动收货时间', 'number', '', '7', 40, '从商家发货时间算起，系统自动收货时间,单位(天),0为不设置自动收货', 49, 'f', 'f'), ('order_refund_flag', '退款方式', 'radio', '0:禁用|1:开启', '1', 8, '', 255, 'f', 'f'), ('order_rsync_time', 'supply', 'text', '', '0.0001', 0, '', 255, 'f', 'f'), ('page_pc_help', '', 'text', '', '[{"items":[{"id":"","title":"一标题1","link":"/product/lists?category_id=2043","switch":true,"index":0},{"id":"","title":"一标题2","link":"/product/lists","switch":true,"index":1}],"index":0,"cat_name":"分类一"},{"cat_name":"分类二","switch":true,"items":[{"id":"","title":"二标题1","link":"/product/lists","switch":true,"index":0}],"index":1}]', 0, '', 255, 'f', 'f'), ('paid_member_agreement', '付费会员协议', 'ueditor', '', '', 33, '', 33, 'f', 'f'), ('pc_enable', 'frontend', 'text', '', '1', 0, '', 255, 'f', 'f'), ('plantform_app_url', 'plantform', 'radio', '0:禁用|1:启用', 'https://test.suteshop.com/index.php', 21, '', 255, 'f', 'f'), ('plantform_commission_withdraw_mode', '结算途径', 'radio', '0:佣金到余额|1:佣金提现', '0', 9, '', 255, 'f', 'f'), ('plantform_fx_auto_withdraw', 'distribution', 'text', '', '1', 0, '', 255, 'f', 'f'), ('plantform_fx_cps_enable', 'distribution', 'text', '', '1', 0, '', 255, 'f', 'f'), ('plantform_fx_cps_rate_1', 'distribution', 'text', '', '5', 0, '', 255, 'f', 'f'), ('plantform_fx_cps_rate_2', 'distribution', 'text', '', '3', 0, '', 255, 'f', 'f'), ('plantform_fx_cps_rate_2_enable', 'distribution', 'text', '', '1', 0, '', 255, 'f', 'f'), ('plantform_fx_cps_rate_3', 'distribution', 'text', '', '1', 0, '', 255, 'f', 'f'), ('plantform_fx_cps_rate_3_enable', 'distribution', 'text', '', '1', 0, '', 255, 'f', 'f'), ('plantform_fx_directseller_customer_exptime', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('plantform_fx_directseller_exptime_type', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('plantform_fx_directseller_rel_exptime', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('plantform_fx_enable', '是否启用微分销', 'radio', '0:禁用|1:开启', '0', 9, '是否启用微分销', 50, 'f', 'f'), ('plantform_fx_gift_point', '推广粉丝赠送积分', 'number', '', '100', 7, '', 255, 'f', 'f'), ('plantform_fx_is_verify', 'distribution', 'text', '', '1', 0, '', 255, 'f', 'f'), ('plantform_fx_settle_time_type', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('plantform_fx_sku_enable', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('plantform_fx_userlevel_flag', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('plantform_fx_withdraw_min_amount', 'distribution', 'text', '', '10', 0, '', 255, 'f', 'f'), ('plantform_poster_bg', '平台推广海报', 'image', '', '', 9, '750 * 1334, 移动端使用', 10, 'f', 'f'), ('plantform_rebate_enable', 'distribution', 'text', '', 'false', 0, '', 255, 'f', 'f'), ('plugin_rows', '系统参数', 'text', '', '{}', 0, '', 255, 'f', 'f'), ('points_consume_max', '每订单最多赠送积分', 'number', '', '500', 7, '', 255, 'f', 'f'), ('points_consume_rate', '消费额赠送积分比例', 'number', '', '0.5', 7, '消费额赠送积分比例。 获得积分额度 = 消费额度 * 赠送比例。 如果填写100， 用户消费1元，则赠送100积分！', 255, 'f', 'f'), ('points_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('points_evaluate_good', '订单商品评论', 'number', '', '10', 7, '', 255, 'f', 'f'), ('points_login', '会员每天签到', 'number', '', '5', 7, '', 255, 'f', 'f'), ('points_pay_enable', '积分支付', 'radio', '0:禁用|1:启用', '0', 1413, '', 0, 'f', 'f'), ('points_pay_logo', '积分支付图标', 'image', '', '', 1413, '', 255, 'f', 'f'), ('points_protocols', '积分协议', 'ueditor', '', '', 34, '', 0, 'f', 'f'), ('points_reg', '注册送积分', 'number', '', '30', 7, '', 255, 'f', 'f'), ('points_vaue_rate', '积分价值', 'number', '', '0.01', 7, '1 积分 = N 元人民币', 255, 'f', 'f'), ('point_content_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('point_content_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('point_content_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('point_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('point_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('point_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('pricing_policy', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('site_email', '电子邮件', 'text', '', 'wangcm@yinglianai.com', 1, '', 17, 'f', 'f'), ('site_icon', 'Favorites Icon', 'image', '', 'https://yinglianai.oss-accelerate.aliyuncs.com/media/user/10472/image/20210422/1619057337196344.ico', 1, '64 * 64, ICO图片', 8, 'f', 'f'), ('private_key', '私钥', 'text', '', 'MIICdwIBADANBgkqhkiG9w0BAQEFAASCAmEwggJdAgEAAoGBAMFPa+v52FkSUXvcUnrGI/XzW3EpZRI0s9BCWJ3oNQmEYA5luWW5p8h0uadTIoTyYweFPdH4hveyxlwmS7oefvbIdiP+o+QIYW/R4Wjsb4Yl8MhR4PJqUE3RCy6IT9fM8ckG4kN9ECs6Ja8fQFc6/mSl5dJczzJO3k1rWMBhKJD/AgMBAAECgYEAucMakH9dWeryhrYoRHcXo4giPVJsH9ypVt4KzmOQY/7jV7KFQK3x//27UoHfUCak51sxFw9ek7UmTPM4HjikA9LkYeE7S381b4QRvFuf3L6IbMP3ywJnJ8pPr2l5SqQ00W+oKv+w/VmEsyUHr+k4Z+4ik+FheTkVWp566WbqFsECQQDjYaMcaKw3j2Zecl8T6eUe7fdaRMIzp/gcpPMfT/9rDzIQk+7ORvm1NI9AUmFv/FAlfpuAMrdL2n7p9uznWb7RAkEA2aP934kbXg5bdV0R313MrL+7WTK/qdcYxATUbMsMuWWQBoS5irrt80WCZbG48hpocJavLNjbtrjmUX3CuJBmzwJAOJg8uP10n/+ZQzjEYXh+BszEHDuw+pp8LuT/fnOy5zrJA0dO0RjpXijO3vuiNPVgHXT9z1LQPJkNrb5ACPVVgQJBALPeb4uV0bNrJDUb5RB4ghZnIxv18CcaqNIft7vuGCcFBAIPIRTBprR+RuVq+xHDt3sNXdsvom4h49+Hky1b0ksCQBBwUtVaqH6ztCtwUF1j2c/Zcrt5P/uN7IHAd44K0gIJc1+Csr3qPG+G2yoqRM8KVqLI8Z2ZYn9c+AvEE+L9OQY=', 1425, '', 255, 'f', 'f'), ('prodcut_ziti_flag', '是否可自提', 'radio', '0:禁用|1:启用', '0', 40, '', 255, 'f', 'f'), ('product_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('product_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('product_poster_bg', '商品推广海报', 'image', '', '', 9, '750 * 1334, 移动端使用', 20, 'f', 'f'), ('product_salenum_flag', '显示销量', 'radio', '0:不显示|1:显示', '1', 39, '', 255, 'f', 'f'), ('product_show_type', 'plantform', 'radio', '0:禁用|1:启用', 'SKU', 21, '', 255, 'f', 'f'), ('product_spec_edit', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('product_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('product_verify_flag', '商品是否审核', 'radio', '0:不审核|1:需要审核', '0', 39, '', 255, 'f', 'f'), ('product_virtual_salenum', '虚拟销量', 'number', '', '10', 39, '', 255, 'f', 'f'), ('product_ziti_flag', '是否显示自提', 'radio', '0:否|1:是', '1', 39, '', 20, 'f', 'f'), ('public_key', '公钥', 'text', '', 'MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDBT2vr+dhZElF73FJ6xiP181txKWUSNLPQQlid6DUJhGAOZblluafIdLmnUyKE8mMHhT3R+Ib3ssZcJku6Hn72yHYj/qPkCGFv0eFo7G+GJfDIUeDyalBN0QsuiE/XzPHJBuJDfRArOiWvH0BXOv5kpeXSXM8yTt5Na1jAYSiQ/wIDAQAB', 1425, '', 255, 'f', 'f'), ('purchase_activity_description', 'protocols', 'text', '', '<p>一、团购的所有权和运作权归本公司。</p><p>二、本公司有权在必要时修改本协议，本协议一旦发生变更，将会在相关页面上公布。如果您不同意所改动的内容，您应主动停止使用团购服务。如果您继续使用服务，则视为接受本协议的变更。</p><p>三、如发生下列任何一种情形，本公司有权中断或终止向您提供的服务而无需通知您：</p><p>1、 您提供的个人资料不真实；</p><p>2、您违反本协议的规定；</p><p>3、 按照政府主管部门的监管要求；</p><p>4、本公司认为您的行为违反团购服务性质或需求的特殊情形。</p><p>四、尽管本协议可能另有其他规定，本公司仍然可以随时终止本协议。</p><p>五、本公司终止本协议的权利不会妨害本公司可能拥有的在本协议终止前因您违反本协议或本公司本应享有的任何其他权利。</p><p>六、您理解并完全接受，本公司有权自行对团购资源作下线处理。</p>', 0, '', 255, 'f', 'f'), ('qq_app_id', 'connect', 'text', '', '101960965', 11, '', 255, 'f', 'f'), ('qq_app_key', 'connect', 'text', '', '20bbd077f0ff3f343949c47b0fd5168a', 11, '', 255, 'f', 'f'), ('qq_callback_url', 'connect', 'text', '', 'https://test.suteshop.com/account/api/connect/qq.php', 11, '', 255, 'f', 'f'), ('qq_status', 'connect', 'text', '', '2', 11, '', 255, 'f', 'f'), ('redpacket_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('reg_ca_bp', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('reg_ca_fee', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('reg_da_bp', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('reg_da_fee', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('reg_privacy_protocols', '隐私政策', 'ueditor', '', '<p><span style="color: rgb(96, 98, 102);">隐私政策内容</span></p>', 31, '', 0, 'f', 'f'), ('reg_protocols', '注册服务协议', 'ueditor', '', '', 30, '', 0, 'f', 'f'), ('reg_protocols_description', 'protocols', 'text', '', '<p>特别提醒用户认真阅读本《用户服务协议及App隐私协议》(下称《协议》) 中各条款。除非您接受本《协议》条款，否则您无权使用本网站提供的相关服务。您的使用行为将视为对本《协议》的接受，并同意接受本《协议》各项条款的约束。&nbsp;<br />
<br />
<strong>一、定义</strong></p>

<ol>
	<li>&quot;用户&quot;指符合本协议所规定的条件，同意遵守本网站各种规则、条款（包括但不限于本协议），并使用本网站的个人或机构。</li>
	<li>&quot;卖家&quot;是指在本网站上出售物品的用户。&quot;买家&quot;是指在本网站购买物品的用户。</li>
	<li>&quot;成交&quot;指买家根据卖家所刊登的交易要求，在特定时间内提出最优的交易条件，因而取得依其提出的条件购买该交易物品的权利。</li>
</ol>

<p><strong>二、用户资格</strong><br />
<br />
只有符合下列条件之一的人员或实体才能申请成为本网站用户，可以使用本网站的服务。</p>

<ol>
	<li>年满十八岁，并具有民事权利能力和民事行为能力的自然人；</li>
	<li>未满十八岁，但监护人（包括但不仅限于父母）予以书面同意的自然人；</li>
	<li>根据中国法律或设立地法律、法规和/或规章成立并合法存在的公司、企事业单位、社团组织和其他组织。</li>
</ol>

<p><br />
无民事行为能力人、限制民事行为能力人以及无经营或特定经营资格的组织不当注册为本网站用户或超过其民事权利或行为能力范围从事交易的，其与本网站之间的协议自始无效，本网站一经发现，有权立即注销该用户，并追究其使用本网站&quot;服务&quot;的一切法律责任。<br />
&nbsp;</p>

<p><strong>三、用户个人隐私信息保护</strong></p>

<ol>
	<li>如果本网站发现或收到他人举报或投诉用户违反本协议约定的，本网站有权不经通知随时对相关内容，包括但不限于用户资料、发贴记录进行审查、删除，并视情节轻重对违规账号处以包括但不限于警告、账号封禁 、设备封禁 、功能封禁 的处罚，且通知用户处理结果。</li>
	<li>因违反用户协议被封禁的用户，可以自行与本网站联系。其中，被实施功能封禁的用户会在封禁期届满后自动恢复被封禁功能。被封禁用户可提交申诉，本网站将对申诉进行审查，并自行合理判断决定是否变更处罚措施。</li>
	<li>用户理解并同意，本网站有权依合理判断对违反有关法律法规或本协议规定的行为进行处罚，对违法违规的任何用户采取适当的法律行动，并依据法律法规保存有关信息向有关部门报告等，用户应承担由此而产生的一切法律责任。</li>
	<li>用户理解并同意，因用户违反本协议约定，导致或产生的任何第三方主张的任何索赔、要求或损失，包括合理的律师费，用户应当赔偿本网站与合作公司、关联公司，并使之免受损害。</li>
</ol>

<p><br />
<strong>四、用户的权利和义务</strong></p>

<ol>
	<li>用户有权根据本协议的规定及本网站发布的相关规则，利用本网站网上交易平台登录物品、发布交易信息、查询物品信息、购买物品、与其他用户订立物品买卖合同、在本网站社区发帖、参加本网站的有关活动及有权享受本网站提供的其他的有关资讯及信息服务。</li>
	<li>用户有权根据需要更改密码和交易密码。用户应对以该用户名进行的所有活动和事件负全部责任。</li>
	<li>用户有义务确保向本网站提供的任何资料、注册信息真实准确，包括但不限于真实姓名、身份证号、联系电话、地址、邮政编码等。保证本网站及其他用户可以通过上述联系方式与自己进行联系。同时，用户也有义务在相关资料实际变更时及时更新有关注册资料。</li>
	<li>用户不得以任何形式擅自转让或授权他人使用自己在本网站的用户账号。</li>
	<li>用户有义务确保在本网站网上交易平台上登录物品、发布的交易信息真实、准确，无误导性。</li>
	<li>用户不得在本网站网上交易平台买卖国家禁止销售的或限制销售的物品、不得买卖侵犯他人知识产权或其他合法权益的物品，也不得买卖违背社会公共利益或公共道德的物品。</li>
	<li>用户不得在本网站发布各类违法或违规信息。包括但不限于物品信息、交易信息、社区帖子、物品留言，店铺留言，评价内容等。</li>
	<li>用户在本网站交易中应当遵守诚实信用原则，不得以干预或操纵物品价格等不正当竞争方式扰乱网上交易秩序，不得从事与网上交易无关的不当行为，不得在交易平台上发布任何违法信息。</li>
	<li>用户不应采取不正当手段（包括但不限于虚假交易、互换好评等方式）提高自身或他人信用度，或采用不正当手段恶意评价其他用户，降低其他用户信用度。</li>
	<li>用户承诺自己在使用本网站网上交易平台实施的所有行为遵守国家法律、法规和本网站的相关规定以及各种社会公共利益或公共道德。对于任何法律后果的发生，用户将以自己的名义独立承担所有相应的法律责任。</li>
	<li>用户在本网站网上交易过程中如与其他用户因交易产生纠纷，可以请求本网站从中予以协调。用户如发现其他用户有违法或违反本协议的行为，可以向本网站举报。如用户因网上交易与其他用户产生诉讼的，用户有权通过司法部门要求本网站提供相关资料。</li>
	<li>用户应自行承担因交易产生的相关费用，并依法纳税。</li>
	<li>未经本网站书面允许，用户不得将本网站资料以及在交易平台上所展示的任何信息以复制、修改、翻译等形式制作衍生作品、分发或公开展示。</li>
	<li>用户同意接收来自本网站的信息，包括但不限于活动信息、交易信息、促销信息等。</li>
</ol>

<p><br />
<br />
<strong>五、 本网站的权利和义务</strong></p>

<ol>
	<li>本网站不是传统意义上的&quot;拍卖商&quot;，仅为用户提供一个信息交流、进行物品买卖的平台，充当买卖双方之间的交流媒介，而非买主或卖主的代理商、合伙 人、雇员或雇主等经营关系人。公布在本网站上的交易物品是用户自行上传进行交易的物品，并非本网站所有。对于用户刊登物品、提供的信息或参与竞标的过程， 本网站均不加以监视或控制，亦不介入物品的交易过程，包括运送、付款、退款、瑕疵担保及其它交易事项，且不承担因交易物品存在品质、权利上的瑕疵以及交易 方履行交易协议的能力而产生的任何责任，对于出现在拍卖上的物品品质、安全性或合法性，本网站均不予保证。</li>
	<li>本网站有义务在现有技术水平的基础上努力确保整个网上交易平台的正常运行，尽力避免服务中断或将中断时间限制在最短时间内，保证用户网上交易活动的顺利进行。</li>
	<li>本网站有义务对用户在注册使用本网站网上交易平台中所遇到的问题及反映的情况及时作出回复。</li>
	<li>本网站有权对用户的注册资料进行查阅，对存在任何问题或怀疑的注册资料，本网站有权发出通知询问用户并要求用户做出解释、改正，或直接做出处罚、删除等处理。</li>
	<li>用 户因在本网站网上交易与其他用户产生纠纷的，用户通过司法部门或行政部门依照法定程序要求本网站提供相关资料，本网站将积极配合并提供有关资料；用户将纠 纷告知本网站，或本网站知悉纠纷情况的，经审核后，本网站有权通过电子邮件及电话联系向纠纷双方了解纠纷情况，并将所了解的情况通过电子邮件互相通知对 方。</li>
	<li>因网上交易平台的特殊性，本网站没有义务对所有用户的注册资料、所有的交易行为以及与交易有关的其他事项进行事先审查，但如发生以下情形，本网站有权限制用户的活动、向用户核实有关资料、发出警告通知、暂时中止、无限期地中止及拒绝向该用户提供服务：
	<ul>
		<li>用户违反本协议或因被提及而纳入本协议的文件；</li>
		<li>存在用户或其他第三方通知本网站，认为某个用户或具体交易事项存在违法或不当行为，并提供相关证据，而本网站无法联系到该用户核证或验证该用户向本网站提供的任何资料；</li>
		<li>存在用户或其他第三方通知本网站，认为某个用户或具体交易事项存在违法或不当行为，并提供相关证据。本网站以普通非专业交易者的知识水平标准对相关内容进行判别，可以明显认为这些内容或行为可能对本网站用户或本网站造成财务损失或法律责任。</li>
	</ul>
	</li>
	<li>在反网络欺诈行动中，本着保护广大用户利益的原则，当用户举报自己交易可能存在欺诈而产生交易争议时，本网站有权通过表面判断暂时冻结相关用户账号，并有权核对当事人身份资料及要求提供交易相关证明材料。</li>
	<li>根据国家法律法规、本协议的内容和本网站所掌握的事实依据，可以认定用户存在违法或违反本协议行为以及在本网站交易平台上的其他不当行为，本网站有权在本网站交易平台及所在网站上以网络发布形式公布用户的违法行为，并有权随时作出删除相关信息，而无须征得用户的同意。</li>
	<li>本 网站有权在不通知用户的前提下删除或采取其他限制性措施处理下列信息：包括但不限于以规避费用为目的；以炒作信用为目的；存在欺诈等恶意或虚假内容；与网 上交易无关或不是以交易为目的；存在恶意竞价或其他试图扰乱正常交易秩序因素；该信息违反公共利益或可能严重损害本网站和其他用户合法利益的。</li>
	<li>用 户授予本网站独家的、全球通用的、永久的、免费的信息许可使用权利，本网站有权对该权利进行再授权，依此授权本网站有权(全部或部份地) 使用、复制、修订、改写、发布、翻译、分发、执行和展示用户公示于网站的各类信息或制作其派生作品，以现在已知或日后开发的任何形式、媒体或技术，将上述 信息纳入其他作品内。</li>
</ol>

<p><br />
<br />
<strong>六、服务的中断和终止</strong></p>

<ol>
	<li>在 本网站未向用户收取相关服务费用的情况下，本网站可自行全权决定以任何理由 (包括但不限于本网站认为用户已违反本协议的字面意义和精神，或用户在超过180天内未登录本网站等) 终止对用户的服务，并不再保存用户在本网站的全部资料（包括但不限于用户信息、商品信息、交易信息等）。同时本网站可自行全权决定，在发出通知或不发出通 知的情况下，随时停止提供全部或部分服务。服务终止后，本网站没有义务为用户保留原用户资料或与之相关的任何信息，或转发任何未曾阅读或发送的信息给用户 或第三方。此外，本网站不就终止对用户的服务而对用户或任何第三方承担任何责任。</li>
	<li>如用户向本网站提出注销本网站注册用户身份，需经本网站审核同意，由本网站注销该注册用户，用户即解除与本网站的协议关系，但本网站仍保留下列权利：
	<ul>
		<li>用户注销后，本网站有权保留该用户的资料,包括但不限于以前的用户资料、店铺资料、商品资料和交易记录等。</li>
		<li>用户注销后，如用户在注销前在本网站交易平台上存在违法行为或违反本协议的行为，本网站仍可行使本协议所规定的权利。</li>
	</ul>
	</li>
	<li>如存在下列情况，本网站可以通过注销用户的方式终止服务：
	<ul>
		<li>在用户违反本协议相关规定时，本网站有权终止向该用户提供服务。本网站将在中断服务时通知用户。但如该用户在被本网站终止提供服务后，再一次直接或间接或以他人名义注册为本网站用户的，本网站有权再次单方面终止为该用户提供服务；</li>
		<li>一旦本网站发现用户注册资料中主要内容是虚假的，本网站有权随时终止为该用户提供服务；</li>
		<li>本协议终止或更新时，用户未确认新的协议的。</li>
		<li>其它本网站认为需终止服务的情况。</li>
	</ul>
	</li>
	<li>因用户违反相关法律法规或者违反本协议规定等原因而致使本网站中断、终止对用户服务的，对于服务中断、终止之前用户交易行为依下列原则处理：
	<ul>
		<li>本网站有权决定是否在中断、终止对用户服务前将用户被中断或终止服务的情况和原因通知用户交易关系方，包括但不限于对该交易有意向但尚未达成交易的用户,参与该交易竞价的用户，已达成交易要约用户。</li>
		<li>服务中断、终止之前，用户已经上传至本网站的物品尚未交易或交易尚未完成的，本网站有权在中断、终止服务的同时删除此项物品的相关信息。</li>
		<li>服务中断、终止之前，用户已经就其他用户出售的具体物品作出要约，但交易尚未结束，本网站有权在中断或终止服务的同时删除该用户的相关要约和信息。</li>
	</ul>
	</li>
	<li>本网站若因用户的行为（包括但不限于刊登的商品、在本网站社区发帖等）侵害了第三方的权利或违反了相关规定，而受到第三方的追偿或受到主管机关的处分时，用户应赔偿本网站因此所产生的一切损失及费用。</li>
	<li>对违反相关法律法规或者违反本协议规定，且情节严重的用户，本网站有权终止该用户的其它服务。</li>
</ol>

<p><br />
<br />
<strong>七、协议的修订</strong><br />
<br />
本协议可由本网站随时修订，并将修订后的协议公告于本网站之上，修订后的条款内容自公告时起生效，并成为本协议的一部分。用户若在本协议修改之后，仍继续使用本网站，则视为用户接受和自愿遵守修订后的协议。本网站行使修改或中断服务时，不需对任何第三方负责。<br />
<br />
<strong>八、 本网站的责任范围&nbsp;</strong><br />
<br />
当用户接受该协议时，用户应明确了解并同意∶</p>

<ol>
	<li>是否经由本网站下载或取得任何资料，由用户自行考虑、衡量并且自负风险，因下载任何资料而导致用户电脑系统的任何损坏或资料流失，用户应负完全责任。</li>
	<li>用户经由本网站取得的建议和资讯，无论其形式或表现，绝不构成本协议未明示规定的任何保证。</li>
	<li>基于以下原因而造成的利润、商誉、使用、资料损失或其它无形损失，本网站不承担任何直接、间接、附带、特别、衍生性或惩罚性赔偿（即使本网站已被告知前款赔偿的可能性）：
	<ul>
		<li>本网站的使用或无法使用。</li>
		<li>经由或通过本网站购买或取得的任何物品，或接收之信息，或进行交易所随之产生的替代物品及服务的购买成本。</li>
		<li>用户的传输或资料遭到未获授权的存取或变更。</li>
		<li>本网站中任何第三方之声明或行为。</li>
		<li>本网站其它相关事宜。</li>
	</ul>
	</li>
	<li>本网站只是为用户提供一个交易的平台，对于用户所刊登的交易物品的合法性、真实性及其品质，以及用户履行交易的能力等，本网站一律不负任何担保责任。用户如果因使用本网站，或因购买刊登于本网站的任何物品，而受有损害时，本网站不负任何补偿或赔偿责任。</li>
	<li>本 网站提供与其它互联网上的网站或资源的链接，用户可能会因此连结至其它运营商经营的网站，但不表示本网站与这些运营商有任何关系。其它运营商经营的网站均 由各经营者自行负责，不属于本网站控制及负责范围之内。对于存在或来源于此类网站或资源的任何内容、广告、产品或其它资料，本网站亦不予保证或负责。因使 用或依赖任何此类网站或资源发布的或经由此类网站或资源获得的任何内容、物品或服务所产生的任何损害或损失，本网站不负任何直接或间接的责任。</li>
</ol>

<p><br />
<br />
<strong>九、不可抗力</strong><br />
<br />
因不可抗力或者其他意外事件，使得本协议的履行不可能、不必要或者无意义的，双方均不承担责任。本合同所称之不可抗力意指不能预见、不能避免并不能克服的 客观情况，包括但不限于战争、台风、水灾、火灾、雷击或地震、罢工、暴动、法定疾病、黑客攻击、网络病毒、电信部门技术管制、政府行为或任何其它自然或人 为造成的灾难等客观情况。<br />
<br />
<strong>十、争议解决方式</strong></p>

<ol>
	<li>本协议及其修订本的有效性、履行和与本协议及其修订本效力有关的所有事宜，将受中华人民共和国法律管辖，任何争议仅适用中华人民共和国法律。</li>
	<li>因 使用本网站服务所引起与本网站的任何争议，均应提交深圳仲裁委员会按照该会届时有效的仲裁规则进行仲裁。相关争议应单独仲裁，不得与任何其它方的争议在任 何仲裁中合并处理，该仲裁裁决是终局，对各方均有约束力。如果所涉及的争议不适于仲裁解决，用户同意一切争议由人民法院管辖。</li>
</ol>
', 0, '', 255, 'f', 'f'), ('reg_seller_fee', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('reg_sp_bp', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('reg_sp_fee', 'distribution', 'text', '', '3000', 0, '', 255, 'f', 'f'), ('rewrite_open', '系统参数', 'text', '', '1', 0, '', 255, 'f', 'f'), ('saas_status', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('sale_prize_ca_rate', 'distribution', 'text', '', '3', 0, '', 255, 'f', 'f'), ('sale_prize_da_rate', 'distribution', 'text', '', '2', 0, '', 255, 'f', 'f'), ('sale_prize_sp_enable', 'distribution', 'text', '', 'false', 0, '', 255, 'f', 'f'), ('sale_prize_sp_rate_1', 'distribution', 'text', '', '', 0, '', 255, 'f', 'f'), ('scope', 'paotui', 'text', '', '10', 0, '', 255, 'f', 'f'), ('sc_order_process', '订单流程', 'checkbox', '2010:待支付|2011:待订单审核|2013:待财务审核|2020:待出库|2030:待发货|2040:待收货|2060:交易完成', '2010,2030,2040,2060,2020', 41, '注意：如果有未处理的订单不要修改这里的订单处理流程！', 0, 'f', 'f'), ('sc_return_process', '退单单流程', 'checkbox', '3100:提交退单|3105:退单审核|3110:退货收货确认|3115:退款确认|3120:收款确认|3125:完成', '3100,3105,3110,3125,3115,3120', 41, '注意：如果有未处理的售后单不要修改这里的处理流程！', 0, 'f', 'f'), ('search_hot_words', '热门搜索默认词', 'array', '', '鞋子, 电脑, 数码办公, 衬衫, 香水, 手机, 夏装', 5, '', 255, 'f', 'f'), ('security_csp', 'security', 'text', '', 'default-src ''self'' ''unsafe-eval''', 1425, '', 255, 'f', 'f'), ('service_app_key', '服务Key', 'text', '', '1111', 20, '', 255, 'f', 'f'), ('service_user_id', '服务编号', 'text', '', '1000', 20, '', 1, 'f', 'f'), ('setting_email', 'setting', 'text', '', '', 0, '', 255, 'f', 'f'), ('setting_phone', 'setting', 'text', '', '', 0, '', 255, 'f', 'f'), ('shop_app_id', 'shop', 'text', '', '102', 0, '', 255, 'f', 'f'), ('shop_app_key', 'shop', 'text', '', 'KKOJIASaFR0Aw08PV1fka', 0, '', 255, 'f', 'f'), ('shop_app_url', 'shop', 'text', '', 'https://test.suteshop.com/index.php', 0, '', 255, 'f', 'f'), ('show_cancel_time', '订单取消倒计时', 'radio', '0:否|1:是', '1', 40, '开启后，显示订单取消倒计时。', 1, 'f', 'f'), ('sidecart_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('site_address', '联系地址', 'text', '', '上海市松江区莘砖公路258号棕榈广场32号楼7楼701-1', 1, '', 15, 'f', 'f'), ('site_admin_logo', '后台Logo', 'image', '', 'https://yinglianai.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230829/0c2b7826ae2943eca247bc53a4645648.png', 1, '菜单展开左上角logo,建议尺寸：128 * 128px', 10, 'f', 'f'), ('site_company_name', '公司名称', 'text', '', '颖链科技', 1, '', 14, 'f', 'f'), ('site_im', 'plantform', 'radio', '0:禁用|1:启用', '', 21, '', 255, 'f', 'f'), ('site_is_https', '启用https', 'radio', '0:关闭|1:开启', '1', 1, '', 199, 'f', 'f'), ('site_keywords', 'seo', 'text', '', '{site_meta_keyword} 网上超市，网上商城，网络购物，进口食品，美容护理，母婴玩具，厨房清洁用品，家用电器，手机数码，电脑软件办公用品，家居生活，服饰内衣，营养保健，钟表珠宝，饰品箱包，汽车生活，图书音像，礼品卡，药品，医疗器械，隐形眼镜等，1号店。', 0, '', 255, 'f', 'f'), ('site_meta_description', '网站描述', 'textarea', '', 'mallsuite网上商城系统套件是基于Java技术的企业级电子商务平台系统，以其安全稳定、强大易用、高效专业等优势赢得了用户的广泛好评。环球软件为大、中、小企业提供一个安全、高效、强大的电子商务解决方案，协助企业快速构建、部署和管理其电子商务平台，拓展企业销售渠道，突显电子商务商业价值，致力于推动Java技术和电子商务行业的发展而不断努力。', 1, '', 4, 'f', 'f'), ('site_meta_keyword', '网站关键词', 'text', '', '网店系统,商城系统,网上商城系统,购物系统,网上购物系统,电子商务系统、订货系统、B2C单用户商城、BBC多用户商城、商城小程序、微商城、微分销、商城ERP系统', 1, '', 3, 'f', 'f'), ('site_mobile_logo', '移动端LOGO', 'image', '', 'https://yinglianai.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230818/753a0487e15b49a097438d887424e823.png', 1, '移动端登录LOGO，建议尺寸：128 * 128 px', 11, 'f', 'f'), ('site_name', '网站全称', 'text', '', 'ModulithShop', 1, '网站名称很多地方会显示的，建议认真填写', 1, 'f', 'f'), ('site_pc_logo', 'PC网站LOGO', 'image', '', 'http://yinglianai.oss-accelerate.aliyuncs.com/mall/images/media/plantform/20220824/33971f5e8288417e90fcce72fc2cb0ba.png', 1, '尺寸 255 * 64', 9, 'f', 'f'), ('site_slogan', 'slogan', 'text', '', '技术为本、服务至上', 1, '', 7, 'f', 'f'), ('site_status', '站点状态', 'radio', '0:关闭|1:开启', '0', 1, '站点开始|关闭（用于升级等临时关闭）', 239, 'f', 'f'), ('site_tel', '联系电话', 'text', '', '19921140807', 1, '', 16, 'f', 'f'), ('site_title', 'seo', 'text', '', '{site_name} - 订货系统、B2C单用户商城、BBC多用户商城、商城小程序、微商城、微分销、商城ERP系统', 0, '', 255, 'f', 'f'), ('site_version', '站点版本', 'text', '', '2.0.269', 1, '', 200, 'f', 'f'), ('sms_type', '短信类型', 'radio', '0:内置短信|1:阿里云|2:腾讯云|3:华为云', '0', 13, '内置短信，需要开通颖链服务账号。', 255, 'f', 'f'), ('sns_description', 'seo', 'text', '', '{description}', 0, '', 255, 'f', 'f'), ('sns_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('sns_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('sns_title', 'seo', 'text', '', '{name}', 0, '', 255, 'f', 'f'), ('sphinx_enable', 'sphinx', 'text', '', '0', 0, '', 255, 'f', 'f'), ('sp_vaue_rate', '扩展，未使用', 'number', '', '0.01', 7, '', 255, 'f', 'f'), ('statistics_code', '第三方流量统计代码', 'textarea', '', '', 1, '', 21, 'f', 'f'), ('stock_warning', '警戒库存', 'number', '', '5', 40, '警戒库存提醒值', 60, 'f', 'f'), ('store_description', 'seo', 'text', '', '', 0, '', 255, 'f', 'f'), ('store_fx_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('store_keywords', 'seo', 'text', '', '{keyword}', 0, '', 255, 'f', 'f'), ('store_supplier_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('store_title', 'seo', 'text', '', '颖链科技-{name}', 0, '', 255, 'f', 'f'), ('Strict-Transport-Security', 'security', 'text', '', 'max-age=600;includeSubDomains', 1425, '', 255, 'f', 'f'), ('subsite_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('suggest_search_words', '默认搜索', 'array', '', '王者荣耀,和平精英,手机', 5, '', 255, 'f', 'f'), ('supplier_market_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('supply_transfer_flag', 'supply', 'text', '', '1', 0, '', 255, 'f', 'f'), ('sw_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('task_pay_protocols_description', 'protocols', 'text', '', '<p>1222</p>
', 0, '', 255, 'f', 'f'), ('task_protocols_description', 'protocols', 'text', '', '<p>111</p>
', 0, '', 255, 'f', 'f'), ('tengxun_app_id', '腾讯AppId', 'text', '', '32133213', 36, '', 21, 'f', 'f'), ('tengxun_default_dir', '腾讯上传目录', 'text', '', '324', 36, '', 26, 'f', 'f'), ('tengxun_endpoint', '腾讯endpoint', 'text', '', '4234', 36, '', 24, 'f', 'f'), ('tengxun_region_region', '腾讯region', 'text', '', '43242344324', 36, '', 25, 'f', 'f'), ('tengxun_secret_id', '腾讯secretId', 'text', '', '43244324', 36, '', 22, 'f', 'f'), ('tengxun_secret_key', '腾讯secretKey', 'text', '', '儿4', 36, '', 23, 'f', 'f'), ('text_filter', '过滤词汇', 'textarea', '', 'admin,2', 3, '多个词之间使用'',''分割', 0, 'f', 'f'), ('time_format', '时间格式', 'text', '', 'H时i分s秒', 1, '', 101, 'f', 'f'), ('time_zone_id', '默认时区', 'text', '', '+08:00', 1, '', 99, 'f', 'f'), ('token_key', '登录Token', 'text', '', 'ULgNsWJ8rPjRtnjzX/Gv2RGS80Ksnm/ZaLpvIL+NrBg=', 1425, '', 255, 'f', 'f'), ('tour_diy_protocols_description', 'protocols', 'text', '', '<p>1111</p>', 0, '', 255, 'f', 'f'), ('transferPla', 'paotui', 'text', '', '5', 0, '', 255, 'f', 'f'), ('transferSto', 'paotui', 'text', '', '6', 0, '', 255, 'f', 'f'), ('translate_channel', 'translate', 'text', '', '1', 15, '', 255, 'f', 'f'), ('unipush_app_id', 'push', 'text', '', 'BSI8xYmHyT76ngmcxFQDy9', 14, '', 255, 'f', 'f'), ('unipush_app_key', 'push', 'text', '', 'nhdgI308yP7HKfiauhbji9', 14, '', 255, 'f', 'f'), ('unipush_app_secret', 'push', 'text', '', 'cTBzsJbcZSAOeBXIREr4y2', 14, '', 255, 'f', 'f'), ('unipush_master_secret', 'push', 'text', '', 'ybdUcVJJKw5bAcQB4DpC0A', 14, '', 255, 'f', 'f'), ('unipush_packagename', 'push', 'text', '', 'com.suisung.yinglianai.bbc', 14, '', 255, 'f', 'f'), ('unipush_packagename_ios', 'push', 'text', '', 'com.suisung.yinglianai.bbc', 14, '', 255, 'f', 'f'), ('upload_file_ext', '文件类型', 'checkbox', 'rar:rar|zip:zip|tar:tar|gz:gz|7z:7z|bz2:bz2|cab:cab|iso:iso|doc:doc|docx:docx|xls:xls|xlsx:xlsx|csv:csv|ppt:ppt|pptx:pptx|pdf:pdf|txt:txt|md:md|xml:xml|html:html|pem:pem', ',zip,md,xlsx,rar,doc,pem,7z,iso,cab,tar,html,bz2,csv,pptx,txt,gz,pdf,ppt', 2, '', 12, 'f', 'f'), ('upload_image_ext', '图片类型', 'checkbox', 'jpg:jpg|jpeg:jpeg|png:png|gif:gif|webp:webp|bmp:bmp|ico:ico', ',1,jpg,bmp,gif,png,jpeg,webp,ico', 2, '', 10, 'f', 'f'), ('upload_max_filesize', '上传大小', 'number', '', '49', 2, '当前服务器环境，最大允许上传 %d MB 的文件(1024 KB = 1MB)。', 1, 'f', 'f'), ('upload_type', '存储类型', 'radio', '0:本地存储|1:阿里云|2:腾讯云|3:华为云', '0', 2, '', 1, 'f', 'f'), ('upload_video_ext', '视频类型', 'checkbox', 'mp4:mp4|mkv:mkv|webm:webm|mpeg:mpeg|mpg:mpg|ogg:ogg|ogv:ogv|mov:mov|wmv:wmv|wav:wav|flv:flv|swf:swf|avi:avi|rm:rm|rmvb:rmvb|mp3:mp3|mid:mid', ',14,wmv,wav,mid,mpg,swf,mkv,mpeg,ogv,rm,webm,ogg,mp4,flv,mp3,rmvb,mov,avi', 2, '', 11, 'f', 'f'), ('user_level_price_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('user_level_rate_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('user_no_avatar', '默认头像', 'image', '', 'http://mallsuite.oss-accelerate.aliyuncs.com/mall/images/media/store/1266/20220707/d88059d3cd4e4d158b53b0f61daff241.png', 1, '256 * 256, 图片', 13, 'f', 'f'), ('virtual_enable', 'plantform', 'radio', '0:禁用|1:启用', '1', 21, '', 255, 'f', 'f'), ('voucher_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('warehouse_enable', 'plantform', 'radio', '0:禁用|1:启用', '0', 21, '', 255, 'f', 'f'), ('wechat_app_app_id', '移动应用APPID', 'text', '', 'wx449456ef15998b79', 23, '微信开放平台（微信登录、支付都需要开通此配置）', 255, 'f', 'f'), ('wechat_app_app_secret', '移动应用AppSecret', 'text', '', '6aabbd8af1093e4015f1d2d0a73e8fb4', 23, '微信开放平台（微信登录、支付都需要开通此配置）', 255, 'f', 'f'), ('wechat_app_id', '公众号APPID', 'text', '', 'wx449456ef15998b79', 4, '', 255, 'f', 'f'), ('wechat_app_secret', '公众号AppSecret', 'text', '', '6aabbd8af1093e4015f1d2d0a73e8fb4', 4, '', 255, 'f', 'f'), ('wechat_bind_mobile', 'wechat', 'text', '', '1', 4, '', 255, 'f', 'f'), ('wechat_callback_url', 'wechat', 'text', '', 'https://demo.mallsuite.cn/mobile/account/weiXin/callbackMp', 4, '', 255, 'f', 'f'), ('wechat_connect_auto', '微信自动登录', 'radio', '0:否|1:是', '0', 11, '微信公众号及小程序中，自动授权登录', 20, 'f', 'f'), ('wechat_debug', 'wechat', 'text', '', '', 4, '', 255, 'f', 'f'), ('wechat_encodingaeskey', 'wechat', 'text', '', 'mTEAL0A6BLPCKw1CKjF7znUm6koPHGUcjSEYzwEVHEe', 4, '', 255, 'f', 'f'), ('wechat_mp_qrcode', '公众号二维码', 'image', '', 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20240625/b8437a9950fd4816b5341dac99ff8b92.png', 1, '', 13, 'f', 'f'), ('wechat_name', 'wechat', 'text', '', '', 4, '', 255, 'f', 'f'), ('wechat_pay_apiclient_cert', '微信支付证书', 'text', '', 'C:/upload/files/20230919/3b206c09c73d44f39af70efc39b2245a.pem', 1403, '微信支付证书，在微信商家平台中可以下载！文件名一般为apiclient_cert.pem', 5, 'f', 'f'), ('wechat_pay_apiclient_key', '微信支付证书密钥', 'text', '', 'C:/upload/files/20230919/c4f75e821e614ba6b8640d6955b29b4c.pem', 1403, '微信支付证书密钥，在微信商家平台中可以下载！文件名一般为apiclient_key.pem', 7, 'f', 'f'), ('wechat_pay_enable', '是否启用', 'radio', '0:禁用|1:启用', '1', 1403, '登录微信商户(地址：https://pay.weixin.qq.com，支付授权目录、回调链接：https://demo.yinglianai.com； http,https最好都配置)。微信平台证书默认放入${upload.dir}中，命名为：wx_cert.pem， 例如： upload/files/wx_cert.pem', 0, 'f', 'f'), ('wechat_pay_logo', '微信支付图标', 'image', '', 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20231008/115cde6d982840c5aee2962ece359fab.jpg', 1403, '', 10, 'f', 'f'), ('wechat_pay_mchid', '商户编号', 'text', '', '1504498771', 1403, '受理商ID,身份标识', 1, 'f', 'f'), ('wechat_pay_serial_no', '证书序列号', 'text', '', '25082384A7D5651BE9E50650167286CCE29A5B42', 1403, '「商户API证书」的「证书序列号」，可以在证书管理里面查看', 2, 'f', 'f'), ('wechat_pay_v3_key', 'v3支付KEY', 'text', '', 'YZnt8B766xMYV1HzuLfQBoflWWzngkNL', 1403, '', 4, 'f', 'f'), ('wechat_prefix_url', 'wechat', 'text', '', '', 4, '', 255, 'f', 'f'), ('wechat_status', 'wechat', 'text', '', '1', 4, '', 255, 'f', 'f'), ('wechat_subscribe_img', 'wechat', 'text', '', '', 4, '', 255, 'f', 'f'), ('wechat_suburl', 'wechat', 'text', '', 'ef3a04f6860f43503d560ecc2763c646', 4, '', 255, 'f', 'f'), ('wechat_summary', 'wechat', 'text', '', '', 4, '', 255, 'f', 'f'), ('wechat_token', 'wechat', 'text', '', 'test', 4, '', 255, 'f', 'f'), ('wechat_xcx_app_id', 'AppId', 'text', '', 'wx9d19d00b58d7878e', 22, '', 255, 'f', 'f'), ('wechat_xcx_app_secret', 'AppSecret', 'text', '', 'e456bb4d7da41a488a59bed2c8a4068c', 22, '', 255, 'f', 'f'), ('weibo_app_id', 'connect', 'text', '', '748829303', 11, '', 255, 'f', 'f'), ('weibo_app_key', 'connect', 'text', '', '75a6d3939e44d16082bf94fede1113fe', 11, '', 255, 'f', 'f'), ('weibo_status', 'connect', 'text', '', '2', 11, '', 255, 'f', 'f'), ('weixin_callback_url', 'connect', 'text', '', 'https://test.suteshop.com/account.php?ctl=Connect_Weixin&met=callback', 11, '', 11, 'f', 'f'), ('weixin_pc_app_id', '网站应用APPID', 'text', '', 'wx2ed622ec8d825617', 29, 'pc端用户扫码登录使用:开放平台网站应用的APPID', 255, 'f', 'f'), ('weixin_pc_app_key', '网站应用AppSecret', 'text', '', '10540c54a4b1391182aae40f6ada6dba', 29, 'pc端用户扫码登录使用', 255, 'f', 'f'), ('weixin_status', '微信登录', 'radio', '0:禁用|1:启用', '1', 11, '微信公众号、微信小程序、PC网站、App', 10, 'f', 'f'), ('withdraw_fee_rate', '提现佣金比例', 'text', '', '0', 8, '提现佣金比例，请填写百分比符号%前面的数字', 255, 'f', 'f'), ('withdraw_min_amount', '提现最低金额', 'text', '', '100', 8, '', 255, 'f', 'f'), ('withdraw_monthday', '佣金提现日期', 'text', '', '1,2,3,10,21,25,30,31,16', 8, '佣金提现日期，填写''1,2''代表只有每月1日,2日可以申请提现', 255, 'f', 'f'), ('withdraw_protocols_description', 'protocols', 'text', '', '<p><u>11111</u></p>', 0, '', 255, 'f', 'f'), ('withdraw_received_day', '客户确认收货后N天可提现', 'text', '', '0.001', 8, '客户收货确认后N天可提现，如果填写7，则代表客户确认收货7天后，这笔订单金额商家可申请提现', 255, 'f', 'f'), ('X-Content-Type-Options', 'security', 'text', '', 'nosniff', 1425, '', 255, 'f', 'f'), ('X-Frame-Options', 'security', 'text', '', 'SAMEORIGIN', 1425, '', 255, 'f', 'f'), ('X-XSS-Protection', 'security', 'text', '', '1; mode=block', 1425, '', 255, 'f', 'f');
COMMIT;

-- ----------------------------
-- Table structure for sys_config_type
-- ----------------------------
DROP TABLE IF EXISTS "sys_config_type";
CREATE TABLE "sys_config_type" (
  "config_type_id" SERIAL8 NOT NULL,
  "config_type_name" varchar(30) NOT NULL DEFAULT '',
  "config_type_sort" int4 NOT NULL DEFAULT 255,
  "config_type_enable" bool NOT NULL DEFAULT true,
  "config_type_buildin" bool NOT NULL DEFAULT false,
  "update_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "create_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "config_type_module"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_config_type"."config_type_id" IS '分组编号';
COMMENT ON COLUMN "sys_config_type"."config_type_name" IS '分组名称';
COMMENT ON COLUMN "sys_config_type"."config_type_sort" IS '分组排序:从小到大';
COMMENT ON COLUMN "sys_config_type"."config_type_enable" IS '是否有效(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_config_type"."config_type_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON COLUMN "sys_config_type"."update_time" IS '更新时间';
COMMENT ON COLUMN "sys_config_type"."create_time" IS '添加时间';
COMMENT ON COLUMN "sys_config_type"."config_type_module" IS '所属模块(ENUM):1001-站点设置;1002-上传设置;1003-运营设置;1004-财务设置;';
COMMENT ON TABLE "sys_config_type" IS '配置分组表';

-- ----------------------------
-- Records of sys_config_type
-- ----------------------------
BEGIN;
INSERT INTO "sys_config_type" ("config_type_id", "config_type_name", "config_type_sort", "config_type_enable", "config_type_buildin", "update_time", "create_time", "config_type_module") VALUES (1, '站点设置', 1, 'f', 'f', '2023-08-05 15:43:39', '2024-01-01 00:00:00', 1001), (2, '上传设置', 50, 'f', 'f', '2023-05-29 08:48:34', '2024-01-01 00:00:00', 1002), (3, '过滤词汇', 3, 'f', 'f', '2023-05-28 12:18:42', '2024-01-01 00:00:00', 1003), (4, '公众号H5', 4, 'f', 'f', '2023-08-05 16:49:20', '2024-01-01 00:00:00', 8001), (5, '搜索设置', 5, 'f', 'f', '2023-08-05 15:47:05', '2024-01-01 00:00:00', 1003), (6, '引导启动', 6, 'f', 'f', '2023-08-05 15:46:22', '2024-01-01 00:00:00', 1003), (7, '积分设置', 7, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1003), (8, '财务设置', 8, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1101), (9, '推广设置', 9, 'f', 'f', '2023-08-05 16:59:04', '2024-01-01 00:00:00', 1003), (10, '物流设置', 10, 'f', 'f', '2022-11-10 16:53:01', '2024-01-01 00:00:00', 0), (11, '互联登录', 11, 'f', 'f', '2022-11-10 16:53:01', '2024-01-01 00:00:00', 0), (12, '邮件设置', 12, 'f', 'f', '2022-11-10 16:53:01', '2024-01-01 00:00:00', 0), (13, '短信设置', 13, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 7001), (14, '推送设置', 14, 'f', 'f', '2022-11-10 16:53:01', '2024-01-01 00:00:00', 0), (15, '翻译设置', 15, 'f', 'f', '2022-11-10 16:53:01', '2024-01-01 00:00:00', 0), (16, '直播设置', 16, 'f', 'f', '2023-08-05 17:13:48', '2024-01-01 00:00:00', 8001), (20, '服务设置', 20, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 6001), (21, '功能设置', 21, 'f', 'f', '2023-07-19 15:25:32', '2024-01-01 00:00:00', 0), (22, '微信小程序', 4, 'f', 'f', '2023-08-05 16:16:42', '2024-01-01 00:00:00', 8001), (23, '开放移动应用', 4, 'f', 'f', '2023-08-05 16:27:46', '2024-01-01 00:00:00', 8001), (29, '开放网站应用', 4, 'f', 'f', '2023-08-05 16:27:08', '2024-01-01 00:00:00', 8001), (30, '注册协议', 41, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1005), (31, '隐私政策', 42, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1005), (32, '注销协议', 43, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1005), (33, '付费会员协议', 44, 'f', 'f', '2023-10-08 11:54:44', '2024-01-01 00:00:00', 1005), (34, '积分协议', 45, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1005), (35, '阿里云Oss', 51, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1002), (36, '腾讯云Oss', 52, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1002), (37, '华为云Oss', 53, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1002), (39, '商品设置', 3, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1003), (40, '交易设置', 3, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1003), (41, '订单流程', 50, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 5001), (1401, '支付宝支付', 32, 'f', 'f', '2023-06-29 12:29:22', '2024-01-01 00:00:00', 1004), (1403, '微信支付', 31, 'f', 'f', '2023-06-29 12:29:59', '2024-01-01 00:00:00', 1004), (1406, '余额支付', 33, 'f', 'f', '2023-06-29 12:30:49', '2024-01-01 00:00:00', 1004), (1413, '积分支付', 35, 'f', 'f', '2023-08-05 15:43:32', '2024-01-01 00:00:00', 1004), (1422, '线下支付', 34, 'f', 'f', '2023-06-29 12:31:17', '2024-01-01 00:00:00', 1004), (1423, '客服类型', 255, 'f', 'f', '2023-08-05 17:00:31', '2024-01-01 00:00:00', 1003), (1424, '升级经验值', 255, 'f', 'f', '2023-08-06 07:48:09', '2024-01-01 00:00:00', 1003), (1425, '安全设置', 255, 'f', 'f', '2023-09-10 08:42:50', '2024-01-01 00:00:00', 0), (1426, '用户管理', 255, 'f', 'f', '2023-10-08 18:01:12', '2024-01-01 00:00:00', 0), (1427, '发票设置', 255, 'f', 'f', '2023-10-27 10:14:35', '2024-01-01 00:00:00', 0);
COMMIT;

-- ----------------------------
-- Table structure for sys_contract_type
-- ----------------------------
DROP TABLE IF EXISTS "sys_contract_type";
CREATE TABLE "sys_contract_type" (
  "contract_type_id" SERIAL8 NOT NULL,
  "contract_type_name" varchar(50) NOT NULL DEFAULT '',
  "contract_type_desc" varchar(50) NOT NULL DEFAULT '',
  "contract_type_text" varchar(1024) NOT NULL DEFAULT '',
  "contract_type_deposit" numeric(8,2) NOT NULL DEFAULT 0,
  "contract_type_icon" varchar(255) NOT NULL DEFAULT '',
  "contract_type_url" varchar(255) NOT NULL DEFAULT '',
  "contract_type_order" int2 NOT NULL DEFAULT 50,
  "contract_type_enable" bool NOT NULL DEFAULT false,
  "contract_type_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "sys_contract_type"."contract_type_id" IS '保障编号';
COMMENT ON COLUMN "sys_contract_type"."contract_type_name" IS '保障名称';
COMMENT ON COLUMN "sys_contract_type"."contract_type_desc" IS '保障简写';
COMMENT ON COLUMN "sys_contract_type"."contract_type_text" IS '保障描述';
COMMENT ON COLUMN "sys_contract_type"."contract_type_deposit" IS '保证金';
COMMENT ON COLUMN "sys_contract_type"."contract_type_icon" IS '项目图标';
COMMENT ON COLUMN "sys_contract_type"."contract_type_url" IS '说明网址';
COMMENT ON COLUMN "sys_contract_type"."contract_type_order" IS '保障排序';
COMMENT ON COLUMN "sys_contract_type"."contract_type_enable" IS '是否开启(BOOL):0-关闭;1-开启';
COMMENT ON COLUMN "sys_contract_type"."contract_type_buildin" IS '系统内置(BOOL): 0-非内置;1-系统内置';
COMMENT ON TABLE "sys_contract_type" IS '消费者保障服务表-店铺加入';

-- ----------------------------
-- Records of sys_contract_type
-- ----------------------------
BEGIN;
INSERT INTO "sys_contract_type" ("contract_type_id", "contract_type_name", "contract_type_desc", "contract_type_text", "contract_type_deposit", "contract_type_icon", "contract_type_url", "contract_type_order", "contract_type_enable", "contract_type_buildin") VALUES (1001, '七天退货', '', '<p>无理由自动同意退货</p>', 0.00, 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20231225/d0968915338e43088b5839822988dec7.png', '', 100, 'f', 'f'), (1002, '品质承诺', '', '品质向买家作出承诺商品为正品。', 1000.00, 'https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211027/1635298741611488.png', '', 255, 'f', 'f'), (1003, '破损补寄', '', '<p>运输中出现破损可申请补寄。</p>', 0.00, 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20231225/e258208f5e714cbb8a704d08654bc551.png', '', 255, 'f', 'f'), (1004, '急速物流', '', '<p>保障买家良好的购物物流体验。</p>', 0.00, 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20231225/88780275192d47aabf68bee1a20e1eb3.png', '', 255, 'f', 'f'), (1006, '不支持退换', '', '<p>不支持退换</p>', 0.00, 'https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20231019/59538399a915445e933ab56f27ad405f.png', '', 255, 'f', 'f');
COMMIT;

-- ----------------------------
-- Table structure for sys_crontab_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_crontab_base";
CREATE TABLE "sys_crontab_base" (
  "crontab_id" SERIAL8 NOT NULL,
  "crontab_name" varchar(50) NOT NULL DEFAULT '',
  "crontab_file" varchar(50) NOT NULL DEFAULT '',
  "crontab_last_exe_time" int8 NOT NULL DEFAULT 0,
  "crontab_next_exe_time" int8 NOT NULL DEFAULT 0,
  "crontab_minute" varchar(200) NOT NULL DEFAULT '*',
  "crontab_hour" varchar(200) NOT NULL DEFAULT '*',
  "crontab_day" varchar(200) NOT NULL DEFAULT '*',
  "crontab_month" varchar(200) NOT NULL DEFAULT '*',
  "crontab_week" varchar(200) NOT NULL DEFAULT '*',
  "crontab_enable" bool NOT NULL DEFAULT true,
  "crontab_buildin" bool NOT NULL DEFAULT false,
  "crontab_remark" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_crontab_base"."crontab_id" IS '任务编号';
COMMENT ON COLUMN "sys_crontab_base"."crontab_name" IS '任务名称';
COMMENT ON COLUMN "sys_crontab_base"."crontab_file" IS '任务脚本';
COMMENT ON COLUMN "sys_crontab_base"."crontab_last_exe_time" IS '上次执行时间';
COMMENT ON COLUMN "sys_crontab_base"."crontab_next_exe_time" IS '下次执行时间';
COMMENT ON COLUMN "sys_crontab_base"."crontab_minute" IS '分钟(LIST):*-每分; 0-0;1-1; 2-2; 3-3; 4-4; 5-5; 6-6; 7-7; 8-8; 9-9; 10-10; 11-11; 12-12; 13-13; 14-14; 15-15; 16-16; 17-17; 18-18; 19-19; 20-20; 21-21; 22-22; 23-23; 24-24; 25-25; 26-26; 27-27; 28-28; 29-29; 30-30; 31-31; 32-32; 33-33; 34-34; 35-35; 36-36; 37-37; 38-38; 39-39; 40-40; 41-41; 42-42; 43-43; 44-44; 45-45; 46-46; 47-47; 48-48; 49-49; 50-50; 51-51; 52-52; 53-53; 54-54; 55-55; 56-56; 57-57; 58-58; 59-59';
COMMENT ON COLUMN "sys_crontab_base"."crontab_hour" IS '小时(LIST):*-任意; 0-0;1-1; 2-2; 3-3; 4-4; 5-5; 6-6; 7-7; 8-8; 9-9; 10-10; 11-11; 12-12; 13-13; 14-14; 15-15; 16-16; 17-17; 18-18; 19-19; 20-20; 21-21; 22-22; 23-23';
COMMENT ON COLUMN "sys_crontab_base"."crontab_day" IS '每天(LIST):*-任意;1-1; 2-2; 3-3; 4-4; 5-5; 6-6; 7-7; 8-8; 9-9; 10-10; 11-11; 12-12; 13-13; 14-14; 15-15; 16-16; 17-17; 18-18; 19-19; 20-20; 21-21; 22-22; 23-23; 24-24; 25-25; 26-26; 27-27; 28-28; 29-29; 30-30; 31-31';
COMMENT ON COLUMN "sys_crontab_base"."crontab_month" IS '每月(LIST):*-任意;1-1月; 2-2月; 3-3月; 4-4月; 5-5月; 6-6月; 7-7月; 8-8月; 9-9月; 10-10月; 11-11月; 12-12月';
COMMENT ON COLUMN "sys_crontab_base"."crontab_week" IS '每周(LIST):*-每周;0-周日; 1-周一;2-周二;3-周三;4-周四;5-周五;6-周六';
COMMENT ON COLUMN "sys_crontab_base"."crontab_enable" IS '是否启用(BOOL):0-禁用; 1-启用';
COMMENT ON COLUMN "sys_crontab_base"."crontab_buildin" IS '是否内置(BOOL):0-否; 1-是';
COMMENT ON COLUMN "sys_crontab_base"."crontab_remark" IS '任务备注';
COMMENT ON TABLE "sys_crontab_base" IS '计划任务表';

-- ----------------------------
-- Records of sys_crontab_base
-- ----------------------------
BEGIN;
INSERT INTO "sys_crontab_base" ("crontab_id", "crontab_name", "crontab_file", "crontab_last_exe_time", "crontab_next_exe_time", "crontab_minute", "crontab_hour", "crontab_day", "crontab_month", "crontab_week", "crontab_enable", "crontab_buildin", "crontab_remark") VALUES (1001, '更新订单状态', 'UpdateOrderStatusJob', 0, 0, '*', '*', '*', '*', '?', 'f', 'f', '');
COMMIT;

-- ----------------------------
-- Table structure for sys_currency_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_currency_base";
CREATE TABLE "sys_currency_base" (
  "currency_id" SERIAL8 NOT NULL,
  "currency_title" varchar(32) NOT NULL DEFAULT '',
  "currency_symbol_left" varchar(12) NOT NULL DEFAULT '',
  "currency_symbol_right" varchar(12) NOT NULL DEFAULT '',
  "currency_decimal_place" int2 NOT NULL DEFAULT 0,
  "currency_exchange_rate" numeric(15,8) NOT NULL DEFAULT 0,
  "currency_status" bool NOT NULL DEFAULT true,
  "currency_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "currency_is_default" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "sys_currency_base"."currency_id" IS '编号:全球各国的电话区号';
COMMENT ON COLUMN "sys_currency_base"."currency_title" IS '货币名称';
COMMENT ON COLUMN "sys_currency_base"."currency_symbol_left" IS '左符号';
COMMENT ON COLUMN "sys_currency_base"."currency_symbol_right" IS '右符号';
COMMENT ON COLUMN "sys_currency_base"."currency_decimal_place" IS '小数位';
COMMENT ON COLUMN "sys_currency_base"."currency_exchange_rate" IS '汇率';
COMMENT ON COLUMN "sys_currency_base"."currency_status" IS '是否启用(BOOL):0-停用; 1-启用';
COMMENT ON COLUMN "sys_currency_base"."currency_time" IS '修改时间';
COMMENT ON COLUMN "sys_currency_base"."currency_is_default" IS '是否默认(BOOL):0-否; 1-默认';
COMMENT ON TABLE "sys_currency_base" IS '货币设置表';

-- ----------------------------
-- Table structure for sys_dict_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_dict_base";
CREATE TABLE "sys_dict_base" (
  "dict_id" varchar(32) NOT NULL DEFAULT '',
  "dict_name" varchar(30) NOT NULL DEFAULT '',
  "dict_sort" int4 NOT NULL DEFAULT 125,
  "dict_note" varchar(255) NOT NULL DEFAULT '',
  "dict_enable" bool NOT NULL DEFAULT true,
  "dict_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "sys_dict_base"."dict_id" IS '主键编号';
COMMENT ON COLUMN "sys_dict_base"."dict_name" IS '字典名称';
COMMENT ON COLUMN "sys_dict_base"."dict_sort" IS '显示顺序:从小到大';
COMMENT ON COLUMN "sys_dict_base"."dict_note" IS '字典备注';
COMMENT ON COLUMN "sys_dict_base"."dict_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_dict_base"."dict_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON TABLE "sys_dict_base" IS '字典类型表';

-- ----------------------------
-- Table structure for sys_dict_item
-- ----------------------------
DROP TABLE IF EXISTS "sys_dict_item";
CREATE TABLE "sys_dict_item" (
  "dict_item_id" varchar(32) NOT NULL DEFAULT '',
  "dict_item_name" varchar(50) NOT NULL DEFAULT '',
  "dict_item_code" varchar(50) NOT NULL DEFAULT '',
  "dict_id" varchar(32) NOT NULL DEFAULT '',
  "dict_item_status" bool NOT NULL DEFAULT false,
  "dict_item_note" varchar(300) NOT NULL DEFAULT '',
  "dict_item_sort" int4 NOT NULL DEFAULT 50,
  "dict_item_enable" bool NOT NULL DEFAULT false,
  "dict_item_buildin" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "sys_dict_item"."dict_item_id" IS '字典项编号';
COMMENT ON COLUMN "sys_dict_item"."dict_item_name" IS '字典项名称';
COMMENT ON COLUMN "sys_dict_item"."dict_item_code" IS '字典项值';
COMMENT ON COLUMN "sys_dict_item"."dict_id" IS '字典类型';
COMMENT ON COLUMN "sys_dict_item"."dict_item_status" IS '是否使用(BOOL):0-未用;1-使用';
COMMENT ON COLUMN "sys_dict_item"."dict_item_note" IS '备注';
COMMENT ON COLUMN "sys_dict_item"."dict_item_sort" IS '显示顺序';
COMMENT ON COLUMN "sys_dict_item"."dict_item_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_dict_item"."dict_item_buildin" IS '系统内置(BOOL):1-是; 0-否';
COMMENT ON TABLE "sys_dict_item" IS '字典项表';

-- ----------------------------
-- Table structure for sys_district_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_district_base";
CREATE TABLE "sys_district_base" (
  "district_id" SERIAL8 NOT NULL,
  "district_name" varchar(255) NOT NULL DEFAULT '',
  "district_parent_id" int8 NOT NULL DEFAULT 0,
  "district_level" int2 NOT NULL DEFAULT 1,
  "district_citycode" varchar(10) NOT NULL DEFAULT '',
  "district_zipcode" varchar(10) NOT NULL DEFAULT '',
  "district_lng" numeric(11,8) NOT NULL DEFAULT 0,
  "district_lat" numeric(11,8) NOT NULL DEFAULT 0,
  "district_sort" int4 NOT NULL DEFAULT 50
)
;
COMMENT ON COLUMN "sys_district_base"."district_id" IS '地区编号';
COMMENT ON COLUMN "sys_district_base"."district_name" IS '地区名称';
COMMENT ON COLUMN "sys_district_base"."district_parent_id" IS '上级编号';
COMMENT ON COLUMN "sys_district_base"."district_level" IS '地区等级';
COMMENT ON COLUMN "sys_district_base"."district_citycode" IS '区号';
COMMENT ON COLUMN "sys_district_base"."district_zipcode" IS '邮编';
COMMENT ON COLUMN "sys_district_base"."district_lng" IS '经度';
COMMENT ON COLUMN "sys_district_base"."district_lat" IS '维度';
COMMENT ON COLUMN "sys_district_base"."district_sort" IS '地区排序';
COMMENT ON TABLE "sys_district_base" IS '地区表';

-- ----------------------------
-- Records of sys_district_base
-- ----------------------------
BEGIN;
INSERT INTO "sys_district_base" ("district_id", "district_name", "district_parent_id", "district_level", "district_citycode", "district_zipcode", "district_lng", "district_lat", "district_sort") VALUES (110000, '北京市', 0, 1, '', '', 0.00000000, 0.00000000, 0), (110100, '北京市', 110000, 2, '', '', 0.00000000, 0.00000000, 0), (110101, '东城区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110102, '西城区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110105, '朝阳区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110106, '丰台区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110107, '石景山区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110108, '海淀区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110109, '门头沟区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110111, '房山区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110112, '通州区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110113, '顺义区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110114, '昌平区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110115, '大兴区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110116, '怀柔区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110117, '平谷区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110118, '密云区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (110119, '延庆区', 110100, 3, '', '', 0.00000000, 0.00000000, 0), (120000, '天津市', 0, 1, '', '', 0.00000000, 0.00000000, 0), (120100, '天津市', 120000, 2, '', '', 0.00000000, 0.00000000, 0), (120101, '和平区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120102, '河东区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120103, '河西区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120104, '南开区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120105, '河北区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120106, '红桥区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120110, '东丽区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120111, '西青区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120112, '津南区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120113, '北辰区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120114, '武清区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120115, '宝坻区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120116, '滨海新区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120117, '宁河区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120118, '静海区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (120119, '蓟州区', 120100, 3, '', '', 0.00000000, 0.00000000, 0), (130000, '河北省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (130100, '石家庄市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130102, '长安区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130104, '桥西区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130105, '新华区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130107, '井陉矿区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130108, '裕华区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130109, '藁城区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130110, '鹿泉区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130111, '栾城区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130121, '井陉县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130123, '正定县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130125, '行唐县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130126, '灵寿县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130127, '高邑县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130128, '深泽县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130129, '赞皇县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130130, '无极县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130131, '平山县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130132, '元氏县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130133, '赵县', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130171, '石家庄高新技术产业开发区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130172, '石家庄循环化工园区', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130181, '辛集市', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130183, '晋州市', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130184, '新乐市', 130100, 3, '', '', 0.00000000, 0.00000000, 0), (130200, '唐山市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130202, '路南区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130203, '路北区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130204, '古冶区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130205, '开平区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130207, '丰南区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130208, '丰润区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130209, '曹妃甸区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130224, '滦南县', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130225, '乐亭县', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130227, '迁西县', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130229, '玉田县', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130271, '河北唐山芦台经济开发区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130272, '唐山市汉沽管理区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130273, '唐山高新技术产业开发区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130274, '河北唐山海港经济开发区', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130281, '遵化市', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130283, '迁安市', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130284, '滦州市', 130200, 3, '', '', 0.00000000, 0.00000000, 0), (130300, '秦皇岛市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130302, '海港区', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130303, '山海关区', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130304, '北戴河区', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130306, '抚宁区', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130321, '青龙满族自治县', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130322, '昌黎县', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130324, '卢龙县', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130371, '秦皇岛市经济技术开发区', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130372, '北戴河新区', 130300, 3, '', '', 0.00000000, 0.00000000, 0), (130400, '邯郸市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130402, '邯山区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130403, '丛台区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130404, '复兴区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130406, '峰峰矿区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130407, '肥乡区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130408, '永年区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130423, '临漳县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130424, '成安县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130425, '大名县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130426, '涉县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130427, '磁县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130430, '邱县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130431, '鸡泽县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130432, '广平县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130433, '馆陶县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130434, '魏县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130435, '曲周县', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130471, '邯郸经济技术开发区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130473, '邯郸冀南新区', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130481, '武安市', 130400, 3, '', '', 0.00000000, 0.00000000, 0), (130500, '邢台市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130502, '襄都区', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130503, '信都区', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130505, '任泽区', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130506, '南和区', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130522, '临城县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130523, '内丘县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130524, '柏乡县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130525, '隆尧县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130528, '宁晋县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130529, '巨鹿县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130530, '新河县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130531, '广宗县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130532, '平乡县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130533, '威县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130534, '清河县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130535, '临西县', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130571, '河北邢台经济开发区', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130581, '南宫市', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130582, '沙河市', 130500, 3, '', '', 0.00000000, 0.00000000, 0), (130600, '保定市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130602, '竞秀区', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130606, '莲池区', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130607, '满城区', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130608, '清苑区', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130609, '徐水区', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130623, '涞水县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130624, '阜平县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130626, '定兴县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130627, '唐县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130628, '高阳县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130629, '容城县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130630, '涞源县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130631, '望都县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130632, '安新县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130633, '易县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130634, '曲阳县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130635, '蠡县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130636, '顺平县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130637, '博野县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130638, '雄县', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130671, '保定高新技术产业开发区', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130672, '保定白沟新城', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130681, '涿州市', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130682, '定州市', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130683, '安国市', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130684, '高碑店市', 130600, 3, '', '', 0.00000000, 0.00000000, 0), (130700, '张家口市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130702, '桥东区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130703, '桥西区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130705, '宣化区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130706, '下花园区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130708, '万全区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130709, '崇礼区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130722, '张北县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130723, '康保县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130724, '沽源县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130725, '尚义县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130726, '蔚县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130727, '阳原县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130728, '怀安县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130730, '怀来县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130731, '涿鹿县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130732, '赤城县', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130771, '张家口经济开发区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130772, '张家口市察北管理区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130773, '张家口市塞北管理区', 130700, 3, '', '', 0.00000000, 0.00000000, 0), (130800, '承德市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130802, '双桥区', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130803, '双滦区', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130804, '鹰手营子矿区', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130821, '承德县', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130822, '兴隆县', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130824, '滦平县', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130825, '隆化县', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130826, '丰宁满族自治县', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130827, '宽城满族自治县', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130828, '围场满族蒙古族自治县', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130871, '承德高新技术产业开发区', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130881, '平泉市', 130800, 3, '', '', 0.00000000, 0.00000000, 0), (130900, '沧州市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (130902, '新华区', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130903, '运河区', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130921, '沧县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130922, '青县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130923, '东光县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130924, '海兴县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130925, '盐山县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130926, '肃宁县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130927, '南皮县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130928, '吴桥县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130929, '献县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130930, '孟村回族自治县', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130971, '河北沧州经济开发区', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130972, '沧州高新技术产业开发区', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130973, '沧州渤海新区', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130981, '泊头市', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130982, '任丘市', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130983, '黄骅市', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (130984, '河间市', 130900, 3, '', '', 0.00000000, 0.00000000, 0), (131000, '廊坊市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (131002, '安次区', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131003, '广阳区', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131022, '固安县', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131023, '永清县', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131024, '香河县', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131025, '大城县', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131026, '文安县', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131028, '大厂回族自治县', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131071, '廊坊经济技术开发区', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131081, '霸州市', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131082, '三河市', 131000, 3, '', '', 0.00000000, 0.00000000, 0), (131100, '衡水市', 130000, 2, '', '', 0.00000000, 0.00000000, 0), (131102, '桃城区', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131103, '冀州区', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131121, '枣强县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131122, '武邑县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131123, '武强县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131124, '饶阳县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131125, '安平县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131126, '故城县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131127, '景县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131128, '阜城县', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131171, '河北衡水高新技术产业开发区', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131172, '衡水滨湖新区', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (131182, '深州市', 131100, 3, '', '', 0.00000000, 0.00000000, 0), (140000, '山西省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (140100, '太原市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140105, '小店区', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140106, '迎泽区', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140107, '杏花岭区', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140108, '尖草坪区', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140109, '万柏林区', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140110, '晋源区', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140121, '清徐县', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140122, '阳曲县', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140123, '娄烦县', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140171, '山西转型综合改革示范区', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140181, '古交市', 140100, 3, '', '', 0.00000000, 0.00000000, 0), (140200, '大同市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140212, '新荣区', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140213, '平城区', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140214, '云冈区', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140215, '云州区', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140221, '阳高县', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140222, '天镇县', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140223, '广灵县', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140224, '灵丘县', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140225, '浑源县', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140226, '左云县', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140271, '山西大同经济开发区', 140200, 3, '', '', 0.00000000, 0.00000000, 0), (140300, '阳泉市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140302, '城区', 140300, 3, '', '', 0.00000000, 0.00000000, 0), (140303, '矿区', 140300, 3, '', '', 0.00000000, 0.00000000, 0), (140311, '郊区', 140300, 3, '', '', 0.00000000, 0.00000000, 0), (140321, '平定县', 140300, 3, '', '', 0.00000000, 0.00000000, 0), (140322, '盂县', 140300, 3, '', '', 0.00000000, 0.00000000, 0), (140400, '长治市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140403, '潞州区', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140404, '上党区', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140405, '屯留区', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140406, '潞城区', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140423, '襄垣县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140425, '平顺县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140426, '黎城县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140427, '壶关县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140428, '长子县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140429, '武乡县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140430, '沁县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140431, '沁源县', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140471, '山西长治高新技术产业园区', 140400, 3, '', '', 0.00000000, 0.00000000, 0), (140500, '晋城市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140502, '城区', 140500, 3, '', '', 0.00000000, 0.00000000, 0), (140521, '沁水县', 140500, 3, '', '', 0.00000000, 0.00000000, 0), (140522, '阳城县', 140500, 3, '', '', 0.00000000, 0.00000000, 0), (140524, '陵川县', 140500, 3, '', '', 0.00000000, 0.00000000, 0), (140525, '泽州县', 140500, 3, '', '', 0.00000000, 0.00000000, 0), (140581, '高平市', 140500, 3, '', '', 0.00000000, 0.00000000, 0), (140600, '朔州市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140602, '朔城区', 140600, 3, '', '', 0.00000000, 0.00000000, 0), (140603, '平鲁区', 140600, 3, '', '', 0.00000000, 0.00000000, 0), (140621, '山阴县', 140600, 3, '', '', 0.00000000, 0.00000000, 0), (140622, '应县', 140600, 3, '', '', 0.00000000, 0.00000000, 0), (140623, '右玉县', 140600, 3, '', '', 0.00000000, 0.00000000, 0), (140671, '山西朔州经济开发区', 140600, 3, '', '', 0.00000000, 0.00000000, 0), (140681, '怀仁市', 140600, 3, '', '', 0.00000000, 0.00000000, 0), (140700, '晋中市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140702, '榆次区', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140703, '太谷区', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140721, '榆社县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140722, '左权县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140723, '和顺县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140724, '昔阳县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140725, '寿阳县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140727, '祁县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140728, '平遥县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140729, '灵石县', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140781, '介休市', 140700, 3, '', '', 0.00000000, 0.00000000, 0), (140800, '运城市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140802, '盐湖区', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140821, '临猗县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140822, '万荣县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140823, '闻喜县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140824, '稷山县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140825, '新绛县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140826, '绛县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140827, '垣曲县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140828, '夏县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140829, '平陆县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140830, '芮城县', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140881, '永济市', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140882, '河津市', 140800, 3, '', '', 0.00000000, 0.00000000, 0), (140900, '忻州市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (140902, '忻府区', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140921, '定襄县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140922, '五台县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140923, '代县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140924, '繁峙县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140925, '宁武县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140926, '静乐县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140927, '神池县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140928, '五寨县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140929, '岢岚县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140930, '河曲县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140931, '保德县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140932, '偏关县', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140971, '五台山风景名胜区', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (140981, '原平市', 140900, 3, '', '', 0.00000000, 0.00000000, 0), (141000, '临汾市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (141002, '尧都区', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141021, '曲沃县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141022, '翼城县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141023, '襄汾县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141024, '洪洞县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141025, '古县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141026, '安泽县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141027, '浮山县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141028, '吉县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141029, '乡宁县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141030, '大宁县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141031, '隰县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141032, '永和县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141033, '蒲县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141034, '汾西县', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141081, '侯马市', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141082, '霍州市', 141000, 3, '', '', 0.00000000, 0.00000000, 0), (141100, '吕梁市', 140000, 2, '', '', 0.00000000, 0.00000000, 0), (141102, '离石区', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141121, '文水县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141122, '交城县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141123, '兴县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141124, '临县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141125, '柳林县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141126, '石楼县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141127, '岚县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141128, '方山县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141129, '中阳县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141130, '交口县', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141181, '孝义市', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (141182, '汾阳市', 141100, 3, '', '', 0.00000000, 0.00000000, 0), (150000, '内蒙古自治区', 0, 1, '', '', 0.00000000, 0.00000000, 0), (150100, '呼和浩特市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150102, '新城区', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150103, '回民区', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150104, '玉泉区', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150105, '赛罕区', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150121, '土默特左旗', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150122, '托克托县', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150123, '和林格尔县', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150124, '清水河县', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150125, '武川县', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150172, '呼和浩特经济技术开发区', 150100, 3, '', '', 0.00000000, 0.00000000, 0), (150200, '包头市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150202, '东河区', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150203, '昆都仑区', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150204, '青山区', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150205, '石拐区', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150206, '白云鄂博矿区', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150207, '九原区', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150221, '土默特右旗', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150222, '固阳县', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150223, '达尔罕茂明安联合旗', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150271, '包头稀土高新技术产业开发区', 150200, 3, '', '', 0.00000000, 0.00000000, 0), (150300, '乌海市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150302, '海勃湾区', 150300, 3, '', '', 0.00000000, 0.00000000, 0), (150303, '海南区', 150300, 3, '', '', 0.00000000, 0.00000000, 0), (150304, '乌达区', 150300, 3, '', '', 0.00000000, 0.00000000, 0), (150400, '赤峰市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150402, '红山区', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150403, '元宝山区', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150404, '松山区', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150421, '阿鲁科尔沁旗', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150422, '巴林左旗', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150423, '巴林右旗', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150424, '林西县', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150425, '克什克腾旗', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150426, '翁牛特旗', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150428, '喀喇沁旗', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150429, '宁城县', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150430, '敖汉旗', 150400, 3, '', '', 0.00000000, 0.00000000, 0), (150500, '通辽市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150502, '科尔沁区', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150521, '科尔沁左翼中旗', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150522, '科尔沁左翼后旗', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150523, '开鲁县', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150524, '库伦旗', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150525, '奈曼旗', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150526, '扎鲁特旗', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150571, '通辽经济技术开发区', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150581, '霍林郭勒市', 150500, 3, '', '', 0.00000000, 0.00000000, 0), (150600, '鄂尔多斯市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150602, '东胜区', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150603, '康巴什区', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150621, '达拉特旗', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150622, '准格尔旗', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150623, '鄂托克前旗', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150624, '鄂托克旗', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150625, '杭锦旗', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150626, '乌审旗', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150627, '伊金霍洛旗', 150600, 3, '', '', 0.00000000, 0.00000000, 0), (150700, '呼伦贝尔市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150702, '海拉尔区', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150703, '扎赉诺尔区', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150721, '阿荣旗', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150722, '莫力达瓦达斡尔族自治旗', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150723, '鄂伦春自治旗', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150724, '鄂温克族自治旗', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150725, '陈巴尔虎旗', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150726, '新巴尔虎左旗', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150727, '新巴尔虎右旗', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150781, '满洲里市', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150782, '牙克石市', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150783, '扎兰屯市', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150784, '额尔古纳市', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150785, '根河市', 150700, 3, '', '', 0.00000000, 0.00000000, 0), (150800, '巴彦淖尔市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150802, '临河区', 150800, 3, '', '', 0.00000000, 0.00000000, 0), (150821, '五原县', 150800, 3, '', '', 0.00000000, 0.00000000, 0), (150822, '磴口县', 150800, 3, '', '', 0.00000000, 0.00000000, 0), (150823, '乌拉特前旗', 150800, 3, '', '', 0.00000000, 0.00000000, 0), (150824, '乌拉特中旗', 150800, 3, '', '', 0.00000000, 0.00000000, 0), (150825, '乌拉特后旗', 150800, 3, '', '', 0.00000000, 0.00000000, 0), (150826, '杭锦后旗', 150800, 3, '', '', 0.00000000, 0.00000000, 0), (150900, '乌兰察布市', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (150902, '集宁区', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150921, '卓资县', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150922, '化德县', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150923, '商都县', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150924, '兴和县', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150925, '凉城县', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150926, '察哈尔右翼前旗', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150927, '察哈尔右翼中旗', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150928, '察哈尔右翼后旗', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150929, '四子王旗', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (150981, '丰镇市', 150900, 3, '', '', 0.00000000, 0.00000000, 0), (152200, '兴安盟', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (152201, '乌兰浩特市', 152200, 3, '', '', 0.00000000, 0.00000000, 0), (152202, '阿尔山市', 152200, 3, '', '', 0.00000000, 0.00000000, 0), (152221, '科尔沁右翼前旗', 152200, 3, '', '', 0.00000000, 0.00000000, 0), (152222, '科尔沁右翼中旗', 152200, 3, '', '', 0.00000000, 0.00000000, 0), (152223, '扎赉特旗', 152200, 3, '', '', 0.00000000, 0.00000000, 0), (152224, '突泉县', 152200, 3, '', '', 0.00000000, 0.00000000, 0), (152500, '锡林郭勒盟', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (152501, '二连浩特市', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152502, '锡林浩特市', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152522, '阿巴嘎旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152523, '苏尼特左旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152524, '苏尼特右旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152525, '东乌珠穆沁旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152526, '西乌珠穆沁旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152527, '太仆寺旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152528, '镶黄旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152529, '正镶白旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152530, '正蓝旗', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152531, '多伦县', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152571, '乌拉盖管委会', 152500, 3, '', '', 0.00000000, 0.00000000, 0), (152900, '阿拉善盟', 150000, 2, '', '', 0.00000000, 0.00000000, 0), (152921, '阿拉善左旗', 152900, 3, '', '', 0.00000000, 0.00000000, 0), (152922, '阿拉善右旗', 152900, 3, '', '', 0.00000000, 0.00000000, 0), (152923, '额济纳旗', 152900, 3, '', '', 0.00000000, 0.00000000, 0), (152971, '内蒙古阿拉善高新技术产业开发区', 152900, 3, '', '', 0.00000000, 0.00000000, 0), (210000, '辽宁省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (210100, '沈阳市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210102, '和平区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210103, '沈河区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210104, '大东区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210105, '皇姑区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210106, '铁西区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210111, '苏家屯区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210112, '浑南区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210113, '沈北新区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210114, '于洪区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210115, '辽中区', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210123, '康平县', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210124, '法库县', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210181, '新民市', 210100, 3, '', '', 0.00000000, 0.00000000, 0), (210200, '大连市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210202, '中山区', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210203, '西岗区', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210204, '沙河口区', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210211, '甘井子区', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210212, '旅顺口区', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210213, '金州区', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210214, '普兰店区', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210224, '长海县', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210281, '瓦房店市', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210283, '庄河市', 210200, 3, '', '', 0.00000000, 0.00000000, 0), (210300, '鞍山市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210302, '铁东区', 210300, 3, '', '', 0.00000000, 0.00000000, 0), (210303, '铁西区', 210300, 3, '', '', 0.00000000, 0.00000000, 0), (210304, '立山区', 210300, 3, '', '', 0.00000000, 0.00000000, 0), (210311, '千山区', 210300, 3, '', '', 0.00000000, 0.00000000, 0), (210321, '台安县', 210300, 3, '', '', 0.00000000, 0.00000000, 0), (210323, '岫岩满族自治县', 210300, 3, '', '', 0.00000000, 0.00000000, 0), (210381, '海城市', 210300, 3, '', '', 0.00000000, 0.00000000, 0), (210400, '抚顺市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210402, '新抚区', 210400, 3, '', '', 0.00000000, 0.00000000, 0), (210403, '东洲区', 210400, 3, '', '', 0.00000000, 0.00000000, 0), (210404, '望花区', 210400, 3, '', '', 0.00000000, 0.00000000, 0), (210411, '顺城区', 210400, 3, '', '', 0.00000000, 0.00000000, 0), (210421, '抚顺县', 210400, 3, '', '', 0.00000000, 0.00000000, 0), (210422, '新宾满族自治县', 210400, 3, '', '', 0.00000000, 0.00000000, 0), (210423, '清原满族自治县', 210400, 3, '', '', 0.00000000, 0.00000000, 0), (210500, '本溪市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210502, '平山区', 210500, 3, '', '', 0.00000000, 0.00000000, 0), (210503, '溪湖区', 210500, 3, '', '', 0.00000000, 0.00000000, 0), (210504, '明山区', 210500, 3, '', '', 0.00000000, 0.00000000, 0), (210505, '南芬区', 210500, 3, '', '', 0.00000000, 0.00000000, 0), (210521, '本溪满族自治县', 210500, 3, '', '', 0.00000000, 0.00000000, 0), (210522, '桓仁满族自治县', 210500, 3, '', '', 0.00000000, 0.00000000, 0), (210600, '丹东市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210602, '元宝区', 210600, 3, '', '', 0.00000000, 0.00000000, 0), (210603, '振兴区', 210600, 3, '', '', 0.00000000, 0.00000000, 0), (210604, '振安区', 210600, 3, '', '', 0.00000000, 0.00000000, 0), (210624, '宽甸满族自治县', 210600, 3, '', '', 0.00000000, 0.00000000, 0), (210681, '东港市', 210600, 3, '', '', 0.00000000, 0.00000000, 0), (210682, '凤城市', 210600, 3, '', '', 0.00000000, 0.00000000, 0), (210700, '锦州市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210702, '古塔区', 210700, 3, '', '', 0.00000000, 0.00000000, 0), (210703, '凌河区', 210700, 3, '', '', 0.00000000, 0.00000000, 0), (210711, '太和区', 210700, 3, '', '', 0.00000000, 0.00000000, 0), (210726, '黑山县', 210700, 3, '', '', 0.00000000, 0.00000000, 0), (210727, '义县', 210700, 3, '', '', 0.00000000, 0.00000000, 0), (210781, '凌海市', 210700, 3, '', '', 0.00000000, 0.00000000, 0), (210782, '北镇市', 210700, 3, '', '', 0.00000000, 0.00000000, 0), (210800, '营口市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210802, '站前区', 210800, 3, '', '', 0.00000000, 0.00000000, 0), (210803, '西市区', 210800, 3, '', '', 0.00000000, 0.00000000, 0), (210804, '鲅鱼圈区', 210800, 3, '', '', 0.00000000, 0.00000000, 0), (210811, '老边区', 210800, 3, '', '', 0.00000000, 0.00000000, 0), (210881, '盖州市', 210800, 3, '', '', 0.00000000, 0.00000000, 0), (210882, '大石桥市', 210800, 3, '', '', 0.00000000, 0.00000000, 0), (210900, '阜新市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (210902, '海州区', 210900, 3, '', '', 0.00000000, 0.00000000, 0), (210903, '新邱区', 210900, 3, '', '', 0.00000000, 0.00000000, 0), (210904, '太平区', 210900, 3, '', '', 0.00000000, 0.00000000, 0), (210905, '清河门区', 210900, 3, '', '', 0.00000000, 0.00000000, 0), (210911, '细河区', 210900, 3, '', '', 0.00000000, 0.00000000, 0), (210921, '阜新蒙古族自治县', 210900, 3, '', '', 0.00000000, 0.00000000, 0), (210922, '彰武县', 210900, 3, '', '', 0.00000000, 0.00000000, 0), (211000, '辽阳市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (211002, '白塔区', 211000, 3, '', '', 0.00000000, 0.00000000, 0), (211003, '文圣区', 211000, 3, '', '', 0.00000000, 0.00000000, 0), (211004, '宏伟区', 211000, 3, '', '', 0.00000000, 0.00000000, 0), (211005, '弓长岭区', 211000, 3, '', '', 0.00000000, 0.00000000, 0), (211011, '太子河区', 211000, 3, '', '', 0.00000000, 0.00000000, 0), (211021, '辽阳县', 211000, 3, '', '', 0.00000000, 0.00000000, 0), (211081, '灯塔市', 211000, 3, '', '', 0.00000000, 0.00000000, 0), (211100, '盘锦市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (211102, '双台子区', 211100, 3, '', '', 0.00000000, 0.00000000, 0), (211103, '兴隆台区', 211100, 3, '', '', 0.00000000, 0.00000000, 0), (211104, '大洼区', 211100, 3, '', '', 0.00000000, 0.00000000, 0), (211122, '盘山县', 211100, 3, '', '', 0.00000000, 0.00000000, 0), (211200, '铁岭市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (211202, '银州区', 211200, 3, '', '', 0.00000000, 0.00000000, 0), (211204, '清河区', 211200, 3, '', '', 0.00000000, 0.00000000, 0), (211221, '铁岭县', 211200, 3, '', '', 0.00000000, 0.00000000, 0), (211223, '西丰县', 211200, 3, '', '', 0.00000000, 0.00000000, 0), (211224, '昌图县', 211200, 3, '', '', 0.00000000, 0.00000000, 0), (211281, '调兵山市', 211200, 3, '', '', 0.00000000, 0.00000000, 0), (211282, '开原市', 211200, 3, '', '', 0.00000000, 0.00000000, 0), (211300, '朝阳市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (211302, '双塔区', 211300, 3, '', '', 0.00000000, 0.00000000, 0), (211303, '龙城区', 211300, 3, '', '', 0.00000000, 0.00000000, 0), (211321, '朝阳县', 211300, 3, '', '', 0.00000000, 0.00000000, 0), (211322, '建平县', 211300, 3, '', '', 0.00000000, 0.00000000, 0), (211324, '喀喇沁左翼蒙古族自治县', 211300, 3, '', '', 0.00000000, 0.00000000, 0), (211381, '北票市', 211300, 3, '', '', 0.00000000, 0.00000000, 0), (211382, '凌源市', 211300, 3, '', '', 0.00000000, 0.00000000, 0), (211400, '葫芦岛市', 210000, 2, '', '', 0.00000000, 0.00000000, 0), (211402, '连山区', 211400, 3, '', '', 0.00000000, 0.00000000, 0), (211403, '龙港区', 211400, 3, '', '', 0.00000000, 0.00000000, 0), (211404, '南票区', 211400, 3, '', '', 0.00000000, 0.00000000, 0), (211421, '绥中县', 211400, 3, '', '', 0.00000000, 0.00000000, 0), (211422, '建昌县', 211400, 3, '', '', 0.00000000, 0.00000000, 0), (211481, '兴城市', 211400, 3, '', '', 0.00000000, 0.00000000, 0), (220000, '吉林省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (220100, '长春市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220102, '南关区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220103, '宽城区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220104, '朝阳区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220105, '二道区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220106, '绿园区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220112, '双阳区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220113, '九台区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220122, '农安县', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220171, '长春经济技术开发区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220172, '长春净月高新技术产业开发区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220173, '长春高新技术产业开发区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220174, '长春汽车经济技术开发区', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220182, '榆树市', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220183, '德惠市', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220184, '公主岭市', 220100, 3, '', '', 0.00000000, 0.00000000, 0), (220200, '吉林市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220202, '昌邑区', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220203, '龙潭区', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220204, '船营区', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220211, '丰满区', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220221, '永吉县', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220271, '吉林经济开发区', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220272, '吉林高新技术产业开发区', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220273, '吉林中国新加坡食品区', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220281, '蛟河市', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220282, '桦甸市', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220283, '舒兰市', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220284, '磐石市', 220200, 3, '', '', 0.00000000, 0.00000000, 0), (220300, '四平市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220302, '铁西区', 220300, 3, '', '', 0.00000000, 0.00000000, 0), (220303, '铁东区', 220300, 3, '', '', 0.00000000, 0.00000000, 0), (220322, '梨树县', 220300, 3, '', '', 0.00000000, 0.00000000, 0), (220323, '伊通满族自治县', 220300, 3, '', '', 0.00000000, 0.00000000, 0), (220382, '双辽市', 220300, 3, '', '', 0.00000000, 0.00000000, 0), (220400, '辽源市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220402, '龙山区', 220400, 3, '', '', 0.00000000, 0.00000000, 0), (220403, '西安区', 220400, 3, '', '', 0.00000000, 0.00000000, 0), (220421, '东丰县', 220400, 3, '', '', 0.00000000, 0.00000000, 0), (220422, '东辽县', 220400, 3, '', '', 0.00000000, 0.00000000, 0), (220500, '通化市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220502, '东昌区', 220500, 3, '', '', 0.00000000, 0.00000000, 0), (220503, '二道江区', 220500, 3, '', '', 0.00000000, 0.00000000, 0), (220521, '通化县', 220500, 3, '', '', 0.00000000, 0.00000000, 0), (220523, '辉南县', 220500, 3, '', '', 0.00000000, 0.00000000, 0), (220524, '柳河县', 220500, 3, '', '', 0.00000000, 0.00000000, 0), (220581, '梅河口市', 220500, 3, '', '', 0.00000000, 0.00000000, 0), (220582, '集安市', 220500, 3, '', '', 0.00000000, 0.00000000, 0), (220600, '白山市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220602, '浑江区', 220600, 3, '', '', 0.00000000, 0.00000000, 0), (220605, '江源区', 220600, 3, '', '', 0.00000000, 0.00000000, 0), (220621, '抚松县', 220600, 3, '', '', 0.00000000, 0.00000000, 0), (220622, '靖宇县', 220600, 3, '', '', 0.00000000, 0.00000000, 0), (220623, '长白朝鲜族自治县', 220600, 3, '', '', 0.00000000, 0.00000000, 0), (220681, '临江市', 220600, 3, '', '', 0.00000000, 0.00000000, 0), (220700, '松原市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220702, '宁江区', 220700, 3, '', '', 0.00000000, 0.00000000, 0), (220721, '前郭尔罗斯蒙古族自治县', 220700, 3, '', '', 0.00000000, 0.00000000, 0), (220722, '长岭县', 220700, 3, '', '', 0.00000000, 0.00000000, 0), (220723, '乾安县', 220700, 3, '', '', 0.00000000, 0.00000000, 0), (220771, '吉林松原经济开发区', 220700, 3, '', '', 0.00000000, 0.00000000, 0), (220781, '扶余市', 220700, 3, '', '', 0.00000000, 0.00000000, 0), (220800, '白城市', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (220802, '洮北区', 220800, 3, '', '', 0.00000000, 0.00000000, 0), (220821, '镇赉县', 220800, 3, '', '', 0.00000000, 0.00000000, 0), (220822, '通榆县', 220800, 3, '', '', 0.00000000, 0.00000000, 0), (220871, '吉林白城经济开发区', 220800, 3, '', '', 0.00000000, 0.00000000, 0), (220881, '洮南市', 220800, 3, '', '', 0.00000000, 0.00000000, 0), (220882, '大安市', 220800, 3, '', '', 0.00000000, 0.00000000, 0), (222400, '延边朝鲜族自治州', 220000, 2, '', '', 0.00000000, 0.00000000, 0), (222401, '延吉市', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (222402, '图们市', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (222403, '敦化市', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (222404, '珲春市', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (222405, '龙井市', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (222406, '和龙市', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (222424, '汪清县', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (222426, '安图县', 222400, 3, '', '', 0.00000000, 0.00000000, 0), (230000, '黑龙江省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (230100, '哈尔滨市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230102, '道里区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230103, '南岗区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230104, '道外区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230108, '平房区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230109, '松北区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230110, '香坊区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230111, '呼兰区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230112, '阿城区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230113, '双城区', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230123, '依兰县', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230124, '方正县', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230125, '宾县', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230126, '巴彦县', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230127, '木兰县', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230128, '通河县', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230129, '延寿县', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230183, '尚志市', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230184, '五常市', 230100, 3, '', '', 0.00000000, 0.00000000, 0), (230200, '齐齐哈尔市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230202, '龙沙区', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230203, '建华区', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230204, '铁锋区', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230205, '昂昂溪区', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230206, '富拉尔基区', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230207, '碾子山区', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230208, '梅里斯达斡尔族区', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230221, '龙江县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230223, '依安县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230224, '泰来县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230225, '甘南县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230227, '富裕县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230229, '克山县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230230, '克东县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230231, '拜泉县', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230281, '讷河市', 230200, 3, '', '', 0.00000000, 0.00000000, 0), (230300, '鸡西市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230302, '鸡冠区', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230303, '恒山区', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230304, '滴道区', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230305, '梨树区', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230306, '城子河区', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230307, '麻山区', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230321, '鸡东县', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230381, '虎林市', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230382, '密山市', 230300, 3, '', '', 0.00000000, 0.00000000, 0), (230400, '鹤岗市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230402, '向阳区', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230403, '工农区', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230404, '南山区', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230405, '兴安区', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230406, '东山区', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230407, '兴山区', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230421, '萝北县', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230422, '绥滨县', 230400, 3, '', '', 0.00000000, 0.00000000, 0), (230500, '双鸭山市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230502, '尖山区', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230503, '岭东区', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230505, '四方台区', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230506, '宝山区', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230521, '集贤县', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230522, '友谊县', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230523, '宝清县', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230524, '饶河县', 230500, 3, '', '', 0.00000000, 0.00000000, 0), (230600, '大庆市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230602, '萨尔图区', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230603, '龙凤区', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230604, '让胡路区', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230605, '红岗区', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230606, '大同区', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230621, '肇州县', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230622, '肇源县', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230623, '林甸县', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230624, '杜尔伯特蒙古族自治县', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230671, '大庆高新技术产业开发区', 230600, 3, '', '', 0.00000000, 0.00000000, 0), (230700, '伊春市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230717, '伊美区', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230718, '乌翠区', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230719, '友好区', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230722, '嘉荫县', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230723, '汤旺县', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230724, '丰林县', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230725, '大箐山县', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230726, '南岔县', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230751, '金林区', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230781, '铁力市', 230700, 3, '', '', 0.00000000, 0.00000000, 0), (230800, '佳木斯市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230803, '向阳区', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230804, '前进区', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230805, '东风区', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230811, '郊区', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230822, '桦南县', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230826, '桦川县', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230828, '汤原县', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230881, '同江市', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230882, '富锦市', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230883, '抚远市', 230800, 3, '', '', 0.00000000, 0.00000000, 0), (230900, '七台河市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (230902, '新兴区', 230900, 3, '', '', 0.00000000, 0.00000000, 0), (230903, '桃山区', 230900, 3, '', '', 0.00000000, 0.00000000, 0), (230904, '茄子河区', 230900, 3, '', '', 0.00000000, 0.00000000, 0), (230921, '勃利县', 230900, 3, '', '', 0.00000000, 0.00000000, 0), (231000, '牡丹江市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (231002, '东安区', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231003, '阳明区', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231004, '爱民区', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231005, '西安区', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231025, '林口县', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231071, '牡丹江经济技术开发区', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231081, '绥芬河市', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231083, '海林市', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231084, '宁安市', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231085, '穆棱市', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231086, '东宁市', 231000, 3, '', '', 0.00000000, 0.00000000, 0), (231100, '黑河市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (231102, '爱辉区', 231100, 3, '', '', 0.00000000, 0.00000000, 0), (231123, '逊克县', 231100, 3, '', '', 0.00000000, 0.00000000, 0), (231124, '孙吴县', 231100, 3, '', '', 0.00000000, 0.00000000, 0), (231181, '北安市', 231100, 3, '', '', 0.00000000, 0.00000000, 0), (231182, '五大连池市', 231100, 3, '', '', 0.00000000, 0.00000000, 0), (231183, '嫩江市', 231100, 3, '', '', 0.00000000, 0.00000000, 0), (231200, '绥化市', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (231202, '北林区', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231221, '望奎县', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231222, '兰西县', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231223, '青冈县', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231224, '庆安县', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231225, '明水县', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231226, '绥棱县', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231281, '安达市', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231282, '肇东市', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (231283, '海伦市', 231200, 3, '', '', 0.00000000, 0.00000000, 0), (232700, '大兴安岭地区', 230000, 2, '', '', 0.00000000, 0.00000000, 0), (232701, '漠河市', 232700, 3, '', '', 0.00000000, 0.00000000, 0), (232721, '呼玛县', 232700, 3, '', '', 0.00000000, 0.00000000, 0), (232722, '塔河县', 232700, 3, '', '', 0.00000000, 0.00000000, 0), (232761, '加格达奇区', 232700, 3, '', '', 0.00000000, 0.00000000, 0), (232762, '松岭区', 232700, 3, '', '', 0.00000000, 0.00000000, 0), (232763, '新林区', 232700, 3, '', '', 0.00000000, 0.00000000, 0), (232764, '呼中区', 232700, 3, '', '', 0.00000000, 0.00000000, 0), (310000, '上海市', 0, 1, '', '', 0.00000000, 0.00000000, 0), (310100, '上海市', 310000, 2, '', '', 0.00000000, 0.00000000, 0), (310101, '黄浦区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310104, '徐汇区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310105, '长宁区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310106, '静安区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310107, '普陀区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310109, '虹口区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310110, '杨浦区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310112, '闵行区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310113, '宝山区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310114, '嘉定区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310115, '浦东新区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310116, '金山区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310117, '松江区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310118, '青浦区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310120, '奉贤区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (310151, '崇明区', 310100, 3, '', '', 0.00000000, 0.00000000, 0), (320000, '江苏省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (320100, '南京市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320102, '玄武区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320104, '秦淮区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320105, '建邺区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320106, '鼓楼区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320111, '浦口区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320113, '栖霞区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320114, '雨花台区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320115, '江宁区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320116, '六合区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320117, '溧水区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320118, '高淳区', 320100, 3, '', '', 0.00000000, 0.00000000, 0), (320200, '无锡市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320205, '锡山区', 320200, 3, '', '', 0.00000000, 0.00000000, 0), (320206, '惠山区', 320200, 3, '', '', 0.00000000, 0.00000000, 0), (320211, '滨湖区', 320200, 3, '', '', 0.00000000, 0.00000000, 0), (320213, '梁溪区', 320200, 3, '', '', 0.00000000, 0.00000000, 0), (320214, '新吴区', 320200, 3, '', '', 0.00000000, 0.00000000, 0), (320281, '江阴市', 320200, 3, '', '', 0.00000000, 0.00000000, 0), (320282, '宜兴市', 320200, 3, '', '', 0.00000000, 0.00000000, 0), (320300, '徐州市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320302, '鼓楼区', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320303, '云龙区', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320305, '贾汪区', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320311, '泉山区', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320312, '铜山区', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320321, '丰县', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320322, '沛县', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320324, '睢宁县', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320371, '徐州经济技术开发区', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320381, '新沂市', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320382, '邳州市', 320300, 3, '', '', 0.00000000, 0.00000000, 0), (320400, '常州市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320402, '天宁区', 320400, 3, '', '', 0.00000000, 0.00000000, 0), (320404, '钟楼区', 320400, 3, '', '', 0.00000000, 0.00000000, 0), (320411, '新北区', 320400, 3, '', '', 0.00000000, 0.00000000, 0), (320412, '武进区', 320400, 3, '', '', 0.00000000, 0.00000000, 0), (320413, '金坛区', 320400, 3, '', '', 0.00000000, 0.00000000, 0), (320481, '溧阳市', 320400, 3, '', '', 0.00000000, 0.00000000, 0), (320500, '苏州市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320505, '虎丘区', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320506, '吴中区', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320507, '相城区', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320508, '姑苏区', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320509, '吴江区', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320571, '苏州工业园区', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320581, '常熟市', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320582, '张家港市', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320583, '昆山市', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320585, '太仓市', 320500, 3, '', '', 0.00000000, 0.00000000, 0), (320600, '南通市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320612, '通州区', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320613, '崇川区', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320614, '海门区', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320623, '如东县', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320671, '南通经济技术开发区', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320681, '启东市', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320682, '如皋市', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320685, '海安市', 320600, 3, '', '', 0.00000000, 0.00000000, 0), (320700, '连云港市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320703, '连云区', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320706, '海州区', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320707, '赣榆区', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320722, '东海县', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320723, '灌云县', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320724, '灌南县', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320771, '连云港经济技术开发区', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320772, '连云港高新技术产业开发区', 320700, 3, '', '', 0.00000000, 0.00000000, 0), (320800, '淮安市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320803, '淮安区', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320804, '淮阴区', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320812, '清江浦区', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320813, '洪泽区', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320826, '涟水县', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320830, '盱眙县', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320831, '金湖县', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320871, '淮安经济技术开发区', 320800, 3, '', '', 0.00000000, 0.00000000, 0), (320900, '盐城市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (320902, '亭湖区', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320903, '盐都区', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320904, '大丰区', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320921, '响水县', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320922, '滨海县', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320923, '阜宁县', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320924, '射阳县', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320925, '建湖县', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320971, '盐城经济技术开发区', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (320981, '东台市', 320900, 3, '', '', 0.00000000, 0.00000000, 0), (321000, '扬州市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (321002, '广陵区', 321000, 3, '', '', 0.00000000, 0.00000000, 0), (321003, '邗江区', 321000, 3, '', '', 0.00000000, 0.00000000, 0), (321012, '江都区', 321000, 3, '', '', 0.00000000, 0.00000000, 0), (321023, '宝应县', 321000, 3, '', '', 0.00000000, 0.00000000, 0), (321071, '扬州经济技术开发区', 321000, 3, '', '', 0.00000000, 0.00000000, 0), (321081, '仪征市', 321000, 3, '', '', 0.00000000, 0.00000000, 0), (321084, '高邮市', 321000, 3, '', '', 0.00000000, 0.00000000, 0), (321100, '镇江市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (321102, '京口区', 321100, 3, '', '', 0.00000000, 0.00000000, 0), (321111, '润州区', 321100, 3, '', '', 0.00000000, 0.00000000, 0), (321112, '丹徒区', 321100, 3, '', '', 0.00000000, 0.00000000, 0), (321171, '镇江新区', 321100, 3, '', '', 0.00000000, 0.00000000, 0), (321181, '丹阳市', 321100, 3, '', '', 0.00000000, 0.00000000, 0), (321182, '扬中市', 321100, 3, '', '', 0.00000000, 0.00000000, 0), (321183, '句容市', 321100, 3, '', '', 0.00000000, 0.00000000, 0), (321200, '泰州市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (321202, '海陵区', 321200, 3, '', '', 0.00000000, 0.00000000, 0), (321203, '高港区', 321200, 3, '', '', 0.00000000, 0.00000000, 0), (321204, '姜堰区', 321200, 3, '', '', 0.00000000, 0.00000000, 0), (321271, '泰州医药高新技术产业开发区', 321200, 3, '', '', 0.00000000, 0.00000000, 0), (321281, '兴化市', 321200, 3, '', '', 0.00000000, 0.00000000, 0), (321282, '靖江市', 321200, 3, '', '', 0.00000000, 0.00000000, 0), (321283, '泰兴市', 321200, 3, '', '', 0.00000000, 0.00000000, 0), (321300, '宿迁市', 320000, 2, '', '', 0.00000000, 0.00000000, 0), (321302, '宿城区', 321300, 3, '', '', 0.00000000, 0.00000000, 0), (321311, '宿豫区', 321300, 3, '', '', 0.00000000, 0.00000000, 0), (321322, '沭阳县', 321300, 3, '', '', 0.00000000, 0.00000000, 0), (321323, '泗阳县', 321300, 3, '', '', 0.00000000, 0.00000000, 0), (321324, '泗洪县', 321300, 3, '', '', 0.00000000, 0.00000000, 0), (321371, '宿迁经济技术开发区', 321300, 3, '', '', 0.00000000, 0.00000000, 0), (330000, '浙江省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (330100, '杭州市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330102, '上城区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330105, '拱墅区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330106, '西湖区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330108, '滨江区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330109, '萧山区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330110, '余杭区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330111, '富阳区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330112, '临安区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330113, '临平区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330114, '钱塘区', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330122, '桐庐县', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330127, '淳安县', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330182, '建德市', 330100, 3, '', '', 0.00000000, 0.00000000, 0), (330200, '宁波市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330203, '海曙区', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330205, '江北区', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330206, '北仑区', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330211, '镇海区', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330212, '鄞州区', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330213, '奉化区', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330225, '象山县', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330226, '宁海县', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330281, '余姚市', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330282, '慈溪市', 330200, 3, '', '', 0.00000000, 0.00000000, 0), (330300, '温州市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330302, '鹿城区', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330303, '龙湾区', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330304, '瓯海区', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330305, '洞头区', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330324, '永嘉县', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330326, '平阳县', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330327, '苍南县', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330328, '文成县', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330329, '泰顺县', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330381, '瑞安市', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330382, '乐清市', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330383, '龙港市', 330300, 3, '', '', 0.00000000, 0.00000000, 0), (330400, '嘉兴市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330402, '南湖区', 330400, 3, '', '', 0.00000000, 0.00000000, 0), (330411, '秀洲区', 330400, 3, '', '', 0.00000000, 0.00000000, 0), (330421, '嘉善县', 330400, 3, '', '', 0.00000000, 0.00000000, 0), (330424, '海盐县', 330400, 3, '', '', 0.00000000, 0.00000000, 0), (330481, '海宁市', 330400, 3, '', '', 0.00000000, 0.00000000, 0), (330482, '平湖市', 330400, 3, '', '', 0.00000000, 0.00000000, 0), (330483, '桐乡市', 330400, 3, '', '', 0.00000000, 0.00000000, 0), (330500, '湖州市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330502, '吴兴区', 330500, 3, '', '', 0.00000000, 0.00000000, 0), (330503, '南浔区', 330500, 3, '', '', 0.00000000, 0.00000000, 0), (330521, '德清县', 330500, 3, '', '', 0.00000000, 0.00000000, 0), (330522, '长兴县', 330500, 3, '', '', 0.00000000, 0.00000000, 0), (330523, '安吉县', 330500, 3, '', '', 0.00000000, 0.00000000, 0), (330600, '绍兴市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330602, '越城区', 330600, 3, '', '', 0.00000000, 0.00000000, 0), (330603, '柯桥区', 330600, 3, '', '', 0.00000000, 0.00000000, 0), (330604, '上虞区', 330600, 3, '', '', 0.00000000, 0.00000000, 0), (330624, '新昌县', 330600, 3, '', '', 0.00000000, 0.00000000, 0), (330681, '诸暨市', 330600, 3, '', '', 0.00000000, 0.00000000, 0), (330683, '嵊州市', 330600, 3, '', '', 0.00000000, 0.00000000, 0), (330700, '金华市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330702, '婺城区', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330703, '金东区', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330723, '武义县', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330726, '浦江县', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330727, '磐安县', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330781, '兰溪市', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330782, '义乌市', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330783, '东阳市', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330784, '永康市', 330700, 3, '', '', 0.00000000, 0.00000000, 0), (330800, '衢州市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330802, '柯城区', 330800, 3, '', '', 0.00000000, 0.00000000, 0), (330803, '衢江区', 330800, 3, '', '', 0.00000000, 0.00000000, 0), (330822, '常山县', 330800, 3, '', '', 0.00000000, 0.00000000, 0), (330824, '开化县', 330800, 3, '', '', 0.00000000, 0.00000000, 0), (330825, '龙游县', 330800, 3, '', '', 0.00000000, 0.00000000, 0), (330881, '江山市', 330800, 3, '', '', 0.00000000, 0.00000000, 0), (330900, '舟山市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (330902, '定海区', 330900, 3, '', '', 0.00000000, 0.00000000, 0), (330903, '普陀区', 330900, 3, '', '', 0.00000000, 0.00000000, 0), (330921, '岱山县', 330900, 3, '', '', 0.00000000, 0.00000000, 0), (330922, '嵊泗县', 330900, 3, '', '', 0.00000000, 0.00000000, 0), (331000, '台州市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (331002, '椒江区', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331003, '黄岩区', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331004, '路桥区', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331022, '三门县', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331023, '天台县', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331024, '仙居县', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331081, '温岭市', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331082, '临海市', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331083, '玉环市', 331000, 3, '', '', 0.00000000, 0.00000000, 0), (331100, '丽水市', 330000, 2, '', '', 0.00000000, 0.00000000, 0), (331102, '莲都区', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331121, '青田县', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331122, '缙云县', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331123, '遂昌县', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331124, '松阳县', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331125, '云和县', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331126, '庆元县', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331127, '景宁畲族自治县', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (331181, '龙泉市', 331100, 3, '', '', 0.00000000, 0.00000000, 0), (340000, '安徽省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (340100, '合肥市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340102, '瑶海区', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340103, '庐阳区', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340104, '蜀山区', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340111, '包河区', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340121, '长丰县', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340122, '肥东县', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340123, '肥西县', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340124, '庐江县', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340171, '合肥高新技术产业开发区', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340172, '合肥经济技术开发区', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340173, '合肥新站高新技术产业开发区', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340181, '巢湖市', 340100, 3, '', '', 0.00000000, 0.00000000, 0), (340200, '芜湖市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340202, '镜湖区', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340207, '鸠江区', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340209, '弋江区', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340210, '湾沚区', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340212, '繁昌区', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340223, '南陵县', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340271, '芜湖经济技术开发区', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340272, '安徽芜湖三山经济开发区', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340281, '无为市', 340200, 3, '', '', 0.00000000, 0.00000000, 0), (340300, '蚌埠市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340302, '龙子湖区', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340303, '蚌山区', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340304, '禹会区', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340311, '淮上区', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340321, '怀远县', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340322, '五河县', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340323, '固镇县', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340371, '蚌埠市高新技术开发区', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340372, '蚌埠市经济开发区', 340300, 3, '', '', 0.00000000, 0.00000000, 0), (340400, '淮南市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340402, '大通区', 340400, 3, '', '', 0.00000000, 0.00000000, 0), (340403, '田家庵区', 340400, 3, '', '', 0.00000000, 0.00000000, 0), (340404, '谢家集区', 340400, 3, '', '', 0.00000000, 0.00000000, 0), (340405, '八公山区', 340400, 3, '', '', 0.00000000, 0.00000000, 0), (340406, '潘集区', 340400, 3, '', '', 0.00000000, 0.00000000, 0), (340421, '凤台县', 340400, 3, '', '', 0.00000000, 0.00000000, 0), (340422, '寿县', 340400, 3, '', '', 0.00000000, 0.00000000, 0), (340500, '马鞍山市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340503, '花山区', 340500, 3, '', '', 0.00000000, 0.00000000, 0), (340504, '雨山区', 340500, 3, '', '', 0.00000000, 0.00000000, 0), (340506, '博望区', 340500, 3, '', '', 0.00000000, 0.00000000, 0), (340521, '当涂县', 340500, 3, '', '', 0.00000000, 0.00000000, 0), (340522, '含山县', 340500, 3, '', '', 0.00000000, 0.00000000, 0), (340523, '和县', 340500, 3, '', '', 0.00000000, 0.00000000, 0), (340600, '淮北市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340602, '杜集区', 340600, 3, '', '', 0.00000000, 0.00000000, 0), (340603, '相山区', 340600, 3, '', '', 0.00000000, 0.00000000, 0), (340604, '烈山区', 340600, 3, '', '', 0.00000000, 0.00000000, 0), (340621, '濉溪县', 340600, 3, '', '', 0.00000000, 0.00000000, 0), (340700, '铜陵市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340705, '铜官区', 340700, 3, '', '', 0.00000000, 0.00000000, 0), (340706, '义安区', 340700, 3, '', '', 0.00000000, 0.00000000, 0), (340711, '郊区', 340700, 3, '', '', 0.00000000, 0.00000000, 0), (340722, '枞阳县', 340700, 3, '', '', 0.00000000, 0.00000000, 0), (340800, '安庆市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (340802, '迎江区', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340803, '大观区', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340811, '宜秀区', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340822, '怀宁县', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340825, '太湖县', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340826, '宿松县', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340827, '望江县', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340828, '岳西县', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340871, '安徽安庆经济开发区', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340881, '桐城市', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (340882, '潜山市', 340800, 3, '', '', 0.00000000, 0.00000000, 0), (341000, '黄山市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341002, '屯溪区', 341000, 3, '', '', 0.00000000, 0.00000000, 0), (341003, '黄山区', 341000, 3, '', '', 0.00000000, 0.00000000, 0), (341004, '徽州区', 341000, 3, '', '', 0.00000000, 0.00000000, 0), (341021, '歙县', 341000, 3, '', '', 0.00000000, 0.00000000, 0), (341022, '休宁县', 341000, 3, '', '', 0.00000000, 0.00000000, 0), (341023, '黟县', 341000, 3, '', '', 0.00000000, 0.00000000, 0), (341024, '祁门县', 341000, 3, '', '', 0.00000000, 0.00000000, 0), (341100, '滁州市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341102, '琅琊区', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341103, '南谯区', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341122, '来安县', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341124, '全椒县', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341125, '定远县', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341126, '凤阳县', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341171, '中新苏滁高新技术产业开发区', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341172, '滁州经济技术开发区', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341181, '天长市', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341182, '明光市', 341100, 3, '', '', 0.00000000, 0.00000000, 0), (341200, '阜阳市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341202, '颍州区', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341203, '颍东区', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341204, '颍泉区', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341221, '临泉县', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341222, '太和县', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341225, '阜南县', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341226, '颍上县', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341271, '阜阳合肥现代产业园区', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341272, '阜阳经济技术开发区', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341282, '界首市', 341200, 3, '', '', 0.00000000, 0.00000000, 0), (341300, '宿州市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341302, '埇桥区', 341300, 3, '', '', 0.00000000, 0.00000000, 0), (341321, '砀山县', 341300, 3, '', '', 0.00000000, 0.00000000, 0), (341322, '萧县', 341300, 3, '', '', 0.00000000, 0.00000000, 0), (341323, '灵璧县', 341300, 3, '', '', 0.00000000, 0.00000000, 0), (341324, '泗县', 341300, 3, '', '', 0.00000000, 0.00000000, 0), (341371, '宿州马鞍山现代产业园区', 341300, 3, '', '', 0.00000000, 0.00000000, 0), (341372, '宿州经济技术开发区', 341300, 3, '', '', 0.00000000, 0.00000000, 0), (341500, '六安市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341502, '金安区', 341500, 3, '', '', 0.00000000, 0.00000000, 0), (341503, '裕安区', 341500, 3, '', '', 0.00000000, 0.00000000, 0), (341504, '叶集区', 341500, 3, '', '', 0.00000000, 0.00000000, 0), (341522, '霍邱县', 341500, 3, '', '', 0.00000000, 0.00000000, 0), (341523, '舒城县', 341500, 3, '', '', 0.00000000, 0.00000000, 0), (341524, '金寨县', 341500, 3, '', '', 0.00000000, 0.00000000, 0), (341525, '霍山县', 341500, 3, '', '', 0.00000000, 0.00000000, 0), (341600, '亳州市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341602, '谯城区', 341600, 3, '', '', 0.00000000, 0.00000000, 0), (341621, '涡阳县', 341600, 3, '', '', 0.00000000, 0.00000000, 0), (341622, '蒙城县', 341600, 3, '', '', 0.00000000, 0.00000000, 0), (341623, '利辛县', 341600, 3, '', '', 0.00000000, 0.00000000, 0), (341700, '池州市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341702, '贵池区', 341700, 3, '', '', 0.00000000, 0.00000000, 0), (341721, '东至县', 341700, 3, '', '', 0.00000000, 0.00000000, 0), (341722, '石台县', 341700, 3, '', '', 0.00000000, 0.00000000, 0), (341723, '青阳县', 341700, 3, '', '', 0.00000000, 0.00000000, 0), (341800, '宣城市', 340000, 2, '', '', 0.00000000, 0.00000000, 0), (341802, '宣州区', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (341821, '郎溪县', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (341823, '泾县', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (341824, '绩溪县', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (341825, '旌德县', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (341871, '宣城市经济开发区', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (341881, '宁国市', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (341882, '广德市', 341800, 3, '', '', 0.00000000, 0.00000000, 0), (350000, '福建省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (350100, '福州市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350102, '鼓楼区', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350103, '台江区', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350104, '仓山区', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350105, '马尾区', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350111, '晋安区', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350112, '长乐区', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350121, '闽侯县', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350122, '连江县', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350123, '罗源县', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350124, '闽清县', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350125, '永泰县', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350128, '平潭县', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350181, '福清市', 350100, 3, '', '', 0.00000000, 0.00000000, 0), (350200, '厦门市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350203, '思明区', 350200, 3, '', '', 0.00000000, 0.00000000, 0), (350205, '海沧区', 350200, 3, '', '', 0.00000000, 0.00000000, 0), (350206, '湖里区', 350200, 3, '', '', 0.00000000, 0.00000000, 0), (350211, '集美区', 350200, 3, '', '', 0.00000000, 0.00000000, 0), (350212, '同安区', 350200, 3, '', '', 0.00000000, 0.00000000, 0), (350213, '翔安区', 350200, 3, '', '', 0.00000000, 0.00000000, 0), (350300, '莆田市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350302, '城厢区', 350300, 3, '', '', 0.00000000, 0.00000000, 0), (350303, '涵江区', 350300, 3, '', '', 0.00000000, 0.00000000, 0), (350304, '荔城区', 350300, 3, '', '', 0.00000000, 0.00000000, 0), (350305, '秀屿区', 350300, 3, '', '', 0.00000000, 0.00000000, 0), (350322, '仙游县', 350300, 3, '', '', 0.00000000, 0.00000000, 0), (350400, '三明市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350404, '三元区', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350405, '沙县区', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350421, '明溪县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350423, '清流县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350424, '宁化县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350425, '大田县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350426, '尤溪县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350428, '将乐县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350429, '泰宁县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350430, '建宁县', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350481, '永安市', 350400, 3, '', '', 0.00000000, 0.00000000, 0), (350500, '泉州市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350502, '鲤城区', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350503, '丰泽区', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350504, '洛江区', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350505, '泉港区', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350521, '惠安县', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350524, '安溪县', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350525, '永春县', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350526, '德化县', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350527, '金门县', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350581, '石狮市', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350582, '晋江市', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350583, '南安市', 350500, 3, '', '', 0.00000000, 0.00000000, 0), (350600, '漳州市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350602, '芗城区', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350603, '龙文区', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350604, '龙海区', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350605, '长泰区', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350622, '云霄县', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350623, '漳浦县', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350624, '诏安县', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350626, '东山县', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350627, '南靖县', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350628, '平和县', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350629, '华安县', 350600, 3, '', '', 0.00000000, 0.00000000, 0), (350700, '南平市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350702, '延平区', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350703, '建阳区', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350721, '顺昌县', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350722, '浦城县', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350723, '光泽县', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350724, '松溪县', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350725, '政和县', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350781, '邵武市', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350782, '武夷山市', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350783, '建瓯市', 350700, 3, '', '', 0.00000000, 0.00000000, 0), (350800, '龙岩市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350802, '新罗区', 350800, 3, '', '', 0.00000000, 0.00000000, 0), (350803, '永定区', 350800, 3, '', '', 0.00000000, 0.00000000, 0), (350821, '长汀县', 350800, 3, '', '', 0.00000000, 0.00000000, 0), (350823, '上杭县', 350800, 3, '', '', 0.00000000, 0.00000000, 0), (350824, '武平县', 350800, 3, '', '', 0.00000000, 0.00000000, 0), (350825, '连城县', 350800, 3, '', '', 0.00000000, 0.00000000, 0), (350881, '漳平市', 350800, 3, '', '', 0.00000000, 0.00000000, 0), (350900, '宁德市', 350000, 2, '', '', 0.00000000, 0.00000000, 0), (350902, '蕉城区', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350921, '霞浦县', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350922, '古田县', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350923, '屏南县', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350924, '寿宁县', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350925, '周宁县', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350926, '柘荣县', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350981, '福安市', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (350982, '福鼎市', 350900, 3, '', '', 0.00000000, 0.00000000, 0), (360000, '江西省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (360100, '南昌市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360102, '东湖区', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360103, '西湖区', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360104, '青云谱区', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360111, '青山湖区', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360112, '新建区', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360113, '红谷滩区', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360121, '南昌县', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360123, '安义县', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360124, '进贤县', 360100, 3, '', '', 0.00000000, 0.00000000, 0), (360200, '景德镇市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360202, '昌江区', 360200, 3, '', '', 0.00000000, 0.00000000, 0), (360203, '珠山区', 360200, 3, '', '', 0.00000000, 0.00000000, 0), (360222, '浮梁县', 360200, 3, '', '', 0.00000000, 0.00000000, 0), (360281, '乐平市', 360200, 3, '', '', 0.00000000, 0.00000000, 0), (360300, '萍乡市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360302, '安源区', 360300, 3, '', '', 0.00000000, 0.00000000, 0), (360313, '湘东区', 360300, 3, '', '', 0.00000000, 0.00000000, 0), (360321, '莲花县', 360300, 3, '', '', 0.00000000, 0.00000000, 0), (360322, '上栗县', 360300, 3, '', '', 0.00000000, 0.00000000, 0), (360323, '芦溪县', 360300, 3, '', '', 0.00000000, 0.00000000, 0), (360400, '九江市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360402, '濂溪区', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360403, '浔阳区', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360404, '柴桑区', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360423, '武宁县', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360424, '修水县', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360425, '永修县', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360426, '德安县', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360428, '都昌县', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360429, '湖口县', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360430, '彭泽县', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360481, '瑞昌市', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360482, '共青城市', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360483, '庐山市', 360400, 3, '', '', 0.00000000, 0.00000000, 0), (360500, '新余市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360502, '渝水区', 360500, 3, '', '', 0.00000000, 0.00000000, 0), (360521, '分宜县', 360500, 3, '', '', 0.00000000, 0.00000000, 0), (360600, '鹰潭市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360602, '月湖区', 360600, 3, '', '', 0.00000000, 0.00000000, 0), (360603, '余江区', 360600, 3, '', '', 0.00000000, 0.00000000, 0), (360681, '贵溪市', 360600, 3, '', '', 0.00000000, 0.00000000, 0), (360700, '赣州市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360702, '章贡区', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360703, '南康区', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360704, '赣县区', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360722, '信丰县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360723, '大余县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360724, '上犹县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360725, '崇义县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360726, '安远县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360728, '定南县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360729, '全南县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360730, '宁都县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360731, '于都县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360732, '兴国县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360733, '会昌县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360734, '寻乌县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360735, '石城县', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360781, '瑞金市', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360783, '龙南市', 360700, 3, '', '', 0.00000000, 0.00000000, 0), (360800, '吉安市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360802, '吉州区', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360803, '青原区', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360821, '吉安县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360822, '吉水县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360823, '峡江县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360824, '新干县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360825, '永丰县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360826, '泰和县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360827, '遂川县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360828, '万安县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360829, '安福县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360830, '永新县', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360881, '井冈山市', 360800, 3, '', '', 0.00000000, 0.00000000, 0), (360900, '宜春市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (360902, '袁州区', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360921, '奉新县', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360922, '万载县', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360923, '上高县', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360924, '宜丰县', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360925, '靖安县', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360926, '铜鼓县', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360981, '丰城市', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360982, '樟树市', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (360983, '高安市', 360900, 3, '', '', 0.00000000, 0.00000000, 0), (361000, '抚州市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (361002, '临川区', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361003, '东乡区', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361021, '南城县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361022, '黎川县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361023, '南丰县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361024, '崇仁县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361025, '乐安县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361026, '宜黄县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361027, '金溪县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361028, '资溪县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361030, '广昌县', 361000, 3, '', '', 0.00000000, 0.00000000, 0), (361100, '上饶市', 360000, 2, '', '', 0.00000000, 0.00000000, 0), (361102, '信州区', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361103, '广丰区', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361104, '广信区', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361123, '玉山县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361124, '铅山县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361125, '横峰县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361126, '弋阳县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361127, '余干县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361128, '鄱阳县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361129, '万年县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361130, '婺源县', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (361181, '德兴市', 361100, 3, '', '', 0.00000000, 0.00000000, 0), (370000, '山东省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (370100, '济南市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370102, '历下区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370103, '市中区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370104, '槐荫区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370105, '天桥区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370112, '历城区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370113, '长清区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370114, '章丘区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370115, '济阳区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370116, '莱芜区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370117, '钢城区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370124, '平阴县', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370126, '商河县', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370171, '济南高新技术产业开发区', 370100, 3, '', '', 0.00000000, 0.00000000, 0), (370200, '青岛市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370202, '市南区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370203, '市北区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370211, '黄岛区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370212, '崂山区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370213, '李沧区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370214, '城阳区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370215, '即墨区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370271, '青岛高新技术产业开发区', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370281, '胶州市', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370283, '平度市', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370285, '莱西市', 370200, 3, '', '', 0.00000000, 0.00000000, 0), (370300, '淄博市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370302, '淄川区', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370303, '张店区', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370304, '博山区', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370305, '临淄区', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370306, '周村区', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370321, '桓台县', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370322, '高青县', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370323, '沂源县', 370300, 3, '', '', 0.00000000, 0.00000000, 0), (370400, '枣庄市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370402, '市中区', 370400, 3, '', '', 0.00000000, 0.00000000, 0), (370403, '薛城区', 370400, 3, '', '', 0.00000000, 0.00000000, 0), (370404, '峄城区', 370400, 3, '', '', 0.00000000, 0.00000000, 0), (370405, '台儿庄区', 370400, 3, '', '', 0.00000000, 0.00000000, 0), (370406, '山亭区', 370400, 3, '', '', 0.00000000, 0.00000000, 0), (370481, '滕州市', 370400, 3, '', '', 0.00000000, 0.00000000, 0), (370500, '东营市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370502, '东营区', 370500, 3, '', '', 0.00000000, 0.00000000, 0), (370503, '河口区', 370500, 3, '', '', 0.00000000, 0.00000000, 0), (370505, '垦利区', 370500, 3, '', '', 0.00000000, 0.00000000, 0), (370522, '利津县', 370500, 3, '', '', 0.00000000, 0.00000000, 0), (370523, '广饶县', 370500, 3, '', '', 0.00000000, 0.00000000, 0), (370571, '东营经济技术开发区', 370500, 3, '', '', 0.00000000, 0.00000000, 0), (370572, '东营港经济开发区', 370500, 3, '', '', 0.00000000, 0.00000000, 0), (370600, '烟台市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370602, '芝罘区', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370611, '福山区', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370612, '牟平区', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370613, '莱山区', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370614, '蓬莱区', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370671, '烟台高新技术产业开发区', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370672, '烟台经济技术开发区', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370681, '龙口市', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370682, '莱阳市', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370683, '莱州市', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370685, '招远市', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370686, '栖霞市', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370687, '海阳市', 370600, 3, '', '', 0.00000000, 0.00000000, 0), (370700, '潍坊市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370702, '潍城区', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370703, '寒亭区', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370704, '坊子区', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370705, '奎文区', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370724, '临朐县', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370725, '昌乐县', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370772, '潍坊滨海经济技术开发区', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370781, '青州市', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370782, '诸城市', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370783, '寿光市', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370784, '安丘市', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370785, '高密市', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370786, '昌邑市', 370700, 3, '', '', 0.00000000, 0.00000000, 0), (370800, '济宁市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370811, '任城区', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370812, '兖州区', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370826, '微山县', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370827, '鱼台县', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370828, '金乡县', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370829, '嘉祥县', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370830, '汶上县', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370831, '泗水县', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370832, '梁山县', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370871, '济宁高新技术产业开发区', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370881, '曲阜市', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370883, '邹城市', 370800, 3, '', '', 0.00000000, 0.00000000, 0), (370900, '泰安市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (370902, '泰山区', 370900, 3, '', '', 0.00000000, 0.00000000, 0), (370911, '岱岳区', 370900, 3, '', '', 0.00000000, 0.00000000, 0), (370921, '宁阳县', 370900, 3, '', '', 0.00000000, 0.00000000, 0), (370923, '东平县', 370900, 3, '', '', 0.00000000, 0.00000000, 0), (370982, '新泰市', 370900, 3, '', '', 0.00000000, 0.00000000, 0), (370983, '肥城市', 370900, 3, '', '', 0.00000000, 0.00000000, 0), (371000, '威海市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (371002, '环翠区', 371000, 3, '', '', 0.00000000, 0.00000000, 0), (371003, '文登区', 371000, 3, '', '', 0.00000000, 0.00000000, 0), (371071, '威海火炬高技术产业开发区', 371000, 3, '', '', 0.00000000, 0.00000000, 0), (371072, '威海经济技术开发区', 371000, 3, '', '', 0.00000000, 0.00000000, 0), (371073, '威海临港经济技术开发区', 371000, 3, '', '', 0.00000000, 0.00000000, 0), (371082, '荣成市', 371000, 3, '', '', 0.00000000, 0.00000000, 0), (371083, '乳山市', 371000, 3, '', '', 0.00000000, 0.00000000, 0), (371100, '日照市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (371102, '东港区', 371100, 3, '', '', 0.00000000, 0.00000000, 0), (371103, '岚山区', 371100, 3, '', '', 0.00000000, 0.00000000, 0), (371121, '五莲县', 371100, 3, '', '', 0.00000000, 0.00000000, 0), (371122, '莒县', 371100, 3, '', '', 0.00000000, 0.00000000, 0), (371171, '日照经济技术开发区', 371100, 3, '', '', 0.00000000, 0.00000000, 0), (371300, '临沂市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (371302, '兰山区', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371311, '罗庄区', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371312, '河东区', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371321, '沂南县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371322, '郯城县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371323, '沂水县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371324, '兰陵县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371325, '费县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371326, '平邑县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371327, '莒南县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371328, '蒙阴县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371329, '临沭县', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371371, '临沂高新技术产业开发区', 371300, 3, '', '', 0.00000000, 0.00000000, 0), (371400, '德州市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (371402, '德城区', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371403, '陵城区', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371422, '宁津县', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371423, '庆云县', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371424, '临邑县', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371425, '齐河县', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371426, '平原县', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371427, '夏津县', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371428, '武城县', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371471, '德州天衢新区', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371481, '乐陵市', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371482, '禹城市', 371400, 3, '', '', 0.00000000, 0.00000000, 0), (371500, '聊城市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (371502, '东昌府区', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371503, '茌平区', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371521, '阳谷县', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371522, '莘县', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371524, '东阿县', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371525, '冠县', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371526, '高唐县', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371581, '临清市', 371500, 3, '', '', 0.00000000, 0.00000000, 0), (371600, '滨州市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (371602, '滨城区', 371600, 3, '', '', 0.00000000, 0.00000000, 0), (371603, '沾化区', 371600, 3, '', '', 0.00000000, 0.00000000, 0), (371621, '惠民县', 371600, 3, '', '', 0.00000000, 0.00000000, 0), (371622, '阳信县', 371600, 3, '', '', 0.00000000, 0.00000000, 0), (371623, '无棣县', 371600, 3, '', '', 0.00000000, 0.00000000, 0), (371625, '博兴县', 371600, 3, '', '', 0.00000000, 0.00000000, 0), (371681, '邹平市', 371600, 3, '', '', 0.00000000, 0.00000000, 0), (371700, '菏泽市', 370000, 2, '', '', 0.00000000, 0.00000000, 0), (371702, '牡丹区', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371703, '定陶区', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371721, '曹县', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371722, '单县', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371723, '成武县', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371724, '巨野县', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371725, '郓城县', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371726, '鄄城县', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371728, '东明县', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371771, '菏泽经济技术开发区', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (371772, '菏泽高新技术开发区', 371700, 3, '', '', 0.00000000, 0.00000000, 0), (410000, '河南省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (410100, '郑州市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410102, '中原区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410103, '二七区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410104, '管城回族区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410105, '金水区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410106, '上街区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410108, '惠济区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410122, '中牟县', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410171, '郑州经济技术开发区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410172, '郑州高新技术产业开发区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410173, '郑州航空港经济综合实验区', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410181, '巩义市', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410182, '荥阳市', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410183, '新密市', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410184, '新郑市', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410185, '登封市', 410100, 3, '', '', 0.00000000, 0.00000000, 0), (410200, '开封市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410202, '龙亭区', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410203, '顺河回族区', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410204, '鼓楼区', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410205, '禹王台区', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410212, '祥符区', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410221, '杞县', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410222, '通许县', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410223, '尉氏县', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410225, '兰考县', 410200, 3, '', '', 0.00000000, 0.00000000, 0), (410300, '洛阳市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410302, '老城区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410303, '西工区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410304, '瀍河回族区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410305, '涧西区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410307, '偃师区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410308, '孟津区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410311, '洛龙区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410323, '新安县', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410324, '栾川县', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410325, '嵩县', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410326, '汝阳县', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410327, '宜阳县', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410328, '洛宁县', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410329, '伊川县', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410371, '洛阳高新技术产业开发区', 410300, 3, '', '', 0.00000000, 0.00000000, 0), (410400, '平顶山市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410402, '新华区', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410403, '卫东区', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410404, '石龙区', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410411, '湛河区', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410421, '宝丰县', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410422, '叶县', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410423, '鲁山县', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410425, '郏县', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410471, '平顶山高新技术产业开发区', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410472, '平顶山市城乡一体化示范区', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410481, '舞钢市', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410482, '汝州市', 410400, 3, '', '', 0.00000000, 0.00000000, 0), (410500, '安阳市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410502, '文峰区', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410503, '北关区', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410505, '殷都区', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410506, '龙安区', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410522, '安阳县', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410523, '汤阴县', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410526, '滑县', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410527, '内黄县', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410571, '安阳高新技术产业开发区', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410581, '林州市', 410500, 3, '', '', 0.00000000, 0.00000000, 0), (410600, '鹤壁市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410602, '鹤山区', 410600, 3, '', '', 0.00000000, 0.00000000, 0), (410603, '山城区', 410600, 3, '', '', 0.00000000, 0.00000000, 0), (410611, '淇滨区', 410600, 3, '', '', 0.00000000, 0.00000000, 0), (410621, '浚县', 410600, 3, '', '', 0.00000000, 0.00000000, 0), (410622, '淇县', 410600, 3, '', '', 0.00000000, 0.00000000, 0), (410671, '鹤壁经济技术开发区', 410600, 3, '', '', 0.00000000, 0.00000000, 0), (410700, '新乡市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410702, '红旗区', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410703, '卫滨区', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410704, '凤泉区', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410711, '牧野区', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410721, '新乡县', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410724, '获嘉县', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410725, '原阳县', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410726, '延津县', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410727, '封丘县', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410771, '新乡高新技术产业开发区', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410772, '新乡经济技术开发区', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410773, '新乡市平原城乡一体化示范区', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410781, '卫辉市', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410782, '辉县市', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410783, '长垣市', 410700, 3, '', '', 0.00000000, 0.00000000, 0), (410800, '焦作市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410802, '解放区', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410803, '中站区', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410804, '马村区', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410811, '山阳区', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410821, '修武县', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410822, '博爱县', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410823, '武陟县', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410825, '温县', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410871, '焦作城乡一体化示范区', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410882, '沁阳市', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410883, '孟州市', 410800, 3, '', '', 0.00000000, 0.00000000, 0), (410900, '濮阳市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (410902, '华龙区', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (410922, '清丰县', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (410923, '南乐县', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (410926, '范县', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (410927, '台前县', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (410928, '濮阳县', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (410971, '河南濮阳工业园区', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (410972, '濮阳经济技术开发区', 410900, 3, '', '', 0.00000000, 0.00000000, 0), (411000, '许昌市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411002, '魏都区', 411000, 3, '', '', 0.00000000, 0.00000000, 0), (411003, '建安区', 411000, 3, '', '', 0.00000000, 0.00000000, 0), (411024, '鄢陵县', 411000, 3, '', '', 0.00000000, 0.00000000, 0), (411025, '襄城县', 411000, 3, '', '', 0.00000000, 0.00000000, 0), (411071, '许昌经济技术开发区', 411000, 3, '', '', 0.00000000, 0.00000000, 0), (411081, '禹州市', 411000, 3, '', '', 0.00000000, 0.00000000, 0), (411082, '长葛市', 411000, 3, '', '', 0.00000000, 0.00000000, 0), (411100, '漯河市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411102, '源汇区', 411100, 3, '', '', 0.00000000, 0.00000000, 0), (411103, '郾城区', 411100, 3, '', '', 0.00000000, 0.00000000, 0), (411104, '召陵区', 411100, 3, '', '', 0.00000000, 0.00000000, 0), (411121, '舞阳县', 411100, 3, '', '', 0.00000000, 0.00000000, 0), (411122, '临颍县', 411100, 3, '', '', 0.00000000, 0.00000000, 0), (411171, '漯河经济技术开发区', 411100, 3, '', '', 0.00000000, 0.00000000, 0), (411200, '三门峡市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411202, '湖滨区', 411200, 3, '', '', 0.00000000, 0.00000000, 0), (411203, '陕州区', 411200, 3, '', '', 0.00000000, 0.00000000, 0), (411221, '渑池县', 411200, 3, '', '', 0.00000000, 0.00000000, 0), (411224, '卢氏县', 411200, 3, '', '', 0.00000000, 0.00000000, 0), (411271, '河南三门峡经济开发区', 411200, 3, '', '', 0.00000000, 0.00000000, 0), (411281, '义马市', 411200, 3, '', '', 0.00000000, 0.00000000, 0), (411282, '灵宝市', 411200, 3, '', '', 0.00000000, 0.00000000, 0), (411300, '南阳市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411302, '宛城区', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411303, '卧龙区', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411321, '南召县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411322, '方城县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411323, '西峡县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411324, '镇平县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411325, '内乡县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411326, '淅川县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411327, '社旗县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411328, '唐河县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411329, '新野县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411330, '桐柏县', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411371, '南阳高新技术产业开发区', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411372, '南阳市城乡一体化示范区', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411381, '邓州市', 411300, 3, '', '', 0.00000000, 0.00000000, 0), (411400, '商丘市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411402, '梁园区', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411403, '睢阳区', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411421, '民权县', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411422, '睢县', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411423, '宁陵县', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411424, '柘城县', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411425, '虞城县', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411426, '夏邑县', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411471, '豫东综合物流产业聚集区', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411472, '河南商丘经济开发区', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411481, '永城市', 411400, 3, '', '', 0.00000000, 0.00000000, 0), (411500, '信阳市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411502, '浉河区', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411503, '平桥区', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411521, '罗山县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411522, '光山县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411523, '新县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411524, '商城县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411525, '固始县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411526, '潢川县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411527, '淮滨县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411528, '息县', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411571, '信阳高新技术产业开发区', 411500, 3, '', '', 0.00000000, 0.00000000, 0), (411600, '周口市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411602, '川汇区', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411603, '淮阳区', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411621, '扶沟县', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411622, '西华县', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411623, '商水县', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411624, '沈丘县', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411625, '郸城县', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411627, '太康县', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411628, '鹿邑县', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411671, '河南周口经济开发区', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411681, '项城市', 411600, 3, '', '', 0.00000000, 0.00000000, 0), (411700, '驻马店市', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (411702, '驿城区', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411721, '西平县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411722, '上蔡县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411723, '平舆县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411724, '正阳县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411725, '确山县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411726, '泌阳县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411727, '汝南县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411728, '遂平县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411729, '新蔡县', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (411771, '河南驻马店经济开发区', 411700, 3, '', '', 0.00000000, 0.00000000, 0), (419000, '省直辖县', 410000, 2, '', '', 0.00000000, 0.00000000, 0), (419001, '济源市', 419000, 3, '', '', 0.00000000, 0.00000000, 0), (420000, '湖北省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (420100, '武汉市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420102, '江岸区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420103, '江汉区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420104, '硚口区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420105, '汉阳区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420106, '武昌区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420107, '青山区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420111, '洪山区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420112, '东西湖区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420113, '汉南区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420114, '蔡甸区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420115, '江夏区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420116, '黄陂区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420117, '新洲区', 420100, 3, '', '', 0.00000000, 0.00000000, 0), (420200, '黄石市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420202, '黄石港区', 420200, 3, '', '', 0.00000000, 0.00000000, 0), (420203, '西塞山区', 420200, 3, '', '', 0.00000000, 0.00000000, 0), (420204, '下陆区', 420200, 3, '', '', 0.00000000, 0.00000000, 0), (420205, '铁山区', 420200, 3, '', '', 0.00000000, 0.00000000, 0), (420222, '阳新县', 420200, 3, '', '', 0.00000000, 0.00000000, 0), (420281, '大冶市', 420200, 3, '', '', 0.00000000, 0.00000000, 0), (420300, '十堰市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420302, '茅箭区', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420303, '张湾区', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420304, '郧阳区', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420322, '郧西县', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420323, '竹山县', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420324, '竹溪县', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420325, '房县', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420381, '丹江口市', 420300, 3, '', '', 0.00000000, 0.00000000, 0), (420500, '宜昌市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420502, '西陵区', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420503, '伍家岗区', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420504, '点军区', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420505, '猇亭区', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420506, '夷陵区', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420525, '远安县', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420526, '兴山县', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420527, '秭归县', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420528, '长阳土家族自治县', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420529, '五峰土家族自治县', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420581, '宜都市', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420582, '当阳市', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420583, '枝江市', 420500, 3, '', '', 0.00000000, 0.00000000, 0), (420600, '襄阳市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420602, '襄城区', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420606, '樊城区', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420607, '襄州区', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420624, '南漳县', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420625, '谷城县', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420626, '保康县', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420682, '老河口市', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420683, '枣阳市', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420684, '宜城市', 420600, 3, '', '', 0.00000000, 0.00000000, 0), (420700, '鄂州市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420702, '梁子湖区', 420700, 3, '', '', 0.00000000, 0.00000000, 0), (420703, '华容区', 420700, 3, '', '', 0.00000000, 0.00000000, 0), (420704, '鄂城区', 420700, 3, '', '', 0.00000000, 0.00000000, 0), (420800, '荆门市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420802, '东宝区', 420800, 3, '', '', 0.00000000, 0.00000000, 0), (420804, '掇刀区', 420800, 3, '', '', 0.00000000, 0.00000000, 0), (420822, '沙洋县', 420800, 3, '', '', 0.00000000, 0.00000000, 0), (420881, '钟祥市', 420800, 3, '', '', 0.00000000, 0.00000000, 0), (420882, '京山市', 420800, 3, '', '', 0.00000000, 0.00000000, 0), (420900, '孝感市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (420902, '孝南区', 420900, 3, '', '', 0.00000000, 0.00000000, 0), (420921, '孝昌县', 420900, 3, '', '', 0.00000000, 0.00000000, 0), (420922, '大悟县', 420900, 3, '', '', 0.00000000, 0.00000000, 0), (420923, '云梦县', 420900, 3, '', '', 0.00000000, 0.00000000, 0), (420981, '应城市', 420900, 3, '', '', 0.00000000, 0.00000000, 0), (420982, '安陆市', 420900, 3, '', '', 0.00000000, 0.00000000, 0), (420984, '汉川市', 420900, 3, '', '', 0.00000000, 0.00000000, 0), (421000, '荆州市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (421002, '沙市区', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421003, '荆州区', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421022, '公安县', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421024, '江陵县', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421071, '荆州经济技术开发区', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421081, '石首市', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421083, '洪湖市', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421087, '松滋市', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421088, '监利市', 421000, 3, '', '', 0.00000000, 0.00000000, 0), (421100, '黄冈市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (421102, '黄州区', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421121, '团风县', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421122, '红安县', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421123, '罗田县', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421124, '英山县', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421125, '浠水县', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421126, '蕲春县', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421127, '黄梅县', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421171, '龙感湖管理区', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421181, '麻城市', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421182, '武穴市', 421100, 3, '', '', 0.00000000, 0.00000000, 0), (421200, '咸宁市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (421202, '咸安区', 421200, 3, '', '', 0.00000000, 0.00000000, 0), (421221, '嘉鱼县', 421200, 3, '', '', 0.00000000, 0.00000000, 0), (421222, '通城县', 421200, 3, '', '', 0.00000000, 0.00000000, 0), (421223, '崇阳县', 421200, 3, '', '', 0.00000000, 0.00000000, 0), (421224, '通山县', 421200, 3, '', '', 0.00000000, 0.00000000, 0), (421281, '赤壁市', 421200, 3, '', '', 0.00000000, 0.00000000, 0), (421300, '随州市', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (421303, '曾都区', 421300, 3, '', '', 0.00000000, 0.00000000, 0), (421321, '随县', 421300, 3, '', '', 0.00000000, 0.00000000, 0), (421381, '广水市', 421300, 3, '', '', 0.00000000, 0.00000000, 0), (422800, '恩施土家族苗族自治州', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (422801, '恩施市', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (422802, '利川市', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (422822, '建始县', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (422823, '巴东县', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (422825, '宣恩县', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (422826, '咸丰县', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (422827, '来凤县', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (422828, '鹤峰县', 422800, 3, '', '', 0.00000000, 0.00000000, 0), (429000, '省直辖县', 420000, 2, '', '', 0.00000000, 0.00000000, 0), (429004, '仙桃市', 429000, 3, '', '', 0.00000000, 0.00000000, 0), (429005, '潜江市', 429000, 3, '', '', 0.00000000, 0.00000000, 0), (429006, '天门市', 429000, 3, '', '', 0.00000000, 0.00000000, 0), (429021, '神农架林区', 429000, 3, '', '', 0.00000000, 0.00000000, 0), (430000, '湖南省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (430100, '长沙市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430102, '芙蓉区', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430103, '天心区', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430104, '岳麓区', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430105, '开福区', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430111, '雨花区', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430112, '望城区', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430121, '长沙县', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430181, '浏阳市', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430182, '宁乡市', 430100, 3, '', '', 0.00000000, 0.00000000, 0), (430200, '株洲市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430202, '荷塘区', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430203, '芦淞区', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430204, '石峰区', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430211, '天元区', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430212, '渌口区', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430223, '攸县', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430224, '茶陵县', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430225, '炎陵县', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430281, '醴陵市', 430200, 3, '', '', 0.00000000, 0.00000000, 0), (430300, '湘潭市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430302, '雨湖区', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430304, '岳塘区', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430321, '湘潭县', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430371, '湖南湘潭高新技术产业园区', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430372, '湘潭昭山示范区', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430373, '湘潭九华示范区', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430381, '湘乡市', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430382, '韶山市', 430300, 3, '', '', 0.00000000, 0.00000000, 0), (430400, '衡阳市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430405, '珠晖区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430406, '雁峰区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430407, '石鼓区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430408, '蒸湘区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430412, '南岳区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430421, '衡阳县', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430422, '衡南县', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430423, '衡山县', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430424, '衡东县', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430426, '祁东县', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430471, '衡阳综合保税区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430472, '湖南衡阳高新技术产业园区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430473, '湖南衡阳松木经济开发区', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430481, '耒阳市', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430482, '常宁市', 430400, 3, '', '', 0.00000000, 0.00000000, 0), (430500, '邵阳市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430502, '双清区', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430503, '大祥区', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430511, '北塔区', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430522, '新邵县', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430523, '邵阳县', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430524, '隆回县', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430525, '洞口县', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430527, '绥宁县', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430528, '新宁县', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430529, '城步苗族自治县', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430581, '武冈市', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430582, '邵东市', 430500, 3, '', '', 0.00000000, 0.00000000, 0), (430600, '岳阳市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430602, '岳阳楼区', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430603, '云溪区', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430611, '君山区', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430621, '岳阳县', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430623, '华容县', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430624, '湘阴县', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430626, '平江县', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430671, '岳阳市屈原管理区', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430681, '汨罗市', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430682, '临湘市', 430600, 3, '', '', 0.00000000, 0.00000000, 0), (430700, '常德市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430702, '武陵区', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430703, '鼎城区', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430721, '安乡县', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430722, '汉寿县', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430723, '澧县', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430724, '临澧县', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430725, '桃源县', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430726, '石门县', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430771, '常德市西洞庭管理区', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430781, '津市市', 430700, 3, '', '', 0.00000000, 0.00000000, 0), (430800, '张家界市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430802, '永定区', 430800, 3, '', '', 0.00000000, 0.00000000, 0), (430811, '武陵源区', 430800, 3, '', '', 0.00000000, 0.00000000, 0), (430821, '慈利县', 430800, 3, '', '', 0.00000000, 0.00000000, 0), (430822, '桑植县', 430800, 3, '', '', 0.00000000, 0.00000000, 0), (430900, '益阳市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (430902, '资阳区', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (430903, '赫山区', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (430921, '南县', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (430922, '桃江县', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (430923, '安化县', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (430971, '益阳市大通湖管理区', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (430972, '湖南益阳高新技术产业园区', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (430981, '沅江市', 430900, 3, '', '', 0.00000000, 0.00000000, 0), (431000, '郴州市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (431002, '北湖区', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431003, '苏仙区', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431021, '桂阳县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431022, '宜章县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431023, '永兴县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431024, '嘉禾县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431025, '临武县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431026, '汝城县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431027, '桂东县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431028, '安仁县', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431081, '资兴市', 431000, 3, '', '', 0.00000000, 0.00000000, 0), (431100, '永州市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (431102, '零陵区', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431103, '冷水滩区', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431122, '东安县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431123, '双牌县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431124, '道县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431125, '江永县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431126, '宁远县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431127, '蓝山县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431128, '新田县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431129, '江华瑶族自治县', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431171, '永州经济技术开发区', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431173, '永州市回龙圩管理区', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431181, '祁阳市', 431100, 3, '', '', 0.00000000, 0.00000000, 0), (431200, '怀化市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (431202, '鹤城区', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431221, '中方县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431222, '沅陵县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431223, '辰溪县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431224, '溆浦县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431225, '会同县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431226, '麻阳苗族自治县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431227, '新晃侗族自治县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431228, '芷江侗族自治县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431229, '靖州苗族侗族自治县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431230, '通道侗族自治县', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431271, '怀化市洪江管理区', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431281, '洪江市', 431200, 3, '', '', 0.00000000, 0.00000000, 0), (431300, '娄底市', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (431302, '娄星区', 431300, 3, '', '', 0.00000000, 0.00000000, 0), (431321, '双峰县', 431300, 3, '', '', 0.00000000, 0.00000000, 0), (431322, '新化县', 431300, 3, '', '', 0.00000000, 0.00000000, 0), (431381, '冷水江市', 431300, 3, '', '', 0.00000000, 0.00000000, 0), (431382, '涟源市', 431300, 3, '', '', 0.00000000, 0.00000000, 0), (433100, '湘西土家族苗族自治州', 430000, 2, '', '', 0.00000000, 0.00000000, 0), (433101, '吉首市', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (433122, '泸溪县', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (433123, '凤凰县', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (433124, '花垣县', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (433125, '保靖县', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (433126, '古丈县', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (433127, '永顺县', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (433130, '龙山县', 433100, 3, '', '', 0.00000000, 0.00000000, 0), (440000, '广东省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (440100, '广州市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440103, '荔湾区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440104, '越秀区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440105, '海珠区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440106, '天河区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440111, '白云区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440112, '黄埔区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440113, '番禺区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440114, '花都区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440115, '南沙区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440117, '从化区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440118, '增城区', 440100, 3, '', '', 0.00000000, 0.00000000, 0), (440200, '韶关市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440203, '武江区', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440204, '浈江区', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440205, '曲江区', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440222, '始兴县', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440224, '仁化县', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440229, '翁源县', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440232, '乳源瑶族自治县', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440233, '新丰县', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440281, '乐昌市', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440282, '南雄市', 440200, 3, '', '', 0.00000000, 0.00000000, 0), (440300, '深圳市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440303, '罗湖区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440304, '福田区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440305, '南山区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440306, '宝安区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440307, '龙岗区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440308, '盐田区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440309, '龙华区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440310, '坪山区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440311, '光明区', 440300, 3, '', '', 0.00000000, 0.00000000, 0), (440400, '珠海市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440402, '香洲区', 440400, 3, '', '', 0.00000000, 0.00000000, 0), (440403, '斗门区', 440400, 3, '', '', 0.00000000, 0.00000000, 0), (440404, '金湾区', 440400, 3, '', '', 0.00000000, 0.00000000, 0), (440500, '汕头市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440507, '龙湖区', 440500, 3, '', '', 0.00000000, 0.00000000, 0), (440511, '金平区', 440500, 3, '', '', 0.00000000, 0.00000000, 0), (440512, '濠江区', 440500, 3, '', '', 0.00000000, 0.00000000, 0), (440513, '潮阳区', 440500, 3, '', '', 0.00000000, 0.00000000, 0), (440514, '潮南区', 440500, 3, '', '', 0.00000000, 0.00000000, 0), (440515, '澄海区', 440500, 3, '', '', 0.00000000, 0.00000000, 0), (440523, '南澳县', 440500, 3, '', '', 0.00000000, 0.00000000, 0), (440600, '佛山市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440604, '禅城区', 440600, 3, '', '', 0.00000000, 0.00000000, 0), (440605, '南海区', 440600, 3, '', '', 0.00000000, 0.00000000, 0), (440606, '顺德区', 440600, 3, '', '', 0.00000000, 0.00000000, 0), (440607, '三水区', 440600, 3, '', '', 0.00000000, 0.00000000, 0), (440608, '高明区', 440600, 3, '', '', 0.00000000, 0.00000000, 0), (440700, '江门市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440703, '蓬江区', 440700, 3, '', '', 0.00000000, 0.00000000, 0), (440704, '江海区', 440700, 3, '', '', 0.00000000, 0.00000000, 0), (440705, '新会区', 440700, 3, '', '', 0.00000000, 0.00000000, 0), (440781, '台山市', 440700, 3, '', '', 0.00000000, 0.00000000, 0), (440783, '开平市', 440700, 3, '', '', 0.00000000, 0.00000000, 0), (440784, '鹤山市', 440700, 3, '', '', 0.00000000, 0.00000000, 0), (440785, '恩平市', 440700, 3, '', '', 0.00000000, 0.00000000, 0), (440800, '湛江市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440802, '赤坎区', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440803, '霞山区', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440804, '坡头区', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440811, '麻章区', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440823, '遂溪县', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440825, '徐闻县', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440881, '廉江市', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440882, '雷州市', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440883, '吴川市', 440800, 3, '', '', 0.00000000, 0.00000000, 0), (440900, '茂名市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (440902, '茂南区', 440900, 3, '', '', 0.00000000, 0.00000000, 0), (440904, '电白区', 440900, 3, '', '', 0.00000000, 0.00000000, 0), (440981, '高州市', 440900, 3, '', '', 0.00000000, 0.00000000, 0), (440982, '化州市', 440900, 3, '', '', 0.00000000, 0.00000000, 0), (440983, '信宜市', 440900, 3, '', '', 0.00000000, 0.00000000, 0), (441200, '肇庆市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (441202, '端州区', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441203, '鼎湖区', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441204, '高要区', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441223, '广宁县', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441224, '怀集县', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441225, '封开县', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441226, '德庆县', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441284, '四会市', 441200, 3, '', '', 0.00000000, 0.00000000, 0), (441300, '惠州市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (441302, '惠城区', 441300, 3, '', '', 0.00000000, 0.00000000, 0), (441303, '惠阳区', 441300, 3, '', '', 0.00000000, 0.00000000, 0), (441322, '博罗县', 441300, 3, '', '', 0.00000000, 0.00000000, 0), (441323, '惠东县', 441300, 3, '', '', 0.00000000, 0.00000000, 0), (441324, '龙门县', 441300, 3, '', '', 0.00000000, 0.00000000, 0), (441400, '梅州市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (441402, '梅江区', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441403, '梅县区', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441422, '大埔县', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441423, '丰顺县', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441424, '五华县', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441426, '平远县', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441427, '蕉岭县', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441481, '兴宁市', 441400, 3, '', '', 0.00000000, 0.00000000, 0), (441500, '汕尾市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (441502, '城区', 441500, 3, '', '', 0.00000000, 0.00000000, 0), (441521, '海丰县', 441500, 3, '', '', 0.00000000, 0.00000000, 0), (441523, '陆河县', 441500, 3, '', '', 0.00000000, 0.00000000, 0), (441581, '陆丰市', 441500, 3, '', '', 0.00000000, 0.00000000, 0), (441600, '河源市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (441602, '源城区', 441600, 3, '', '', 0.00000000, 0.00000000, 0), (441621, '紫金县', 441600, 3, '', '', 0.00000000, 0.00000000, 0), (441622, '龙川县', 441600, 3, '', '', 0.00000000, 0.00000000, 0), (441623, '连平县', 441600, 3, '', '', 0.00000000, 0.00000000, 0), (441624, '和平县', 441600, 3, '', '', 0.00000000, 0.00000000, 0), (441625, '东源县', 441600, 3, '', '', 0.00000000, 0.00000000, 0), (441700, '阳江市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (441702, '江城区', 441700, 3, '', '', 0.00000000, 0.00000000, 0), (441704, '阳东区', 441700, 3, '', '', 0.00000000, 0.00000000, 0), (441721, '阳西县', 441700, 3, '', '', 0.00000000, 0.00000000, 0), (441781, '阳春市', 441700, 3, '', '', 0.00000000, 0.00000000, 0), (441800, '清远市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (441802, '清城区', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441803, '清新区', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441821, '佛冈县', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441823, '阳山县', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441825, '连山壮族瑶族自治县', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441826, '连南瑶族自治县', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441881, '英德市', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441882, '连州市', 441800, 3, '', '', 0.00000000, 0.00000000, 0), (441900, '东莞市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (442000, '中山市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (445100, '潮州市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (445102, '湘桥区', 445100, 3, '', '', 0.00000000, 0.00000000, 0), (445103, '潮安区', 445100, 3, '', '', 0.00000000, 0.00000000, 0), (445122, '饶平县', 445100, 3, '', '', 0.00000000, 0.00000000, 0), (445200, '揭阳市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (445202, '榕城区', 445200, 3, '', '', 0.00000000, 0.00000000, 0), (445203, '揭东区', 445200, 3, '', '', 0.00000000, 0.00000000, 0), (445222, '揭西县', 445200, 3, '', '', 0.00000000, 0.00000000, 0), (445224, '惠来县', 445200, 3, '', '', 0.00000000, 0.00000000, 0), (445281, '普宁市', 445200, 3, '', '', 0.00000000, 0.00000000, 0), (445300, '云浮市', 440000, 2, '', '', 0.00000000, 0.00000000, 0), (445302, '云城区', 445300, 3, '', '', 0.00000000, 0.00000000, 0), (445303, '云安区', 445300, 3, '', '', 0.00000000, 0.00000000, 0), (445321, '新兴县', 445300, 3, '', '', 0.00000000, 0.00000000, 0), (445322, '郁南县', 445300, 3, '', '', 0.00000000, 0.00000000, 0), (445381, '罗定市', 445300, 3, '', '', 0.00000000, 0.00000000, 0), (450000, '广西壮族自治区', 0, 1, '', '', 0.00000000, 0.00000000, 0), (450100, '南宁市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450102, '兴宁区', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450103, '青秀区', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450105, '江南区', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450107, '西乡塘区', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450108, '良庆区', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450109, '邕宁区', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450110, '武鸣区', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450123, '隆安县', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450124, '马山县', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450125, '上林县', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450126, '宾阳县', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450181, '横州市', 450100, 3, '', '', 0.00000000, 0.00000000, 0), (450200, '柳州市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450202, '城中区', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450203, '鱼峰区', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450204, '柳南区', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450205, '柳北区', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450206, '柳江区', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450222, '柳城县', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450223, '鹿寨县', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450224, '融安县', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450225, '融水苗族自治县', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450226, '三江侗族自治县', 450200, 3, '', '', 0.00000000, 0.00000000, 0), (450300, '桂林市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450302, '秀峰区', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450303, '叠彩区', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450304, '象山区', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450305, '七星区', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450311, '雁山区', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450312, '临桂区', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450321, '阳朔县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450323, '灵川县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450324, '全州县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450325, '兴安县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450326, '永福县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450327, '灌阳县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450328, '龙胜各族自治县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450329, '资源县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450330, '平乐县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450332, '恭城瑶族自治县', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450381, '荔浦市', 450300, 3, '', '', 0.00000000, 0.00000000, 0), (450400, '梧州市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450403, '万秀区', 450400, 3, '', '', 0.00000000, 0.00000000, 0), (450405, '长洲区', 450400, 3, '', '', 0.00000000, 0.00000000, 0), (450406, '龙圩区', 450400, 3, '', '', 0.00000000, 0.00000000, 0), (450421, '苍梧县', 450400, 3, '', '', 0.00000000, 0.00000000, 0), (450422, '藤县', 450400, 3, '', '', 0.00000000, 0.00000000, 0), (450423, '蒙山县', 450400, 3, '', '', 0.00000000, 0.00000000, 0), (450481, '岑溪市', 450400, 3, '', '', 0.00000000, 0.00000000, 0), (450500, '北海市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450502, '海城区', 450500, 3, '', '', 0.00000000, 0.00000000, 0), (450503, '银海区', 450500, 3, '', '', 0.00000000, 0.00000000, 0), (450512, '铁山港区', 450500, 3, '', '', 0.00000000, 0.00000000, 0), (450521, '合浦县', 450500, 3, '', '', 0.00000000, 0.00000000, 0), (450600, '防城港市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450602, '港口区', 450600, 3, '', '', 0.00000000, 0.00000000, 0), (450603, '防城区', 450600, 3, '', '', 0.00000000, 0.00000000, 0), (450621, '上思县', 450600, 3, '', '', 0.00000000, 0.00000000, 0), (450681, '东兴市', 450600, 3, '', '', 0.00000000, 0.00000000, 0), (450700, '钦州市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450702, '钦南区', 450700, 3, '', '', 0.00000000, 0.00000000, 0), (450703, '钦北区', 450700, 3, '', '', 0.00000000, 0.00000000, 0), (450721, '灵山县', 450700, 3, '', '', 0.00000000, 0.00000000, 0), (450722, '浦北县', 450700, 3, '', '', 0.00000000, 0.00000000, 0), (450800, '贵港市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450802, '港北区', 450800, 3, '', '', 0.00000000, 0.00000000, 0), (450803, '港南区', 450800, 3, '', '', 0.00000000, 0.00000000, 0), (450804, '覃塘区', 450800, 3, '', '', 0.00000000, 0.00000000, 0), (450821, '平南县', 450800, 3, '', '', 0.00000000, 0.00000000, 0), (450881, '桂平市', 450800, 3, '', '', 0.00000000, 0.00000000, 0), (450900, '玉林市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (450902, '玉州区', 450900, 3, '', '', 0.00000000, 0.00000000, 0), (450903, '福绵区', 450900, 3, '', '', 0.00000000, 0.00000000, 0), (450921, '容县', 450900, 3, '', '', 0.00000000, 0.00000000, 0), (450922, '陆川县', 450900, 3, '', '', 0.00000000, 0.00000000, 0), (450923, '博白县', 450900, 3, '', '', 0.00000000, 0.00000000, 0), (450924, '兴业县', 450900, 3, '', '', 0.00000000, 0.00000000, 0), (450981, '北流市', 450900, 3, '', '', 0.00000000, 0.00000000, 0), (451000, '百色市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (451002, '右江区', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451003, '田阳区', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451022, '田东县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451024, '德保县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451026, '那坡县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451027, '凌云县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451028, '乐业县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451029, '田林县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451030, '西林县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451031, '隆林各族自治县', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451081, '靖西市', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451082, '平果市', 451000, 3, '', '', 0.00000000, 0.00000000, 0), (451100, '贺州市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (451102, '八步区', 451100, 3, '', '', 0.00000000, 0.00000000, 0), (451103, '平桂区', 451100, 3, '', '', 0.00000000, 0.00000000, 0), (451121, '昭平县', 451100, 3, '', '', 0.00000000, 0.00000000, 0), (451122, '钟山县', 451100, 3, '', '', 0.00000000, 0.00000000, 0), (451123, '富川瑶族自治县', 451100, 3, '', '', 0.00000000, 0.00000000, 0), (451200, '河池市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (451202, '金城江区', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451203, '宜州区', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451221, '南丹县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451222, '天峨县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451223, '凤山县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451224, '东兰县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451225, '罗城仫佬族自治县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451226, '环江毛南族自治县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451227, '巴马瑶族自治县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451228, '都安瑶族自治县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451229, '大化瑶族自治县', 451200, 3, '', '', 0.00000000, 0.00000000, 0), (451300, '来宾市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (451302, '兴宾区', 451300, 3, '', '', 0.00000000, 0.00000000, 0), (451321, '忻城县', 451300, 3, '', '', 0.00000000, 0.00000000, 0), (451322, '象州县', 451300, 3, '', '', 0.00000000, 0.00000000, 0), (451323, '武宣县', 451300, 3, '', '', 0.00000000, 0.00000000, 0), (451324, '金秀瑶族自治县', 451300, 3, '', '', 0.00000000, 0.00000000, 0), (451381, '合山市', 451300, 3, '', '', 0.00000000, 0.00000000, 0), (451400, '崇左市', 450000, 2, '', '', 0.00000000, 0.00000000, 0), (451402, '江州区', 451400, 3, '', '', 0.00000000, 0.00000000, 0), (451421, '扶绥县', 451400, 3, '', '', 0.00000000, 0.00000000, 0), (451422, '宁明县', 451400, 3, '', '', 0.00000000, 0.00000000, 0), (451423, '龙州县', 451400, 3, '', '', 0.00000000, 0.00000000, 0), (451424, '大新县', 451400, 3, '', '', 0.00000000, 0.00000000, 0), (451425, '天等县', 451400, 3, '', '', 0.00000000, 0.00000000, 0), (451481, '凭祥市', 451400, 3, '', '', 0.00000000, 0.00000000, 0), (460000, '海南省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (460100, '海口市', 460000, 2, '', '', 0.00000000, 0.00000000, 0), (460105, '秀英区', 460100, 3, '', '', 0.00000000, 0.00000000, 0), (460106, '龙华区', 460100, 3, '', '', 0.00000000, 0.00000000, 0), (460107, '琼山区', 460100, 3, '', '', 0.00000000, 0.00000000, 0), (460108, '美兰区', 460100, 3, '', '', 0.00000000, 0.00000000, 0), (460200, '三亚市', 460000, 2, '', '', 0.00000000, 0.00000000, 0), (460202, '海棠区', 460200, 3, '', '', 0.00000000, 0.00000000, 0), (460203, '吉阳区', 460200, 3, '', '', 0.00000000, 0.00000000, 0), (460204, '天涯区', 460200, 3, '', '', 0.00000000, 0.00000000, 0), (460205, '崖州区', 460200, 3, '', '', 0.00000000, 0.00000000, 0), (460300, '三沙市', 460000, 2, '', '', 0.00000000, 0.00000000, 0), (460321, '西沙群岛', 460300, 3, '', '', 0.00000000, 0.00000000, 0), (460322, '南沙群岛', 460300, 3, '', '', 0.00000000, 0.00000000, 0), (460323, '中沙群岛的岛礁及其海域', 460300, 3, '', '', 0.00000000, 0.00000000, 0), (460400, '儋州市', 460000, 2, '', '', 0.00000000, 0.00000000, 0), (469000, '省直辖县', 460000, 2, '', '', 0.00000000, 0.00000000, 0), (469001, '五指山市', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469002, '琼海市', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469005, '文昌市', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469006, '万宁市', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469007, '东方市', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469021, '定安县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469022, '屯昌县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469023, '澄迈县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469024, '临高县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469025, '白沙黎族自治县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469026, '昌江黎族自治县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469027, '乐东黎族自治县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469028, '陵水黎族自治县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469029, '保亭黎族苗族自治县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (469030, '琼中黎族苗族自治县', 469000, 3, '', '', 0.00000000, 0.00000000, 0), (500000, '重庆市', 0, 1, '', '', 0.00000000, 0.00000000, 0), (500100, '重庆市', 500000, 2, '', '', 0.00000000, 0.00000000, 0), (500101, '万州区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500102, '涪陵区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500103, '渝中区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500104, '大渡口区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500105, '江北区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500106, '沙坪坝区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500107, '九龙坡区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500108, '南岸区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500109, '北碚区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500110, '綦江区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500111, '大足区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500112, '渝北区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500113, '巴南区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500114, '黔江区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500115, '长寿区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500116, '江津区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500117, '合川区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500118, '永川区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500119, '南川区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500120, '璧山区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500151, '铜梁区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500152, '潼南区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500153, '荣昌区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500154, '开州区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500155, '梁平区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500156, '武隆区', 500100, 3, '', '', 0.00000000, 0.00000000, 0), (500200, '重庆市', 500000, 2, '', '', 0.00000000, 0.00000000, 0), (500229, '城口县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500230, '丰都县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500231, '垫江县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500233, '忠县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500235, '云阳县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500236, '奉节县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500237, '巫山县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500238, '巫溪县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500240, '石柱土家族自治县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500241, '秀山土家族苗族自治县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500242, '酉阳土家族苗族自治县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (500243, '彭水苗族土家族自治县', 500200, 3, '', '', 0.00000000, 0.00000000, 0), (510000, '四川省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (510100, '成都市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510104, '锦江区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510105, '青羊区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510106, '金牛区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510107, '武侯区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510108, '成华区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510112, '龙泉驿区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510113, '青白江区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510114, '新都区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510115, '温江区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510116, '双流区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510117, '郫都区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510118, '新津区', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510121, '金堂县', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510129, '大邑县', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510131, '蒲江县', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510181, '都江堰市', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510182, '彭州市', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510183, '邛崃市', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510184, '崇州市', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510185, '简阳市', 510100, 3, '', '', 0.00000000, 0.00000000, 0), (510300, '自贡市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510302, '自流井区', 510300, 3, '', '', 0.00000000, 0.00000000, 0), (510303, '贡井区', 510300, 3, '', '', 0.00000000, 0.00000000, 0), (510304, '大安区', 510300, 3, '', '', 0.00000000, 0.00000000, 0), (510311, '沿滩区', 510300, 3, '', '', 0.00000000, 0.00000000, 0), (510321, '荣县', 510300, 3, '', '', 0.00000000, 0.00000000, 0), (510322, '富顺县', 510300, 3, '', '', 0.00000000, 0.00000000, 0), (510400, '攀枝花市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510402, '东区', 510400, 3, '', '', 0.00000000, 0.00000000, 0), (510403, '西区', 510400, 3, '', '', 0.00000000, 0.00000000, 0), (510411, '仁和区', 510400, 3, '', '', 0.00000000, 0.00000000, 0), (510421, '米易县', 510400, 3, '', '', 0.00000000, 0.00000000, 0), (510422, '盐边县', 510400, 3, '', '', 0.00000000, 0.00000000, 0), (510500, '泸州市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510502, '江阳区', 510500, 3, '', '', 0.00000000, 0.00000000, 0), (510503, '纳溪区', 510500, 3, '', '', 0.00000000, 0.00000000, 0), (510504, '龙马潭区', 510500, 3, '', '', 0.00000000, 0.00000000, 0), (510521, '泸县', 510500, 3, '', '', 0.00000000, 0.00000000, 0), (510522, '合江县', 510500, 3, '', '', 0.00000000, 0.00000000, 0), (510524, '叙永县', 510500, 3, '', '', 0.00000000, 0.00000000, 0), (510525, '古蔺县', 510500, 3, '', '', 0.00000000, 0.00000000, 0), (510600, '德阳市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510603, '旌阳区', 510600, 3, '', '', 0.00000000, 0.00000000, 0), (510604, '罗江区', 510600, 3, '', '', 0.00000000, 0.00000000, 0), (510623, '中江县', 510600, 3, '', '', 0.00000000, 0.00000000, 0), (510681, '广汉市', 510600, 3, '', '', 0.00000000, 0.00000000, 0), (510682, '什邡市', 510600, 3, '', '', 0.00000000, 0.00000000, 0), (510683, '绵竹市', 510600, 3, '', '', 0.00000000, 0.00000000, 0), (510700, '绵阳市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510703, '涪城区', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510704, '游仙区', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510705, '安州区', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510722, '三台县', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510723, '盐亭县', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510725, '梓潼县', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510726, '北川羌族自治县', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510727, '平武县', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510781, '江油市', 510700, 3, '', '', 0.00000000, 0.00000000, 0), (510800, '广元市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510802, '利州区', 510800, 3, '', '', 0.00000000, 0.00000000, 0), (510811, '昭化区', 510800, 3, '', '', 0.00000000, 0.00000000, 0), (510812, '朝天区', 510800, 3, '', '', 0.00000000, 0.00000000, 0), (510821, '旺苍县', 510800, 3, '', '', 0.00000000, 0.00000000, 0), (510822, '青川县', 510800, 3, '', '', 0.00000000, 0.00000000, 0), (510823, '剑阁县', 510800, 3, '', '', 0.00000000, 0.00000000, 0), (510824, '苍溪县', 510800, 3, '', '', 0.00000000, 0.00000000, 0), (510900, '遂宁市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (510903, '船山区', 510900, 3, '', '', 0.00000000, 0.00000000, 0), (510904, '安居区', 510900, 3, '', '', 0.00000000, 0.00000000, 0), (510921, '蓬溪县', 510900, 3, '', '', 0.00000000, 0.00000000, 0), (510923, '大英县', 510900, 3, '', '', 0.00000000, 0.00000000, 0), (510981, '射洪市', 510900, 3, '', '', 0.00000000, 0.00000000, 0), (511000, '内江市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511002, '市中区', 511000, 3, '', '', 0.00000000, 0.00000000, 0), (511011, '东兴区', 511000, 3, '', '', 0.00000000, 0.00000000, 0), (511024, '威远县', 511000, 3, '', '', 0.00000000, 0.00000000, 0), (511025, '资中县', 511000, 3, '', '', 0.00000000, 0.00000000, 0), (511083, '隆昌市', 511000, 3, '', '', 0.00000000, 0.00000000, 0), (511100, '乐山市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511102, '市中区', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511111, '沙湾区', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511112, '五通桥区', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511113, '金口河区', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511123, '犍为县', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511124, '井研县', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511126, '夹江县', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511129, '沐川县', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511132, '峨边彝族自治县', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511133, '马边彝族自治县', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511181, '峨眉山市', 511100, 3, '', '', 0.00000000, 0.00000000, 0), (511300, '南充市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511302, '顺庆区', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511303, '高坪区', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511304, '嘉陵区', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511321, '南部县', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511322, '营山县', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511323, '蓬安县', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511324, '仪陇县', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511325, '西充县', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511381, '阆中市', 511300, 3, '', '', 0.00000000, 0.00000000, 0), (511400, '眉山市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511402, '东坡区', 511400, 3, '', '', 0.00000000, 0.00000000, 0), (511403, '彭山区', 511400, 3, '', '', 0.00000000, 0.00000000, 0), (511421, '仁寿县', 511400, 3, '', '', 0.00000000, 0.00000000, 0), (511423, '洪雅县', 511400, 3, '', '', 0.00000000, 0.00000000, 0), (511424, '丹棱县', 511400, 3, '', '', 0.00000000, 0.00000000, 0), (511425, '青神县', 511400, 3, '', '', 0.00000000, 0.00000000, 0), (511500, '宜宾市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511502, '翠屏区', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511503, '南溪区', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511504, '叙州区', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511523, '江安县', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511524, '长宁县', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511525, '高县', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511526, '珙县', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511527, '筠连县', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511528, '兴文县', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511529, '屏山县', 511500, 3, '', '', 0.00000000, 0.00000000, 0), (511600, '广安市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511602, '广安区', 511600, 3, '', '', 0.00000000, 0.00000000, 0), (511603, '前锋区', 511600, 3, '', '', 0.00000000, 0.00000000, 0), (511621, '岳池县', 511600, 3, '', '', 0.00000000, 0.00000000, 0), (511622, '武胜县', 511600, 3, '', '', 0.00000000, 0.00000000, 0), (511623, '邻水县', 511600, 3, '', '', 0.00000000, 0.00000000, 0), (511681, '华蓥市', 511600, 3, '', '', 0.00000000, 0.00000000, 0), (511700, '达州市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511702, '通川区', 511700, 3, '', '', 0.00000000, 0.00000000, 0), (511703, '达川区', 511700, 3, '', '', 0.00000000, 0.00000000, 0), (511722, '宣汉县', 511700, 3, '', '', 0.00000000, 0.00000000, 0), (511723, '开江县', 511700, 3, '', '', 0.00000000, 0.00000000, 0), (511724, '大竹县', 511700, 3, '', '', 0.00000000, 0.00000000, 0), (511725, '渠县', 511700, 3, '', '', 0.00000000, 0.00000000, 0), (511781, '万源市', 511700, 3, '', '', 0.00000000, 0.00000000, 0), (511800, '雅安市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511802, '雨城区', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511803, '名山区', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511822, '荥经县', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511823, '汉源县', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511824, '石棉县', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511825, '天全县', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511826, '芦山县', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511827, '宝兴县', 511800, 3, '', '', 0.00000000, 0.00000000, 0), (511900, '巴中市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (511902, '巴州区', 511900, 3, '', '', 0.00000000, 0.00000000, 0), (511903, '恩阳区', 511900, 3, '', '', 0.00000000, 0.00000000, 0), (511921, '通江县', 511900, 3, '', '', 0.00000000, 0.00000000, 0), (511922, '南江县', 511900, 3, '', '', 0.00000000, 0.00000000, 0), (511923, '平昌县', 511900, 3, '', '', 0.00000000, 0.00000000, 0), (512000, '资阳市', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (512002, '雁江区', 512000, 3, '', '', 0.00000000, 0.00000000, 0), (512021, '安岳县', 512000, 3, '', '', 0.00000000, 0.00000000, 0), (512022, '乐至县', 512000, 3, '', '', 0.00000000, 0.00000000, 0), (513200, '阿坝藏族羌族自治州', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (513201, '马尔康市', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513221, '汶川县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513222, '理县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513223, '茂县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513224, '松潘县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513225, '九寨沟县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513226, '金川县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513227, '小金县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513228, '黑水县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513230, '壤塘县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513231, '阿坝县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513232, '若尔盖县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513233, '红原县', 513200, 3, '', '', 0.00000000, 0.00000000, 0), (513300, '甘孜藏族自治州', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (513301, '康定市', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513322, '泸定县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513323, '丹巴县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513324, '九龙县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513325, '雅江县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513326, '道孚县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513327, '炉霍县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513328, '甘孜县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513329, '新龙县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513330, '德格县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513331, '白玉县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513332, '石渠县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513333, '色达县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513334, '理塘县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513335, '巴塘县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513336, '乡城县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513337, '稻城县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513338, '得荣县', 513300, 3, '', '', 0.00000000, 0.00000000, 0), (513400, '凉山彝族自治州', 510000, 2, '', '', 0.00000000, 0.00000000, 0), (513401, '西昌市', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513402, '会理市', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513422, '木里藏族自治县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513423, '盐源县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513424, '德昌县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513426, '会东县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513427, '宁南县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513428, '普格县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513429, '布拖县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513430, '金阳县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513431, '昭觉县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513432, '喜德县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513433, '冕宁县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513434, '越西县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513435, '甘洛县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513436, '美姑县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (513437, '雷波县', 513400, 3, '', '', 0.00000000, 0.00000000, 0), (520000, '贵州省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (520100, '贵阳市', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (520102, '南明区', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520103, '云岩区', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520111, '花溪区', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520112, '乌当区', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520113, '白云区', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520115, '观山湖区', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520121, '开阳县', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520122, '息烽县', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520123, '修文县', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520181, '清镇市', 520100, 3, '', '', 0.00000000, 0.00000000, 0), (520200, '六盘水市', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (520201, '钟山区', 520200, 3, '', '', 0.00000000, 0.00000000, 0), (520203, '六枝特区', 520200, 3, '', '', 0.00000000, 0.00000000, 0), (520204, '水城区', 520200, 3, '', '', 0.00000000, 0.00000000, 0), (520281, '盘州市', 520200, 3, '', '', 0.00000000, 0.00000000, 0), (520300, '遵义市', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (520302, '红花岗区', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520303, '汇川区', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520304, '播州区', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520322, '桐梓县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520323, '绥阳县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520324, '正安县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520325, '道真仡佬族苗族自治县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520326, '务川仡佬族苗族自治县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520327, '凤冈县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520328, '湄潭县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520329, '余庆县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520330, '习水县', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520381, '赤水市', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520382, '仁怀市', 520300, 3, '', '', 0.00000000, 0.00000000, 0), (520400, '安顺市', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (520402, '西秀区', 520400, 3, '', '', 0.00000000, 0.00000000, 0), (520403, '平坝区', 520400, 3, '', '', 0.00000000, 0.00000000, 0), (520422, '普定县', 520400, 3, '', '', 0.00000000, 0.00000000, 0), (520423, '镇宁布依族苗族自治县', 520400, 3, '', '', 0.00000000, 0.00000000, 0), (520424, '关岭布依族苗族自治县', 520400, 3, '', '', 0.00000000, 0.00000000, 0), (520425, '紫云苗族布依族自治县', 520400, 3, '', '', 0.00000000, 0.00000000, 0), (520500, '毕节市', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (520502, '七星关区', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520521, '大方县', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520523, '金沙县', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520524, '织金县', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520525, '纳雍县', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520526, '威宁彝族回族苗族自治县', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520527, '赫章县', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520581, '黔西市', 520500, 3, '', '', 0.00000000, 0.00000000, 0), (520600, '铜仁市', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (520602, '碧江区', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520603, '万山区', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520621, '江口县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520622, '玉屏侗族自治县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520623, '石阡县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520624, '思南县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520625, '印江土家族苗族自治县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520626, '德江县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520627, '沿河土家族自治县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (520628, '松桃苗族自治县', 520600, 3, '', '', 0.00000000, 0.00000000, 0), (522300, '黔西南布依族苗族自治州', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (522301, '兴义市', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522302, '兴仁市', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522323, '普安县', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522324, '晴隆县', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522325, '贞丰县', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522326, '望谟县', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522327, '册亨县', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522328, '安龙县', 522300, 3, '', '', 0.00000000, 0.00000000, 0), (522600, '黔东南苗族侗族自治州', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (522601, '凯里市', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522622, '黄平县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522623, '施秉县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522624, '三穗县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522625, '镇远县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522626, '岑巩县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522627, '天柱县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522628, '锦屏县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522629, '剑河县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522630, '台江县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522631, '黎平县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522632, '榕江县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522633, '从江县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522634, '雷山县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522635, '麻江县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522636, '丹寨县', 522600, 3, '', '', 0.00000000, 0.00000000, 0), (522700, '黔南布依族苗族自治州', 520000, 2, '', '', 0.00000000, 0.00000000, 0), (522701, '都匀市', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522702, '福泉市', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522722, '荔波县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522723, '贵定县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522725, '瓮安县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522726, '独山县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522727, '平塘县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522728, '罗甸县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522729, '长顺县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522730, '龙里县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522731, '惠水县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (522732, '三都水族自治县', 522700, 3, '', '', 0.00000000, 0.00000000, 0), (530000, '云南省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (530100, '昆明市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530102, '五华区', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530103, '盘龙区', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530111, '官渡区', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530112, '西山区', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530113, '东川区', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530114, '呈贡区', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530115, '晋宁区', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530124, '富民县', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530125, '宜良县', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530126, '石林彝族自治县', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530127, '嵩明县', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530128, '禄劝彝族苗族自治县', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530129, '寻甸回族彝族自治县', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530181, '安宁市', 530100, 3, '', '', 0.00000000, 0.00000000, 0), (530300, '曲靖市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530302, '麒麟区', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530303, '沾益区', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530304, '马龙区', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530322, '陆良县', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530323, '师宗县', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530324, '罗平县', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530325, '富源县', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530326, '会泽县', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530381, '宣威市', 530300, 3, '', '', 0.00000000, 0.00000000, 0), (530400, '玉溪市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530402, '红塔区', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530403, '江川区', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530423, '通海县', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530424, '华宁县', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530425, '易门县', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530426, '峨山彝族自治县', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530427, '新平彝族傣族自治县', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530428, '元江哈尼族彝族傣族自治县', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530481, '澄江市', 530400, 3, '', '', 0.00000000, 0.00000000, 0), (530500, '保山市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530502, '隆阳区', 530500, 3, '', '', 0.00000000, 0.00000000, 0), (530521, '施甸县', 530500, 3, '', '', 0.00000000, 0.00000000, 0), (530523, '龙陵县', 530500, 3, '', '', 0.00000000, 0.00000000, 0), (530524, '昌宁县', 530500, 3, '', '', 0.00000000, 0.00000000, 0), (530581, '腾冲市', 530500, 3, '', '', 0.00000000, 0.00000000, 0), (530600, '昭通市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530602, '昭阳区', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530621, '鲁甸县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530622, '巧家县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530623, '盐津县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530624, '大关县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530625, '永善县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530626, '绥江县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530627, '镇雄县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530628, '彝良县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530629, '威信县', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530681, '水富市', 530600, 3, '', '', 0.00000000, 0.00000000, 0), (530700, '丽江市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530702, '古城区', 530700, 3, '', '', 0.00000000, 0.00000000, 0), (530721, '玉龙纳西族自治县', 530700, 3, '', '', 0.00000000, 0.00000000, 0), (530722, '永胜县', 530700, 3, '', '', 0.00000000, 0.00000000, 0), (530723, '华坪县', 530700, 3, '', '', 0.00000000, 0.00000000, 0), (530724, '宁蒗彝族自治县', 530700, 3, '', '', 0.00000000, 0.00000000, 0), (530800, '普洱市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530802, '思茅区', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530821, '宁洱哈尼族彝族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530822, '墨江哈尼族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530823, '景东彝族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530824, '景谷傣族彝族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530825, '镇沅彝族哈尼族拉祜族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530826, '江城哈尼族彝族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530827, '孟连傣族拉祜族佤族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530828, '澜沧拉祜族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530829, '西盟佤族自治县', 530800, 3, '', '', 0.00000000, 0.00000000, 0), (530900, '临沧市', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (530902, '临翔区', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (530921, '凤庆县', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (530922, '云县', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (530923, '永德县', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (530924, '镇康县', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (530925, '双江拉祜族佤族布朗族傣族自治县', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (530926, '耿马傣族佤族自治县', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (530927, '沧源佤族自治县', 530900, 3, '', '', 0.00000000, 0.00000000, 0), (532300, '楚雄彝族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (532301, '楚雄市', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532302, '禄丰市', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532322, '双柏县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532323, '牟定县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532324, '南华县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532325, '姚安县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532326, '大姚县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532327, '永仁县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532328, '元谋县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532329, '武定县', 532300, 3, '', '', 0.00000000, 0.00000000, 0), (532500, '红河哈尼族彝族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (532501, '个旧市', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532502, '开远市', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532503, '蒙自市', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532504, '弥勒市', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532523, '屏边苗族自治县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532524, '建水县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532525, '石屏县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532527, '泸西县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532528, '元阳县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532529, '红河县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532530, '金平苗族瑶族傣族自治县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532531, '绿春县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532532, '河口瑶族自治县', 532500, 3, '', '', 0.00000000, 0.00000000, 0), (532600, '文山壮族苗族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (532601, '文山市', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532622, '砚山县', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532623, '西畴县', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532624, '麻栗坡县', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532625, '马关县', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532626, '丘北县', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532627, '广南县', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532628, '富宁县', 532600, 3, '', '', 0.00000000, 0.00000000, 0), (532800, '西双版纳傣族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (532801, '景洪市', 532800, 3, '', '', 0.00000000, 0.00000000, 0), (532822, '勐海县', 532800, 3, '', '', 0.00000000, 0.00000000, 0), (532823, '勐腊县', 532800, 3, '', '', 0.00000000, 0.00000000, 0), (532900, '大理白族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (532901, '大理市', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532922, '漾濞彝族自治县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532923, '祥云县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532924, '宾川县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532925, '弥渡县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532926, '南涧彝族自治县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532927, '巍山彝族回族自治县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532928, '永平县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532929, '云龙县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532930, '洱源县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532931, '剑川县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (532932, '鹤庆县', 532900, 3, '', '', 0.00000000, 0.00000000, 0), (533100, '德宏傣族景颇族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (533102, '瑞丽市', 533100, 3, '', '', 0.00000000, 0.00000000, 0), (533103, '芒市', 533100, 3, '', '', 0.00000000, 0.00000000, 0), (533122, '梁河县', 533100, 3, '', '', 0.00000000, 0.00000000, 0), (533123, '盈江县', 533100, 3, '', '', 0.00000000, 0.00000000, 0), (533124, '陇川县', 533100, 3, '', '', 0.00000000, 0.00000000, 0), (533300, '怒江傈僳族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (533301, '泸水市', 533300, 3, '', '', 0.00000000, 0.00000000, 0), (533323, '福贡县', 533300, 3, '', '', 0.00000000, 0.00000000, 0), (533324, '贡山独龙族怒族自治县', 533300, 3, '', '', 0.00000000, 0.00000000, 0), (533325, '兰坪白族普米族自治县', 533300, 3, '', '', 0.00000000, 0.00000000, 0), (533400, '迪庆藏族自治州', 530000, 2, '', '', 0.00000000, 0.00000000, 0), (533401, '香格里拉市', 533400, 3, '', '', 0.00000000, 0.00000000, 0), (533422, '德钦县', 533400, 3, '', '', 0.00000000, 0.00000000, 0), (533423, '维西傈僳族自治县', 533400, 3, '', '', 0.00000000, 0.00000000, 0), (540000, '西藏自治区', 0, 1, '', '', 0.00000000, 0.00000000, 0), (540100, '拉萨市', 540000, 2, '', '', 0.00000000, 0.00000000, 0), (540102, '城关区', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540103, '堆龙德庆区', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540104, '达孜区', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540121, '林周县', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540122, '当雄县', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540123, '尼木县', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540124, '曲水县', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540127, '墨竹工卡县', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540171, '格尔木藏青工业园区', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540172, '拉萨经济技术开发区', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540173, '西藏文化旅游创意园区', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540174, '达孜工业园区', 540100, 3, '', '', 0.00000000, 0.00000000, 0), (540200, '日喀则市', 540000, 2, '', '', 0.00000000, 0.00000000, 0), (540202, '桑珠孜区', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540221, '南木林县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540222, '江孜县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540223, '定日县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540224, '萨迦县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540225, '拉孜县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540226, '昂仁县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540227, '谢通门县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540228, '白朗县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540229, '仁布县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540230, '康马县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540231, '定结县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540232, '仲巴县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540233, '亚东县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540234, '吉隆县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540235, '聂拉木县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540236, '萨嘎县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540237, '岗巴县', 540200, 3, '', '', 0.00000000, 0.00000000, 0), (540300, '昌都市', 540000, 2, '', '', 0.00000000, 0.00000000, 0), (540302, '卡若区', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540321, '江达县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540322, '贡觉县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540323, '类乌齐县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540324, '丁青县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540325, '察雅县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540326, '八宿县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540327, '左贡县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540328, '芒康县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540329, '洛隆县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540330, '边坝县', 540300, 3, '', '', 0.00000000, 0.00000000, 0), (540400, '林芝市', 540000, 2, '', '', 0.00000000, 0.00000000, 0), (540402, '巴宜区', 540400, 3, '', '', 0.00000000, 0.00000000, 0), (540421, '工布江达县', 540400, 3, '', '', 0.00000000, 0.00000000, 0), (540422, '米林县', 540400, 3, '', '', 0.00000000, 0.00000000, 0), (540423, '墨脱县', 540400, 3, '', '', 0.00000000, 0.00000000, 0), (540424, '波密县', 540400, 3, '', '', 0.00000000, 0.00000000, 0), (540425, '察隅县', 540400, 3, '', '', 0.00000000, 0.00000000, 0), (540426, '朗县', 540400, 3, '', '', 0.00000000, 0.00000000, 0), (540500, '山南市', 540000, 2, '', '', 0.00000000, 0.00000000, 0), (540502, '乃东区', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540521, '扎囊县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540522, '贡嘎县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540523, '桑日县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540524, '琼结县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540525, '曲松县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540526, '措美县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540527, '洛扎县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540528, '加查县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540529, '隆子县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540530, '错那县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540531, '浪卡子县', 540500, 3, '', '', 0.00000000, 0.00000000, 0), (540600, '那曲市', 540000, 2, '', '', 0.00000000, 0.00000000, 0), (540602, '色尼区', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540621, '嘉黎县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540622, '比如县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540623, '聂荣县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540624, '安多县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540625, '申扎县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540626, '索县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540627, '班戈县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540628, '巴青县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540629, '尼玛县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (540630, '双湖县', 540600, 3, '', '', 0.00000000, 0.00000000, 0), (542500, '阿里地区', 540000, 2, '', '', 0.00000000, 0.00000000, 0), (542521, '普兰县', 542500, 3, '', '', 0.00000000, 0.00000000, 0), (542522, '札达县', 542500, 3, '', '', 0.00000000, 0.00000000, 0), (542523, '噶尔县', 542500, 3, '', '', 0.00000000, 0.00000000, 0), (542524, '日土县', 542500, 3, '', '', 0.00000000, 0.00000000, 0), (542525, '革吉县', 542500, 3, '', '', 0.00000000, 0.00000000, 0), (542526, '改则县', 542500, 3, '', '', 0.00000000, 0.00000000, 0), (542527, '措勤县', 542500, 3, '', '', 0.00000000, 0.00000000, 0), (610000, '陕西省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (610100, '西安市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610102, '新城区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610103, '碑林区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610104, '莲湖区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610111, '灞桥区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610112, '未央区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610113, '雁塔区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610114, '阎良区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610115, '临潼区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610116, '长安区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610117, '高陵区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610118, '鄠邑区', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610122, '蓝田县', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610124, '周至县', 610100, 3, '', '', 0.00000000, 0.00000000, 0), (610200, '铜川市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610202, '王益区', 610200, 3, '', '', 0.00000000, 0.00000000, 0), (610203, '印台区', 610200, 3, '', '', 0.00000000, 0.00000000, 0), (610204, '耀州区', 610200, 3, '', '', 0.00000000, 0.00000000, 0), (610222, '宜君县', 610200, 3, '', '', 0.00000000, 0.00000000, 0), (610300, '宝鸡市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610302, '渭滨区', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610303, '金台区', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610304, '陈仓区', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610305, '凤翔区', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610323, '岐山县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610324, '扶风县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610326, '眉县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610327, '陇县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610328, '千阳县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610329, '麟游县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610330, '凤县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610331, '太白县', 610300, 3, '', '', 0.00000000, 0.00000000, 0), (610400, '咸阳市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610402, '秦都区', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610403, '杨陵区', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610404, '渭城区', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610422, '三原县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610423, '泾阳县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610424, '乾县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610425, '礼泉县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610426, '永寿县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610428, '长武县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610429, '旬邑县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610430, '淳化县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610431, '武功县', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610481, '兴平市', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610482, '彬州市', 610400, 3, '', '', 0.00000000, 0.00000000, 0), (610500, '渭南市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610502, '临渭区', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610503, '华州区', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610522, '潼关县', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610523, '大荔县', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610524, '合阳县', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610525, '澄城县', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610526, '蒲城县', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610527, '白水县', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610528, '富平县', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610581, '韩城市', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610582, '华阴市', 610500, 3, '', '', 0.00000000, 0.00000000, 0), (610600, '延安市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610602, '宝塔区', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610603, '安塞区', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610621, '延长县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610622, '延川县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610625, '志丹县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610626, '吴起县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610627, '甘泉县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610628, '富县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610629, '洛川县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610630, '宜川县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610631, '黄龙县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610632, '黄陵县', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610681, '子长市', 610600, 3, '', '', 0.00000000, 0.00000000, 0), (610700, '汉中市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610702, '汉台区', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610703, '南郑区', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610722, '城固县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610723, '洋县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610724, '西乡县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610725, '勉县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610726, '宁强县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610727, '略阳县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610728, '镇巴县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610729, '留坝县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610730, '佛坪县', 610700, 3, '', '', 0.00000000, 0.00000000, 0), (610800, '榆林市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610802, '榆阳区', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610803, '横山区', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610822, '府谷县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610824, '靖边县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610825, '定边县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610826, '绥德县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610827, '米脂县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610828, '佳县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610829, '吴堡县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610830, '清涧县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610831, '子洲县', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610881, '神木市', 610800, 3, '', '', 0.00000000, 0.00000000, 0), (610900, '安康市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (610902, '汉滨区', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610921, '汉阴县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610922, '石泉县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610923, '宁陕县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610924, '紫阳县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610925, '岚皋县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610926, '平利县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610927, '镇坪县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610929, '白河县', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (610981, '旬阳市', 610900, 3, '', '', 0.00000000, 0.00000000, 0), (611000, '商洛市', 610000, 2, '', '', 0.00000000, 0.00000000, 0), (611002, '商州区', 611000, 3, '', '', 0.00000000, 0.00000000, 0), (611021, '洛南县', 611000, 3, '', '', 0.00000000, 0.00000000, 0), (611022, '丹凤县', 611000, 3, '', '', 0.00000000, 0.00000000, 0), (611023, '商南县', 611000, 3, '', '', 0.00000000, 0.00000000, 0), (611024, '山阳县', 611000, 3, '', '', 0.00000000, 0.00000000, 0), (611025, '镇安县', 611000, 3, '', '', 0.00000000, 0.00000000, 0), (611026, '柞水县', 611000, 3, '', '', 0.00000000, 0.00000000, 0), (620000, '甘肃省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (620100, '兰州市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620102, '城关区', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620103, '七里河区', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620104, '西固区', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620105, '安宁区', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620111, '红古区', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620121, '永登县', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620122, '皋兰县', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620123, '榆中县', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620171, '兰州新区', 620100, 3, '', '', 0.00000000, 0.00000000, 0), (620200, '嘉峪关市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620201, '市辖区', 620200, 3, '', '', 0.00000000, 0.00000000, 0), (620300, '金昌市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620302, '金川区', 620300, 3, '', '', 0.00000000, 0.00000000, 0), (620321, '永昌县', 620300, 3, '', '', 0.00000000, 0.00000000, 0), (620400, '白银市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620402, '白银区', 620400, 3, '', '', 0.00000000, 0.00000000, 0), (620403, '平川区', 620400, 3, '', '', 0.00000000, 0.00000000, 0), (620421, '靖远县', 620400, 3, '', '', 0.00000000, 0.00000000, 0), (620422, '会宁县', 620400, 3, '', '', 0.00000000, 0.00000000, 0), (620423, '景泰县', 620400, 3, '', '', 0.00000000, 0.00000000, 0), (620500, '天水市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620502, '秦州区', 620500, 3, '', '', 0.00000000, 0.00000000, 0), (620503, '麦积区', 620500, 3, '', '', 0.00000000, 0.00000000, 0), (620521, '清水县', 620500, 3, '', '', 0.00000000, 0.00000000, 0), (620522, '秦安县', 620500, 3, '', '', 0.00000000, 0.00000000, 0), (620523, '甘谷县', 620500, 3, '', '', 0.00000000, 0.00000000, 0), (620524, '武山县', 620500, 3, '', '', 0.00000000, 0.00000000, 0), (620525, '张家川回族自治县', 620500, 3, '', '', 0.00000000, 0.00000000, 0), (620600, '武威市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620602, '凉州区', 620600, 3, '', '', 0.00000000, 0.00000000, 0), (620621, '民勤县', 620600, 3, '', '', 0.00000000, 0.00000000, 0), (620622, '古浪县', 620600, 3, '', '', 0.00000000, 0.00000000, 0), (620623, '天祝藏族自治县', 620600, 3, '', '', 0.00000000, 0.00000000, 0), (620700, '张掖市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620702, '甘州区', 620700, 3, '', '', 0.00000000, 0.00000000, 0), (620721, '肃南裕固族自治县', 620700, 3, '', '', 0.00000000, 0.00000000, 0), (620722, '民乐县', 620700, 3, '', '', 0.00000000, 0.00000000, 0), (620723, '临泽县', 620700, 3, '', '', 0.00000000, 0.00000000, 0), (620724, '高台县', 620700, 3, '', '', 0.00000000, 0.00000000, 0), (620725, '山丹县', 620700, 3, '', '', 0.00000000, 0.00000000, 0), (620800, '平凉市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620802, '崆峒区', 620800, 3, '', '', 0.00000000, 0.00000000, 0), (620821, '泾川县', 620800, 3, '', '', 0.00000000, 0.00000000, 0), (620822, '灵台县', 620800, 3, '', '', 0.00000000, 0.00000000, 0), (620823, '崇信县', 620800, 3, '', '', 0.00000000, 0.00000000, 0), (620825, '庄浪县', 620800, 3, '', '', 0.00000000, 0.00000000, 0), (620826, '静宁县', 620800, 3, '', '', 0.00000000, 0.00000000, 0), (620881, '华亭市', 620800, 3, '', '', 0.00000000, 0.00000000, 0), (620900, '酒泉市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (620902, '肃州区', 620900, 3, '', '', 0.00000000, 0.00000000, 0), (620921, '金塔县', 620900, 3, '', '', 0.00000000, 0.00000000, 0), (620922, '瓜州县', 620900, 3, '', '', 0.00000000, 0.00000000, 0), (620923, '肃北蒙古族自治县', 620900, 3, '', '', 0.00000000, 0.00000000, 0), (620924, '阿克塞哈萨克族自治县', 620900, 3, '', '', 0.00000000, 0.00000000, 0), (620981, '玉门市', 620900, 3, '', '', 0.00000000, 0.00000000, 0), (620982, '敦煌市', 620900, 3, '', '', 0.00000000, 0.00000000, 0), (621000, '庆阳市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (621002, '西峰区', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621021, '庆城县', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621022, '环县', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621023, '华池县', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621024, '合水县', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621025, '正宁县', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621026, '宁县', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621027, '镇原县', 621000, 3, '', '', 0.00000000, 0.00000000, 0), (621100, '定西市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (621102, '安定区', 621100, 3, '', '', 0.00000000, 0.00000000, 0), (621121, '通渭县', 621100, 3, '', '', 0.00000000, 0.00000000, 0), (621122, '陇西县', 621100, 3, '', '', 0.00000000, 0.00000000, 0), (621123, '渭源县', 621100, 3, '', '', 0.00000000, 0.00000000, 0), (621124, '临洮县', 621100, 3, '', '', 0.00000000, 0.00000000, 0), (621125, '漳县', 621100, 3, '', '', 0.00000000, 0.00000000, 0), (621126, '岷县', 621100, 3, '', '', 0.00000000, 0.00000000, 0), (621200, '陇南市', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (621202, '武都区', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621221, '成县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621222, '文县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621223, '宕昌县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621224, '康县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621225, '西和县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621226, '礼县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621227, '徽县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (621228, '两当县', 621200, 3, '', '', 0.00000000, 0.00000000, 0), (622900, '临夏回族自治州', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (622901, '临夏市', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (622921, '临夏县', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (622922, '康乐县', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (622923, '永靖县', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (622924, '广河县', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (622925, '和政县', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (622926, '东乡族自治县', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (622927, '积石山保安族东乡族撒拉族自治县', 622900, 3, '', '', 0.00000000, 0.00000000, 0), (623000, '甘南藏族自治州', 620000, 2, '', '', 0.00000000, 0.00000000, 0), (623001, '合作市', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (623021, '临潭县', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (623022, '卓尼县', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (623023, '舟曲县', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (623024, '迭部县', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (623025, '玛曲县', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (623026, '碌曲县', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (623027, '夏河县', 623000, 3, '', '', 0.00000000, 0.00000000, 0), (630000, '青海省', 0, 1, '', '', 0.00000000, 0.00000000, 0), (630100, '西宁市', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (630102, '城东区', 630100, 3, '', '', 0.00000000, 0.00000000, 0), (630103, '城中区', 630100, 3, '', '', 0.00000000, 0.00000000, 0), (630104, '城西区', 630100, 3, '', '', 0.00000000, 0.00000000, 0), (630105, '城北区', 630100, 3, '', '', 0.00000000, 0.00000000, 0), (630106, '湟中区', 630100, 3, '', '', 0.00000000, 0.00000000, 0), (630121, '大通回族土族自治县', 630100, 3, '', '', 0.00000000, 0.00000000, 0), (630123, '湟源县', 630100, 3, '', '', 0.00000000, 0.00000000, 0), (630200, '海东市', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (630202, '乐都区', 630200, 3, '', '', 0.00000000, 0.00000000, 0), (630203, '平安区', 630200, 3, '', '', 0.00000000, 0.00000000, 0), (630222, '民和回族土族自治县', 630200, 3, '', '', 0.00000000, 0.00000000, 0), (630223, '互助土族自治县', 630200, 3, '', '', 0.00000000, 0.00000000, 0), (630224, '化隆回族自治县', 630200, 3, '', '', 0.00000000, 0.00000000, 0), (630225, '循化撒拉族自治县', 630200, 3, '', '', 0.00000000, 0.00000000, 0), (632200, '海北藏族自治州', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (632221, '门源回族自治县', 632200, 3, '', '', 0.00000000, 0.00000000, 0), (632222, '祁连县', 632200, 3, '', '', 0.00000000, 0.00000000, 0), (632223, '海晏县', 632200, 3, '', '', 0.00000000, 0.00000000, 0), (632224, '刚察县', 632200, 3, '', '', 0.00000000, 0.00000000, 0), (632300, '黄南藏族自治州', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (632301, '同仁市', 632300, 3, '', '', 0.00000000, 0.00000000, 0), (632322, '尖扎县', 632300, 3, '', '', 0.00000000, 0.00000000, 0), (632323, '泽库县', 632300, 3, '', '', 0.00000000, 0.00000000, 0), (632324, '河南蒙古族自治县', 632300, 3, '', '', 0.00000000, 0.00000000, 0), (632500, '海南藏族自治州', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (632521, '共和县', 632500, 3, '', '', 0.00000000, 0.00000000, 0), (632522, '同德县', 632500, 3, '', '', 0.00000000, 0.00000000, 0), (632523, '贵德县', 632500, 3, '', '', 0.00000000, 0.00000000, 0), (632524, '兴海县', 632500, 3, '', '', 0.00000000, 0.00000000, 0), (632525, '贵南县', 632500, 3, '', '', 0.00000000, 0.00000000, 0), (632600, '果洛藏族自治州', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (632621, '玛沁县', 632600, 3, '', '', 0.00000000, 0.00000000, 0), (632622, '班玛县', 632600, 3, '', '', 0.00000000, 0.00000000, 0), (632623, '甘德县', 632600, 3, '', '', 0.00000000, 0.00000000, 0), (632624, '达日县', 632600, 3, '', '', 0.00000000, 0.00000000, 0), (632625, '久治县', 632600, 3, '', '', 0.00000000, 0.00000000, 0), (632626, '玛多县', 632600, 3, '', '', 0.00000000, 0.00000000, 0), (632700, '玉树藏族自治州', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (632701, '玉树市', 632700, 3, '', '', 0.00000000, 0.00000000, 0), (632722, '杂多县', 632700, 3, '', '', 0.00000000, 0.00000000, 0), (632723, '称多县', 632700, 3, '', '', 0.00000000, 0.00000000, 0), (632724, '治多县', 632700, 3, '', '', 0.00000000, 0.00000000, 0), (632725, '囊谦县', 632700, 3, '', '', 0.00000000, 0.00000000, 0), (632726, '曲麻莱县', 632700, 3, '', '', 0.00000000, 0.00000000, 0), (632800, '海西蒙古族藏族自治州', 630000, 2, '', '', 0.00000000, 0.00000000, 0), (632801, '格尔木市', 632800, 3, '', '', 0.00000000, 0.00000000, 0), (632802, '德令哈市', 632800, 3, '', '', 0.00000000, 0.00000000, 0), (632803, '茫崖市', 632800, 3, '', '', 0.00000000, 0.00000000, 0), (632821, '乌兰县', 632800, 3, '', '', 0.00000000, 0.00000000, 0), (632822, '都兰县', 632800, 3, '', '', 0.00000000, 0.00000000, 0), (632823, '天峻县', 632800, 3, '', '', 0.00000000, 0.00000000, 0), (632857, '大柴旦行政委员会', 632800, 3, '', '', 0.00000000, 0.00000000, 0), (640000, '宁夏回族自治区', 0, 1, '', '', 0.00000000, 0.00000000, 0), (640100, '银川市', 640000, 2, '', '', 0.00000000, 0.00000000, 0), (640104, '兴庆区', 640100, 3, '', '', 0.00000000, 0.00000000, 0), (640105, '西夏区', 640100, 3, '', '', 0.00000000, 0.00000000, 0), (640106, '金凤区', 640100, 3, '', '', 0.00000000, 0.00000000, 0), (640121, '永宁县', 640100, 3, '', '', 0.00000000, 0.00000000, 0), (640122, '贺兰县', 640100, 3, '', '', 0.00000000, 0.00000000, 0), (640181, '灵武市', 640100, 3, '', '', 0.00000000, 0.00000000, 0), (640200, '石嘴山市', 640000, 2, '', '', 0.00000000, 0.00000000, 0), (640202, '大武口区', 640200, 3, '', '', 0.00000000, 0.00000000, 0), (640205, '惠农区', 640200, 3, '', '', 0.00000000, 0.00000000, 0), (640221, '平罗县', 640200, 3, '', '', 0.00000000, 0.00000000, 0), (640300, '吴忠市', 640000, 2, '', '', 0.00000000, 0.00000000, 0), (640302, '利通区', 640300, 3, '', '', 0.00000000, 0.00000000, 0), (640303, '红寺堡区', 640300, 3, '', '', 0.00000000, 0.00000000, 0), (640323, '盐池县', 640300, 3, '', '', 0.00000000, 0.00000000, 0), (640324, '同心县', 640300, 3, '', '', 0.00000000, 0.00000000, 0), (640381, '青铜峡市', 640300, 3, '', '', 0.00000000, 0.00000000, 0), (640400, '固原市', 640000, 2, '', '', 0.00000000, 0.00000000, 0), (640402, '原州区', 640400, 3, '', '', 0.00000000, 0.00000000, 0), (640422, '西吉县', 640400, 3, '', '', 0.00000000, 0.00000000, 0), (640423, '隆德县', 640400, 3, '', '', 0.00000000, 0.00000000, 0), (640424, '泾源县', 640400, 3, '', '', 0.00000000, 0.00000000, 0), (640425, '彭阳县', 640400, 3, '', '', 0.00000000, 0.00000000, 0), (640500, '中卫市', 640000, 2, '', '', 0.00000000, 0.00000000, 0), (640502, '沙坡头区', 640500, 3, '', '', 0.00000000, 0.00000000, 0), (640521, '中宁县', 640500, 3, '', '', 0.00000000, 0.00000000, 0), (640522, '海原县', 640500, 3, '', '', 0.00000000, 0.00000000, 0), (650000, '新疆维吾尔自治区', 0, 1, '', '', 0.00000000, 0.00000000, 0), (650100, '乌鲁木齐市', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (650102, '天山区', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650103, '沙依巴克区', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650104, '新市区', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650105, '水磨沟区', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650106, '头屯河区', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650107, '达坂城区', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650109, '米东区', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650121, '乌鲁木齐县', 650100, 3, '', '', 0.00000000, 0.00000000, 0), (650200, '克拉玛依市', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (650202, '独山子区', 650200, 3, '', '', 0.00000000, 0.00000000, 0), (650203, '克拉玛依区', 650200, 3, '', '', 0.00000000, 0.00000000, 0), (650204, '白碱滩区', 650200, 3, '', '', 0.00000000, 0.00000000, 0), (650205, '乌尔禾区', 650200, 3, '', '', 0.00000000, 0.00000000, 0), (650400, '吐鲁番市', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (650402, '高昌区', 650400, 3, '', '', 0.00000000, 0.00000000, 0), (650421, '鄯善县', 650400, 3, '', '', 0.00000000, 0.00000000, 0), (650422, '托克逊县', 650400, 3, '', '', 0.00000000, 0.00000000, 0), (650500, '哈密市', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (650502, '伊州区', 650500, 3, '', '', 0.00000000, 0.00000000, 0), (650521, '巴里坤哈萨克自治县', 650500, 3, '', '', 0.00000000, 0.00000000, 0), (650522, '伊吾县', 650500, 3, '', '', 0.00000000, 0.00000000, 0), (652300, '昌吉回族自治州', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (652301, '昌吉市', 652300, 3, '', '', 0.00000000, 0.00000000, 0), (652302, '阜康市', 652300, 3, '', '', 0.00000000, 0.00000000, 0), (652323, '呼图壁县', 652300, 3, '', '', 0.00000000, 0.00000000, 0), (652324, '玛纳斯县', 652300, 3, '', '', 0.00000000, 0.00000000, 0), (652325, '奇台县', 652300, 3, '', '', 0.00000000, 0.00000000, 0), (652327, '吉木萨尔县', 652300, 3, '', '', 0.00000000, 0.00000000, 0), (652328, '木垒哈萨克自治县', 652300, 3, '', '', 0.00000000, 0.00000000, 0), (652700, '博尔塔拉蒙古自治州', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (652701, '博乐市', 652700, 3, '', '', 0.00000000, 0.00000000, 0), (652702, '阿拉山口市', 652700, 3, '', '', 0.00000000, 0.00000000, 0), (652722, '精河县', 652700, 3, '', '', 0.00000000, 0.00000000, 0), (652723, '温泉县', 652700, 3, '', '', 0.00000000, 0.00000000, 0), (652800, '巴音郭楞蒙古自治州', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (652801, '库尔勒市', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652822, '轮台县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652823, '尉犁县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652824, '若羌县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652825, '且末县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652826, '焉耆回族自治县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652827, '和静县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652828, '和硕县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652829, '博湖县', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652871, '库尔勒经济技术开发区', 652800, 3, '', '', 0.00000000, 0.00000000, 0), (652900, '阿克苏地区', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (652901, '阿克苏市', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652902, '库车市', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652922, '温宿县', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652924, '沙雅县', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652925, '新和县', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652926, '拜城县', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652927, '乌什县', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652928, '阿瓦提县', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (652929, '柯坪县', 652900, 3, '', '', 0.00000000, 0.00000000, 0), (653000, '克孜勒苏柯尔克孜自治州', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (653001, '阿图什市', 653000, 3, '', '', 0.00000000, 0.00000000, 0), (653022, '阿克陶县', 653000, 3, '', '', 0.00000000, 0.00000000, 0), (653023, '阿合奇县', 653000, 3, '', '', 0.00000000, 0.00000000, 0), (653024, '乌恰县', 653000, 3, '', '', 0.00000000, 0.00000000, 0), (653100, '喀什地区', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (653101, '喀什市', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653121, '疏附县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653122, '疏勒县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653123, '英吉沙县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653124, '泽普县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653125, '莎车县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653126, '叶城县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653127, '麦盖提县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653128, '岳普湖县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653129, '伽师县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653130, '巴楚县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653131, '塔什库尔干塔吉克自治县', 653100, 3, '', '', 0.00000000, 0.00000000, 0), (653200, '和田地区', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (653201, '和田市', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (653221, '和田县', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (653222, '墨玉县', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (653223, '皮山县', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (653224, '洛浦县', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (653225, '策勒县', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (653226, '于田县', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (653227, '民丰县', 653200, 3, '', '', 0.00000000, 0.00000000, 0), (654000, '伊犁哈萨克自治州', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (654002, '伊宁市', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654003, '奎屯市', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654004, '霍尔果斯市', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654021, '伊宁县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654022, '察布查尔锡伯自治县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654023, '霍城县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654024, '巩留县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654025, '新源县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654026, '昭苏县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654027, '特克斯县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654028, '尼勒克县', 654000, 3, '', '', 0.00000000, 0.00000000, 0), (654200, '塔城地区', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (654201, '塔城市', 654200, 3, '', '', 0.00000000, 0.00000000, 0), (654202, '乌苏市', 654200, 3, '', '', 0.00000000, 0.00000000, 0), (654203, '沙湾市', 654200, 3, '', '', 0.00000000, 0.00000000, 0), (654221, '额敏县', 654200, 3, '', '', 0.00000000, 0.00000000, 0), (654224, '托里县', 654200, 3, '', '', 0.00000000, 0.00000000, 0), (654225, '裕民县', 654200, 3, '', '', 0.00000000, 0.00000000, 0), (654226, '和布克赛尔蒙古自治县', 654200, 3, '', '', 0.00000000, 0.00000000, 0), (654300, '阿勒泰地区', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (654301, '阿勒泰市', 654300, 3, '', '', 0.00000000, 0.00000000, 0), (654321, '布尔津县', 654300, 3, '', '', 0.00000000, 0.00000000, 0), (654322, '富蕴县', 654300, 3, '', '', 0.00000000, 0.00000000, 0), (654323, '福海县', 654300, 3, '', '', 0.00000000, 0.00000000, 0), (654324, '哈巴河县', 654300, 3, '', '', 0.00000000, 0.00000000, 0), (654325, '青河县', 654300, 3, '', '', 0.00000000, 0.00000000, 0), (654326, '吉木乃县', 654300, 3, '', '', 0.00000000, 0.00000000, 0), (659000, '自治区直辖县', 650000, 2, '', '', 0.00000000, 0.00000000, 0), (659001, '石河子市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659002, '阿拉尔市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659003, '图木舒克市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659004, '五家渠市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659005, '北屯市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659006, '铁门关市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659007, '双河市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659008, '可克达拉市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659009, '昆玉市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659010, '胡杨河市', 659000, 3, '', '', 0.00000000, 0.00000000, 0), (659011, '新星市', 659000, 3, '', '', 0.00000000, 0.00000000, 0);
COMMIT;

-- ----------------------------
-- Table structure for sys_express_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_express_base";
CREATE TABLE "sys_express_base" (
  "express_id" SERIAL8 NOT NULL,
  "express_name" varchar(100) NOT NULL DEFAULT '',
  "express_pinyin" varchar(100) NOT NULL DEFAULT '',
  "express_pinyin_100" varchar(100) NOT NULL DEFAULT '',
  "express_site" varchar(255) NOT NULL DEFAULT '',
  "express_is_fav" bool NOT NULL DEFAULT false,
  "express_order" int4 NOT NULL DEFAULT 50,
  "express_enable" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "sys_express_base"."express_id" IS '快递编号';
COMMENT ON COLUMN "sys_express_base"."express_name" IS '快递名称';
COMMENT ON COLUMN "sys_express_base"."express_pinyin" IS '快递编码';
COMMENT ON COLUMN "sys_express_base"."express_pinyin_100" IS '快递公司100';
COMMENT ON COLUMN "sys_express_base"."express_site" IS '快递官网';
COMMENT ON COLUMN "sys_express_base"."express_is_fav" IS '是否常用';
COMMENT ON COLUMN "sys_express_base"."express_order" IS '快递排序:越小越靠前';
COMMENT ON COLUMN "sys_express_base"."express_enable" IS '启用状态(BOOL):0-禁用;1-启用';
COMMENT ON TABLE "sys_express_base" IS '快递表';

-- ----------------------------
-- Table structure for sys_feedback_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_feedback_base";
CREATE TABLE "sys_feedback_base" (
  "feedback_id" SERIAL8 NOT NULL,
  "feedback_category_id" int4 NOT NULL DEFAULT 1001,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_nickname" varchar(50) NOT NULL DEFAULT '',
  "feedback_question" varchar(255) NOT NULL DEFAULT '',
  "feedback_question_url" varchar(255) NOT NULL DEFAULT '',
  "feedback_question_answer" varchar(255) NOT NULL DEFAULT '',
  "feedback_question_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "feedback_question_answer_time" timestamp(6),
  "feedback_question_status" bool NOT NULL DEFAULT true,
  "feedback_question_result" int4 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "admin_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_feedback_base"."feedback_id" IS '反馈编号';
COMMENT ON COLUMN "sys_feedback_base"."feedback_category_id" IS '分类编号';
COMMENT ON COLUMN "sys_feedback_base"."user_id" IS '用户编号';
COMMENT ON COLUMN "sys_feedback_base"."user_nickname" IS '用户昵称';
COMMENT ON COLUMN "sys_feedback_base"."feedback_question" IS '反馈问题:在这里描述您遇到的问题';
COMMENT ON COLUMN "sys_feedback_base"."feedback_question_url" IS '页面链接';
COMMENT ON COLUMN "sys_feedback_base"."feedback_question_answer" IS '反馈问题';
COMMENT ON COLUMN "sys_feedback_base"."feedback_question_time" IS '反馈时间';
COMMENT ON COLUMN "sys_feedback_base"."feedback_question_answer_time" IS '回复时间';
COMMENT ON COLUMN "sys_feedback_base"."feedback_question_status" IS '举报状态(BOOL):0-未处理;1-已处理';
COMMENT ON COLUMN "sys_feedback_base"."feedback_question_result" IS '举报处理结果(ENUM):1-无效举报;2-恶意举报;3-有效举报';
COMMENT ON COLUMN "sys_feedback_base"."item_id" IS '产品编号';
COMMENT ON COLUMN "sys_feedback_base"."admin_id" IS '回复人员';
COMMENT ON TABLE "sys_feedback_base" IS '平台反馈表';

-- ----------------------------
-- Table structure for sys_feedback_category
-- ----------------------------
DROP TABLE IF EXISTS "sys_feedback_category";
CREATE TABLE "sys_feedback_category" (
  "feedback_category_id" SERIAL8 NOT NULL,
  "feedback_category_name" varchar(50) NOT NULL DEFAULT '',
  "feedback_type_id" int4 NOT NULL DEFAULT 1002,
  "feedback_category_enable" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "sys_feedback_category"."feedback_category_id" IS '分类编号';
COMMENT ON COLUMN "sys_feedback_category"."feedback_category_name" IS '分类名称';
COMMENT ON COLUMN "sys_feedback_category"."feedback_type_id" IS '反馈类型';
COMMENT ON COLUMN "sys_feedback_category"."feedback_category_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON TABLE "sys_feedback_category" IS '平台反馈主题分类表';

-- ----------------------------
-- Table structure for sys_feedback_type
-- ----------------------------
DROP TABLE IF EXISTS "sys_feedback_type";
CREATE TABLE "sys_feedback_type" (
  "feedback_type_id" SERIAL8 NOT NULL,
  "feedback_type_name" varchar(50) NOT NULL DEFAULT '',
  "feedback_type_enable" bool NOT NULL DEFAULT true,
  "feedback_type_genus"int4 NOT NULL DEFAULT 1
)
;
COMMENT ON COLUMN "sys_feedback_type"."feedback_type_id" IS '类型编号';
COMMENT ON COLUMN "sys_feedback_type"."feedback_type_name" IS '类型名称';
COMMENT ON COLUMN "sys_feedback_type"."feedback_type_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_feedback_type"."feedback_type_genus" IS '所属身份(ENUM):1-会员所属;2-经销商所属';
COMMENT ON TABLE "sys_feedback_type" IS '平台反馈类型表';

-- ----------------------------
-- Table structure for sys_filter_keyword
-- ----------------------------
DROP TABLE IF EXISTS "sys_filter_keyword";
CREATE TABLE "sys_filter_keyword" (
  "filter_id" SERIAL8 NOT NULL,
  "filter_find" varchar(50) NOT NULL DEFAULT '',
  "filter_replace" varchar(50) NOT NULL DEFAULT '',
  "filter_type" int2 NOT NULL DEFAULT 1,
  "filter_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "filter_buildin" int2 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "filter_enable"int2 NOT NULL DEFAULT 1
)
;
COMMENT ON COLUMN "sys_filter_keyword"."filter_id" IS '敏感词编号';
COMMENT ON COLUMN "sys_filter_keyword"."filter_find" IS '查找敏感词';
COMMENT ON COLUMN "sys_filter_keyword"."filter_replace" IS '替换内容';
COMMENT ON COLUMN "sys_filter_keyword"."filter_type" IS '过滤类型(ENUM):1-banned禁止;2-替换replace';
COMMENT ON COLUMN "sys_filter_keyword"."filter_time" IS '添加时间';
COMMENT ON COLUMN "sys_filter_keyword"."filter_buildin" IS '是否系统内置(ENUM): 0-非内置;1-系统内置';
COMMENT ON COLUMN "sys_filter_keyword"."user_id" IS '用户编号';
COMMENT ON COLUMN "sys_filter_keyword"."filter_enable" IS '是否启用(ENUM): 0-未启用; 1-已启用';
COMMENT ON TABLE "sys_filter_keyword" IS '敏感词过滤-启用api';

-- ----------------------------
-- Table structure for sys_ip_ban
-- ----------------------------
DROP TABLE IF EXISTS "sys_ip_ban";
CREATE TABLE "sys_ip_ban" (
  "ban_ip" varchar(25) NOT NULL DEFAULT '',
  "ban_reason" varchar(50) NOT NULL DEFAULT '',
  "ban_unlock_time" int8 NOT NULL DEFAULT 0,
  "ban_lock_time" int8 NOT NULL DEFAULT 0,
  "ban_autorelease" bool NOT NULL DEFAULT true,
  "ban_status" int2 NOT NULL DEFAULT 1,
  "ban_type"int2 NOT NULL DEFAULT 1
)
;
COMMENT ON COLUMN "sys_ip_ban"."ban_ip" IS 'IP';
COMMENT ON COLUMN "sys_ip_ban"."ban_reason" IS '原因';
COMMENT ON COLUMN "sys_ip_ban"."ban_unlock_time" IS '解锁时间';
COMMENT ON COLUMN "sys_ip_ban"."ban_lock_time" IS '锁定时间';
COMMENT ON COLUMN "sys_ip_ban"."ban_autorelease" IS '自动打开(BOOL):1-自动解锁; 0-人工解锁';
COMMENT ON COLUMN "sys_ip_ban"."ban_status" IS '锁定状态(ENUM):1-锁定中; 2-已解锁';
COMMENT ON COLUMN "sys_ip_ban"."ban_type" IS '锁定类型(ENUM):1-禁止访问; 2-禁止注册';
COMMENT ON TABLE "sys_ip_ban" IS 'IP禁止表';

-- ----------------------------
-- Table structure for sys_lang_meta
-- ----------------------------
DROP TABLE IF EXISTS "sys_lang_meta";
CREATE TABLE "sys_lang_meta" (
  "meta_id" varchar(50) NOT NULL DEFAULT '',
  "data_id" varchar(32) NOT NULL DEFAULT '0',
  "meta_key" varchar(20) NOT NULL DEFAULT '',
  "meta_ori" varchar(5120) NOT NULL DEFAULT '',
  "meta_value" text NOT NULL DEFAULT '',
  "meta_datatype" varchar(255) NOT NULL DEFAULT 'string',
  "meta_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "meta_buildin" int2 NOT NULL DEFAULT 0,
  "table_name" varchar(50) NOT NULL DEFAULT '',
  "primary_key" varchar(50) NOT NULL DEFAULT '',
  "column_name" varchar(50) NOT NULL DEFAULT '',
  "store_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_lang_meta"."meta_id" IS 'Meta id = data_id-meta_key';
COMMENT ON COLUMN "sys_lang_meta"."data_id" IS '翻译内容Md5';
COMMENT ON COLUMN "sys_lang_meta"."meta_key" IS '所属语言';
COMMENT ON COLUMN "sys_lang_meta"."meta_ori" IS '源';
COMMENT ON COLUMN "sys_lang_meta"."meta_value" IS '值';
COMMENT ON COLUMN "sys_lang_meta"."meta_datatype" IS '数据类型';
COMMENT ON COLUMN "sys_lang_meta"."meta_time" IS '时间';
COMMENT ON COLUMN "sys_lang_meta"."meta_buildin" IS '系统内置(BOOL):0-非内置;1-内置';
COMMENT ON COLUMN "sys_lang_meta"."table_name" IS '表明';
COMMENT ON COLUMN "sys_lang_meta"."primary_key" IS '主键';
COMMENT ON COLUMN "sys_lang_meta"."column_name" IS '字段';
COMMENT ON COLUMN "sys_lang_meta"."store_id" IS '所属店铺';
COMMENT ON TABLE "sys_lang_meta" IS '用户数据翻译扩展表';

-- ----------------------------
-- Table structure for sys_lang_standard
-- ----------------------------
DROP TABLE IF EXISTS "sys_lang_standard";
CREATE TABLE "sys_lang_standard" (
  "zh_CN" varchar(200) NOT NULL DEFAULT '',
  "zh_TW" varchar(200) NOT NULL DEFAULT '',
  "en_GB" varchar(300) NOT NULL DEFAULT '',
  "th_TH" varchar(200) NOT NULL DEFAULT '',
  "es_MX" varchar(200) NOT NULL DEFAULT '',
  "ar_SA" varchar(200) NOT NULL DEFAULT '',
  "vi_VN" varchar(200) NOT NULL DEFAULT '',
  "tr_TR" varchar(200) NOT NULL DEFAULT '',
  "ja_JP" varchar(200) NOT NULL DEFAULT '',
  "id_ID" varchar(200) NOT NULL DEFAULT '',
  "de_DE" varchar(200) NOT NULL DEFAULT '',
  "fr_FR" varchar(200) NOT NULL DEFAULT '',
  "pt_PT" varchar(200) NOT NULL DEFAULT '',
  "it_IT" varchar(200) NOT NULL DEFAULT '',
  "ru_RU" varchar(200) NOT NULL DEFAULT '',
  "ro_RO" varchar(200) NOT NULL DEFAULT '',
  "az_AZ" varchar(200) NOT NULL DEFAULT '',
  "el_GR" varchar(200) NOT NULL DEFAULT '',
  "fi_FI" varchar(200) NOT NULL DEFAULT '',
  "lv_LV" varchar(200) NOT NULL DEFAULT '',
  "nl_NL" varchar(200) NOT NULL DEFAULT '',
  "da_DK" varchar(255) NOT NULL DEFAULT '',
  "sr_RS" varchar(255) NOT NULL DEFAULT '',
  "pl_PL" varchar(200) NOT NULL DEFAULT '',
  "uk_UA" varchar(200) NOT NULL DEFAULT '',
  "kk_KZ" varchar(200) NOT NULL DEFAULT '',
  "my_MM" varchar(200) NOT NULL DEFAULT '',
  "ko_KR" text NOT NULL DEFAULT '',
  "ms_MY" text NOT NULL DEFAULT '',
  "time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "is_imp" int2 NOT NULL DEFAULT 0,
  "is_used" int2 NOT NULL DEFAULT 1,
  "frontend" int2 NOT NULL DEFAULT 0,
  "backend"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_lang_standard"."zh_CN" IS '中文';
COMMENT ON COLUMN "sys_lang_standard"."zh_TW" IS '繁体中文';
COMMENT ON COLUMN "sys_lang_standard"."en_GB" IS '英文';
COMMENT ON COLUMN "sys_lang_standard"."th_TH" IS '泰语';
COMMENT ON COLUMN "sys_lang_standard"."es_MX" IS '西班牙';
COMMENT ON COLUMN "sys_lang_standard"."ar_SA" IS '阿拉伯';
COMMENT ON COLUMN "sys_lang_standard"."vi_VN" IS '越南语';
COMMENT ON COLUMN "sys_lang_standard"."tr_TR" IS '土耳其';
COMMENT ON COLUMN "sys_lang_standard"."ja_JP" IS '日语';
COMMENT ON COLUMN "sys_lang_standard"."id_ID" IS '印尼语';
COMMENT ON COLUMN "sys_lang_standard"."de_DE" IS '德语';
COMMENT ON COLUMN "sys_lang_standard"."fr_FR" IS '法语';
COMMENT ON COLUMN "sys_lang_standard"."pt_PT" IS '葡萄牙';
COMMENT ON COLUMN "sys_lang_standard"."it_IT" IS '意大利';
COMMENT ON COLUMN "sys_lang_standard"."ru_RU" IS '俄罗斯';
COMMENT ON COLUMN "sys_lang_standard"."ro_RO" IS '罗马尼亚';
COMMENT ON COLUMN "sys_lang_standard"."az_AZ" IS '阿塞拜疆语';
COMMENT ON COLUMN "sys_lang_standard"."el_GR" IS '希腊语';
COMMENT ON COLUMN "sys_lang_standard"."fi_FI" IS '芬兰语';
COMMENT ON COLUMN "sys_lang_standard"."lv_LV" IS '拉脱维亚语';
COMMENT ON COLUMN "sys_lang_standard"."nl_NL" IS '荷兰语';
COMMENT ON COLUMN "sys_lang_standard"."da_DK" IS '丹麦语';
COMMENT ON COLUMN "sys_lang_standard"."sr_RS" IS '塞尔维亚语';
COMMENT ON COLUMN "sys_lang_standard"."pl_PL" IS '波兰语';
COMMENT ON COLUMN "sys_lang_standard"."uk_UA" IS '乌克兰语';
COMMENT ON COLUMN "sys_lang_standard"."kk_KZ" IS '哈萨克斯坦';
COMMENT ON COLUMN "sys_lang_standard"."my_MM" IS '缅甸语';
COMMENT ON COLUMN "sys_lang_standard"."ko_KR" IS '韩语';
COMMENT ON COLUMN "sys_lang_standard"."ms_MY" IS '马来语';
COMMENT ON COLUMN "sys_lang_standard"."time" IS '时间';
COMMENT ON COLUMN "sys_lang_standard"."is_imp" IS '重要文字';
COMMENT ON COLUMN "sys_lang_standard"."is_used" IS '是否启用(BOOL):1-启用;0-禁用';
COMMENT ON COLUMN "sys_lang_standard"."frontend" IS '前端启用(BOOL):1-启用;0-禁用';
COMMENT ON COLUMN "sys_lang_standard"."backend" IS '后端启用(BOOL):1-启用;0-禁用';
COMMENT ON TABLE "sys_lang_standard" IS '语言翻译表';

-- ----------------------------
-- Table structure for sys_log_action
-- ----------------------------
DROP TABLE IF EXISTS "sys_log_action";
CREATE TABLE "sys_log_action" (
  "log_id" SERIAL8 NOT NULL,
  "user_id" int4 NOT NULL DEFAULT 0,
  "user_account" varchar(100) NOT NULL DEFAULT '',
  "user_name" varchar(20) NOT NULL DEFAULT '',
  "log_name" varchar(30) NOT NULL DEFAULT '',
  "action_id" int4 NOT NULL DEFAULT 0,
  "action_type_id" int4 NOT NULL DEFAULT 0,
  "log_url" varchar(512) NOT NULL DEFAULT '',
  "log_method" varchar(10) NOT NULL DEFAULT '',
  "log_param" text NOT NULL DEFAULT '',
  "log_ip" varchar(20) NOT NULL DEFAULT '',
  "log_date" date NOT NULL DEFAULT CURRENT_DATE,
  "log_time" varchar(50) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_log_action"."log_id" IS '日志编号';
COMMENT ON COLUMN "sys_log_action"."user_id" IS '玩家编号';
COMMENT ON COLUMN "sys_log_action"."user_account" IS '角色账户';
COMMENT ON COLUMN "sys_log_action"."user_name" IS '角色名称';
COMMENT ON COLUMN "sys_log_action"."log_name" IS '请求名称';
COMMENT ON COLUMN "sys_log_action"."action_id" IS '行为id:protocal_id -> rights_id';
COMMENT ON COLUMN "sys_log_action"."action_type_id" IS '操作类型编号:right_parent_id';
COMMENT ON COLUMN "sys_log_action"."log_url" IS '请求接口';
COMMENT ON COLUMN "sys_log_action"."log_method" IS '请求方法';
COMMENT ON COLUMN "sys_log_action"."log_param" IS '请求的参数';
COMMENT ON COLUMN "sys_log_action"."log_ip" IS '日志IP';
COMMENT ON COLUMN "sys_log_action"."log_date" IS '日志日期';
COMMENT ON COLUMN "sys_log_action"."log_time" IS '记录时间';
COMMENT ON TABLE "sys_log_action" IS '用户行为日志表';

-- ----------------------------
-- Table structure for sys_log_error
-- ----------------------------
DROP TABLE IF EXISTS "sys_log_error";
CREATE TABLE "sys_log_error" (
  "log_error_id" SERIAL8 NOT NULL,
  "log_error_type" varchar(10) NOT NULL DEFAULT '0',
  "log_error_name" varchar(255) NOT NULL DEFAULT '',
  "log_error_line" varchar(255) NOT NULL DEFAULT '0',
  "log_error_time" numeric(20,0) NOT NULL DEFAULT 0,
  "log_error_info" text NOT NULL DEFAULT '',
  "log_error_date" date NOT NULL DEFAULT CURRENT_DATE,
  "log_time" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_log_error"."log_error_id" IS '日志编号';
COMMENT ON COLUMN "sys_log_error"."log_error_type" IS '日志类型';
COMMENT ON COLUMN "sys_log_error"."log_error_name" IS '日志名称';
COMMENT ON COLUMN "sys_log_error"."log_error_line" IS '日志文件';
COMMENT ON COLUMN "sys_log_error"."log_error_time" IS '日志时间';
COMMENT ON COLUMN "sys_log_error"."log_error_info" IS '日志内容';
COMMENT ON COLUMN "sys_log_error"."log_error_date" IS '日志日期';
COMMENT ON COLUMN "sys_log_error"."log_time" IS '日志时间';
COMMENT ON TABLE "sys_log_error" IS '系统错误日志表';

-- ----------------------------
-- Table structure for sys_market_category
-- ----------------------------
DROP TABLE IF EXISTS "sys_market_category";
CREATE TABLE "sys_market_category" (
  "market_category_id" SERIAL8 NOT NULL,
  "category_parent_id" int4 NOT NULL DEFAULT 0,
  "category_name" varchar(50) NOT NULL DEFAULT '',
  "category_image" varchar(255) NOT NULL DEFAULT '',
  "category_order" int2 NOT NULL DEFAULT 50,
  "category_level" int2 NOT NULL DEFAULT 1,
  "category_is_leaf" int2 NOT NULL DEFAULT 0,
  "category_is_enable" bool NOT NULL DEFAULT true,
  "market_latitude" varchar(20) NOT NULL DEFAULT '',
  "market_longitude" varchar(20) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_market_category"."market_category_id" IS '市场分类编号';
COMMENT ON COLUMN "sys_market_category"."category_parent_id" IS '市场分类父编号';
COMMENT ON COLUMN "sys_market_category"."category_name" IS '市场分类名称';
COMMENT ON COLUMN "sys_market_category"."category_image" IS '分类图片:客户群不同';
COMMENT ON COLUMN "sys_market_category"."category_order" IS '排序';
COMMENT ON COLUMN "sys_market_category"."category_level" IS '车型分类等级';
COMMENT ON COLUMN "sys_market_category"."category_is_leaf" IS '是否叶节点';
COMMENT ON COLUMN "sys_market_category"."category_is_enable" IS '是否启用(BOOL):0-不显示;1-显示';
COMMENT ON COLUMN "sys_market_category"."market_latitude" IS '纬度';
COMMENT ON COLUMN "sys_market_category"."market_longitude" IS '经度';
COMMENT ON TABLE "sys_market_category" IS '市场分类表';

-- ----------------------------
-- Table structure for sys_material_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_material_base";
CREATE TABLE "sys_material_base" (
  "material_id" SERIAL8 NOT NULL,
  "material_number" char(32) NOT NULL DEFAULT '',
  "gallery_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "material_url" varchar(255) NOT NULL DEFAULT '',
  "material_source" varchar(255) NOT NULL DEFAULT '',
  "material_sort" int4 NOT NULL DEFAULT 0,
  "material_path" varchar(255) NOT NULL DEFAULT '',
  "material_type" varchar(255) NOT NULL DEFAULT 'image',
  "material_image_h" int8 NOT NULL DEFAULT 0,
  "material_image_w" int8 NOT NULL DEFAULT 0,
  "material_size" numeric(20,0) NOT NULL DEFAULT 0,
  "material_mime_type" varchar(100) NOT NULL DEFAULT '',
  "material_alt" varchar(255) NOT NULL DEFAULT '',
  "material_name" varchar(255) NOT NULL DEFAULT '',
  "material_desc" varchar(255) NOT NULL DEFAULT '',
  "material_duration" varchar(100) NOT NULL DEFAULT '',
  "material_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "sys_material_base"."material_id" IS '素材编号';
COMMENT ON COLUMN "sys_material_base"."material_number" IS '附件md5';
COMMENT ON COLUMN "sys_material_base"."gallery_id" IS '分类编号';
COMMENT ON COLUMN "sys_material_base"."store_id" IS '店铺编号';
COMMENT ON COLUMN "sys_material_base"."user_id" IS '用户编号';
COMMENT ON COLUMN "sys_material_base"."subsite_id" IS '所属分站:0-总站';
COMMENT ON COLUMN "sys_material_base"."material_url" IS '文件URL';
COMMENT ON COLUMN "sys_material_base"."material_source" IS '素材来源';
COMMENT ON COLUMN "sys_material_base"."material_sort" IS '素材排序';
COMMENT ON COLUMN "sys_material_base"."material_path" IS '素材path:本地存储';
COMMENT ON COLUMN "sys_material_base"."material_type" IS '素材类型';
COMMENT ON COLUMN "sys_material_base"."material_image_h" IS '素材高度';
COMMENT ON COLUMN "sys_material_base"."material_image_w" IS '素材宽度';
COMMENT ON COLUMN "sys_material_base"."material_size" IS '素材大小';
COMMENT ON COLUMN "sys_material_base"."material_mime_type" IS '素材类型';
COMMENT ON COLUMN "sys_material_base"."material_alt" IS '素材alt';
COMMENT ON COLUMN "sys_material_base"."material_name" IS '素材标题';
COMMENT ON COLUMN "sys_material_base"."material_desc" IS '素材描述';
COMMENT ON COLUMN "sys_material_base"."material_duration" IS '素材时长:（音频/视频）';
COMMENT ON COLUMN "sys_material_base"."material_time" IS '素材日期';
COMMENT ON TABLE "sys_material_base" IS '素材表';

-- ----------------------------
-- Records of sys_material_base
-- ----------------------------
BEGIN;
INSERT INTO "sys_material_base" ("material_id", "material_number", "gallery_id", "store_id", "user_id", "subsite_id", "material_url", "material_source", "material_sort", "material_path", "material_type", "material_image_h", "material_image_w", "material_size", "material_mime_type", "material_alt", "material_name", "material_desc", "material_duration", "material_time") VALUES (2, '                                ', 1001, 0, 0, 0, 'https://yinglianai.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230829/0c2b7826ae2943eca247bc53a4645648.png', '', 0, './resource/public/uploads/videos/10001/20240704/d2gh5qszl1x8ovpcmo.png', 'image', 0, 0, 20637, 'image/png', '资源 2@2x.png', '资源 2@2x.png', '', '', '2024-07-04 12:37:15');
COMMIT;

-- ----------------------------
-- Table structure for sys_material_gallery
-- ----------------------------
DROP TABLE IF EXISTS "sys_material_gallery" CASCADE;
DROP SEQUENCE IF EXISTS sys_material_gallery_gallery_id_seq;
CREATE SEQUENCE sys_material_gallery_gallery_id_seq START WITH 1002 INCREMENT BY 1;
CREATE TABLE "sys_material_gallery" (
  "gallery_id" SERIAL8 NOT NULL,
  "gallery_name" varchar(100) NOT NULL DEFAULT '',
  "gallery_desc" varchar(255) NOT NULL DEFAULT '',
  "gallery_num" int4 NOT NULL DEFAULT 0,
  "gallery_is_default" int2 NOT NULL DEFAULT 0,
  "gallery_sort" int4 NOT NULL DEFAULT 0,
  "gallery_type" varchar(255) NOT NULL DEFAULT 'image',
  "gallery_cover" varchar(255) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_material_gallery"."gallery_id" IS '分类编号';
COMMENT ON COLUMN "sys_material_gallery"."gallery_name" IS '分类名称';
COMMENT ON COLUMN "sys_material_gallery"."gallery_desc" IS '分类描述';
COMMENT ON COLUMN "sys_material_gallery"."gallery_num" IS '素材数量';
COMMENT ON COLUMN "sys_material_gallery"."gallery_is_default" IS '是否默认(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_material_gallery"."gallery_sort" IS '分类排序';
COMMENT ON COLUMN "sys_material_gallery"."gallery_type" IS '分类类型';
COMMENT ON COLUMN "sys_material_gallery"."gallery_cover" IS '分类封面';
COMMENT ON COLUMN "sys_material_gallery"."store_id" IS '所属店铺';
COMMENT ON COLUMN "sys_material_gallery"."subsite_id" IS '所属分站:0-总站';
COMMENT ON COLUMN "sys_material_gallery"."version" IS '版本';
COMMENT ON TABLE "sys_material_gallery" IS '素材分类表';

-- ----------------------------
-- Records of sys_material_gallery
-- ----------------------------
BEGIN;
INSERT INTO "sys_material_gallery" ("gallery_id", "gallery_name", "gallery_desc", "gallery_num", "gallery_is_default", "gallery_sort", "gallery_type", "gallery_cover", "store_id", "subsite_id", "version") VALUES (1001, '系统使用', '', 0, 0, 10, 'image', '', 0, 0, 0);
COMMIT;

-- ----------------------------
-- Table structure for sys_message_template
-- ----------------------------
DROP TABLE IF EXISTS "sys_message_template";
CREATE TABLE "sys_message_template" (
  "message_id" varchar(100) NOT NULL DEFAULT '',
  "message_code" varchar(100) NOT NULL DEFAULT '',
  "message_name" varchar(100) NOT NULL DEFAULT '',
  "message_email_title" varchar(100) NOT NULL DEFAULT '',
  "message_email_content" varchar(1024) NOT NULL DEFAULT '',
  "message_content" varchar(255) NOT NULL DEFAULT '',
  "message_sms" varchar(255) NOT NULL DEFAULT '',
  "message_app" varchar(255) NOT NULL DEFAULT '',
  "message_type" int4 NOT NULL DEFAULT 1,
  "message_enable" bool NOT NULL DEFAULT true,
  "message_sms_enable" bool NOT NULL DEFAULT false,
  "message_email_enable" bool NOT NULL DEFAULT false,
  "message_wechat_enable" bool NOT NULL DEFAULT false,
  "message_xcx_enable" bool NOT NULL DEFAULT false,
  "message_app_enable" bool NOT NULL DEFAULT false,
  "message_sms_force" bool NOT NULL DEFAULT false,
  "message_email_force" bool NOT NULL DEFAULT false,
  "message_app_force" bool NOT NULL DEFAULT false,
  "message_force" bool NOT NULL DEFAULT false,
  "message_category" int4 NOT NULL DEFAULT 0,
  "message_order" int4 NOT NULL DEFAULT 50,
  "message_tpl_id" varchar(50) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_message_template"."message_id" IS '模板编号';
COMMENT ON COLUMN "sys_message_template"."message_code" IS '模板编码';
COMMENT ON COLUMN "sys_message_template"."message_name" IS '模板名称';
COMMENT ON COLUMN "sys_message_template"."message_email_title" IS '邮件标题';
COMMENT ON COLUMN "sys_message_template"."message_email_content" IS '邮件内容';
COMMENT ON COLUMN "sys_message_template"."message_content" IS '站内消息';
COMMENT ON COLUMN "sys_message_template"."message_sms" IS '短信内容';
COMMENT ON COLUMN "sys_message_template"."message_app" IS 'APP内容';
COMMENT ON COLUMN "sys_message_template"."message_type" IS '消息类型(ENUM):1-用户;2-商家;3-平台;';
COMMENT ON COLUMN "sys_message_template"."message_enable" IS '站内通知(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_message_template"."message_sms_enable" IS '短息通知(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_message_template"."message_email_enable" IS '邮件通知(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_message_template"."message_wechat_enable" IS '微信通知(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_message_template"."message_xcx_enable" IS '小程序通知(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_message_template"."message_app_enable" IS 'APP推送(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_message_template"."message_sms_force" IS '手机短信(BOOL):0-不强制;1-强制';
COMMENT ON COLUMN "sys_message_template"."message_email_force" IS '邮件(BOOL):0-不强制;1-强制';
COMMENT ON COLUMN "sys_message_template"."message_app_force" IS 'APP(BOOL):0-不强制;1-强制';
COMMENT ON COLUMN "sys_message_template"."message_force" IS '站内信(BOOL):0-不强制;1-强制';
COMMENT ON COLUMN "sys_message_template"."message_category" IS '消息分组(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息';
COMMENT ON COLUMN "sys_message_template"."message_order" IS '消息排序';
COMMENT ON COLUMN "sys_message_template"."message_tpl_id" IS '模板编号';
COMMENT ON TABLE "sys_message_template" IS '消息模板表';

-- ----------------------------
-- Table structure for sys_number_seq
-- ----------------------------
DROP TABLE IF EXISTS "sys_number_seq";
CREATE TABLE "sys_number_seq" (
  "prefix" varchar(20) NOT NULL DEFAULT '',
  "number" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_number_seq"."prefix" IS '前缀';
COMMENT ON COLUMN "sys_number_seq"."number" IS '增长值';
COMMENT ON TABLE "sys_number_seq" IS '编号管理表';

-- ----------------------------
-- Records of sys_number_seq
-- ----------------------------
BEGIN;
INSERT INTO "sys_number_seq" ("prefix", "number") VALUES ('product_id', 10002);
COMMIT;

-- ----------------------------
-- Table structure for sys_option_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_option_base";
CREATE TABLE "sys_option_base" (
  "option_id" SERIAL8 NOT NULL,
  "option_type" varchar(32) NOT NULL DEFAULT '',
  "option_name" varchar(32) NOT NULL DEFAULT '',
  "option_sort"int2 NOT NULL DEFAULT 50
)
;
COMMENT ON COLUMN "sys_option_base"."option_id" IS '选项编号';
COMMENT ON COLUMN "sys_option_base"."option_type" IS '选项类型';
COMMENT ON COLUMN "sys_option_base"."option_name" IS '选项名称';
COMMENT ON COLUMN "sys_option_base"."option_sort" IS '选项排序';
COMMENT ON TABLE "sys_option_base" IS '选项表';

-- ----------------------------
-- Table structure for sys_page_base
-- ----------------------------
DROP TABLE IF EXISTS "sys_page_base";
CREATE TABLE "sys_page_base" (
  "page_id" SERIAL8 NOT NULL,
  "page_name" varchar(20) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "page_buildin" bool NOT NULL DEFAULT false,
  "page_type" int4 NOT NULL DEFAULT 1,
  "page_tpl" int8 NOT NULL DEFAULT 0,
  "app_id" int8 NOT NULL DEFAULT 0,
  "page_code" text NOT NULL DEFAULT '',
  "page_nav" text NOT NULL DEFAULT '',
  "page_config" varchar(1024) NOT NULL DEFAULT '',
  "page_share_title" varchar(255) NOT NULL DEFAULT '',
  "page_share_image" varchar(255) NOT NULL DEFAULT '',
  "page_qrcode" varchar(255) NOT NULL DEFAULT '',
  "page_index" bool NOT NULL DEFAULT false,
  "page_gb" bool NOT NULL DEFAULT false,
  "page_activity" bool NOT NULL DEFAULT false,
  "page_point" bool NOT NULL DEFAULT false,
  "page_gbs" bool NOT NULL DEFAULT false,
  "page_package" bool NOT NULL DEFAULT false,
  "page_pfgb" bool NOT NULL DEFAULT false,
  "page_sns" bool NOT NULL DEFAULT false,
  "page_article" bool NOT NULL DEFAULT false,
  "page_zerobuy" bool NOT NULL DEFAULT false,
  "page_higharea" bool NOT NULL DEFAULT false,
  "page_taday" bool NOT NULL DEFAULT false,
  "page_everyday" bool NOT NULL DEFAULT false,
  "page_secondkill" bool NOT NULL DEFAULT false,
  "page_secondday" bool NOT NULL DEFAULT false,
  "page_rura" bool NOT NULL DEFAULT false,
  "page_likeyou" bool NOT NULL DEFAULT false,
  "page_exchange" bool NOT NULL DEFAULT false,
  "page_new" bool NOT NULL DEFAULT false,
  "page_newperson" bool NOT NULL DEFAULT false,
  "page_upgrade" bool NOT NULL DEFAULT false,
  "page_message" bool NOT NULL DEFAULT false,
  "page_release" bool NOT NULL DEFAULT true
)
;
COMMENT ON COLUMN "sys_page_base"."page_id" IS '页面编号';
COMMENT ON COLUMN "sys_page_base"."page_name" IS '页面名称';
COMMENT ON COLUMN "sys_page_base"."store_id" IS '所属店铺';
COMMENT ON COLUMN "sys_page_base"."user_id" IS '所属用户';
COMMENT ON COLUMN "sys_page_base"."subsite_id" IS '所属分站:0-总站';
COMMENT ON COLUMN "sys_page_base"."page_buildin" IS '是否内置(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_type" IS '类型(ENUM):1-WAP;2-PC;3-APP';
COMMENT ON COLUMN "sys_page_base"."page_tpl" IS '页面布局模板';
COMMENT ON COLUMN "sys_page_base"."app_id" IS '所属APP';
COMMENT ON COLUMN "sys_page_base"."page_code" IS '页面代码';
COMMENT ON COLUMN "sys_page_base"."page_nav" IS '导航数据';
COMMENT ON COLUMN "sys_page_base"."page_config" IS '页面配置';
COMMENT ON COLUMN "sys_page_base"."page_share_title" IS '分享标题';
COMMENT ON COLUMN "sys_page_base"."page_share_image" IS '分享图片';
COMMENT ON COLUMN "sys_page_base"."page_qrcode" IS '分享二维码';
COMMENT ON COLUMN "sys_page_base"."page_index" IS '是否首页(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_gb" IS '拼团首页(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_activity" IS '活动首页(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_point" IS '积分首页(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_gbs" IS '团购首页(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_package" IS '组合套餐(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_pfgb" IS '批发团购首页(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_sns" IS '社区(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_article" IS '资讯(BOOL):0-非首页;1-首页';
COMMENT ON COLUMN "sys_page_base"."page_zerobuy" IS '零元购区(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_higharea" IS '高额返区(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_taday" IS '今日爆款(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_everyday" IS '每日好店(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_secondkill" IS '整点秒杀(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_secondday" IS '天天秒淘(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_rura" IS '设置土特产(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_likeyou" IS '用户页banner(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_exchange" IS '兑换专区(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_new" IS '新品首发(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_newperson" IS '新人优惠(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_upgrade" IS '升级VIP(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_message" IS '信息发布(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_page_base"."page_release" IS '是否发布(BOOL):0-否;1-是';
COMMENT ON TABLE "sys_page_base" IS '页面表';

-- ----------------------------
-- Records of sys_page_base
-- ----------------------------
BEGIN;
INSERT INTO "sys_page_base" ("page_id", "page_name", "store_id", "user_id", "subsite_id", "page_buildin", "page_type", "page_tpl", "app_id", "page_code", "page_nav", "page_config", "page_share_title", "page_share_image", "page_qrcode", "page_index", "page_gb", "page_activity", "page_point", "page_gbs", "page_package", "page_pfgb", "page_sns", "page_article", "page_zerobuy", "page_higharea", "page_taday", "page_everyday", "page_secondkill", "page_secondday", "page_rura", "page_likeyou", "page_exchange", "page_new", "page_newperson", "page_upgrade", "page_message", "page_release") VALUES (1638151353229, 'pc商城首页_2021', 0, 0, 0, 'f', 2, 0, 0, '', '', '', '', '', '', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f'), (1695182055303, '审核专题', 0, 0, 0, 'f', 3, 0, 0, '[{"id":1700550641146,"eltmType":"3","bgColor":"#0185b2","paddingTop":"0","paddingRight":"0","paddingBottom":"0","paddingLeft":"0","borderTopLeftRadius":"0","borderTopRightRadius":"0","borderBottomLeftRadius":"0","borderBottomRightRadius":"0","eltm3":{"showNbg":1,"align":"1","padding":0,"width":"375","height":"181","borderRadius":"0","progress":true,"color":"#ffffff","activeColor":"#000000","autoplay":true,"data":[{"id":1700557994137,"did":3,"ids":"","name":"CHANEL香奈儿柔和净肤洁面乳150ml","ItemSalePrice":490,"path":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20220224/1645670522349034.jpg","pathBg":"","flexNum":0,"ProductTips":"新品上市","selectType":1,"UserLimit":0,"OrderCount":0},{"id":1700557995524,"did":10,"ids":"","name":"Apple/苹果 13 英寸 Macbook Air Apple M1芯片","ItemSalePrice":7199,"path":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/10472/image/20210901/1630492845720352.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0}]}},{"id":1700559260453,"eltmType":"7","bgColor":"#ffffff","paddingTop":0,"paddingRight":0,"paddingBottom":0,"paddingLeft":0,"borderTopLeftRadius":0,"borderTopRightRadius":0,"borderBottomLeftRadius":0,"borderBottomRightRadius":0,"eltm7":{"column":"5","bgColor":"#fff","paddingTop":20,"paddingRight":10,"paddingBottom":20,"paddingLeft":10,"border":false,"data":[{"id":1700559266664,"did":16,"ids":"","name":"美妆护肤","ItemSalePrice":0,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/guest/image/plantform/20231121/cf1f3c86c4754381b27f87dbcfc7a96a.png","pathBg":"","flexNum":0,"selectType":"4","AppUrl":"/pagesub/product/list?category_id=1269&cname=护肤","UserLimit":0,"OrderCount":0},{"id":1700559274341,"did":13,"ids":"","name":"拼团活动","ItemSalePrice":0,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/guest/image/plantform/20231121/343dd2df544d44ab8e24cc9a5ac45bb9.gif","pathBg":"","flexNum":0,"selectType":"4","AppUrl":"/activity/fightgroup/list","UserLimit":0,"OrderCount":0},{"id":1700559275370,"did":36,"ids":"","name":"限时折扣","ItemSalePrice":0,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/guest/image/plantform/20231121/eadcff5b6010401e9a1595e673fa676c.gif","pathBg":"","flexNum":0,"selectType":"4","AppUrl":"/pagesub/product/list?activity_type_id=1103&cname=限时折扣","UserLimit":0,"OrderCount":0},{"id":1700559276092,"did":34,"ids":"","name":"积分商城","ItemSalePrice":0,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/guest/image/plantform/20231121/0cdf60770c854aa6aa4a45d6f859e240.gif","pathBg":"","flexNum":0,"selectType":"4","AppUrl":"/integral/integral/integral","UserLimit":0,"OrderCount":0},{"id":1700559276870,"did":9,"ids":"","name":"领券中心","ItemSalePrice":0,"path":"https://static.yinglianai.com/xcxfile/appicon/icon9.png","pathBg":"","flexNum":0,"selectType":"4","AppUrl":"/activity/coupon/list","UserLimit":0,"OrderCount":0}]}},{"id":1695182067667,"eltmType":"4","bgColor":"#ffffff","paddingTop":0,"paddingRight":0,"paddingBottom":0,"paddingLeft":0,"borderTopLeftRadius":0,"borderTopRightRadius":0,"borderBottomLeftRadius":0,"borderBottomRightRadius":0,"eltm4":{"shadow":true,"btnType":0,"listTyle":"2","isPrice":true,"isProductTips":true,"btnColor":"#DB384C","btnText":"购买","priceColor":"#DB384C","btnFontColor":"#fff","data":[{"id":1695182072183,"did":95,"ids":"","name":"Calvin Klein卡文克莱男士皮革钱包","ItemSalePrice":300,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230918/1a68f6a7b39847f58b1c322ee7453e84.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0},{"id":1695182077798,"did":94,"ids":"","name":"OCCA大容量纯PC拉杆行李箱 托运箱","ItemSalePrice":800,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230918/08ab31c8993e404897266b1373db6414.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0},{"id":1695182082694,"did":91,"ids":"","name":"飞利浦27英寸IPS显示器家用办公屏","ItemSalePrice":659,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230918/32182910e2c4487e9a3c3a0203ce16ce.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0},{"id":1695182087175,"did":88,"ids":"","name":"林氏木业床头收纳柜原木白色四抽","ItemSalePrice":139,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230918/05d75c8e523d439aa06dec8136b620e7.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0},{"id":1695182094398,"did":86,"ids":"","name":"琥珀原木收纳柜桌面收纳","ItemSalePrice":49,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230918/5fde11d72222445f856c93b5daa83eb8.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0},{"id":1695182101639,"did":83,"ids":"","name":"秋季新款圆头拼接玛丽珍单鞋","ItemSalePrice":369,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230915/203bf87519fd4700a419ec659331613c.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0},{"id":1695182109752,"did":68,"ids":"","name":"HLA/海澜之家条纹长袖衬衫","ItemSalePrice":268,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230915/e44d40c5a12b4a06840c58c1995e17f4.jpg","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0},{"id":1695182122183,"did":62,"ids":"","name":"美的一级能效3匹冷暖变频客厅家用壁挂式空调","ItemSalePrice":5999,"path":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/image/media/plantform/20230915/09d2ec59268c4139bdd6a79030da571b.png","pathBg":"","flexNum":0,"selectType":1,"UserLimit":0,"OrderCount":0}]}},{"id":1695182180323,"eltmType":"5","bgColor":"","paddingTop":0,"paddingRight":0,"paddingBottom":0,"paddingLeft":0,"borderTopLeftRadius":0,"borderTopRightRadius":0,"borderBottomLeftRadius":0,"borderBottomRightRadius":0,"eltm5":{"height":20}}]', '{"window":{"navigationBarBackgroundColor":"#ffffff","navigationBarTextStyle":"black","navigationBarTitleText":"","backgroundColor":"#f8f8f8","backgroundTextStyle":"dark"},"tabBar":{"color":"#999999","selectedColor":"#DB384C","backgroundColor":"#ffffff","borderStyle":"white","position":"bottom","list":[{"pagePath":"pages/index/index","iconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/aa07e66f-d4fb-4a2b-bc4c-67ed9aace69b.png","selectedIconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/2840118f-dd01-471a-a749-d910905cefc3.png","text":"首页"},{"pagePath":"pages/category/category","iconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/16ff7864-3513-4ff8-bf12-a9a9808d39e5.png","selectedIconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/cdb5e3df-9d40-42ef-a46a-686dac547fd8.png","text":"分类"},{"pagePath":"pages/cart/cart","iconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/63d2f0b9-7059-4b06-b170-d3b93a749f99.png","selectedIconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/ea018028-20c0-4f1d-a914-3bfc55c8f13f.png","text":"购物车"},{"pagePath":"pages/UserCenter/UserCenter","iconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/50737e26-52e6-4c10-858a-ae2c025c2ebc.png","selectedIconPath":"https://static.yinglianai.com/xcxfile/img003/2017082515/462eb69a-b3ec-446c-9997-c9f1e3212bcb.png","text":"我的"}]}}', '{"BackgroundObj":{"type":"1","bgColor":"#ffffff","pathColor":"#f8f8f8","path":""}}', '', '', '', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f');
COMMIT;

-- ----------------------------
-- Table structure for sys_page_category_nav
-- ----------------------------
DROP TABLE IF EXISTS "sys_page_category_nav";
CREATE TABLE "sys_page_category_nav" (
  "category_nav_id" SERIAL8 NOT NULL,
  "category_nav_name" varchar(50) NOT NULL DEFAULT '',
  "category_nav_image" varchar(255) NOT NULL DEFAULT '',
  "category_ids" varchar(5120) NOT NULL DEFAULT '',
  "item_ids" varchar(5120) NOT NULL DEFAULT '',
  "brand_ids" varchar(2048) NOT NULL DEFAULT '',
  "category_nav_adv" varchar(2048) NOT NULL DEFAULT '[]',
  "category_nav_type" int2 NOT NULL DEFAULT 1,
  "category_nav_order" int2 NOT NULL DEFAULT 50,
  "category_nav_enable" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "sys_page_category_nav"."category_nav_id" IS '编号';
COMMENT ON COLUMN "sys_page_category_nav"."category_nav_name" IS '分类名称';
COMMENT ON COLUMN "sys_page_category_nav"."category_nav_image" IS '分类图片';
COMMENT ON COLUMN "sys_page_category_nav"."category_ids" IS '推荐分类(DOT)';
COMMENT ON COLUMN "sys_page_category_nav"."item_ids" IS '推荐商品(DOT)';
COMMENT ON COLUMN "sys_page_category_nav"."brand_ids" IS '推荐品牌(DOT)';
COMMENT ON COLUMN "sys_page_category_nav"."category_nav_adv" IS '广告数据(JSON)';
COMMENT ON COLUMN "sys_page_category_nav"."category_nav_type" IS '模板分类(ENUM):1-分类模板1;2-商品模板';
COMMENT ON COLUMN "sys_page_category_nav"."category_nav_order" IS '排序';
COMMENT ON COLUMN "sys_page_category_nav"."category_nav_enable" IS '是否启用(BOOL):0-不显示;1-显示';
COMMENT ON TABLE "sys_page_category_nav" IS 'PC分类导航表';

-- ----------------------------
-- Table structure for sys_page_mobile_nav
-- ----------------------------
DROP TABLE IF EXISTS "sys_page_mobile_nav";
CREATE TABLE "sys_page_mobile_nav" (
  "category_id" SERIAL8 NOT NULL,
  "category_name" varchar(50) NOT NULL DEFAULT '',
  "category_alias" varchar(50) NOT NULL DEFAULT '',
  "category_image" varchar(255) NOT NULL DEFAULT '',
  "page_id" int8 NOT NULL DEFAULT 1,
  "category_order" int2 NOT NULL DEFAULT 50,
  "subsite_id" varchar(20) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_page_mobile_nav"."category_id" IS '商品类别编号-一级分类使用';
COMMENT ON COLUMN "sys_page_mobile_nav"."category_name" IS '分类名称';
COMMENT ON COLUMN "sys_page_mobile_nav"."category_alias" IS '分类别名';
COMMENT ON COLUMN "sys_page_mobile_nav"."category_image" IS '分类图片';
COMMENT ON COLUMN "sys_page_mobile_nav"."page_id" IS '页面编号';
COMMENT ON COLUMN "sys_page_mobile_nav"."category_order" IS '排序';
COMMENT ON COLUMN "sys_page_mobile_nav"."subsite_id" IS '分站id';
COMMENT ON TABLE "sys_page_mobile_nav" IS '移动端首页分类使用';

-- ----------------------------
-- Table structure for sys_page_module
-- ----------------------------
DROP TABLE IF EXISTS "sys_page_module";
CREATE TABLE "sys_page_module" (
  "pm_id" SERIAL8 NOT NULL,
  "pm_name" varchar(20) NOT NULL DEFAULT '',
  "page_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "pm_color" varchar(20) NOT NULL DEFAULT '',
  "pm_type" varchar(10) NOT NULL DEFAULT '',
  "module_id" varchar(10) NOT NULL DEFAULT '0',
  "pm_utime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "pm_order" int4 NOT NULL DEFAULT 1,
  "pm_enable" int2 NOT NULL DEFAULT 1,
  "pm_html" varchar(10000) NOT NULL DEFAULT '',
  "pm_json" text NOT NULL DEFAULT '',
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "pm_position" varchar(255) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_page_module"."pm_name" IS '模块名称';
COMMENT ON COLUMN "sys_page_module"."user_id" IS '所属用户';
COMMENT ON COLUMN "sys_page_module"."pm_color" IS '颜色';
COMMENT ON COLUMN "sys_page_module"."pm_type" IS '所在页面';
COMMENT ON COLUMN "sys_page_module"."module_id" IS '模版';
COMMENT ON COLUMN "sys_page_module"."pm_utime" IS '更新时间';
COMMENT ON COLUMN "sys_page_module"."pm_order" IS '排序';
COMMENT ON COLUMN "sys_page_module"."pm_enable" IS '是否显示';
COMMENT ON COLUMN "sys_page_module"."pm_html" IS '模块html代码';
COMMENT ON COLUMN "sys_page_module"."pm_json" IS '模块JSON代码(JSON)';
COMMENT ON COLUMN "sys_page_module"."subsite_id" IS '所属分站Id:0-总站';
COMMENT ON COLUMN "sys_page_module"."pm_position" IS 'column_left:content_top';
COMMENT ON TABLE "sys_page_module" IS '页面模块表';

-- ----------------------------
-- Records of sys_page_module
-- ----------------------------
BEGIN;
INSERT INTO "sys_page_module" ("pm_id", "pm_name", "page_id", "user_id", "pm_color", "pm_type", "module_id", "pm_utime", "pm_order", "pm_enable", "pm_html", "pm_json", "subsite_id", "pm_position") VALUES (650, '', 1638151353229, 11791, '', '', '1104', '2024-01-01 00:00:00', 1, 1, '', '{"banner_nav1":{"name":"<h2>品牌闪购</h2>麦吉丽<span>·</span>得宝<span>·</span>美赞臣<span>·</span>美的"},"banner_nav2":{"name":"<b class=''hot_pic''></b><h2>频道广场</h2>拍拍二手·</span>女装馆"},"banner_nav3":{"name":"<b class=''zhuan_pic''></b><h2>精选热点</h2>电子产品<span>.</span>护肤产品<span>·</span>潮流家电<span></span><span></span>"},"nb1_1":{"url":"/product/lists?category_id=1086","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640781363297770.png","imgSize":"290x260"},"nb1_2":{"url":"/product/lists?category_id=1283","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211228/1640678149692703.png","imgSize":"290x170"},"nb1_3":{"url":"/product/lists?category_id=1007","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640781149517607.png","imgSize":"400x363"},"nb1_4":{"url":"/product/detail?item_id=115","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640785766619118.png","imgSize":"120x47"},"nb1_5":{"name":"美的智能家电狂欢购","desc":"至高24期免息"},"nb1_6":{"url":"/product/lists?category_id=1006","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211228/1640679511494281.png","imgSize":"290x260"},"nb1_7":{"url":"/product/lists?category_id=1008","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640871056897252.png","imgSize":"290x170"},"nb1_8":{"url":"/product/lists?category_id=1002","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640832506559289.png","imgSize":"190x400"},"nb2_1":{"url":"/product/lists?category_id=2127","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211228/1640682052177249.png","imgSize":"294x320"},"nb2_2":{"url":"/product/lists?category_id=2042","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211228/1640682057255539.png","imgSize":"294x320"},"nb2_3":{"url":"/product/lists?category_id=1007","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211228/1640682615844097.png","imgSize":"294x320"},"nb2_4":{"url":"/product/lists?category_id=1292","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211228/1640682388708882.png","imgSize":"294x320"},"nb3_1":{"url":"/product/detail?item_id=50","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640749559922238.png","imgSize":"326x215"},"nb3_2":{"url":"/product/detail?item_id=46","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640749565442063.png","imgSize":"326x215"},"nb3_3":{"url":"/product/detail?item_id=40","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640749571131763.png","imgSize":"326x215"},"nb3_4":{"url":"/product/detail?item_id=48","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640749576241625.png","imgSize":"326x215"},"nb3_5":{"url":"/product/detail?item_id=40","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640749583174322.png","imgSize":"326x215"},"nb3_6":{"url":"/product/detail?item_id=40","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640749590301558.png","imgSize":"326x215"},"nb3_7":{"url":"/product/lists?category_id=2127","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211229/1640772734398197.png","imgSize":"190x480"},"module_id":"1104","pm_id":650,"pm_enable":true}', 0, ''), (659, '', 1638151353229, 11791, '', '', '1101', '2024-01-01 00:00:00', 4, 1, '', '{"banner1":{"url":"/product/lists?category_id=1008","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640850680691258.png","name":"横幅名称","imgSize":"1200x120"},"module_id":"1101","pm_id":659,"pm_enable":true}', 0, ''), (661, '', 1638151353229, 11791, '', '', '1011', '2023-07-17 17:09:32', 5, 1, '', '{"pm_id":661,"banner4":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640865739845411.png","url":"/product/detail?item_id=3","name":"资生堂SKII","desc":"平衡水油柔嫩肌肤"},"img_items2":[{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640952826330503.png","url":"https://demo.modulithshop.cn/product/lists?category_id=1008"},{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955545462234.png","url":"/product/lists?category_id=1008"}],"img_items3":[{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640951596530870.png","url":"https://demo.modulithshop.cn/product/detail?item_id=30"},{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640951601717331.png","url":"/product/detail?item_id=30"}],"img_items1":[{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20220105/1641365252810834.png","url":"https://demo.modulithshop.cn/product/lists?category_id=1008"},{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640872306536720.png","url":"/product/lists?category_id=1008"}],"banner2":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640865722962833.png","url":"/product/detail?item_id=99","name":"Olay/玉兰油","desc":"淡斑小白瓶美白精华液"},"banner3":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640865674139598.png","url":"/product/detail?item_id=179","name":"怡丽丝尔水乳","desc":"抗初老维持肌肤弹力"},"setting":{"classSelect":"floor1,floor2,floor3,floor4,floor5,floor6,floor7,floor8,floor9","tabs":{"productItemLimit":"6"},"showFloorName":"0","className":"floor2"},"banner1":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640865705881676.png","url":"/product/detail?item_id=99","name":"美妆护肤","desc":"抗氧化面部保湿精油"},"pm_enable":true,"module_id":"1011","links":[{"link":"/product/lists?category_id=1008","name":"卡姿兰"},{"link":"/product/lists?category_id=1008","name":"范思哲"},{"link":"/product/lists?category_id=1008","name":"百雀羚"},{"link":"/product/lists?category_id=1008","name":"自然堂"},{"link":"/product/lists?category_id=1008","name":"珀莱雅"},{"link":"/product/lists?category_id=1008","name":"薇诺娜"}],"floor":{"imgSize":"38x38","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211230/1640870274370510.png","url":"https://demo.modulithshop.cn/product/lists?category_id=1008","name":"美妆护肤"}}', 0, ''), (664, '', 1638151353229, 11791, '', '', '1101', '2024-01-01 00:00:00', 2, 1, '', '{"banner1":{"url":"","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640938551514028.png","name":"横幅名称","imgSize":"1200x120"},"module_id":"1101","pm_id":664,"pm_enable":true}', 0, ''), (665, '', 1638151353229, 11791, '', '', '1011', '2023-07-17 17:33:03', 3, 1, '', '{"pm_id":665,"banner4":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640945165889342.png","url":"/product/lists?category_id=1007","name":"韩国大宇加湿器","desc":"纯净型无雾 贴近自然"},"img_items2":[{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955627165765.png","url":"https://demo.modulithshop.cn/product/lists?category_id=1007"},{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955788289443.png","url":"https://demo.modulithshop.cn/product/lists?category_id=1007"}],"img_items3":[{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640949771391089.png","url":"https://demo.modulithshop.cn/product/lists?category_id=1007"},{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640949777657827.png","url":"/product/lists?category_id=1007"}],"img_items1":[{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640952514200860.png","url":"https://demo.modulithshop.cn/product/lists?category_id=1007"},{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640952525631973.png","url":"//test.suteshop.com/Product/detail/item_id/1025"}],"banner2":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640944630850143.png","url":"/product/lists?category_id=1007","name":"美的除螨仪","desc":"旋风气旋 深层除螨"},"banner3":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640944620946159.png","url":"/product/lists?category_id=1007","name":"CTT烘干机","desc":"双向翻转 全自动干衣"},"setting":{"classSelect":"floor1,floor2,floor3,floor4,floor5,floor6,floor7,floor8,floor9","tabs":{"productItemLimit":"6"},"showFloorName":"1","className":"floor7"},"banner1":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640944641312197.png","url":"/product/lists?category_id=1007","name":"科沃斯集尘王扫","desc":"12期免息分期 送天猫精灵"},"pm_enable":true,"module_id":"1011","links":[{"link":"/product/lists?category_id=1007","name":"美的"},{"link":"/product/lists?category_id=1007","name":"九阳"},{"link":"/product/lists?category_id=1007","name":"飞利浦"},{"link":"/product/lists?category_id=1007","name":"苏泊尔"},{"link":"/product/lists?category_id=1007","name":"荣事达"},{"link":"/product/lists?category_id=1007","name":"科沃斯"}],"floor":{"imgSize":"38x38","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640938873534470.png","url":"/product/lists?category_id=1007","name":"家用电器"}}', 0, ''), (666, '', 1638151353229, 11791, '', '', '1101', '2024-01-01 00:00:00', 8, 1, '', '{"banner1":{"url":"","picimg":"https:\/\/yinglianai.oss-accelerate.aliyuncs.com\/media\/user\/11791\/image\/20211231\/1640953314620031.png","name":"横幅名称","imgSize":"1200x120"},"module_id":"1101","pm_id":"666","pm_enable":"1"}', 0, ''), (667, '', 1638151353229, 11791, '', '', '1011', '2023-07-17 17:15:02', 9, 1, '', '{"pm_id":667,"banner4":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640954214169691.png","url":"/product/detail?item_id=90","name":"新生儿衣服","desc":"纯棉三角爬 可开档"},"img_items2":[{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955023644977.png","url":"https://demo.modulithshop.cn/product/detail?item_id=105"},{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955013708512.png","url":"https://demo.modulithshop.cn/product/detail?item_id=105"}],"img_items3":[{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955136654995.png","url":"https://demo.modulithshop.cn/product/detail?item_id=90"},{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955124149121.png","url":"/product/detail?item_id=90"}],"img_items1":[{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20220105/1641354911583188.png","url":"https://test.suteshop.com/i/9304"},{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955265173363.png","url":"/product/detail?item_id=89"}],"banner2":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640954208670368.png","url":"/product/detail?item_id=102","name":"新生儿摇椅","desc":"沉浸式哄睡体验"},"banner3":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640954198702737.png","url":"/product/detail?item_id=90","name":"新生儿衣服","desc":"婴幼儿A类标准"},"setting":{"classSelect":"floor1,floor2,floor3,floor4,floor5,floor6,floor7,floor8,floor9","tabs":{"productItemLimit":"6"},"showFloorName":"1","className":"floor9"},"banner1":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640954203349605.png","url":"/product/detail?item_id=56","name":"新生儿礼盒","desc":"创意梦幻手拎礼盒"},"pm_enable":true,"module_id":"1011","links":[{"link":"/product/lists?category_id=1002","name":"马克珍妮"},{"link":"/product/lists?category_id=1002","name":"戴维贝拉"},{"link":"/product/lists?category_id=1002","name":"小雅象"},{"link":"/product/lists?category_id=1002","name":"木木屋"},{"link":"/product/lists?category_id=1002","name":"布鲁可"},{"link":"/product/lists?category_id=1002","name":"艾惟诺"}],"floor":{"imgSize":"38x38","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640953076930470.png","url":"product/detail?item_id=90","name":"母婴玩具"}}', 0, ''), (668, '', 1638151353229, 11791, '', '', '1101', '2024-01-01 00:00:00', 6, 1, '', '{"banner1":{"url":"/product/lists?category_id=2133","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640955981889073.png","name":"横幅名称","imgSize":"1200x120"},"module_id":"1101","pm_id":668,"pm_enable":true}', 0, ''), (669, '', 1638151353229, 11791, '', '', '1011', '2023-07-17 17:12:37', 7, 1, '', '{"pm_id":669,"banner4":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959178470711.png","url":"/product/detail?item_id=387","name":"高钙全脂奶粉","desc":"含A2蛋白质"},"img_items2":[{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640960196387969.png","url":"https://demo.modulithshop.cn/product/detail?item_id=402"},{"imgSize":"400x430","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640960204976465.png","url":"/product/detail?item_id=297"}],"img_items3":[{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959565780376.png","url":"//test.suteshop.com/Product/detail/item_id/1025"},{"imgSize":"390x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959193389326.png","url":"/product/detail?item_id=382"}],"img_items1":[{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959578203525.png","url":"//test.suteshop.com/Product/detail/item_id/1025"},{"imgSize":"200x200","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959183486391.png","url":"https://test.suteshop.com/i/9599"}],"banner2":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959171874068.png","url":"/product/detail?item_id=402","name":"修正左旋肉碱","desc":"肥瘦身燃脂减脂非酵素"},"banner3":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959159510852.png","url":"/product/detail?item_id=416","name":"浓缩磷脂软胶囊 ","desc":"健康从血管开始"},"setting":{"classSelect":"floor1,floor2,floor3,floor4,floor5,floor6,floor7,floor8,floor9","tabs":{"productItemLimit":"6"},"showFloorName":"1","className":"floor5"},"banner1":{"imgSize":"190x210","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640959164698674.png","url":"/product/detail?item_id=323","name":"玛咖胶囊","desc":"原装进口有机黑玛卡粉"},"pm_enable":true,"module_id":"1011","links":[{"link":"/product/detail?item_id=323","name":"康恩贝"},{"link":"/product/detail?item_id=298","name":"同仁堂"},{"link":"/product/detail?item_id=341","name":"青源堂"},{"link":"/product/detail?item_id=387","name":"燕之坊"},{"link":"/product/detail?item_id=387","name":"东阿阿胶"},{"link":"/product/detail?item_id=447","name":"汤成倍健"}],"floor":{"imgSize":"38x38","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640957732151037.png","url":"https://demo.modulithshop.cn/product/lists?category_id=2133","name":"医药保健"}}', 0, ''), (671, '', 1638151353229, 11791, '', '', '1101', '2024-01-01 00:00:00', 10, 1, '', '{"banner1":{"url":"/product/lists","picimg":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/guest/image/plantform/20231107/7475eb913745480ea9a976d3c38c582d.jpg","name":"横幅名称","imgSize":"1200x120"},"module_id":"1101","pm_id":671,"pm_enable":true}', 0, ''), (672, '', 1638151353229, 11791, '', '', '1101', '2024-01-01 00:00:00', 13, 0, '', '{"banner1":{"url":"","picimg":"https://yinglianai.oss-accelerate.aliyuncs.com/media/user/11791/image/20211231/1640960385108620.png","name":"横幅名称","imgSize":"1200x120"},"module_id":"1101","pm_id":672,"pm_enable":false}', 0, ''), (801, '', 1638151353229, 0, '', '', '3001', '2023-07-17 17:56:21', 0, 1, '', '{"banner2":{"imgSize":"210x210","picimg":"//static.yinglianai.com/pagepreview/data/01_210x210.png","url":"//test.yinglianai.com/","name":"FURNITURE"},"setting":{"showMegamenus":0},"banner1":{"imgSize":"210x210","picimg":"//static.yinglianai.com/pagepreview/data/01_210x210.png","url":"//test.yinglianai.com/","name":"FURNITURE"},"items":[{"imgSize":"1920x453","picimg":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/guest/image/plantform/20231107/188cb569a8c047bca2c8562fcd91e251.jpg","url":"/product/lists?category_id=1001","bgColor":"#fff","name":"商品信息"},{"url":"","picimg":"https://kuteshop.oss-accelerate.aliyuncs.com/modulithshop/guest/image/plantform/20231107/c22e11693cad4226a02df98e2b6115e3.jpg","name":"","imgSize":"1920x453","bgColor":"#fff"}],"module_id":"3001","pm_id":801,"pm_enable":true}', 0, ''), (6675, '', 1638151353229, 0, '', '', '1103', '2023-07-24 18:18:25', 1, 0, '', '{"banner1":{"imgSize":"370x200","name":"横幅名称1","picimg":"//static.yinglianai.com/demodata/assets/data/option14/b1.jpg","url":"/product/detail?item_id=139"},"banner2":{"imgSize":"370x370","name":"横幅名称","picimg":"//static.yinglianai.com/demodata/assets/data/option14/b2.jpg","url":"/product/detail?item_id=143"},"banner3":{"imgSize":"370x360","name":"横幅名称","picimg":"//static.yinglianai.com/demodata/assets/data/option14/b3.jpg","url":"/product/detail?item_id=144"},"banner4":{"imgSize":"370x370","name":"横幅名称","picimg":"//static.yinglianai.com/demodata/assets/data/option14/b4.jpg","url":"/product/detail?item_id=92"},"banner5":{"imgSize":"370x200","name":"横幅名称","picimg":"//static.yinglianai.com/demodata/assets/data/option14/b5.jpg","url":"/product/detail?item_id=31"},"module_id":"1103","pm_enable":false,"pm_id":6675,"setting":{}}', 0, '');
COMMIT;

-- ----------------------------
-- Table structure for sys_page_pc_nav
-- ----------------------------
DROP TABLE IF EXISTS "sys_page_pc_nav";
CREATE TABLE "sys_page_pc_nav" (
  "nav_id" SERIAL8 NOT NULL,
  "nav_type" int2 NOT NULL DEFAULT 0,
  "nav_item_id" int8 NOT NULL DEFAULT 0,
  "nav_title" varchar(100) NOT NULL DEFAULT '',
  "nav_url" varchar(250) NOT NULL DEFAULT '',
  "nav_position" int2 NOT NULL DEFAULT 0,
  "nav_target_blank" bool NOT NULL DEFAULT false,
  "nav_image" varchar(255) NOT NULL DEFAULT '',
  "nav_dropdown_menu" varchar(15000) NOT NULL DEFAULT '',
  "nav_order" int2 NOT NULL DEFAULT 50,
  "nav_enable" bool NOT NULL DEFAULT true,
  "nav_buildin"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_page_pc_nav"."nav_id" IS '导航编号';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_type" IS '类别(ENUM):0-自定义导航;1-商品分类;2-文章导航;3-活动导航';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_item_id" IS '类别内容编号';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_title" IS '导航标题';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_url" IS '导航链接(HTML)';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_position" IS '导航位置(ENUM):0-头部;1-中部;2-底部';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_target_blank" IS '是否以新窗口打开(BOOL):1-是; 0-否';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_image" IS '导航图片';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_dropdown_menu" IS '导航下拉内容(HTML)';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_order" IS '排序';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_enable" IS '是否启用(BOOL):1-是; 0-否';
COMMENT ON COLUMN "sys_page_pc_nav"."nav_buildin" IS '系统内置(ENUM):1-是; 0-否';
COMMENT ON TABLE "sys_page_pc_nav" IS '页面导航表';

-- ----------------------------
-- Table structure for sys_page_user_form
-- ----------------------------
DROP TABLE IF EXISTS "sys_page_user_form";
CREATE TABLE "sys_page_user_form" (
  "user_form_id" SERIAL8 NOT NULL,
  "page_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_nickname" varchar(50) NOT NULL DEFAULT '',
  "user_form_data" text NOT NULL DEFAULT '',
  "form_question_data" text NOT NULL DEFAULT '',
  "user_form_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "store_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_page_user_form"."user_form_id" IS '页面编号';
COMMENT ON COLUMN "sys_page_user_form"."page_id" IS '所属店铺';
COMMENT ON COLUMN "sys_page_user_form"."user_id" IS '所属用户';
COMMENT ON COLUMN "sys_page_user_form"."user_nickname" IS '用户昵称';
COMMENT ON COLUMN "sys_page_user_form"."user_form_data" IS '提交数据';
COMMENT ON COLUMN "sys_page_user_form"."form_question_data" IS '表单数据';
COMMENT ON COLUMN "sys_page_user_form"."user_form_time" IS '提交时间';
COMMENT ON COLUMN "sys_page_user_form"."store_id" IS '商家编号';
COMMENT ON TABLE "sys_page_user_form" IS '页面表';

-- ----------------------------
-- Table structure for sys_plantform_notice
-- ----------------------------
DROP TABLE IF EXISTS "sys_plantform_notice";
CREATE TABLE "sys_plantform_notice" (
  "notice_id" SERIAL8 NOT NULL,
  "notice_titile" varchar(50) NOT NULL DEFAULT '',
  "notice_content" varchar(1024) NOT NULL DEFAULT '',
  "notice_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "notice_enable"int2 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_plantform_notice"."notice_id" IS '公告编号';
COMMENT ON COLUMN "sys_plantform_notice"."notice_titile" IS '公告标题';
COMMENT ON COLUMN "sys_plantform_notice"."notice_content" IS '公告内容(HTML)';
COMMENT ON COLUMN "sys_plantform_notice"."notice_time" IS '推送时间';
COMMENT ON COLUMN "sys_plantform_notice"."notice_enable" IS '是否启用(BOOL):1-启用;0-禁用';
COMMENT ON TABLE "sys_plantform_notice" IS '平台公告表';

-- ----------------------------
-- Table structure for sys_user_reg_source
-- ----------------------------
DROP TABLE IF EXISTS "sys_user_reg_source";
CREATE TABLE "sys_user_reg_source" (
  "user_reg_id" SERIAL8 NOT NULL,
  "user_reg_date" date NOT NULL DEFAULT CURRENT_DATE,
  "user_reg_num" int8 NOT NULL DEFAULT 0,
  "user_reg_mobile" int8 NOT NULL DEFAULT 0,
  "user_reg_pad" int8 NOT NULL DEFAULT 0,
  "user_reg_pc" int8 NOT NULL DEFAULT 0,
  "user_reg_h5" int8 NOT NULL DEFAULT 0,
  "user_reg_app" int8 NOT NULL DEFAULT 0,
  "user_reg_mp" int8 NOT NULL DEFAULT 0,
  "user_reg_wechat" int8 NOT NULL DEFAULT 0,
  "user_reg_baidu" int8 NOT NULL DEFAULT 0,
  "user_reg_alipay" int8 NOT NULL DEFAULT 0,
  "user_reg_toutiao"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_id" IS '注册编号';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_date" IS '日期编号';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_num" IS '用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_mobile" IS '手机用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_pad" IS '平板用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_pc" IS 'PC用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_h5" IS 'H5用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_app" IS 'APP用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_mp" IS '小程序用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_wechat" IS '微信用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_baidu" IS '百度用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_alipay" IS '支付宝用户数';
COMMENT ON COLUMN "sys_user_reg_source"."user_reg_toutiao" IS '头条用户数';
COMMENT ON TABLE "sys_user_reg_source" IS '用户来源终端表';

-- ----------------------------
-- Table structure for sys_wechat_tplmsg
-- ----------------------------
DROP TABLE IF EXISTS "sys_wechat_tplmsg";
CREATE TABLE "sys_wechat_tplmsg" (
  "tplmsg_id" SERIAL8 NOT NULL,
  "tplmsg_title" varchar(100) NOT NULL DEFAULT '',
  "tplmsg_type_id" int4 NOT NULL DEFAULT 1,
  "tplmsg_name" varchar(100) NOT NULL DEFAULT '',
  "tplmsg_number" varchar(255) NOT NULL DEFAULT '',
  "tplmsg_tpl_id" varchar(255) NOT NULL DEFAULT '',
  "tplmsg_enable" int2 NOT NULL DEFAULT 1,
  "tplmsg_is_buildin" int2 NOT NULL DEFAULT 0,
  "tplmsg_remark" varchar(255) NOT NULL DEFAULT '',
  "tplmsg_sort" int2 NOT NULL DEFAULT 50,
  "store_id" int8 NOT NULL DEFAULT 0,
  "message_id" varchar(100) NOT NULL DEFAULT ''
)
;
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_id" IS '模版编号';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_title" IS '模版标题';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_type_id" IS '模版类型(LIST):1-订单提醒; 2-支付提醒;3-发货提醒';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_name" IS '微信消息模板标题';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_number" IS '模版库编号';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_tpl_id" IS '模版库编号';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_is_buildin" IS '系统内置(BOOL):0-否;1-是';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_remark" IS '备注';
COMMENT ON COLUMN "sys_wechat_tplmsg"."tplmsg_sort" IS '排序';
COMMENT ON COLUMN "sys_wechat_tplmsg"."store_id" IS '商城编号';
COMMENT ON COLUMN "sys_wechat_tplmsg"."message_id" IS '消息模板id:关联消息模板';
COMMENT ON TABLE "sys_wechat_tplmsg" IS '消息模板表';

-- ----------------------------
-- Table structure for sys_yeepay_bank
-- ----------------------------
DROP TABLE IF EXISTS "public"."sys_yeepay_bank";
CREATE TABLE "public"."sys_yeepay_bank" (
  "bank_id" SERIAL8 NOT NULL,
  "bank_code" varchar(100) NOT NULL,
  "bank_name" varchar(100) NOT NULL,
  "bank_short" varchar(100) NOT NULL,
  "bank_no" varchar(100) NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."sys_yeepay_bank"."bank_id" IS '易宝银行总行标识';
COMMENT ON COLUMN "public"."sys_yeepay_bank"."bank_code" IS '总行编码';
COMMENT ON COLUMN "public"."sys_yeepay_bank"."bank_name" IS '总行名称';
COMMENT ON COLUMN "public"."sys_yeepay_bank"."bank_short" IS '总行简称';
COMMENT ON COLUMN "public"."sys_yeepay_bank"."bank_no" IS '总行代号';
COMMENT ON COLUMN "public"."sys_yeepay_bank"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."sys_yeepay_bank"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."sys_yeepay_bank" IS '易宝支付总行编码';

-- ----------------------------
-- Primary Key structure for table sys_yeepay_bank
-- ----------------------------
ALTER TABLE "public"."sys_yeepay_bank" ADD CONSTRAINT "sys_yeepay_bank_pkey" PRIMARY KEY ("bank_id");


-- ----------------------------
-- Table structure for sys_yeepay_bank_branch
-- ----------------------------
DROP TABLE IF EXISTS "public"."sys_yeepay_bank_branch";
CREATE TABLE "public"."sys_yeepay_bank_branch" (
   "bank_id" SERIAL8 NOT NULL,
   "bank_name" varchar(100) COLLATE "pg_catalog"."default" NOT NULL,
   "bank_no" varchar(100) COLLATE "pg_catalog"."default" NOT NULL,
   "bank_code" varchar(100) COLLATE "pg_catalog"."default" NOT NULL,
   "bank_branch_name" varchar(100) COLLATE "pg_catalog"."default" NOT NULL,
   "bank_branch_no" varchar(100) COLLATE "pg_catalog"."default" NOT NULL,
   "province" varchar(50) COLLATE "pg_catalog"."default" NOT NULL DEFAULT ''::character varying,
   "city" varchar(50) COLLATE "pg_catalog"."default" NOT NULL DEFAULT ''::character varying,
   "province_id" int8 NOT NULL DEFAULT 0,
   "city_id" int8 NOT NULL DEFAULT 0,
   "county_id" int8 NOT NULL DEFAULT 0,
   "county" varchar(50) COLLATE "pg_catalog"."default" NOT NULL DEFAULT ''::character varying,
   "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."bank_id" IS '易宝银行总行标识';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."bank_name" IS '总行名称';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."bank_no" IS '总行代号';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."bank_code" IS '总行编码';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."bank_branch_name" IS '支行名称';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."bank_branch_no" IS '支行代号';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."province" IS '省份';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."city" IS '市';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."province_id" IS '省编号';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."city_id" IS '市编号';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."county_id" IS '县';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."county" IS '县区';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."sys_yeepay_bank_branch"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."sys_yeepay_bank_branch" IS '易宝支付总行编码';

-- ----------------------------
-- Primary Key structure for table sys_yeepay_bank_branch
-- ----------------------------
ALTER TABLE "public"."sys_yeepay_bank_branch" ADD CONSTRAINT "sys_yeepay_bank_branch_pkey" PRIMARY KEY ("bank_id");

-- ----------------------------
-- Table structure for trade_chain_code
-- ----------------------------
DROP TABLE IF EXISTS "trade_chain_code";
CREATE TABLE "trade_chain_code" (
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "chain_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "chain_code" varchar(50) NOT NULL DEFAULT '',
  "chain_code_status" int8 NOT NULL DEFAULT 0,
  "chain_code_usetime" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "virtual_service_date" date NOT NULL DEFAULT CURRENT_DATE,
  "virtual_service_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "product_validity_end"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_chain_code"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_chain_code"."chain_id" IS '门店编号';
COMMENT ON COLUMN "trade_chain_code"."item_id" IS '订单商品编号';
COMMENT ON COLUMN "trade_chain_code"."chain_code" IS '虚拟码:pickupcode';
COMMENT ON COLUMN "trade_chain_code"."chain_code_status" IS '虚拟码状态(ENUM): 0-未使用; 1-已使用; 2-冻结';
COMMENT ON COLUMN "trade_chain_code"."chain_code_usetime" IS '虚拟兑换码使用时间';
COMMENT ON COLUMN "trade_chain_code"."user_id" IS '用户编号';
COMMENT ON COLUMN "trade_chain_code"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_chain_code"."product_validity_end" IS '失效时间';
COMMENT ON TABLE "trade_chain_code" IS '虚拟兑换码门店自提兑换码表pickupcode';

-- ----------------------------
-- Table structure for trade_distribution_generated_commission
-- ----------------------------
DROP TABLE IF EXISTS "trade_distribution_generated_commission";
CREATE TABLE "trade_distribution_generated_commission" (
  "ugc_id" varchar(50) NOT NULL DEFAULT '',
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_parent_id" int4 NOT NULL DEFAULT 0,
  "ugc_level" int2 NOT NULL DEFAULT 1,
  "ugc_amount" numeric(16,6) NOT NULL DEFAULT 0,
  "ugc_num" int8 NOT NULL DEFAULT 0,
  "user_time" numeric(20,0) NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_distribution_generated_commission"."ugc_id" IS '贡献佣金编号:user_id + ''-'' + level';
COMMENT ON COLUMN "trade_distribution_generated_commission"."user_id" IS '推广粉丝';
COMMENT ON COLUMN "trade_distribution_generated_commission"."user_parent_id" IS '上级推广员编号';
COMMENT ON COLUMN "trade_distribution_generated_commission"."ugc_level" IS '推广层级: 1父  ,2祖父, 记录不变，如果关系更变，则增加其它记录';
COMMENT ON COLUMN "trade_distribution_generated_commission"."ugc_amount" IS '产生佣金';
COMMENT ON COLUMN "trade_distribution_generated_commission"."ugc_num" IS '订单数量';
COMMENT ON COLUMN "trade_distribution_generated_commission"."user_time" IS '注册时间';
COMMENT ON TABLE "trade_distribution_generated_commission" IS '平台推广粉丝产生佣金汇总表';

-- ----------------------------
-- Table structure for trade_distribution_order
-- ----------------------------
DROP TABLE IF EXISTS "trade_distribution_order";
CREATE TABLE "trade_distribution_order" (
  "uo_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "uo_buy_commission" numeric(15,6) NOT NULL DEFAULT 0,
  "uo_directseller_commission" numeric(15,6) NOT NULL DEFAULT 0,
  "buyer_user_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "uo_level" int4 NOT NULL DEFAULT 0,
  "uo_time" numeric(20,0) NOT NULL DEFAULT 0,
  "uo_active" int2 NOT NULL DEFAULT 0,
  "uo_remark" varchar(255) NOT NULL DEFAULT '',
  "uo_is_paid" int2 NOT NULL DEFAULT 0,
  "uo_paytime" int8 NOT NULL DEFAULT 0,
  "uo_receivetime"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_distribution_order"."uo_id" IS '订单收益编号';
COMMENT ON COLUMN "trade_distribution_order"."user_id" IS '用户编号:上级ID,获取佣金推广员';
COMMENT ON COLUMN "trade_distribution_order"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_distribution_order"."uo_buy_commission" IS '推广员佣金';
COMMENT ON COLUMN "trade_distribution_order"."uo_directseller_commission" IS '销售员佣金';
COMMENT ON COLUMN "trade_distribution_order"."buyer_user_id" IS '买家编号';
COMMENT ON COLUMN "trade_distribution_order"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_distribution_order"."uo_level" IS '等级';
COMMENT ON COLUMN "trade_distribution_order"."uo_time" IS '时间';
COMMENT ON COLUMN "trade_distribution_order"."uo_active" IS '是否有效(BOOL):0-未生效;1-有效';
COMMENT ON COLUMN "trade_distribution_order"."uo_remark" IS '备注';
COMMENT ON COLUMN "trade_distribution_order"."uo_is_paid" IS '是否有效(BOOL):0-未支付;1-已支付';
COMMENT ON COLUMN "trade_distribution_order"."uo_paytime" IS '支付时间';
COMMENT ON COLUMN "trade_distribution_order"."uo_receivetime" IS '收货时间';
COMMENT ON TABLE "trade_distribution_order" IS '推广订单收益详情表';

-- ----------------------------
-- Table structure for trade_distribution_order_item
-- ----------------------------
DROP TABLE IF EXISTS "trade_distribution_order_item";
CREATE TABLE "trade_distribution_order_item" (
  "uoi_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "uoi_buy_commission" numeric(15,6) NOT NULL DEFAULT 0,
  "uoi_directseller_commission" numeric(15,6) NOT NULL DEFAULT 0,
  "uoi_distributor_commission" numeric(15,0) NOT NULL DEFAULT 0,
  "buyer_user_id" int8 NOT NULL DEFAULT 0,
  "uoi_level" int4 NOT NULL DEFAULT 0,
  "uoi_time" numeric(20,0) NOT NULL DEFAULT 0,
  "uoi_active" bool NOT NULL DEFAULT false,
  "store_id" int8 NOT NULL DEFAULT 0,
  "uoi_is_paid" bool NOT NULL DEFAULT false,
  "uoi_receivetime"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_id" IS '订单收益编号';
COMMENT ON COLUMN "trade_distribution_order_item"."user_id" IS '用户编号';
COMMENT ON COLUMN "trade_distribution_order_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_distribution_order_item"."product_id" IS '商品编号';
COMMENT ON COLUMN "trade_distribution_order_item"."item_id" IS '商品SKU';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_buy_commission" IS '推广员佣金';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_directseller_commission" IS '销售员佣金';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_distributor_commission" IS '分销商收益-本店销售获取差价';
COMMENT ON COLUMN "trade_distribution_order_item"."buyer_user_id" IS '买家编号';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_level" IS '等级';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_time" IS '时间';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_active" IS '是否有效(BOOL):0-未生效;1-有效';
COMMENT ON COLUMN "trade_distribution_order_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_is_paid" IS '是否有效(BOOL):0-未支付;1-已支付';
COMMENT ON COLUMN "trade_distribution_order_item"."uoi_receivetime" IS '收货时间';
COMMENT ON TABLE "trade_distribution_order_item" IS '推广订单商品收益详情表';

-- ----------------------------
-- Table structure for trade_order_base
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_base";
CREATE TABLE "trade_order_base" (
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_number" varchar(50) NOT NULL DEFAULT '',
  "order_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "order_product_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_payment_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "currency_id" int8 NOT NULL DEFAULT 86,
  "currency_symbol_left" varchar(12) NOT NULL DEFAULT '￥',
  "buyer_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "store_name" varchar(50) NOT NULL DEFAULT '',
  "buyer_nickname" varchar(50) NOT NULL DEFAULT '',
  "order_state_id"int4 NOT NULL DEFAULT 2010,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "trade_order_base"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_base"."order_number" IS '订单编号';
COMMENT ON COLUMN "trade_order_base"."order_time" IS '下单时间';
COMMENT ON COLUMN "trade_order_base"."order_product_amount" IS '商品原价总和:商品发布原价';
COMMENT ON COLUMN "trade_order_base"."order_payment_amount" IS '应付金额:order_product_amount - order_discount_amount + order_shipping_fee - order_voucher_price - order_points_fee - order_adjust_fee';
COMMENT ON COLUMN "trade_order_base"."currency_id" IS '货币编号';
COMMENT ON COLUMN "trade_order_base"."currency_symbol_left" IS '左符号';
COMMENT ON COLUMN "trade_order_base"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_order_base"."store_name" IS '店铺名称';
COMMENT ON COLUMN "trade_order_base"."buyer_store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_order_base"."buyer_id" IS '买家编号';
COMMENT ON COLUMN "trade_order_base"."buyer_nickname" IS '买家昵称';
COMMENT ON COLUMN "trade_order_base"."order_state_id" IS '订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;';
COMMENT ON TABLE "trade_order_base" IS '订单详细信息-检索不分表也行，cache';

-- ----------------------------
-- Table structure for trade_order_comment
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_comment";
CREATE TABLE "trade_order_comment" (
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "store_name" varchar(50) NOT NULL DEFAULT '',
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_name" varchar(50) NOT NULL DEFAULT '',
  "comment_points" numeric(10,2) NOT NULL DEFAULT 0,
  "comment_scores" int2 NOT NULL DEFAULT 3,
  "comment_content" varchar(255) NOT NULL DEFAULT '',
  "comment_image" varchar(1000) NOT NULL DEFAULT '',
  "comment_helpful" int8 NOT NULL DEFAULT 0,
  "comment_nohelpful" int8 NOT NULL DEFAULT 0,
  "comment_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "comment_is_anonymous" int2 NOT NULL DEFAULT 0,
  "comment_enable" bool NOT NULL DEFAULT true,
  "comment_store_desc_credit" int2 NOT NULL DEFAULT 5,
  "comment_store_service_credit" int2 NOT NULL DEFAULT 5,
  "comment_store_delivery_credit" int2 NOT NULL DEFAULT 5,
  "subsite_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_order_comment"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_comment"."store_id" IS '卖家店铺编号-冗余';
COMMENT ON COLUMN "trade_order_comment"."store_name" IS '店铺名称';
COMMENT ON COLUMN "trade_order_comment"."user_id" IS '买家编号';
COMMENT ON COLUMN "trade_order_comment"."user_name" IS '买家姓名';
COMMENT ON COLUMN "trade_order_comment"."comment_points" IS '获得积分-冗余，独立表记录';
COMMENT ON COLUMN "trade_order_comment"."comment_scores" IS '评价星级1-5积分';
COMMENT ON COLUMN "trade_order_comment"."comment_content" IS '评价内容';
COMMENT ON COLUMN "trade_order_comment"."comment_image" IS '评论上传的图片：|分割多张图片';
COMMENT ON COLUMN "trade_order_comment"."comment_helpful" IS '有帮助';
COMMENT ON COLUMN "trade_order_comment"."comment_nohelpful" IS '无帮助';
COMMENT ON COLUMN "trade_order_comment"."comment_time" IS '评价时间';
COMMENT ON COLUMN "trade_order_comment"."comment_is_anonymous" IS '匿名评价';
COMMENT ON COLUMN "trade_order_comment"."comment_enable" IS '评价信息的状态(BOOL): 1-正常显示; 0-禁止显示';
COMMENT ON COLUMN "trade_order_comment"."comment_store_desc_credit" IS '描述相符评分 - order_buyer_evaluation_status , 评价状态改变后不需要再次评论，根据订单走';
COMMENT ON COLUMN "trade_order_comment"."comment_store_service_credit" IS '服务态度评分 - order_buyer_evaluation_status';
COMMENT ON COLUMN "trade_order_comment"."comment_store_delivery_credit" IS '发货速度评分 - order_buyer_evaluation_status';
COMMENT ON COLUMN "trade_order_comment"."subsite_id" IS '所属分站:0-总站';
COMMENT ON TABLE "trade_order_comment" IS '订单店铺评价表';

-- ----------------------------
-- Table structure for trade_order_data
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_data";
CREATE TABLE "trade_order_data" (
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_desc" varchar(200) NOT NULL DEFAULT '',
  "order_message" varchar(64) NOT NULL DEFAULT '',
  "order_item_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_discount_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_adjust_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "order_points_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "order_shipping_fee_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_shipping_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "voucher_id" int8 NOT NULL DEFAULT 0,
  "voucher_number" varchar(32) NOT NULL DEFAULT '',
  "voucher_price" numeric(10,2) NOT NULL DEFAULT 0,
  "redpacket_id" int8 NOT NULL DEFAULT 0,
  "redpacket_number" varchar(32) NOT NULL DEFAULT '',
  "redpacket_price" numeric(10,2) NOT NULL DEFAULT 0,
  "order_redpacket_price" numeric(10,2) NOT NULL DEFAULT 0,
  "order_resource_ext1" numeric(10,2) NOT NULL DEFAULT 0,
  "order_resource_ext2" numeric(10,2) NOT NULL DEFAULT 0,
  "order_resource_ext3" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_money" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_recharge_card" numeric(10,2) NOT NULL DEFAULT 0,
  "trade_payment_credit" numeric(10,2) NOT NULL DEFAULT 0,
  "order_refund_status" int2 NOT NULL DEFAULT 0,
  "order_refund_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_refund_agree_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_refund_agree_cash" numeric(10,2) NOT NULL DEFAULT 0,
  "order_refund_agree_points" numeric(10,2) NOT NULL DEFAULT 0,
  "order_return_status" int2 NOT NULL DEFAULT 0,
  "order_return_num" int8 NOT NULL DEFAULT 0,
  "order_return_ids" varchar(200) NOT NULL DEFAULT '',
  "order_commission_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "order_commission_fee_refund" numeric(10,2) NOT NULL DEFAULT 0,
  "order_points_add" numeric(10,0) NOT NULL DEFAULT 0,
  "order_cancel_identity" int2 NOT NULL DEFAULT 0,
  "order_cancel_reason" varchar(255) NOT NULL DEFAULT '',
  "order_cancel_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "order_bp_add" int8 NOT NULL DEFAULT 0,
  "order_rebate" numeric(10,2) NOT NULL DEFAULT 0,
  "buyer_mobile" int8 NOT NULL DEFAULT 0,
  "buyer_contacter" varchar(30) NOT NULL DEFAULT '',
  "version"int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "trade_order_data"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_data"."order_desc" IS '订单描述';
COMMENT ON COLUMN "trade_order_data"."order_message" IS '买家订单留言';
COMMENT ON COLUMN "trade_order_data"."order_item_amount" IS '商品总价格/商品金额, 不包含运费';
COMMENT ON COLUMN "trade_order_data"."order_discount_amount" IS '折扣价格/优惠总金额';
COMMENT ON COLUMN "trade_order_data"."order_adjust_fee" IS '手工调整费用店铺优惠';
COMMENT ON COLUMN "trade_order_data"."order_points_fee" IS '积分抵扣费用';
COMMENT ON COLUMN "trade_order_data"."order_shipping_fee_amount" IS '运费价格/运费金额';
COMMENT ON COLUMN "trade_order_data"."order_shipping_fee" IS '实际运费金额-卖家可修改';
COMMENT ON COLUMN "trade_order_data"."voucher_id" IS '代金券id/优惠券/返现:发放选择使用';
COMMENT ON COLUMN "trade_order_data"."voucher_number" IS '代金券编码';
COMMENT ON COLUMN "trade_order_data"."voucher_price" IS '代金券面额';
COMMENT ON COLUMN "trade_order_data"."redpacket_id" IS '红包id-平台代金券';
COMMENT ON COLUMN "trade_order_data"."redpacket_number" IS '红包编码';
COMMENT ON COLUMN "trade_order_data"."redpacket_price" IS '红包面额';
COMMENT ON COLUMN "trade_order_data"."order_redpacket_price" IS '红包抵扣订单金额';
COMMENT ON COLUMN "trade_order_data"."order_resource_ext1" IS '第二需要支付资源例如积分';
COMMENT ON COLUMN "trade_order_data"."order_resource_ext2" IS '众宝';
COMMENT ON COLUMN "trade_order_data"."order_resource_ext3" IS '金宝';
COMMENT ON COLUMN "trade_order_data"."trade_payment_money" IS '余额支付';
COMMENT ON COLUMN "trade_order_data"."trade_payment_recharge_card" IS '充值卡支付';
COMMENT ON COLUMN "trade_order_data"."trade_payment_credit" IS '信用支付';
COMMENT ON COLUMN "trade_order_data"."order_refund_status" IS '退款状态:0-是无退款;1-是部分退款;2-是全部退款';
COMMENT ON COLUMN "trade_order_data"."order_refund_amount" IS '退款金额:申请额度';
COMMENT ON COLUMN "trade_order_data"."order_refund_agree_amount" IS '退款金额:同意额度';
COMMENT ON COLUMN "trade_order_data"."order_refund_agree_cash" IS '已同意退的现金';
COMMENT ON COLUMN "trade_order_data"."order_refund_agree_points" IS '已退的积分额度';
COMMENT ON COLUMN "trade_order_data"."order_return_status" IS '退货状态(ENUM):0-是无退货;1-是部分退货;2-是全部退货';
COMMENT ON COLUMN "trade_order_data"."order_return_num" IS '退货数量';
COMMENT ON COLUMN "trade_order_data"."order_return_ids" IS '退货单编号s(DOT):冗余';
COMMENT ON COLUMN "trade_order_data"."order_commission_fee" IS '平台交易佣金';
COMMENT ON COLUMN "trade_order_data"."order_commission_fee_refund" IS '交易佣金-退款';
COMMENT ON COLUMN "trade_order_data"."order_points_add" IS '订单赠送积分';
COMMENT ON COLUMN "trade_order_data"."order_cancel_identity" IS '订单取消者身份(ENUM):1-买家; 2-卖家; 3-系统';
COMMENT ON COLUMN "trade_order_data"."order_cancel_reason" IS '订单取消原因';
COMMENT ON COLUMN "trade_order_data"."order_cancel_time" IS '订单取消时间';
COMMENT ON COLUMN "trade_order_data"."order_bp_add" IS '赠送资源2';
COMMENT ON COLUMN "trade_order_data"."order_rebate" IS '订单返利';
COMMENT ON COLUMN "trade_order_data"."buyer_mobile" IS '手机号码';
COMMENT ON COLUMN "trade_order_data"."buyer_contacter" IS '联系人';
COMMENT ON COLUMN "trade_order_data"."version" IS '版本';
COMMENT ON TABLE "trade_order_data" IS '订单详细信息';

-- ----------------------------
-- Table structure for trade_order_delivery_address
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_delivery_address";
CREATE TABLE "trade_order_delivery_address" (
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "da_name" varchar(20) NOT NULL DEFAULT '',
  "da_intl" varchar(6) NOT NULL DEFAULT '+86',
  "da_mobile" varchar(20) NOT NULL DEFAULT '',
  "da_telephone" varchar(30) NOT NULL DEFAULT '',
  "da_province_id" int8 NOT NULL DEFAULT 0,
  "da_province" varchar(50) NOT NULL DEFAULT '',
  "da_city_id" int8 NOT NULL DEFAULT 0,
  "da_city" varchar(50) NOT NULL DEFAULT '',
  "da_county_id" int8 NOT NULL DEFAULT 0,
  "da_county" varchar(50) NOT NULL DEFAULT '',
  "da_address" varchar(255) NOT NULL DEFAULT '',
  "da_postalcode" varchar(30) NOT NULL DEFAULT '',
  "da_tag_name" varchar(50) NOT NULL DEFAULT '0',
  "da_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "da_longitude" float8 NOT NULL DEFAULT 0,
  "da_latitude" float8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_order_delivery_address"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_delivery_address"."da_name" IS '联系人';
COMMENT ON COLUMN "trade_order_delivery_address"."da_intl" IS '国家编码';
COMMENT ON COLUMN "trade_order_delivery_address"."da_mobile" IS '手机号码';
COMMENT ON COLUMN "trade_order_delivery_address"."da_telephone" IS '联系电话';
COMMENT ON COLUMN "trade_order_delivery_address"."da_province_id" IS '省编号';
COMMENT ON COLUMN "trade_order_delivery_address"."da_province" IS '省份';
COMMENT ON COLUMN "trade_order_delivery_address"."da_city_id" IS '市编号';
COMMENT ON COLUMN "trade_order_delivery_address"."da_city" IS '市';
COMMENT ON COLUMN "trade_order_delivery_address"."da_county_id" IS '县';
COMMENT ON COLUMN "trade_order_delivery_address"."da_county" IS '县区';
COMMENT ON COLUMN "trade_order_delivery_address"."da_address" IS '详细地址';
COMMENT ON COLUMN "trade_order_delivery_address"."da_postalcode" IS '邮政编码';
COMMENT ON COLUMN "trade_order_delivery_address"."da_tag_name" IS '地址标签：家里、公司等等';
COMMENT ON COLUMN "trade_order_delivery_address"."da_time" IS '添加时间';
COMMENT ON COLUMN "trade_order_delivery_address"."da_longitude" IS '经度';
COMMENT ON COLUMN "trade_order_delivery_address"."da_latitude" IS '纬读';
COMMENT ON TABLE "trade_order_delivery_address" IS '收货地址表';

-- ----------------------------
-- Table structure for trade_order_info
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_info";
CREATE TABLE "trade_order_info" (
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_title" varchar(200) NOT NULL DEFAULT '',
  "buyer_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "subsite_id" int8 NOT NULL DEFAULT 0,
  "kind_id" int4 NOT NULL DEFAULT 1201,
  "order_lock_status" bool NOT NULL DEFAULT false,
  "order_is_settlemented" bool NOT NULL DEFAULT false,
  "order_settlement_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "order_buyer_evaluation_status" int2 NOT NULL DEFAULT 0,
  "order_seller_evaluation_status" int2 NOT NULL DEFAULT 0,
  "order_buyer_hidden" bool NOT NULL DEFAULT false,
  "order_shop_hidden" bool NOT NULL DEFAULT false,
  "payment_type_id" int8 NOT NULL DEFAULT 2,
  "payment_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "order_state_id" int4 NOT NULL DEFAULT 10,
  "order_is_review" bool NOT NULL DEFAULT false,
  "order_finance_review" bool NOT NULL DEFAULT false,
  "order_is_paid" int4 NOT NULL DEFAULT 3010,
  "order_is_out" int4 NOT NULL DEFAULT 3020,
  "order_is_shipped" int4 NOT NULL DEFAULT 3030,
  "order_is_received" int4 NOT NULL DEFAULT 3040,
  "order_received_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "delivery_type_id" int2 NOT NULL DEFAULT 0,
  "order_is_offline" bool NOT NULL DEFAULT false,
  "order_express_print" bool NOT NULL DEFAULT false,
  "salesperson_id" int8 NOT NULL DEFAULT 0,
  "order_is_sync" bool NOT NULL DEFAULT false,
  "store_is_selfsupport" bool NOT NULL DEFAULT true,
  "store_type" int2 NOT NULL DEFAULT 1,
  "order_erp_id" varchar(100) NOT NULL DEFAULT '',
  "distributor_user_id" int8 NOT NULL DEFAULT 0,
  "order_is_cb" bool NOT NULL DEFAULT false,
  "order_is_cb_sync" bool NOT NULL DEFAULT false,
  "src_order_id" varchar(50) NOT NULL DEFAULT '',
  "order_is_transfer" bool NOT NULL DEFAULT false,
  "order_is_transfer_note" varchar(255) NOT NULL DEFAULT '',
  "order_fx_is_settlemented" bool NOT NULL DEFAULT false,
  "order_fx_settlement_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "order_type" int4 NOT NULL DEFAULT 3061,
  "order_withdraw_confirm" bool NOT NULL DEFAULT false,
  "payment_form_id" int2 NOT NULL DEFAULT 1,
  "cart_type_id" int2 NOT NULL DEFAULT 1,
  "card_kind_id" int4 NOT NULL DEFAULT 0,
  "create_time" numeric(20,0) NOT NULL DEFAULT 0,
  "update_time" numeric(20,0) NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_order_info"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_info"."order_title" IS '订单标题';
COMMENT ON COLUMN "trade_order_info"."store_id" IS '卖家店铺编号';
COMMENT ON COLUMN "trade_order_info"."buyer_id" IS '买家编号';
COMMENT ON COLUMN "trade_order_info"."buyer_store_id" IS '卖家店铺编号';
COMMENT ON COLUMN "trade_order_info"."subsite_id" IS '所属分站:0-总站';
COMMENT ON COLUMN "trade_order_info"."kind_id" IS '订单种类(ENUM): 1201-实物 ; 1202-教育类 ; 1203-电子卡券  ; 1204-其它';
COMMENT ON COLUMN "trade_order_info"."order_lock_status" IS '锁定状态(BOOL):0-正常;1-锁定,退款退货';
COMMENT ON COLUMN "trade_order_info"."order_is_settlemented" IS '订单是否结算(BOOL):0-未结算; 1-已结算';
COMMENT ON COLUMN "trade_order_info"."order_settlement_time" IS '订单结算时间';
COMMENT ON COLUMN "trade_order_info"."order_buyer_evaluation_status" IS '买家针对订单对店铺评价(ENUM): 0-未评价;1-已评价;  2-已过期未评价';
COMMENT ON COLUMN "trade_order_info"."order_seller_evaluation_status" IS '卖家评价状态(ENUM):0-未评价;1-已评价;  2-已过期未评价';
COMMENT ON COLUMN "trade_order_info"."order_buyer_hidden" IS '买家删除(BOOL): 1-是; 0-否';
COMMENT ON COLUMN "trade_order_info"."order_shop_hidden" IS '店铺删除(BOOL): 1-是; 0-否';
COMMENT ON COLUMN "trade_order_info"."payment_type_id" IS '支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付; ';
COMMENT ON COLUMN "trade_order_info"."payment_time" IS '付款时间';
COMMENT ON COLUMN "trade_order_info"."order_state_id" IS '订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;';
COMMENT ON COLUMN "trade_order_info"."order_is_review" IS '订单审核(BOOL):0-未审核;1-已审核;';
COMMENT ON COLUMN "trade_order_info"."order_finance_review" IS '财务状态(BOOL):0-未审核;1-已审核';
COMMENT ON COLUMN "trade_order_info"."order_is_paid" IS '付款状态(ENUM):3010-未付款;3011-付款待审核;3012-部分付款;3013-已付款';
COMMENT ON COLUMN "trade_order_info"."order_is_out" IS '出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库';
COMMENT ON COLUMN "trade_order_info"."order_is_shipped" IS '发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货';
COMMENT ON COLUMN "trade_order_info"."order_is_received" IS '收货状态(ENUM):3040-未收货;3041-部分收货;3042-已收货';
COMMENT ON COLUMN "trade_order_info"."order_received_time" IS '订单签收时间';
COMMENT ON COLUMN "trade_order_info"."chain_id" IS '门店编号';
COMMENT ON COLUMN "trade_order_info"."delivery_type_id" IS '配送方式';
COMMENT ON COLUMN "trade_order_info"."order_is_offline" IS '线下订单(BOOL):0-线上;1-线下';
COMMENT ON COLUMN "trade_order_info"."order_express_print" IS '是否打印(BOOL):0-未打印;1-已打印';
COMMENT ON COLUMN "trade_order_info"."salesperson_id" IS '销售员编号:用户编号';
COMMENT ON COLUMN "trade_order_info"."order_is_sync" IS '是否ERP同步(BOOL):0-未同步; 1-已同步';
COMMENT ON COLUMN "trade_order_info"."store_is_selfsupport" IS '是否自营(ENUM): 1-自营;0-非自营';
COMMENT ON COLUMN "trade_order_info"."store_type" IS '店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺';
COMMENT ON COLUMN "trade_order_info"."order_erp_id" IS 'ERP订单编号';
COMMENT ON COLUMN "trade_order_info"."distributor_user_id" IS '分销商编号:用户编号';
COMMENT ON COLUMN "trade_order_info"."order_is_cb" IS '跨境订单(BOOL):0-否; 1-是';
COMMENT ON COLUMN "trade_order_info"."order_is_cb_sync" IS '是否报关(BOOL):0-否; 1-是';
COMMENT ON COLUMN "trade_order_info"."src_order_id" IS '来源订单';
COMMENT ON COLUMN "trade_order_info"."order_is_transfer" IS '是否代发(BOOL):0-否; 1-是';
COMMENT ON COLUMN "trade_order_info"."order_is_transfer_note" IS '转单执行结果';
COMMENT ON COLUMN "trade_order_info"."order_fx_is_settlemented" IS '佣金是否发放(BOOL):0 -未发放;1 -已发放';
COMMENT ON COLUMN "trade_order_info"."order_fx_settlement_time" IS '佣金结算时间';
COMMENT ON COLUMN "trade_order_info"."order_type" IS '订单类型(ENUM)';
COMMENT ON COLUMN "trade_order_info"."order_withdraw_confirm" IS '提现审核(BOOL):0-未审核; 1-已审核';
COMMENT ON COLUMN "trade_order_info"."payment_form_id" IS '支付方式(BOOL):1-先预约后支付;0-先支付后预约';
COMMENT ON COLUMN "trade_order_info"."cart_type_id" IS '购买类型(ENUM):1-购买; 2-积分兑换; 3-赠品; 4-活动促销';
COMMENT ON COLUMN "trade_order_info"."card_kind_id" IS '商品绑定卡片类型(ENUM): 1001-次卡商品; 1002-优惠券商品;1003-券码商品;';
COMMENT ON COLUMN "trade_order_info"."create_time" IS '下单时间:检索使用';
COMMENT ON COLUMN "trade_order_info"."update_time" IS '当前状态的处理时间';
COMMENT ON COLUMN "trade_order_info"."version" IS '乐观锁';
COMMENT ON TABLE "trade_order_info" IS '订单信息表';

-- ----------------------------
-- Table structure for trade_order_invoice
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_invoice";
CREATE TABLE "trade_order_invoice" (
  "order_invoice_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "user_id" int8 NOT NULL DEFAULT 0,
  "store_id" int4 NOT NULL DEFAULT 0,
  "invoice_title" varchar(50) NOT NULL DEFAULT '',
  "invoice_content" varchar(255) NOT NULL DEFAULT '',
  "invoice_amount" numeric(16,6) NOT NULL DEFAULT 0,
  "invoice_company_code" varchar(100) NOT NULL DEFAULT '',
  "invoice_is_company" bool NOT NULL DEFAULT true,
  "invoice_is_electronic" bool NOT NULL DEFAULT true,
  "invoice_type" int2 NOT NULL DEFAULT 0,
  "invoice_status" bool NOT NULL DEFAULT false,
  "invoice_img" varchar(255) NOT NULL DEFAULT '',
  "invoice_datetime" numeric(20,0) NOT NULL DEFAULT 0,
  "invoice_address" varchar(255) NOT NULL DEFAULT '',
  "invoice_phone" varchar(255) NOT NULL DEFAULT '',
  "invoice_bankname" varchar(255) NOT NULL DEFAULT '',
  "invoice_bankaccount" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_name" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_area" varchar(255) NOT NULL DEFAULT '',
  "invoice_contact_address" varchar(255) NOT NULL DEFAULT '',
  "user_intl" varchar(6) NOT NULL DEFAULT '+86',
  "user_mobile" varchar(20) NOT NULL DEFAULT '',
  "user_email" varchar(50) NOT NULL DEFAULT '',
  "order_is_paid" bool NOT NULL DEFAULT false,
  "invoice_time" numeric(20,0) NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "invoice_cancel" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "trade_order_invoice"."order_invoice_id" IS '发票编号';
COMMENT ON COLUMN "trade_order_invoice"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_invoice"."user_id" IS '所属用户';
COMMENT ON COLUMN "trade_order_invoice"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_order_invoice"."invoice_title" IS '发票抬头';
COMMENT ON COLUMN "trade_order_invoice"."invoice_content" IS '发票内容';
COMMENT ON COLUMN "trade_order_invoice"."invoice_amount" IS '开票金额';
COMMENT ON COLUMN "trade_order_invoice"."invoice_company_code" IS '纳税人识别号';
COMMENT ON COLUMN "trade_order_invoice"."invoice_is_company" IS '公司开票(BOOL):0-个人;1-公司';
COMMENT ON COLUMN "trade_order_invoice"."invoice_is_electronic" IS '电子发票(ENUM):0-纸质发票;1-电子发票';
COMMENT ON COLUMN "trade_order_invoice"."invoice_type" IS '发票类型(ENUM):1-普通发票;2-增值税专用发票';
COMMENT ON COLUMN "trade_order_invoice"."invoice_status" IS '开票状态(BOOL): 0-未开票; 1-已开票;';
COMMENT ON COLUMN "trade_order_invoice"."invoice_img" IS '电子发票图片';
COMMENT ON COLUMN "trade_order_invoice"."invoice_datetime" IS '开票时间';
COMMENT ON COLUMN "trade_order_invoice"."invoice_address" IS '单位地址';
COMMENT ON COLUMN "trade_order_invoice"."invoice_phone" IS '单位电话';
COMMENT ON COLUMN "trade_order_invoice"."invoice_bankname" IS '开户银行';
COMMENT ON COLUMN "trade_order_invoice"."invoice_bankaccount" IS '银行账号';
COMMENT ON COLUMN "trade_order_invoice"."invoice_contact_name" IS '收票人';
COMMENT ON COLUMN "trade_order_invoice"."invoice_contact_area" IS '收票人地区';
COMMENT ON COLUMN "trade_order_invoice"."invoice_contact_address" IS '收票详细地址';
COMMENT ON COLUMN "trade_order_invoice"."user_intl" IS '国家编码';
COMMENT ON COLUMN "trade_order_invoice"."user_mobile" IS '手机号码(mobile)';
COMMENT ON COLUMN "trade_order_invoice"."user_email" IS '用户邮箱(email)';
COMMENT ON COLUMN "trade_order_invoice"."order_is_paid" IS '是否支付(BOOL): 0-未支付; 1-已支付;';
COMMENT ON COLUMN "trade_order_invoice"."invoice_time" IS '创建时间';
COMMENT ON COLUMN "trade_order_invoice"."invoice_cancel" IS '是否取消(BOOL): 0-未取消; 1-取消;';
COMMENT ON TABLE "trade_order_invoice" IS '订单发票管理表';

-- ----------------------------
-- Table structure for trade_order_item
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_item";
CREATE TABLE "trade_order_item" (
  "order_item_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "buyer_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "product_name" varchar(100) NOT NULL DEFAULT '',
  "item_id" int8 NOT NULL DEFAULT 0,
  "item_name" varchar(100) NOT NULL DEFAULT '',
  "category_id" int4 NOT NULL DEFAULT 0,
  "item_cost_price" numeric(10,2) NOT NULL DEFAULT 0,
  "item_unit_price" numeric(10,2) NOT NULL DEFAULT 0,
  "item_unit_points" numeric(10,2) NOT NULL DEFAULT 0,
  "item_unit_sp" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_sale_price" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_quantity" int4 NOT NULL DEFAULT 1,
  "order_item_inventory_lock" int4 NOT NULL DEFAULT 0,
  "order_item_image" varchar(255) NOT NULL DEFAULT '',
  "order_item_return_num" int4 NOT NULL DEFAULT 0,
  "order_item_return_subtotal" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_return_agree_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_discount_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_adjust_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_points_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_points_add" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_payment_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_evaluation_status" int2 NOT NULL DEFAULT 0,
  "activity_type_id" int8 NOT NULL DEFAULT 0,
  "activity_id" int8 NOT NULL DEFAULT 0,
  "activity_code" varchar(50) NOT NULL DEFAULT '',
  "order_item_commission_rate" numeric(6,2) NOT NULL DEFAULT 0,
  "order_item_commission_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_commission_fee_refund" numeric(10,2) NOT NULL DEFAULT 0,
  "policy_discountrate" numeric(6,2) NOT NULL DEFAULT 100.00,
  "order_item_voucher" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_reduce" numeric(10,2) NOT NULL DEFAULT 0,
  "order_item_note" varchar(100) NOT NULL DEFAULT '',
  "order_item_file" varchar(255) NOT NULL DEFAULT '',
  "order_item_confirm_file" varchar(255) NOT NULL DEFAULT '',
  "order_item_confirm_status" bool NOT NULL DEFAULT false,
  "order_item_saler_id" int8 NOT NULL DEFAULT 0,
  "item_src_id" int8 NOT NULL DEFAULT 0,
  "order_item_supplier_sync" bool NOT NULL DEFAULT false,
  "src_order_id" varchar(50) NOT NULL DEFAULT '',
  "order_item_return_agree_num" int4 NOT NULL DEFAULT 0,
  "order_give_id" int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_order_item"."order_item_id" IS '编号';
COMMENT ON COLUMN "trade_order_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_item"."buyer_id" IS '买家编号';
COMMENT ON COLUMN "trade_order_item"."buyer_store_id" IS '买家店铺编号';
COMMENT ON COLUMN "trade_order_item"."store_id" IS '卖家店铺编号';
COMMENT ON COLUMN "trade_order_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "trade_order_item"."product_name" IS '商品名称';
COMMENT ON COLUMN "trade_order_item"."item_id" IS '货品编号';
COMMENT ON COLUMN "trade_order_item"."item_name" IS '商品名称';
COMMENT ON COLUMN "trade_order_item"."category_id" IS '分类编号';
COMMENT ON COLUMN "trade_order_item"."item_cost_price" IS '成本价';
COMMENT ON COLUMN "trade_order_item"."item_unit_price" IS '商品价格单价';
COMMENT ON COLUMN "trade_order_item"."item_unit_points" IS '资源1单价';
COMMENT ON COLUMN "trade_order_item"."item_unit_sp" IS '资源2单价';
COMMENT ON COLUMN "trade_order_item"."order_item_sale_price" IS '商品实际成交价单价';
COMMENT ON COLUMN "trade_order_item"."order_item_quantity" IS '商品数量';
COMMENT ON COLUMN "trade_order_item"."order_item_inventory_lock" IS '库存锁定(ENUM):1001-下单锁定;1002-支付锁定;';
COMMENT ON COLUMN "trade_order_item"."order_item_image" IS '商品图片';
COMMENT ON COLUMN "trade_order_item"."order_item_return_num" IS '退货数量';
COMMENT ON COLUMN "trade_order_item"."order_item_return_subtotal" IS '退款总额';
COMMENT ON COLUMN "trade_order_item"."order_item_return_agree_amount" IS '退款金额:同意额度';
COMMENT ON COLUMN "trade_order_item"."order_item_amount" IS '商品实际总金额: order_item_sale_price * order_item_quantity';
COMMENT ON COLUMN "trade_order_item"."order_item_discount_amount" IS '优惠金额:只考虑单品的，订单及店铺总活动优惠不影响';
COMMENT ON COLUMN "trade_order_item"."order_item_adjust_fee" IS '手工调整金额';
COMMENT ON COLUMN "trade_order_item"."order_item_points_fee" IS '积分费用';
COMMENT ON COLUMN "trade_order_item"."order_item_points_add" IS '赠送积分';
COMMENT ON COLUMN "trade_order_item"."order_item_payment_amount" IS '实付金额: order_item_payment_amount =  order_item_amount - order_item_discount_amount - order_item_adjust_fee - order_item_point_fee';
COMMENT ON COLUMN "trade_order_item"."order_item_evaluation_status" IS '评价状态(ENUM): 0-未评价;1-已评价;2-失效评价';
COMMENT ON COLUMN "trade_order_item"."activity_type_id" IS '活动类型(ENUM):0-默认;1101-加价购=搭配宝;1102-店铺满赠-小礼品;1103-限时折扣;1104-优惠套装;1105-店铺代金券coupon优惠券;1106-拼团;1107-满减送;1108-阶梯价;1109-积分换购';
COMMENT ON COLUMN "trade_order_item"."activity_id" IS '促销活动ID:与activity_type_id搭配使用, 团购ID/限时折扣ID/优惠套装ID/积分兑换编号';
COMMENT ON COLUMN "trade_order_item"."activity_code" IS '礼包活动对应兑换码code';
COMMENT ON COLUMN "trade_order_item"."order_item_commission_rate" IS '分佣金比例百分比';
COMMENT ON COLUMN "trade_order_item"."order_item_commission_fee" IS '佣金';
COMMENT ON COLUMN "trade_order_item"."order_item_commission_fee_refund" IS '退款佣金';
COMMENT ON COLUMN "trade_order_item"."policy_discountrate" IS '价格策略折扣率';
COMMENT ON COLUMN "trade_order_item"."order_item_voucher" IS '分配优惠券额度';
COMMENT ON COLUMN "trade_order_item"."order_item_reduce" IS '分配满减额度';
COMMENT ON COLUMN "trade_order_item"."order_item_note" IS '备注';
COMMENT ON COLUMN "trade_order_item"."order_item_file" IS '订单附件';
COMMENT ON COLUMN "trade_order_item"."order_item_confirm_file" IS '商家附件';
COMMENT ON COLUMN "trade_order_item"."order_item_confirm_status" IS '买家确认状态(BOOL):0-为确认;1-已确认';
COMMENT ON COLUMN "trade_order_item"."order_item_saler_id" IS '单品分销者编号';
COMMENT ON COLUMN "trade_order_item"."item_src_id" IS '分销商品编号';
COMMENT ON COLUMN "trade_order_item"."order_item_supplier_sync" IS '拆单同步状态(BOOL):0-未同步;1-已同步';
COMMENT ON COLUMN "trade_order_item"."src_order_id" IS '来源订单';
COMMENT ON COLUMN "trade_order_item"."order_item_return_agree_num" IS '同意退货数量';
COMMENT ON COLUMN "trade_order_item"."order_give_id" IS '满返优惠券id';
COMMENT ON COLUMN "trade_order_item"."version" IS '版本';
COMMENT ON TABLE "trade_order_item" IS '订单商品表';

-- ----------------------------
-- Table structure for trade_order_item_receive
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_item_receive";
CREATE TABLE "trade_order_item_receive" (
    "receive_item_id" SERIAL8 NOT NULL,
    "order_id" varchar(50) NOT NULL DEFAULT '',
    "order_item_id" int8 NOT NULL,
    "buyer_id" int8 NOT NULL ,
    "buyer_store_id" int8 NOT NULL,
    "store_id" int8 NOT NULL,
    "product_id" int8 NOT NULL,
    "product_name" varchar(100) NOT NULL DEFAULT '',
    "item_id" int8 NOT NULL,
    "item_name" varchar(100) NOT NULL DEFAULT '',
    "order_item_quantity" int4 NOT NULL DEFAULT 0,
    "receive_quantity" int4 NOT NULL DEFAULT 0,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("receive_item_id")
)
;
COMMENT ON COLUMN "trade_order_item_receive"."receive_item_id" IS '收货编号';
COMMENT ON COLUMN "trade_order_item_receive"."order_item_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_item_receive"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_item_receive"."buyer_id" IS '收货人编号';
COMMENT ON COLUMN "trade_order_item_receive"."buyer_store_id" IS '买家店铺编号';
COMMENT ON COLUMN "trade_order_item_receive"."store_id" IS '卖家店铺编号';
COMMENT ON COLUMN "trade_order_item_receive"."product_id" IS '产品编号';
COMMENT ON COLUMN "trade_order_item_receive"."product_name" IS '商品名称';
COMMENT ON COLUMN "trade_order_item_receive"."item_id" IS '货品编号';
COMMENT ON COLUMN "trade_order_item_receive"."item_name" IS '商品名称';
COMMENT ON COLUMN "trade_order_item_receive"."order_item_quantity" IS '商品数量';
COMMENT ON COLUMN "trade_order_item_receive"."receive_quantity" IS '商品收货数量';
COMMENT ON TABLE "trade_order_item_receive" IS '订单商品收货表';
-- ----------------------------
-- Table structure for trade_order_logistics
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_logistics";
CREATE TABLE "trade_order_logistics" (
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "express_num" varchar(200) NOT NULL,
  "buyer_id" int8 NOT NULL ,
  "buyer_store_id" int8 NOT NULL,
  "store_id" int8 NOT NULL,
  "ss_id" int8 NOT NULL,
  "express_id" int4 NOT NULL,
  "express_name" varchar(200) NOT NULL DEFAULT '',
  "logistics_srv" varchar(200) NOT NULL DEFAULT 'kuaidi100',
  "logistics_state" int2 NOT NULL DEFAULT 0,
  "logistics_remark" text NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "trade_order_logistics"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_logistics"."ss_id" IS '送货编号';
COMMENT ON COLUMN "trade_order_logistics"."express_id" IS '快递编号';
COMMENT ON COLUMN "trade_order_logistics"."express_num" IS '快递单号';
COMMENT ON COLUMN "trade_order_logistics"."express_name" IS '快递名称';
COMMENT ON COLUMN "trade_order_logistics"."logistics_srv" IS '物流查询服务公司：快递100';
COMMENT ON COLUMN "trade_order_logistics"."logistics_state" IS '物流状态';
COMMENT ON COLUMN "trade_order_logistics"."logistics_remark" IS '物流备注';
COMMENT ON TABLE "trade_order_logistics" IS '订单发货物流信息表';

-- ----------------------------
-- Primary Key structure for table trade_order_logistics
-- ----------------------------
ALTER TABLE "trade_order_logistics" ADD CONSTRAINT "trade_order_logistics_pkey" PRIMARY KEY ("order_id","express_num");


-- ----------------------------
-- Table structure for trade_logistics_map_sub
-- ----------------------------
DROP TABLE IF EXISTS "trade_logistics_map_sub";
CREATE TABLE "trade_logistics_map_sub" (
  "order_id" varchar(50) NOT NULL,
  "number" varchar(200) NOT NULL,
  "buyer_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "store_id" int8 NOT NULL,
  "key" varchar(200) NOT NULL,
  "company" varchar(200) NOT NULL,
  "from" varchar(200) NOT NULL,
  "to" varchar(200) NOT NULL,
  "callbackurl" varchar(200) NOT NULL,
  "salt" varchar(50) NOT NULL DEFAULT '',
  "phone" varchar(50) NOT NULL DEFAULT '',
  "mapConfigKey" varchar(50) NOT NULL DEFAULT '',
  "resultv2" varchar(50) NOT NULL DEFAULT '5',
  "return_code" varchar(50) NOT NULL DEFAULT '',
  "message" varchar(200) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "trade_logistics_map_sub"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_logistics_map_sub"."buyer_store_id" IS '申请人店铺编号';
COMMENT ON COLUMN "trade_logistics_map_sub"."buyer_id" IS '申请人';
COMMENT ON COLUMN "trade_logistics_map_sub"."store_id" IS '发放人店铺编号';
COMMENT ON COLUMN "trade_logistics_map_sub"."key" IS '授权码';
COMMENT ON COLUMN "trade_logistics_map_sub"."company" IS '订阅的快递公司的编码';
COMMENT ON COLUMN "trade_logistics_map_sub"."number" IS '快递单号';
COMMENT ON COLUMN "trade_logistics_map_sub"."from" IS '寄件地址';
COMMENT ON COLUMN "trade_logistics_map_sub"."to" IS '收件地址';
COMMENT ON COLUMN "trade_logistics_map_sub"."callbackurl" IS '回调接口';
COMMENT ON COLUMN "trade_logistics_map_sub"."salt" IS '签名用随机字符串';
COMMENT ON COLUMN "trade_logistics_map_sub"."phone" IS '收寄件人的移动电话号码';
COMMENT ON COLUMN "trade_logistics_map_sub"."mapConfigKey" IS '地图轨迹模板id';
COMMENT ON COLUMN "trade_logistics_map_sub"."resultv2" IS '表示开通行政区域解析功能。空：关闭（默认），3：开通行政区域解析功能以及物流轨迹增加物流状态名称 5: 开通行政解析功能以及物流轨迹增加物流高级状态名称、状态值并且返回出发、目的及当前城市信息';
COMMENT ON COLUMN "trade_logistics_map_sub"."return_code" IS '返回状态码';
COMMENT ON TABLE "trade_logistics_map_sub" IS '地图轨迹订阅';

-- ----------------------------
-- Primary Key structure for table trade_logistics_map_sub
-- ----------------------------
ALTER TABLE "trade_logistics_map_sub" ADD CONSTRAINT "trade_logistics_map_sub_pkey" PRIMARY KEY ("order_id","number");




-- ----------------------------
-- Table structure for trade_logistics_map_poll
-- ----------------------------
DROP TABLE IF EXISTS "trade_logistics_map_poll";
CREATE TABLE "trade_logistics_map_poll" (
  "order_id" varchar(50) NOT NULL,
  "nu" varchar(50) NOT NULL DEFAULT '',
  "buyer_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "store_id" int8 NOT NULL,
  "xstatus" varchar(200) NOT NULL,
  "xbillstatus" varchar(200) NOT NULL,
  "xmessage" varchar(200) NOT NULL DEFAULT '',
  "message" varchar(200) NOT NULL DEFAULT '',
  "state" int2 NOT NULL DEFAULT 0,
  "status" int2 NOT NULL DEFAULT 0,
  "condition" varchar(50) NOT NULL DEFAULT '',
  "ischeck" int2 NOT NULL DEFAULT 0,
  "com" varchar(50) NOT NULL DEFAULT '',
  "trail_url" text NOT NULL DEFAULT '',
  "arrival_time" varchar(50) NOT NULL DEFAULT '',
  "total_time" varchar(50) NOT NULL DEFAULT '5',
  "remain_time" varchar(50) NOT NULL DEFAULT '',
  "is_loop" bool NOT NULL DEFAULT false,
  "route_info" json NOT NULL DEFAULT '{}',
  "data" json NOT NULL DEFAULT '{}',
  "param" json NOT NULL DEFAULT '{}',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "trade_logistics_map_poll"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_logistics_map_poll"."buyer_store_id" IS '申请人店铺编号';
COMMENT ON COLUMN "trade_logistics_map_poll"."buyer_id" IS '申请人';
COMMENT ON COLUMN "trade_logistics_map_poll"."store_id" IS '发放人店铺编号';
COMMENT ON COLUMN "trade_logistics_map_poll"."xstatus" IS '监控状态:polling:监控中，shutdown:结束，abort:中止，updateall：重新推送';
COMMENT ON COLUMN "trade_logistics_map_poll"."xbillstatus" IS '包括got、sending、check三个状态';
COMMENT ON COLUMN "trade_logistics_map_poll"."xmessage" IS '监控状态相关消息';
COMMENT ON COLUMN "trade_logistics_map_poll"."message" IS '消息体';
COMMENT ON COLUMN "trade_logistics_map_poll"."state" IS '快递单当前状态，默认为0在途，1揽收，2疑难，3签收，4退签，5派件，8清关，14拒签等10个主状态';
COMMENT ON COLUMN "trade_logistics_map_poll"."status" IS '通讯状态';
COMMENT ON COLUMN "trade_logistics_map_poll"."ischeck" IS '是否签收标记，0未签收，1已签收，请忽略，明细状态请参考state字段';
COMMENT ON COLUMN "trade_logistics_map_poll"."com" IS '快递公司编码,一律用小写字母';
COMMENT ON COLUMN "trade_logistics_map_poll"."nu" IS '单号';
COMMENT ON COLUMN "trade_logistics_map_poll"."trail_url" IS '轨迹地图链接';
COMMENT ON COLUMN "trade_logistics_map_poll"."arrival_time" IS '预计到达时间';
COMMENT ON COLUMN "trade_logistics_map_poll"."total_time" IS '平均耗时';
COMMENT ON COLUMN "trade_logistics_map_poll"."remain_time" IS '到达还需多少时间';
COMMENT ON COLUMN "trade_logistics_map_poll"."is_loop" IS '是否存在环路';
COMMENT ON TABLE "trade_logistics_map_poll" IS '地图轨迹推送';

-- ----------------------------
-- Primary Key structure for table trade_logistics_map_poll
-- ----------------------------
ALTER TABLE "trade_logistics_map_poll" ADD CONSTRAINT "trade_logistics_map_poll_pkey" PRIMARY KEY ("order_id","nu");
-- ----------------------------
-- Table structure for trade_order_return
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_return";
CREATE TABLE "trade_order_return" (
  "return_id" varchar(50) NOT NULL DEFAULT '',
  "service_type_id" int2 NOT NULL DEFAULT 2,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "return_refund_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "return_refund_point" numeric(10,2) NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "buyer_user_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "return_add_time" int8 NOT NULL DEFAULT 0,
  "return_reason_id" int8 NOT NULL DEFAULT 0,
  "return_buyer_message" varchar(300) NOT NULL DEFAULT '',
  "return_addr_contacter" varchar(30) NOT NULL DEFAULT '',
  "return_tel" varchar(20) NOT NULL DEFAULT '',
  "return_addr" varchar(150) NOT NULL DEFAULT '',
  "return_post_code" int4 NOT NULL DEFAULT 0,
  "express_id" int2 NOT NULL DEFAULT 0,
  "return_tracking_name" varchar(30) NOT NULL DEFAULT '',
  "return_tracking_number" varchar(30) NOT NULL DEFAULT '',
  "plantform_return_state_id" int4 NOT NULL DEFAULT 3180,
  "return_state_id" int4 NOT NULL DEFAULT 0,
  "return_is_paid" bool NOT NULL DEFAULT false,
  "return_is_shipping_fee" bool NOT NULL DEFAULT false,
  "return_shipping_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "return_flag" int2 NOT NULL DEFAULT 1,
  "return_type" int2 NOT NULL DEFAULT 1,
  "return_order_lock" int2 NOT NULL DEFAULT 1,
  "return_item_state_id" int4 NOT NULL DEFAULT 2030,
  "return_store_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "return_store_message" varchar(300) NOT NULL DEFAULT '',
  "return_commision_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "return_finish_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "return_platform_message" varchar(255) NOT NULL DEFAULT '',
  "return_is_settlemented" int2 NOT NULL DEFAULT 0,
  "return_settlement_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "return_channel_code" varchar(255) NOT NULL DEFAULT '',
  "return_channel_flag" int2 NOT NULL DEFAULT 0,
  "return_channel_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "return_channel_trans_id" varchar(255) NOT NULL DEFAULT '',
  "deposit_trade_no" varchar(255) NOT NULL DEFAULT '',
  "payment_channel_id" int4 NOT NULL DEFAULT 0,
  "trade_payment_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "return_contact_name" varchar(10) NOT NULL DEFAULT '',
  "return_store_user_id" int8 NOT NULL DEFAULT 0,
  "return_withdraw_confirm" int2 NOT NULL DEFAULT 0,
  "return_financial_confirm" int2 NOT NULL DEFAULT 0,
  "return_financial_confirm_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "subsite_id"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_order_return"."return_id" IS '退单号';
COMMENT ON COLUMN "trade_order_return"."service_type_id" IS '服务类型(ENUM):1-退款;2-退货;3-换货;4-维修';
COMMENT ON COLUMN "trade_order_return"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_return"."return_refund_amount" IS '退款金额';
COMMENT ON COLUMN "trade_order_return"."return_refund_point" IS '积分部分';
COMMENT ON COLUMN "trade_order_return"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_order_return"."buyer_user_id" IS '买家编号';
COMMENT ON COLUMN "trade_order_return"."buyer_store_id" IS '买家是否有店铺';
COMMENT ON COLUMN "trade_order_return"."return_add_time" IS '添加时间';
COMMENT ON COLUMN "trade_order_return"."return_reason_id" IS '退款理由编号';
COMMENT ON COLUMN "trade_order_return"."return_buyer_message" IS '买家退货备注';
COMMENT ON COLUMN "trade_order_return"."return_addr_contacter" IS '收货人';
COMMENT ON COLUMN "trade_order_return"."return_tel" IS '联系电话';
COMMENT ON COLUMN "trade_order_return"."return_addr" IS '收货地址详情';
COMMENT ON COLUMN "trade_order_return"."return_post_code" IS '邮编';
COMMENT ON COLUMN "trade_order_return"."express_id" IS '物流公司编号';
COMMENT ON COLUMN "trade_order_return"."return_tracking_name" IS '物流名称';
COMMENT ON COLUMN "trade_order_return"."return_tracking_number" IS '物流单号';
COMMENT ON COLUMN "trade_order_return"."plantform_return_state_id" IS '申请状态平台(ENUM):3180-未申请;3181-待处理;3182-为已完成';
COMMENT ON COLUMN "trade_order_return"."return_state_id" IS '卖家处理状态(ENUM): 3100-【客户】提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-客户】收款确认;3125-完成';
COMMENT ON COLUMN "trade_order_return"."return_is_paid" IS '退款完成';
COMMENT ON COLUMN "trade_order_return"."return_is_shipping_fee" IS '退货类型(BOOL): 0-退款单;1-退运费单';
COMMENT ON COLUMN "trade_order_return"."return_shipping_fee" IS '退运费额度';
COMMENT ON COLUMN "trade_order_return"."return_flag" IS '退货类型(ENUM): 0-不用退货;1-需要退货';
COMMENT ON COLUMN "trade_order_return"."return_type" IS '申请类型(ENUM): 1-退款申请; 2-退货申请; 3-虚拟退款  ';
COMMENT ON COLUMN "trade_order_return"."return_order_lock" IS '订单锁定类型(BOOL):1-不用锁定;2-需要锁定';
COMMENT ON COLUMN "trade_order_return"."return_item_state_id" IS '物流状态(LIST):2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;';
COMMENT ON COLUMN "trade_order_return"."return_store_time" IS '商家处理时间';
COMMENT ON COLUMN "trade_order_return"."return_store_message" IS '商家备注';
COMMENT ON COLUMN "trade_order_return"."return_commision_fee" IS '退还佣金';
COMMENT ON COLUMN "trade_order_return"."return_finish_time" IS '退款完成时间';
COMMENT ON COLUMN "trade_order_return"."return_platform_message" IS '平台留言';
COMMENT ON COLUMN "trade_order_return"."return_is_settlemented" IS '订单是否结算(BOOL): 0-未结算; 1-已结算';
COMMENT ON COLUMN "trade_order_return"."return_settlement_time" IS '订单结算时间';
COMMENT ON COLUMN "trade_order_return"."return_channel_code" IS '退款渠道(ENUM):money-余额;alipay-支付宝;wx_native-微信';
COMMENT ON COLUMN "trade_order_return"."return_channel_flag" IS '渠道是否退款(ENUM): 0-待退; 1-已退; 2-异常';
COMMENT ON COLUMN "trade_order_return"."return_channel_time" IS '渠道退款时间';
COMMENT ON COLUMN "trade_order_return"."return_channel_trans_id" IS '渠道退款单号';
COMMENT ON COLUMN "trade_order_return"."deposit_trade_no" IS '交易号';
COMMENT ON COLUMN "trade_order_return"."payment_channel_id" IS '支付渠道';
COMMENT ON COLUMN "trade_order_return"."trade_payment_amount" IS '实付金额:在线支付金额';
COMMENT ON COLUMN "trade_order_return"."return_contact_name" IS '联系人';
COMMENT ON COLUMN "trade_order_return"."return_store_user_id" IS '审核人员id';
COMMENT ON COLUMN "trade_order_return"."return_withdraw_confirm" IS '提现审核(BOOL):0-未审核; 1-已审核';
COMMENT ON COLUMN "trade_order_return"."return_financial_confirm" IS '退款财务确认(BOOL):0-未确认; 1-已确认';
COMMENT ON COLUMN "trade_order_return"."return_financial_confirm_time" IS '退款财务确认时间';
COMMENT ON COLUMN "trade_order_return"."subsite_id" IS '所属分站:0-总站';
COMMENT ON TABLE "trade_order_return" IS '退款退货表-发货退货,卖家也可以决定不退货退款，买家申请退款不支持。卖家可以主动退款。';

-- ----------------------------
-- Table structure for trade_order_return_item
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_return_item";
CREATE TABLE "trade_order_return_item" (
  "order_return_item_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "return_id" varchar(50) NOT NULL DEFAULT '',
  "order_item_id" int8 NOT NULL DEFAULT 0,
  "return_item_num" int4 NOT NULL DEFAULT 0,
  "return_item_store_remark" varchar(255) NOT NULL DEFAULT '',
  "return_reason_id" int4 NOT NULL DEFAULT 0,
  "return_item_note" varchar(255) NOT NULL DEFAULT '',
  "return_item_subtotal" numeric(10,2) NOT NULL DEFAULT 0,
  "return_item_commision_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "return_item_image" varchar(1024) NOT NULL DEFAULT '',
  "return_state_id"int4 NOT NULL DEFAULT 3105
)
;
COMMENT ON COLUMN "trade_order_return_item"."order_return_item_id" IS '编号';
COMMENT ON COLUMN "trade_order_return_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_return_item"."return_id" IS '退单号';
COMMENT ON COLUMN "trade_order_return_item"."order_item_id" IS '订单项目编号';
COMMENT ON COLUMN "trade_order_return_item"."return_item_num" IS '退货商品数量';
COMMENT ON COLUMN "trade_order_return_item"."return_item_store_remark" IS '商家备注';
COMMENT ON COLUMN "trade_order_return_item"."return_reason_id" IS '退款理由';
COMMENT ON COLUMN "trade_order_return_item"."return_item_note" IS '退货申请原因';
COMMENT ON COLUMN "trade_order_return_item"."return_item_subtotal" IS '退款总额';
COMMENT ON COLUMN "trade_order_return_item"."return_item_commision_fee" IS '退款佣金总额';
COMMENT ON COLUMN "trade_order_return_item"."return_item_image" IS '退款凭据(DOT)';
COMMENT ON COLUMN "trade_order_return_item"."return_state_id" IS '卖家处理状态(ENUM): 3100-【客户】提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-客户】收款确认;3125-完成';
COMMENT ON TABLE "trade_order_return_item" IS '订单退货详情表';

-- ----------------------------
-- Table structure for trade_order_return_reason
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_return_reason";
CREATE TABLE "trade_order_return_reason" (
  "return_reason_id" SERIAL8 NOT NULL,
  "return_reason_name" varchar(255) NOT NULL DEFAULT '',
  "return_reason_sort"int4 NOT NULL DEFAULT 225
)
;
COMMENT ON COLUMN "trade_order_return_reason"."return_reason_id" IS '售后编号';
COMMENT ON COLUMN "trade_order_return_reason"."return_reason_name" IS '售后理由';
COMMENT ON COLUMN "trade_order_return_reason"."return_reason_sort" IS '售后排序';
COMMENT ON TABLE "trade_order_return_reason" IS '退货原因表';

-- ----------------------------
-- Table structure for trade_order_state_log
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_state_log";
CREATE TABLE "trade_order_state_log" (
  "order_state_log_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_state_id" int4 NOT NULL DEFAULT 0,
  "order_state_pre_id" int4 NOT NULL DEFAULT 0,
  "order_state_type" varchar(50) NOT NULL DEFAULT '',
  "order_state_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_account" varchar(50) NOT NULL DEFAULT '',
  "order_state_note" varchar(50) NOT NULL DEFAULT '',
  "order_state_is_sync" bool NOT NULL DEFAULT false
)
;
COMMENT ON COLUMN "trade_order_state_log"."order_state_log_id" IS '状态编号';
COMMENT ON COLUMN "trade_order_state_log"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_state_log"."order_state_id" IS '订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;';
COMMENT ON COLUMN "trade_order_state_log"."order_state_pre_id" IS '订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;';
COMMENT ON COLUMN "trade_order_state_log"."order_state_type" IS '操作类别';
COMMENT ON COLUMN "trade_order_state_log"."order_state_time" IS '操作时间';
COMMENT ON COLUMN "trade_order_state_log"."user_id" IS '操作用户';
COMMENT ON COLUMN "trade_order_state_log"."user_account" IS '操作账号';
COMMENT ON COLUMN "trade_order_state_log"."order_state_note" IS '操作备注';
COMMENT ON COLUMN "trade_order_state_log"."order_state_is_sync" IS '是否同步(BOOL):0-否;1-是';
COMMENT ON TABLE "trade_order_state_log" IS '订单状态记录表';

-- ----------------------------
-- Table structure for trade_user_cart
-- ----------------------------
DROP TABLE IF EXISTS "trade_user_cart";
CREATE TABLE "trade_user_cart" (
  "cart_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "chain_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "cart_quantity" int8 NOT NULL DEFAULT 1,
  "cart_type" int4 NOT NULL DEFAULT 1,
  "activity_id" int8 NOT NULL DEFAULT 0,
  "activity_item_id" int8 NOT NULL DEFAULT 0,
  "cart_select" bool NOT NULL DEFAULT true,
  "cart_ttl" numeric(20,0) NOT NULL DEFAULT 0,
  "cart_time" numeric(20,0) NOT NULL DEFAULT 0,
  "cart_file" varchar(255) NOT NULL DEFAULT '',
  "version"int8 NOT NULL DEFAULT 0
)
;
COMMENT ON COLUMN "trade_user_cart"."cart_id" IS '编号';
COMMENT ON COLUMN "trade_user_cart"."user_id" IS '买家编号';
COMMENT ON COLUMN "trade_user_cart"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_user_cart"."chain_id" IS '门店编号';
COMMENT ON COLUMN "trade_user_cart"."product_id" IS '产品编号';
COMMENT ON COLUMN "trade_user_cart"."item_id" IS '商品编号';
COMMENT ON COLUMN "trade_user_cart"."cart_quantity" IS '购买商品数量';
COMMENT ON COLUMN "trade_user_cart"."cart_type" IS '购买类型(ENUM):1-购买; 2-积分兑换; 3-赠品; 4-活动促销';
COMMENT ON COLUMN "trade_user_cart"."activity_id" IS '活动Id-加价购等等加入购物的需要提示';
COMMENT ON COLUMN "trade_user_cart"."activity_item_id" IS '加入购物车所属活动Item编号';
COMMENT ON COLUMN "trade_user_cart"."cart_select" IS '选中状态(BOOL):0-未选;1-已选';
COMMENT ON COLUMN "trade_user_cart"."cart_ttl" IS '有效时间戳';
COMMENT ON COLUMN "trade_user_cart"."cart_time" IS '添加时间戳';
COMMENT ON COLUMN "trade_user_cart"."cart_file" IS '文件';
COMMENT ON COLUMN "trade_user_cart"."version" IS '版本';
COMMENT ON TABLE "trade_user_cart" IS '购物车表';


DROP TABLE IF EXISTS "pay_yeepay_merchant";
CREATE TABLE "pay_yeepay_merchant"
(
  "mer_id"               SERIAL8       NOT NULL,
  "store_id"             int8          NOT NULL DEFAULT 0,
  "user_id"              int8          NOT NULL DEFAULT 0,
  "merchant_no"          int8          NOT NULL DEFAULT 0,
  "application_no"       varchar(64)   NOT NULL DEFAULT '',
  "request_no"           varchar(64)   NOT NULL DEFAULT '',
  "application_status"   varchar(64)   NOT NULL DEFAULT '',
  "agreement_sign_url"   varchar(256)  NOT NULL DEFAULT '',
  "progress_description" varchar(128)  NOT NULL DEFAULT '',
  "audit_opinion"        varchar(1024) NOT NULL DEFAULT '',
  "merchant_status"      varchar(64)   NOT NULL DEFAULT '',
  "reason_list"          varchar(128)  NOT NULL DEFAULT '',
  "notify_text"          text NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("mer_id")
)
;
COMMENT ON COLUMN "pay_yeepay_merchant"."mer_id" IS '自增 id';
COMMENT ON COLUMN "pay_yeepay_merchant"."store_id" IS '店铺 id';
COMMENT ON COLUMN "pay_yeepay_merchant"."user_id" IS '操作用户 id';
COMMENT ON COLUMN "pay_yeepay_merchant"."merchant_no" IS '入网生成的易宝内部商户编号';
COMMENT ON COLUMN "pay_yeepay_merchant"."application_no" IS '入网申请单编号';
COMMENT ON COLUMN "pay_yeepay_merchant"."request_no" IS '入网请求号';
COMMENT ON COLUMN "pay_yeepay_merchant"."application_status" IS '申请状态 REVIEWING:申请审核中 REVIEW_BACK:申请已驳回 AGREEMENT_SIGNING:协议待签署 BUSINESS_OPENING:业务开通中 COMPLETED:申请已完成';
COMMENT ON COLUMN "pay_yeepay_merchant"."agreement_sign_url" IS '当申请状态为“协议待签署”时，回调给商户该协议签署地址';
COMMENT ON COLUMN "pay_yeepay_merchant"."audit_opinion" IS '“申请已驳回”或者“申请已完成”时，回传的审核意见';
COMMENT ON COLUMN "pay_yeepay_merchant"."progress_description" IS '当申请状态为“真实性验证中”时，回调给商户入网进度说明。\"REMIT_AUTH\"(待打款验资)';
COMMENT ON COLUMN "pay_yeepay_merchant"."merchant_status" IS '商户状态 ACTIVE：活跃中 FROZEN：已冻结 OPERATION_EXCEPTION：运营异常';
COMMENT ON COLUMN "pay_yeepay_merchant"."reason_list" IS '运营异常原因 SILENT_MERCHANT：沉默商户 INSPECTION_EXCEPTION：巡检异常 SUPPLEMENTARY_MATERIAL_TIMEOUT：后补材料超时 AGGREEMENT_NOT_RECEIVE：协议未回 OTHER：其他';
COMMENT ON COLUMN "pay_yeepay_merchant"."notify_text" IS '易宝回调信息';
COMMENT ON TABLE "pay_yeepay_merchant" IS '易宝申请开户表';

-- ----------------------------
-- Indexes structure for table account_user_base
-- ----------------------------
CREATE UNIQUE INDEX "user_base_user_account" ON "account_user_base" USING btree (
  "user_account" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_base
-- ----------------------------
ALTER TABLE "account_user_base" ADD CONSTRAINT "account_user_base_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Indexes structure for table account_user_bind_connect
-- ----------------------------
CREATE UNIQUE INDEX "user_bind_connect_bind_type" ON "account_user_bind_connect" USING btree (
  "bind_type" ASC NULLS LAST,
  "bind_id" ASC NULLS LAST,
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_bind_connect
-- ----------------------------
ALTER TABLE "account_user_bind_connect" ADD CONSTRAINT "account_user_bind_connect_pkey" PRIMARY KEY ("bind_id");

-- ----------------------------
-- Indexes structure for table account_user_block
-- ----------------------------
CREATE UNIQUE INDEX "user_block_user_id" ON "account_user_block" USING btree (
  "user_id" ASC NULLS LAST,
  "black_id" ASC NULLS LAST
);

-- ----------------------------
-- Indexes structure for table account_user_delivery_address
-- ----------------------------
CREATE INDEX "user_delivery_address_user_id" ON "account_user_delivery_address" USING btree (
  "user_id" ASC NULLS LAST,
  "ud_is_default" ASC NULLS LAST
);

-- ----------------------------
-- Indexes structure for table account_user_distribution
-- ----------------------------
CREATE INDEX "user_distribution_user_parent_id" ON "account_user_distribution" USING btree (
  "user_parent_id" ASC NULLS LAST,
  "user_time" ASC NULLS LAST
);
CREATE INDEX "user_distribution_user_time" ON "account_user_distribution" USING btree (
  "user_time" ASC NULLS LAST
);

-- ----------------------------
-- Indexes structure for table account_user_friend
-- ----------------------------
CREATE UNIQUE INDEX "user_friend_user_id" ON "account_user_friend" USING btree (
  "user_id" ASC NULLS LAST,
  "friend_id" ASC NULLS LAST
);

-- ----------------------------
-- Indexes structure for table account_user_group
-- ----------------------------
CREATE INDEX "user_group_group_name" ON "account_user_group" USING btree (
  "group_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_group
-- ----------------------------
ALTER TABLE "account_user_group" ADD CONSTRAINT "account_user_group_pkey" PRIMARY KEY ("group_id");

-- ----------------------------
-- Indexes structure for table account_user_group_rel
-- ----------------------------
CREATE UNIQUE INDEX "user_group_rel_group_name" ON "account_user_group_rel" USING btree (
  "group_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_group_rel
-- ----------------------------
ALTER TABLE "account_user_group_rel" ADD CONSTRAINT "account_user_group_rel_pkey" PRIMARY KEY ("group_rel_id");

-- ----------------------------
-- Primary Key structure for table account_user_history
-- ----------------------------
ALTER TABLE "account_user_history" ADD CONSTRAINT "account_user_history_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Primary Key structure for table account_user_info
-- ----------------------------
ALTER TABLE "account_user_info" ADD CONSTRAINT "account_user_info_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Indexes structure for table account_user_invoice
-- ----------------------------
CREATE INDEX "user_invoice_user_id" ON "account_user_invoice" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_invoice
-- ----------------------------
ALTER TABLE "account_user_invoice" ADD CONSTRAINT "account_user_invoice_pkey" PRIMARY KEY ("user_invoice_id");

-- ----------------------------
-- Primary Key structure for table account_user_level
-- ----------------------------
ALTER TABLE "account_user_level" ADD CONSTRAINT "account_user_level_pkey" PRIMARY KEY ("user_level_id");

-- ----------------------------
-- Primary Key structure for table account_user_level_log
-- ----------------------------
ALTER TABLE "account_user_level_log" ADD CONSTRAINT "account_user_level_log_pkey" PRIMARY KEY ("user_level_log_id");

-- ----------------------------
-- Indexes structure for table account_user_login
-- ----------------------------
CREATE INDEX "user_login_user_reg_date" ON "account_user_login" USING btree (
  "user_reg_date" ASC NULLS LAST
);
CREATE INDEX "user_login_user_reg_time" ON "account_user_login" USING btree (
  "user_reg_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_login
-- ----------------------------
ALTER TABLE "account_user_login" ADD CONSTRAINT "account_user_login_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Indexes structure for table account_user_login_history
-- ----------------------------
CREATE INDEX "user_login_history_user_id" ON "account_user_login_history" USING btree (
  "user_id" ASC NULLS LAST
);
CREATE INDEX "user_login_history_user_login_ip" ON "account_user_login_history" USING btree (
  "user_login_ip" ASC NULLS LAST,
  "user_login_state" ASC NULLS LAST,
  "user_login_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_login_history
-- ----------------------------
ALTER TABLE "account_user_login_history" ADD CONSTRAINT "account_user_login_history_pkey" PRIMARY KEY ("user_login_history_id");

-- ----------------------------
-- Indexes structure for table account_user_message
-- ----------------------------
CREATE INDEX "user_message_from_member_id" ON "account_user_message" USING btree (
  "user_other_id" ASC NULLS LAST
);
CREATE INDEX "user_message_to_member_id" ON "account_user_message" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_message
-- ----------------------------
ALTER TABLE "account_user_message" ADD CONSTRAINT "account_user_message_pkey" PRIMARY KEY ("message_id");

-- ----------------------------
-- Primary Key structure for table account_user_sns
-- ----------------------------
ALTER TABLE "account_user_sns" ADD CONSTRAINT "account_user_sns_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Indexes structure for table account_user_tag_base
-- ----------------------------
CREATE INDEX "user_tag_base_tag_group_id" ON "account_user_tag_base" USING btree (
  "tag_group_id" ASC NULLS LAST,
  "tag_sort" ASC NULLS LAST,
  "tag_enable" ASC NULLS LAST
);
CREATE INDEX "user_tag_base_tag_title" ON "account_user_tag_base" USING btree (
  "tag_title" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_tag_base
-- ----------------------------
ALTER TABLE "account_user_tag_base" ADD CONSTRAINT "account_user_tag_base_pkey" PRIMARY KEY ("tag_id");

-- ----------------------------
-- Indexes structure for table account_user_tag_group
-- ----------------------------
CREATE INDEX "user_tag_group_index_name" ON "account_user_tag_group" USING btree (
  "tag_group_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_tag_group
-- ----------------------------
ALTER TABLE "account_user_tag_group" ADD CONSTRAINT "account_user_tag_group_pkey" PRIMARY KEY ("tag_group_id");

-- ----------------------------
-- Indexes structure for table account_user_zone
-- ----------------------------
CREATE UNIQUE INDEX "user_zone_group_name" ON "account_user_zone" USING btree (
  "zone_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_zone
-- ----------------------------
ALTER TABLE "account_user_zone" ADD CONSTRAINT "account_user_zone_pkey" PRIMARY KEY ("zone_id");

-- ----------------------------
-- Indexes structure for table account_user_zone_message
-- ----------------------------
CREATE INDEX "user_zone_message_from_member_id" ON "account_user_zone_message" USING btree (
  "zone_id" ASC NULLS LAST
);
CREATE INDEX "user_zone_message_to_member_id" ON "account_user_zone_message" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table account_user_zone_message
-- ----------------------------
ALTER TABLE "account_user_zone_message" ADD CONSTRAINT "account_user_zone_message_pkey" PRIMARY KEY ("zone_message_id");

-- ----------------------------
-- Primary Key structure for table account_user_zone_rel
-- ----------------------------
ALTER TABLE "account_user_zone_rel" ADD CONSTRAINT "account_user_zone_rel_pkey" PRIMARY KEY ("zone_rel_id");

-- ----------------------------
-- Indexes structure for table admin_menu_base
-- ----------------------------
CREATE INDEX "menu_base_menu_path" ON "admin_menu_base" USING btree (
  "menu_path" ASC NULLS LAST,
  "menu_type" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table admin_menu_base
-- ----------------------------
ALTER TABLE "admin_menu_base" ADD CONSTRAINT "admin_menu_base_pkey" PRIMARY KEY ("menu_id");

-- ----------------------------
-- Primary Key structure for table admin_user_admin
-- ----------------------------
ALTER TABLE "admin_user_admin" ADD CONSTRAINT "admin_user_admin_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Primary Key structure for table admin_user_role
-- ----------------------------
ALTER TABLE "admin_user_role" ADD CONSTRAINT "admin_user_role_pkey" PRIMARY KEY ("user_role_id");

-- ----------------------------
-- Primary Key structure for table cms_article_analytics
-- ----------------------------
ALTER TABLE "cms_article_analytics" ADD CONSTRAINT "cms_article_analytics_pkey" PRIMARY KEY ("article_id");

-- ----------------------------
-- Indexes structure for table cms_article_attachment
-- ----------------------------
CREATE INDEX "article_attachment_article_author" ON "cms_article_attachment" USING btree (
  "user_id" ASC NULLS LAST
);
CREATE INDEX "article_attachment_article_name" ON "cms_article_attachment" USING btree (
  "attachment_name" ASC NULLS LAST
);
CREATE INDEX "article_attachment_type_status_date" ON "cms_article_attachment" USING btree (
  "attachment_time" ASC NULLS LAST,
  "attachment_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_attachment
-- ----------------------------
ALTER TABLE "cms_article_attachment" ADD CONSTRAINT "cms_article_attachment_pkey" PRIMARY KEY ("attachment_id");

-- ----------------------------
-- Indexes structure for table cms_article_base
-- ----------------------------
CREATE INDEX "article_base_article_sort" ON "cms_article_base" USING btree (
  "user_id" ASC NULLS LAST,
  "category_id" ASC NULLS LAST,
  "article_status" ASC NULLS LAST
);
CREATE UNIQUE INDEX "article_base_article_title" ON "cms_article_base" USING btree (
  "article_title" ASC NULLS LAST
);
CREATE INDEX "article_base_category_id" ON "cms_article_base" USING btree (
  "category_id" ASC NULLS LAST,
  "article_sort" ASC NULLS LAST
);
CREATE INDEX "article_base_category_id_2" ON "cms_article_base" USING btree (
  "category_id" ASC NULLS LAST,
  "article_type" ASC NULLS LAST,
  "article_status" ASC NULLS LAST,
  "article_sort" ASC NULLS LAST
);
CREATE INDEX "article_base_category_id_3" ON "cms_article_base" USING btree (
  "category_id" ASC NULLS LAST,
  "article_status" ASC NULLS LAST,
  "article_sort" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_base
-- ----------------------------
ALTER TABLE "cms_article_base" ADD CONSTRAINT "cms_article_base_pkey" PRIMARY KEY ("article_id");

-- ----------------------------
-- Indexes structure for table cms_article_category
-- ----------------------------
CREATE UNIQUE INDEX "article_category_category_name" ON "cms_article_category" USING btree (
  "category_name" ASC NULLS LAST
);
CREATE INDEX "article_category_category_parent_id" ON "cms_article_category" USING btree (
  "category_parent_id" ASC NULLS LAST,
  "category_order" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_category
-- ----------------------------
ALTER TABLE "cms_article_category" ADD CONSTRAINT "cms_article_category_pkey" PRIMARY KEY ("category_id");

-- ----------------------------
-- Indexes structure for table cms_article_category_relationship
-- ----------------------------
CREATE INDEX "article_category_relationship_article_id" ON "cms_article_category_relationship" USING btree (
  "article_id" ASC NULLS LAST
);
CREATE INDEX "article_category_relationship_article_status" ON "cms_article_category_relationship" USING btree (
  "article_status" ASC NULLS LAST
);
CREATE INDEX "article_category_relationship_category_id" ON "cms_article_category_relationship" USING btree (
  "category_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_category_relationship
-- ----------------------------
ALTER TABLE "cms_article_category_relationship" ADD CONSTRAINT "cms_article_category_relationship_pkey" PRIMARY KEY ("category_relationship_id");

-- ----------------------------
-- Indexes structure for table cms_article_comment
-- ----------------------------
CREATE INDEX "article_comment_comment_approved_date_gmt" ON "cms_article_comment" USING btree (
  "comment_approved" ASC NULLS LAST
);
CREATE INDEX "article_comment_comment_parent" ON "cms_article_comment" USING btree (
  "comment_parent_id" ASC NULLS LAST
);
CREATE INDEX "article_comment_comment_post_id" ON "cms_article_comment" USING btree (
  "article_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_comment
-- ----------------------------
ALTER TABLE "cms_article_comment" ADD CONSTRAINT "cms_article_comment_pkey" PRIMARY KEY ("comment_id");

-- ----------------------------
-- Indexes structure for table cms_article_comment_helpful
-- ----------------------------
CREATE INDEX "article_comment_helpful_goods_evaluation_comment_ibfk_1" ON "cms_article_comment_helpful" USING btree (
  "comment_id" ASC NULLS LAST
);
CREATE INDEX "article_comment_helpful_goods_evaluation_comment_ibfk_2" ON "cms_article_comment_helpful" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_comment_reply
-- ----------------------------
ALTER TABLE "cms_article_comment_reply" ADD CONSTRAINT "cms_article_comment_reply_pkey" PRIMARY KEY ("comment_reply_id");

-- ----------------------------
-- Indexes structure for table cms_article_comment_reply_helpful
-- ----------------------------
CREATE INDEX "article_comment_reply_helpful_goods_evaluation_comment_ibfk_1" ON "cms_article_comment_reply_helpful" USING btree (
  "comment_reply_id" ASC NULLS LAST
);
CREATE INDEX "article_comment_reply_helpful_goods_evaluation_comment_ibfk_2" ON "cms_article_comment_reply_helpful" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_comment_reply_helpful
-- ----------------------------
ALTER TABLE "cms_article_comment_reply_helpful" ADD CONSTRAINT "cms_article_comment_reply_helpful_pkey" PRIMARY KEY ("comment_reply_id");

-- ----------------------------
-- Primary Key structure for table cms_article_group
-- ----------------------------
ALTER TABLE "cms_article_group" ADD CONSTRAINT "cms_article_group_pkey" PRIMARY KEY ("article_group_id");

-- ----------------------------
-- Indexes structure for table cms_article_id_number
-- ----------------------------
CREATE INDEX "article_id_number_type_status_date" ON "cms_article_id_number" USING btree (
  "article_time" ASC NULLS LAST,
  "article_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_id_number
-- ----------------------------
ALTER TABLE "cms_article_id_number" ADD CONSTRAINT "cms_article_id_number_pkey" PRIMARY KEY ("article_id");

-- ----------------------------
-- Primary Key structure for table cms_article_read
-- ----------------------------
ALTER TABLE "cms_article_read" ADD CONSTRAINT "cms_article_read_pkey" PRIMARY KEY ("read_id");

-- ----------------------------
-- Primary Key structure for table cms_article_recommend
-- ----------------------------
ALTER TABLE "cms_article_recommend" ADD CONSTRAINT "cms_article_recommend_pkey" PRIMARY KEY ("recommend_id");

-- ----------------------------
-- Primary Key structure for table cms_article_reply
-- ----------------------------
ALTER TABLE "cms_article_reply" ADD CONSTRAINT "cms_article_reply_pkey" PRIMARY KEY ("article_reply_id");

-- ----------------------------
-- Primary Key structure for table cms_article_tag
-- ----------------------------
ALTER TABLE "cms_article_tag" ADD CONSTRAINT "cms_article_tag_pkey" PRIMARY KEY ("tag_id");

-- ----------------------------
-- Indexes structure for table cms_article_tag_relationship
-- ----------------------------
CREATE INDEX "article_tag_relationship_term_taxonomy_id" ON "cms_article_tag_relationship" USING btree (
  "tag_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table cms_article_tag_relationship
-- ----------------------------
ALTER TABLE "cms_article_tag_relationship" ADD CONSTRAINT "cms_article_tag_relationship_pkey" PRIMARY KEY ("tag_relationship_id");

-- ----------------------------
-- Primary Key structure for table invoicing_stock_bill
-- ----------------------------
ALTER TABLE "invoicing_stock_bill" ADD CONSTRAINT "invoicing_stock_bill_pkey" PRIMARY KEY ("stock_bill_id");

-- ----------------------------
-- Primary Key structure for table invoicing_stock_bill_item
-- ----------------------------
ALTER TABLE "invoicing_stock_bill_item" ADD CONSTRAINT "invoicing_stock_bill_item_pkey" PRIMARY KEY ("stock_bill_item_id");

-- ----------------------------
-- Primary Key structure for table invoicing_warehouse_base
-- ----------------------------
ALTER TABLE "invoicing_warehouse_base" ADD CONSTRAINT "invoicing_warehouse_base_pkey" PRIMARY KEY ("warehouse_id");

-- ----------------------------
-- Primary Key structure for table invoicing_warehouse_item
-- ----------------------------
ALTER TABLE "invoicing_warehouse_item" ADD CONSTRAINT "invoicing_warehouse_item_pkey" PRIMARY KEY ("warehouse_item_id");

-- ----------------------------
-- Primary Key structure for table live_user_apply
-- ----------------------------
ALTER TABLE "live_user_apply" ADD CONSTRAINT "live_user_apply_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Primary Key structure for table live_user_room
-- ----------------------------
ALTER TABLE "live_user_room" ADD CONSTRAINT "live_user_room_pkey" PRIMARY KEY ("room_id");


-- ----------------------------
-- Primary Key structure for table marketing_activity_type
-- ----------------------------
ALTER TABLE "marketing_activity_type" ADD CONSTRAINT "marketing_activity_type_pkey" PRIMARY KEY ("activity_type_id");

-- ----------------------------
-- Indexes structure for table o2o_chain_base
-- ----------------------------
CREATE UNIQUE INDEX "chain_base_chain_name" ON "o2o_chain_base" USING btree (
  "chain_name" ASC NULLS LAST
);
CREATE INDEX "chain_base_store_id" ON "o2o_chain_base" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table o2o_chain_base
-- ----------------------------
ALTER TABLE "o2o_chain_base" ADD CONSTRAINT "o2o_chain_base_pkey" PRIMARY KEY ("chain_id");

-- ----------------------------
-- Primary Key structure for table o2o_chain_category
-- ----------------------------
ALTER TABLE "o2o_chain_category" ADD CONSTRAINT "o2o_chain_category_pkey" PRIMARY KEY ("chain_category_id");

-- ----------------------------
-- Indexes structure for table o2o_chain_item
-- ----------------------------
CREATE INDEX "chain_item_category_id" ON "o2o_chain_item" USING btree (
  "category_id" ASC NULLS LAST
);
CREATE INDEX "chain_item_chain_id" ON "o2o_chain_item" USING btree (
  "chain_id" ASC NULLS LAST
);
CREATE INDEX "chain_item_item_id" ON "o2o_chain_item" USING btree (
  "item_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table o2o_chain_item
-- ----------------------------
ALTER TABLE "o2o_chain_item" ADD CONSTRAINT "o2o_chain_item_pkey" PRIMARY KEY ("chain_item_id");

-- ----------------------------
-- Indexes structure for table o2o_chain_user
-- ----------------------------
CREATE INDEX "chain_user_chain_id" ON "o2o_chain_user" USING btree (
  "chain_id" ASC NULLS LAST
);
CREATE INDEX "chain_user_store_id" ON "o2o_chain_user" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "chain_user_user_id" ON "o2o_chain_user" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table o2o_chain_user
-- ----------------------------
ALTER TABLE "o2o_chain_user" ADD CONSTRAINT "o2o_chain_user_pkey" PRIMARY KEY ("chain_user_id");

-- ----------------------------
-- Primary Key structure for table pay_base_bank
-- ----------------------------
ALTER TABLE "pay_base_bank" ADD CONSTRAINT "pay_base_bank_pkey" PRIMARY KEY ("bank_id");

-- ----------------------------
-- Indexes structure for table pay_card_history
-- ----------------------------
CREATE INDEX "card_history_user_id" ON "pay_card_history" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_card_history
-- ----------------------------
ALTER TABLE "pay_card_history" ADD CONSTRAINT "pay_card_history_pkey" PRIMARY KEY ("card_history_id");

-- ----------------------------
-- Indexes structure for table pay_card_info
-- ----------------------------
CREATE INDEX "card_info_card_type_id" ON "pay_card_info" USING btree (
  "card_type_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_card_info
-- ----------------------------
ALTER TABLE "pay_card_info" ADD CONSTRAINT "pay_card_info_pkey" PRIMARY KEY ("card_code");

-- ----------------------------
-- Primary Key structure for table pay_card_type
-- ----------------------------
ALTER TABLE "pay_card_type" ADD CONSTRAINT "pay_card_type_pkey" PRIMARY KEY ("card_type_id");

-- ----------------------------
-- Indexes structure for table pay_consume_combine
-- ----------------------------
CREATE INDEX "consume_combine_order_ids" ON "pay_consume_combine" USING btree (
  "order_ids" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_consume_combine
-- ----------------------------
ALTER TABLE "pay_consume_combine" ADD CONSTRAINT "pay_consume_combine_pkey" PRIMARY KEY ("ctc_id");

-- ----------------------------
-- Indexes structure for table pay_consume_deposit
-- ----------------------------
CREATE UNIQUE INDEX "consume_deposit_deposit_no" ON "pay_consume_deposit" USING btree (
  "deposit_no" ASC NULLS LAST
);
CREATE INDEX "consume_deposit_order_id" ON "pay_consume_deposit" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "consume_deposit_store_id" ON "pay_consume_deposit" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "consume_deposit_user_id" ON "pay_consume_deposit" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_consume_deposit
-- ----------------------------
ALTER TABLE "pay_consume_deposit" ADD CONSTRAINT "pay_consume_deposit_pkey" PRIMARY KEY ("deposit_id");

-- ----------------------------
-- Indexes structure for table pay_consume_record
-- ----------------------------
CREATE INDEX "consume_record_order_id" ON "pay_consume_record" USING btree (
  "order_id" ASC NULLS LAST,
  "trade_type_id" ASC NULLS LAST
);
CREATE INDEX "consume_record_store_id" ON "pay_consume_record" USING btree (
  "store_id" ASC NULLS LAST,
  "trade_type_id" ASC NULLS LAST
);
CREATE INDEX "consume_record_user_id" ON "pay_consume_record" USING btree (
  "user_id" ASC NULLS LAST,
  "trade_type_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_consume_record
-- ----------------------------
ALTER TABLE "pay_consume_record" ADD CONSTRAINT "pay_consume_record_pkey" PRIMARY KEY ("consume_record_id");

-- ----------------------------
-- Indexes structure for table pay_consume_trade
-- ----------------------------
CREATE INDEX "consume_trade_buyer_id" ON "pay_consume_trade" USING btree (
  "buyer_id" ASC NULLS LAST,
  "trade_type_id" ASC NULLS LAST
);
CREATE INDEX "consume_trade_order_id" ON "pay_consume_trade" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "consume_trade_payment_channel_id" ON "pay_consume_trade" USING btree (
  "payment_channel_id" ASC NULLS LAST
);
CREATE INDEX "consume_trade_store_id" ON "pay_consume_trade" USING btree (
  "store_id" ASC NULLS LAST,
  "trade_type_id" ASC NULLS LAST
);
CREATE INDEX "consume_trade_trade_is_paid" ON "pay_consume_trade" USING btree (
  "trade_is_paid" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_consume_trade
-- ----------------------------
ALTER TABLE "pay_consume_trade" ADD CONSTRAINT "pay_consume_trade_pkey" PRIMARY KEY ("consume_trade_id");

-- ----------------------------
-- Indexes structure for table pay_consume_withdraw
-- ----------------------------
CREATE INDEX "consume_withdraw_store_id" ON "pay_consume_withdraw" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "consume_withdraw_user_id" ON "pay_consume_withdraw" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_consume_withdraw
-- ----------------------------
ALTER TABLE "pay_consume_withdraw" ADD CONSTRAINT "pay_consume_withdraw_pkey" PRIMARY KEY ("withdraw_id");

-- ----------------------------
-- Primary Key structure for table pay_distribution_commission
-- ----------------------------
ALTER TABLE "pay_distribution_commission" ADD CONSTRAINT "pay_distribution_commission_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Indexes structure for table pay_distribution_withdraw
-- ----------------------------
CREATE INDEX "distribution_withdraw_user_id" ON "pay_distribution_withdraw" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_distribution_withdraw
-- ----------------------------
ALTER TABLE "pay_distribution_withdraw" ADD CONSTRAINT "pay_distribution_withdraw_pkey" PRIMARY KEY ("duw_id");

-- ----------------------------
-- Primary Key structure for table pay_payment_type
-- ----------------------------
ALTER TABLE "pay_payment_type" ADD CONSTRAINT "pay_payment_type_pkey" PRIMARY KEY ("payment_type_id");

-- ----------------------------
-- Primary Key structure for table pay_recharge_level
-- ----------------------------
ALTER TABLE "pay_recharge_level" ADD CONSTRAINT "pay_recharge_level_pkey" PRIMARY KEY ("recharge_level_id");

-- ----------------------------
-- Primary Key structure for table pay_trade_type
-- ----------------------------
ALTER TABLE "pay_trade_type" ADD CONSTRAINT "pay_trade_type_pkey" PRIMARY KEY ("trade_type_id");

-- ----------------------------
-- Primary Key structure for table pay_user_bank_card
-- ----------------------------
ALTER TABLE "pay_user_bank_card" ADD CONSTRAINT "pay_user_bank_card_pkey" PRIMARY KEY ("user_bank_id");

-- ----------------------------
-- Primary Key structure for table pay_user_exp_history
-- ----------------------------
ALTER TABLE "pay_user_exp_history" ADD CONSTRAINT "pay_user_exp_history_pkey" PRIMARY KEY ("exp_log_id");

-- ----------------------------
-- Primary Key structure for table pay_user_pay
-- ----------------------------
ALTER TABLE "pay_user_pay" ADD CONSTRAINT "pay_user_pay_pkey" PRIMARY KEY ("user_id");

-- ----------------------------
-- Primary Key structure for table pay_store_pay
-- ----------------------------
ALTER TABLE "pay_store_pay" ADD CONSTRAINT "pay_store_pay_pkey" PRIMARY KEY ("store_id");

-- ----------------------------
-- Indexes structure for table pay_user_points_api_history
-- ----------------------------
CREATE INDEX "user_points_api_history_buyer_id" ON "pay_user_points_api_history" USING btree (
  "buyer_id" ASC NULLS LAST,
  "processed" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_user_points_api_history
-- ----------------------------
ALTER TABLE "pay_user_points_api_history" ADD CONSTRAINT "pay_user_points_api_history_pkey" PRIMARY KEY ("id");

-- ----------------------------
-- Indexes structure for table pay_user_points_history
-- ----------------------------
CREATE INDEX "user_points_history_user_id" ON "pay_user_points_history" USING btree (
  "user_id" ASC NULLS LAST,
  "points_type_id" ASC NULLS LAST,
  "points_log_date" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pay_user_points_history
-- ----------------------------
ALTER TABLE "pay_user_points_history" ADD CONSTRAINT "pay_user_points_history_pkey" PRIMARY KEY ("points_log_id");

-- ----------------------------
-- Primary Key structure for table pay_user_resource
-- ----------------------------
ALTER TABLE "pay_user_resource" ADD CONSTRAINT "pay_user_resource_pkey" PRIMARY KEY ("user_id");

ALTER TABLE "pay_store_resource" ADD CONSTRAINT "pay_store_resource_pkey" PRIMARY KEY ("store_id");
-- ----------------------------
-- Indexes structure for table pt_product_ask_base
-- ----------------------------
CREATE INDEX "product_ask_base_ask_question" ON "pt_product_ask_base" USING btree (
  "ask_question" ASC NULLS LAST
);
CREATE INDEX "product_ask_base_product_id" ON "pt_product_ask_base" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "product_ask_base_product_id_2" ON "pt_product_ask_base" USING btree (
  "product_id" ASC NULLS LAST
);
CREATE INDEX "product_ask_base_user_id" ON "pt_product_ask_base" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_ask_base
-- ----------------------------
ALTER TABLE "pt_product_ask_base" ADD CONSTRAINT "pt_product_ask_base_pkey" PRIMARY KEY ("ask_id");

-- ----------------------------
-- Indexes structure for table pt_product_assist
-- ----------------------------
CREATE INDEX "product_assist_type_id" ON "pt_product_assist" USING btree (
  "type_id" ASC NULLS LAST,
  "assist_sort" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_assist
-- ----------------------------
ALTER TABLE "pt_product_assist" ADD CONSTRAINT "pt_product_assist_pkey" PRIMARY KEY ("assist_id");

-- ----------------------------
-- Indexes structure for table pt_product_assist_index
-- ----------------------------
CREATE INDEX "product_assist_index_assist_id" ON "pt_product_assist_index" USING btree (
  "assist_id" ASC NULLS LAST,
  "assist_item_id" ASC NULLS LAST
);
CREATE UNIQUE INDEX "product_assist_index_product_id" ON "pt_product_assist_index" USING btree (
  "product_id" ASC NULLS LAST,
  "assist_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_assist_index
-- ----------------------------
ALTER TABLE "pt_product_assist_index" ADD CONSTRAINT "pt_product_assist_index_pkey" PRIMARY KEY ("product_assist_index_id");

-- ----------------------------
-- Indexes structure for table pt_product_assist_item
-- ----------------------------
CREATE INDEX "product_assist_item_assist_id" ON "pt_product_assist_item" USING btree (
  "assist_id" ASC NULLS LAST,
  "assist_item_sort" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_assist_item
-- ----------------------------
ALTER TABLE "pt_product_assist_item" ADD CONSTRAINT "pt_product_assist_item_pkey" PRIMARY KEY ("assist_item_id");

-- ----------------------------
-- Indexes structure for table pt_product_base
-- ----------------------------
CREATE INDEX "product_base_store_id" ON "pt_product_base" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_base
-- ----------------------------
ALTER TABLE "pt_product_base" ADD CONSTRAINT "pt_product_base_pkey" PRIMARY KEY ("product_id");

-- ----------------------------
-- Indexes structure for table pt_product_brand
-- ----------------------------
CREATE INDEX "product_brand_category_id" ON "pt_product_brand" USING btree (
  "store_id" ASC NULLS LAST,
  "category_id" ASC NULLS LAST,
  "brand_enable" ASC NULLS LAST
);
CREATE INDEX "product_brand_category_id_2" ON "pt_product_brand" USING btree (
  "category_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_brand
-- ----------------------------
ALTER TABLE "pt_product_brand" ADD CONSTRAINT "pt_product_brand_pkey" PRIMARY KEY ("brand_id");

-- ----------------------------
-- Indexes structure for table pt_product_category
-- ----------------------------
CREATE INDEX "product_category_category_name" ON "pt_product_category" USING btree (
  "category_name" ASC NULLS LAST
);
CREATE INDEX "product_category_category_order" ON "pt_product_category" USING btree (
  "category_sort" ASC NULLS LAST
);
CREATE INDEX "product_category_category_parent_id" ON "pt_product_category" USING btree (
  "category_parent_id" ASC NULLS LAST,
  "category_sort" ASC NULLS LAST,
  "category_is_enable" ASC NULLS LAST
);
CREATE INDEX "product_category_type_id" ON "pt_product_category" USING btree (
  "type_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_category
-- ----------------------------
ALTER TABLE "pt_product_category" ADD CONSTRAINT "pt_product_category_pkey" PRIMARY KEY ("category_id");

-- ----------------------------
-- Indexes structure for table pt_product_comment
-- ----------------------------
CREATE INDEX "product_comment_goods_evaluation_ibfk_2" ON "pt_product_comment" USING btree (
  "user_id" ASC NULLS LAST
);
CREATE INDEX "product_comment_goods_id" ON "pt_product_comment" USING btree (
  "product_id" ASC NULLS LAST
);
CREATE INDEX "product_comment_item_id" ON "pt_product_comment" USING btree (
  "item_id" ASC NULLS LAST
);
CREATE UNIQUE INDEX "product_comment_order_id" ON "pt_product_comment" USING btree (
  "order_id" ASC NULLS LAST,
  "item_id" ASC NULLS LAST
);
CREATE INDEX "product_comment_product_id" ON "pt_product_comment" USING btree (
  "store_id" ASC NULLS LAST,
  "product_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_comment
-- ----------------------------
ALTER TABLE "pt_product_comment" ADD CONSTRAINT "pt_product_comment_pkey" PRIMARY KEY ("comment_id");

-- ----------------------------
-- Indexes structure for table pt_product_comment_helpful
-- ----------------------------
CREATE INDEX "product_comment_helpful_goods_evaluation_comment_ibfk_1" ON "pt_product_comment_helpful" USING btree (
  "comment_id" ASC NULLS LAST
);
CREATE INDEX "product_comment_helpful_goods_evaluation_comment_ibfk_2" ON "pt_product_comment_helpful" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_comment_helpful
-- ----------------------------
ALTER TABLE "pt_product_comment_helpful" ADD CONSTRAINT "pt_product_comment_helpful_pkey" PRIMARY KEY ("comment_id", "user_id");

-- ----------------------------
-- Indexes structure for table pt_product_comment_reply
-- ----------------------------
CREATE INDEX "product_comment_reply_goods_evaluation_comment_ibfk_1" ON "pt_product_comment_reply" USING btree (
  "user_id" ASC NULLS LAST
);
CREATE INDEX "product_comment_reply_goods_evaluation_comment_ibfk_2" ON "pt_product_comment_reply" USING btree (
  "comment_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_comment_reply
-- ----------------------------
ALTER TABLE "pt_product_comment_reply" ADD CONSTRAINT "pt_product_comment_reply_pkey" PRIMARY KEY ("comment_reply_id");

-- ----------------------------
-- Indexes structure for table pt_product_image
-- ----------------------------
CREATE UNIQUE INDEX "product_image_p-color_id" ON "pt_product_image" USING btree (
  "product_id" ASC NULLS LAST,
  "color_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_image
-- ----------------------------
ALTER TABLE "pt_product_image" ADD CONSTRAINT "pt_product_image_pkey" PRIMARY KEY ("product_image_id");

-- ----------------------------
-- Indexes structure for table pt_product_index
-- ----------------------------
CREATE INDEX "product_index_category_id" ON "pt_product_index" USING btree (
  "category_id" ASC NULLS LAST
);
CREATE INDEX "product_index_category_id_2" ON "pt_product_index" USING btree (
  "category_id" ASC NULLS LAST,
  "product_sale_num" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_category_id_3" ON "pt_product_index" USING btree (
  "category_id" ASC NULLS LAST,
  "product_unit_price_min" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_category_id_4" ON "pt_product_index" USING btree (
  "category_id" ASC NULLS LAST,
  "product_favorite_num" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_category_id_5" ON "pt_product_index" USING btree (
  "category_id" ASC NULLS LAST,
  "product_sale_num" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_category_id_6" ON "pt_product_index" USING btree (
  "category_id" ASC NULLS LAST,
  "product_unit_price_min" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_category_id_7" ON "pt_product_index" USING btree (
  "category_id" ASC NULLS LAST,
  "product_favorite_num" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_product_add_time" ON "pt_product_index" USING btree (
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_product_assist_data" ON "pt_product_index" USING btree (
  "product_assist_data" ASC NULLS LAST
);
CREATE INDEX "product_index_product_favorite_num" ON "pt_product_index" USING btree (
  "product_favorite_num" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_product_name" ON "pt_product_index" USING btree (
  "product_name" ASC NULLS LAST
);
CREATE INDEX "product_index_product_name_index" ON "pt_product_index" USING btree (
  "product_name_index" ASC NULLS LAST
);
CREATE INDEX "product_index_product_name_index_2" ON "pt_product_index" USING btree (
  "product_name_index" ASC NULLS LAST
);
CREATE INDEX "product_index_product_number" ON "pt_product_index" USING btree (
  "product_number" ASC NULLS LAST
);
CREATE INDEX "product_index_product_sale_num" ON "pt_product_index" USING btree (
  "product_sale_num" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_product_state_id" ON "pt_product_index" USING btree (
  "product_state_id" ASC NULLS LAST
);
CREATE INDEX "product_index_product_state_id_2" ON "pt_product_index" USING btree (
  "product_verify_id" ASC NULLS LAST,
  "product_state_id" ASC NULLS LAST,
  "product_sale_time" ASC NULLS LAST
);
CREATE INDEX "product_index_product_unit_price" ON "pt_product_index" USING btree (
  "product_unit_price_min" ASC NULLS LAST,
  "product_add_time" ASC NULLS LAST
);
CREATE INDEX "product_index_product_verify_id" ON "pt_product_index" USING btree (
  "product_verify_id" ASC NULLS LAST
);
CREATE INDEX "product_index_store_category_ids" ON "pt_product_index" USING btree (
  "store_category_ids" ASC NULLS LAST
);
CREATE INDEX "product_index_type_id" ON "pt_product_index" USING btree (
  "type_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_index
-- ----------------------------
ALTER TABLE "pt_product_index" ADD CONSTRAINT "pt_product_index_pkey" PRIMARY KEY ("product_id");

-- ----------------------------
-- Primary Key structure for table pt_product_info
-- ----------------------------
ALTER TABLE "pt_product_info" ADD CONSTRAINT "pt_product_info_pkey" PRIMARY KEY ("product_id");

-- ----------------------------
-- Indexes structure for table pt_product_item
-- ----------------------------
CREATE INDEX "product_item_item_base_ibfk_1" ON "pt_product_item" USING btree (
  "product_id" ASC NULLS LAST,
  "color_id" ASC NULLS LAST,
  "item_enable" ASC NULLS LAST,
  "item_is_default" ASC NULLS LAST
);
CREATE INDEX "product_item_item_src_id" ON "pt_product_item" USING btree (
  "item_src_id" ASC NULLS LAST,
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_item
-- ----------------------------
ALTER TABLE "pt_product_item" ADD CONSTRAINT "pt_product_item_pkey" PRIMARY KEY ("item_id");

-- ----------------------------
-- Indexes structure for table pt_product_item_seq
-- ----------------------------
CREATE INDEX "product_item_seq_item_base_ibfk_1" ON "pt_product_item_seq" USING btree (
  "product_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_item_seq
-- ----------------------------
ALTER TABLE "pt_product_item_seq" ADD CONSTRAINT "pt_product_item_seq_pkey" PRIMARY KEY ("product_item_seq_id");

-- ----------------------------
-- Primary Key structure for table pt_product_kind
-- ----------------------------
ALTER TABLE "pt_product_kind" ADD CONSTRAINT "pt_product_kind_pkey" PRIMARY KEY ("kind_id");

-- ----------------------------
-- Primary Key structure for table pt_product_log
-- ----------------------------
ALTER TABLE "pt_product_log" ADD CONSTRAINT "pt_product_log_pkey" PRIMARY KEY ("product_id");

-- ----------------------------
-- Indexes structure for table pt_product_meta
-- ----------------------------
CREATE INDEX "product_meta_meta_key" ON "pt_product_meta" USING btree (
  "meta_key" ASC NULLS LAST
);
CREATE INDEX "product_meta_user_id" ON "pt_product_meta" USING btree (
  "data_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_meta
-- ----------------------------
ALTER TABLE "pt_product_meta" ADD CONSTRAINT "pt_product_meta_pkey" PRIMARY KEY ("meta_id");

-- ----------------------------
-- Indexes structure for table pt_product_pricing_policy
-- ----------------------------
CREATE UNIQUE INDEX "product_pricing_policy_policy_item_id" ON "pt_product_pricing_policy" USING btree (
  "item_id" ASC NULLS LAST,
  "store_id" ASC NULLS LAST,
  "customer_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_pricing_policy
-- ----------------------------
ALTER TABLE "pt_product_pricing_policy" ADD CONSTRAINT "pt_product_pricing_policy_pkey" PRIMARY KEY ("policy_id");

-- ----------------------------
-- Indexes structure for table pt_product_pricing_policy_level
-- ----------------------------
CREATE UNIQUE INDEX "product_pricing_policy_level_policy_item_id" ON "pt_product_pricing_policy_level" USING btree (
  "store_id" ASC NULLS LAST,
  "customer_level_id" ASC NULLS LAST,
  "item_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_pricing_policy_level
-- ----------------------------
ALTER TABLE "pt_product_pricing_policy_level" ADD CONSTRAINT "pt_product_pricing_policy_level_pkey" PRIMARY KEY ("policy_level_id");

-- ----------------------------
-- Indexes structure for table pt_product_pricing_policy_wholesale
-- ----------------------------
CREATE INDEX "product_pricing_policy_wholesale_item_id" ON "pt_product_pricing_policy_wholesale" USING btree (
  "item_id" ASC NULLS LAST,
  "policy_wholesale_price" ASC NULLS LAST
);
CREATE INDEX "product_pricing_policy_wholesale_store_id" ON "pt_product_pricing_policy_wholesale" USING btree (
  "store_id" ASC NULLS LAST,
  "item_id" ASC NULLS LAST,
  "policy_wholesale_price" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_pricing_policy_wholesale
-- ----------------------------
ALTER TABLE "pt_product_pricing_policy_wholesale" ADD CONSTRAINT "pt_product_pricing_policy_wholesale_pkey" PRIMARY KEY ("policy_wholesale_id");

-- ----------------------------
-- Primary Key structure for table pt_product_spec
-- ----------------------------
ALTER TABLE "pt_product_spec" ADD CONSTRAINT "pt_product_spec_pkey" PRIMARY KEY ("spec_id");

-- ----------------------------
-- Indexes structure for table pt_product_spec_item
-- ----------------------------
CREATE INDEX "product_spec_item_spec_id" ON "pt_product_spec_item" USING btree (
  "spec_id" ASC NULLS LAST
);
CREATE INDEX "product_spec_item_store_id" ON "pt_product_spec_item" USING btree (
  "store_id" ASC NULLS LAST,
  "spec_id" ASC NULLS LAST,
  "spec_item_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_spec_item
-- ----------------------------
ALTER TABLE "pt_product_spec_item" ADD CONSTRAINT "pt_product_spec_item_pkey" PRIMARY KEY ("spec_item_id");

-- ----------------------------
-- Primary Key structure for table pt_product_state
-- ----------------------------
ALTER TABLE "pt_product_state" ADD CONSTRAINT "pt_product_state_pkey" PRIMARY KEY ("product_state_id");

-- ----------------------------
-- Primary Key structure for table pt_product_tag
-- ----------------------------
ALTER TABLE "pt_product_tag" ADD CONSTRAINT "pt_product_tag_pkey" PRIMARY KEY ("product_tag_id");

-- ----------------------------
-- Indexes structure for table pt_product_type
-- ----------------------------
CREATE INDEX "product_type_type_is_draft" ON "pt_product_type" USING btree (
  "type_is_draft" ASC NULLS LAST
);
CREATE INDEX "product_type_type_spec_ids" ON "pt_product_type" USING btree (
  "spec_ids" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table pt_product_type
-- ----------------------------
ALTER TABLE "pt_product_type" ADD CONSTRAINT "pt_product_type_pkey" PRIMARY KEY ("type_id");

-- ----------------------------
-- Primary Key structure for table pt_product_unit
-- ----------------------------
ALTER TABLE "pt_product_unit" ADD CONSTRAINT "pt_product_unit_pkey" PRIMARY KEY ("unit_id");

-- ----------------------------
-- Primary Key structure for table pt_product_unit_type
-- ----------------------------
ALTER TABLE "pt_product_unit_type" ADD CONSTRAINT "pt_product_unit_type_pkey" PRIMARY KEY ("unit_type_id");

-- ----------------------------
-- Primary Key structure for table pt_product_valid_period
-- ----------------------------
ALTER TABLE "pt_product_valid_period" ADD CONSTRAINT "pt_product_valid_period_pkey" PRIMARY KEY ("product_id");

-- ----------------------------
-- Primary Key structure for table pt_product_verify
-- ----------------------------
ALTER TABLE "pt_product_verify" ADD CONSTRAINT "pt_product_verify_pkey" PRIMARY KEY ("product_verify_id");

-- ----------------------------
-- Primary Key structure for table shop_store_analytics
-- ----------------------------
ALTER TABLE "shop_store_analytics" ADD CONSTRAINT "shop_store_analytics_pkey" PRIMARY KEY ("store_id");

-- ----------------------------
-- Indexes structure for table shop_store_base
-- ----------------------------
CREATE INDEX "store_base_store_category_id" ON "shop_store_base" USING btree (
  "store_category_id" ASC NULLS LAST
);
CREATE INDEX "store_base_store_name" ON "shop_store_base" USING btree (
  "store_name" ASC NULLS LAST
);
CREATE INDEX "store_base_store_state_id" ON "shop_store_base" USING btree (
  "store_is_open" ASC NULLS LAST
);


-- ----------------------------
-- Indexes structure for table shop_store_category
-- ----------------------------
CREATE INDEX "store_category_category_name" ON "shop_store_category" USING btree (
  "store_category_name" ASC NULLS LAST
);
CREATE INDEX "store_category_category_order" ON "shop_store_category" USING btree (
  "store_category_sort" ASC NULLS LAST
);
CREATE INDEX "store_category_category_parent_id" ON "shop_store_category" USING btree (
  "store_category_parent_id" ASC NULLS LAST,
  "store_category_sort" ASC NULLS LAST,
  "store_category_is_enable" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_store_category
-- ----------------------------
ALTER TABLE "shop_store_category" ADD CONSTRAINT "shop_store_category_pkey" PRIMARY KEY ("store_category_id");



-- ----------------------------
-- Primary Key structure for table shop_store_express_logistics
-- ----------------------------
ALTER TABLE "shop_store_express_logistics" ADD CONSTRAINT "shop_store_express_logistics_pkey" PRIMARY KEY ("logistics_id");

-- ----------------------------
-- Primary Key structure for table shop_store_grade
-- ----------------------------
ALTER TABLE "shop_store_grade" ADD CONSTRAINT "shop_store_grade_pkey" PRIMARY KEY ("store_grade_id");


-- ----------------------------
-- Indexes structure for table shop_store_shipping_address
-- ----------------------------
CREATE INDEX "store_shipping_address_ss_is_default" ON "shop_store_shipping_address" USING btree (
  "store_id" ASC NULLS LAST,
  "ss_is_default" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_store_shipping_address
-- ----------------------------
ALTER TABLE "shop_store_shipping_address" ADD CONSTRAINT "shop_store_shipping_address_pkey" PRIMARY KEY ("ss_id");

-- ----------------------------
-- Indexes structure for table shop_store_transport_item
-- ----------------------------
CREATE INDEX "store_transport_item_temp_id" ON "shop_store_transport_item" USING btree (
  "transport_type_id" ASC NULLS LAST
);
CREATE INDEX "store_transport_item_transport_item_city_ids" ON "shop_store_transport_item" USING btree (
  "transport_item_city_ids" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_store_transport_item
-- ----------------------------
ALTER TABLE "shop_store_transport_item" ADD CONSTRAINT "shop_store_transport_item_pkey" PRIMARY KEY ("transport_item_id");

-- ----------------------------
-- Indexes structure for table shop_store_transport_type
-- ----------------------------
CREATE INDEX "store_transport_type_user_id" ON "shop_store_transport_type" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_store_transport_type
-- ----------------------------
ALTER TABLE "shop_store_transport_type" ADD CONSTRAINT "shop_store_transport_type_pkey" PRIMARY KEY ("transport_type_id");

-- ----------------------------
-- Indexes structure for table shop_user_favorites_brand
-- ----------------------------
CREATE UNIQUE INDEX "user_favorites_brand_user_id" ON "shop_user_favorites_brand" USING btree (
  "user_id" ASC NULLS LAST,
  "brand_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_favorites_brand
-- ----------------------------
ALTER TABLE "shop_user_favorites_brand" ADD CONSTRAINT "shop_user_favorites_brand_pkey" PRIMARY KEY ("favorites_brand_id");

-- ----------------------------
-- Indexes structure for table shop_user_favorites_item
-- ----------------------------
CREATE UNIQUE INDEX "user_favorites_item_user_id" ON "shop_user_favorites_item" USING btree (
  "user_id" ASC NULLS LAST,
  "item_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_favorites_item
-- ----------------------------
ALTER TABLE "shop_user_favorites_item" ADD CONSTRAINT "shop_user_favorites_item_pkey" PRIMARY KEY ("favorites_item_id");

-- ----------------------------
-- Indexes structure for table shop_user_favorites_store
-- ----------------------------
CREATE UNIQUE INDEX "user_favorites_store_user_id" ON "shop_user_favorites_store" USING btree (
  "user_id" ASC NULLS LAST,
  "store_id" ASC NULLS LAST
);


-- ----------------------------
-- Indexes structure for table shop_user_product_buy
-- ----------------------------
CREATE INDEX "user_product_buy_product_id" ON "shop_user_product_buy" USING btree (
  "product_id" ASC NULLS LAST
);
CREATE INDEX "user_product_buy_user_id" ON "shop_user_product_buy" USING btree (
  "user_id" ASC NULLS LAST,
  "product_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_product_buy
-- ----------------------------
ALTER TABLE "shop_user_product_buy" ADD CONSTRAINT "shop_user_product_buy_pkey" PRIMARY KEY ("product_buy_id");

-- ----------------------------
-- Indexes structure for table shop_user_product_stock
-- ----------------------------
CREATE INDEX "user_product_stock_product_id" ON "shop_user_product_stock" USING btree (
  "product_id" ASC NULLS LAST
);
CREATE INDEX "user_product_stock_user_id" ON "shop_user_product_stock" USING btree (
  "user_id" ASC NULLS LAST,
  "product_id" ASC NULLS LAST,
  "item_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_product_stock
-- ----------------------------
ALTER TABLE "shop_user_product_stock" ADD CONSTRAINT "shop_user_product_stock_pkey" PRIMARY KEY ("ps_id");

-- ----------------------------
-- Indexes structure for table shop_user_product_stock_history
-- ----------------------------
CREATE INDEX "user_product_stock_history_user_id" ON "shop_user_product_stock_history" USING btree (
  "user_id" ASC NULLS LAST,
  "upsh_type_id" ASC NULLS LAST,
  "upsh_date" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_product_stock_history
-- ----------------------------
ALTER TABLE "shop_user_product_stock_history" ADD CONSTRAINT "shop_user_product_stock_history_pkey" PRIMARY KEY ("upsh_id");

-- ----------------------------
-- Indexes structure for table shop_user_search_history
-- ----------------------------
CREATE INDEX "shop_user_search_history_user_id" ON "shop_user_search_history" USING btree (
  "user_id" ASC NULLS LAST,
  "created_at" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_search_history
-- ----------------------------
ALTER TABLE "shop_user_search_history" ADD CONSTRAINT "shop_user_search_history_pkey" PRIMARY KEY ("search_id");

-- ----------------------------
-- Primary Key structure for table shop_user_sign
-- ----------------------------
ALTER TABLE "shop_user_sign" ADD CONSTRAINT "shop_user_sign_pkey" PRIMARY KEY ("sign_id");

-- ----------------------------
-- Indexes structure for table shop_user_voucher
-- ----------------------------
CREATE INDEX "user_voucher_activity_id" ON "shop_user_voucher" USING btree (
  "activity_id" ASC NULLS LAST
);
CREATE INDEX "user_voucher_store_id" ON "shop_user_voucher" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "user_voucher_user_id" ON "shop_user_voucher" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_voucher
-- ----------------------------
ALTER TABLE "shop_user_voucher" ADD CONSTRAINT "shop_user_voucher_pkey" PRIMARY KEY ("user_voucher_id");

-- ----------------------------
-- Indexes structure for table shop_user_voucher_num
-- ----------------------------
CREATE UNIQUE INDEX "user_voucher_num_user_id" ON "shop_user_voucher_num" USING btree (
  "user_id" ASC NULLS LAST,
  "activity_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table shop_user_voucher_num
-- ----------------------------
ALTER TABLE "shop_user_voucher_num" ADD CONSTRAINT "shop_user_voucher_num_pkey" PRIMARY KEY ("uvn_id");

-- ----------------------------
-- Primary Key structure for table sns_story_advertisement
-- ----------------------------
ALTER TABLE "sns_story_advertisement" ADD CONSTRAINT "sns_story_advertisement_pkey" PRIMARY KEY ("id");

-- ----------------------------
-- Indexes structure for table sns_story_base
-- ----------------------------
CREATE INDEX "story_base_user_id" ON "sns_story_base" USING btree (
  "user_id" ASC NULLS LAST,
  "story_type" ASC NULLS LAST,
  "story_status" ASC NULLS LAST,
  "story_enable" ASC NULLS LAST
);
CREATE INDEX "story_base_user_id_2" ON "sns_story_base" USING btree (
  "user_id" ASC NULLS LAST,
  "story_status" ASC NULLS LAST,
  "story_enable" ASC NULLS LAST
);
CREATE INDEX "story_base_user_id_3" ON "sns_story_base" USING btree (
  "user_id" ASC NULLS LAST,
  "story_source" ASC NULLS LAST,
  "story_status" ASC NULLS LAST,
  "story_enable" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_base
-- ----------------------------
ALTER TABLE "sns_story_base" ADD CONSTRAINT "sns_story_base_pkey" PRIMARY KEY ("story_id");

-- ----------------------------
-- Indexes structure for table sns_story_category
-- ----------------------------
CREATE UNIQUE INDEX "story_category_story_category_name" ON "sns_story_category" USING btree (
  "story_category_name" ASC NULLS LAST
);
CREATE INDEX "story_category_story_category_parent_id" ON "sns_story_category" USING btree (
  "story_category_parent_id" ASC NULLS LAST,
  "story_category_order" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_category
-- ----------------------------
ALTER TABLE "sns_story_category" ADD CONSTRAINT "sns_story_category_pkey" PRIMARY KEY ("story_category_id");

-- ----------------------------
-- Indexes structure for table sns_story_collection
-- ----------------------------
CREATE INDEX "story_collection_story_id" ON "sns_story_collection" USING btree (
  "story_id" ASC NULLS LAST,
  "user_id" ASC NULLS LAST,
  "collection_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_collection
-- ----------------------------
ALTER TABLE "sns_story_collection" ADD CONSTRAINT "sns_story_collection_pkey" PRIMARY KEY ("collection_id");

-- ----------------------------
-- Indexes structure for table sns_story_comment
-- ----------------------------
CREATE INDEX "story_comment_story_id" ON "sns_story_comment" USING btree (
  "story_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_comment
-- ----------------------------
ALTER TABLE "sns_story_comment" ADD CONSTRAINT "sns_story_comment_pkey" PRIMARY KEY ("comment_id");

-- ----------------------------
-- Indexes structure for table sns_story_comment_helpful
-- ----------------------------
CREATE INDEX "story_comment_helpful_goods_evaluation_comment_ibfk_1" ON "sns_story_comment_helpful" USING btree (
  "comment_id" ASC NULLS LAST
);
CREATE INDEX "story_comment_helpful_goods_evaluation_comment_ibfk_2" ON "sns_story_comment_helpful" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_comment_helpful
-- ----------------------------
ALTER TABLE "sns_story_comment_helpful" ADD CONSTRAINT "sns_story_comment_helpful_pkey" PRIMARY KEY ("comment_helpful_id");

-- ----------------------------
-- Indexes structure for table sns_story_comment_reply
-- ----------------------------
CREATE INDEX "story_comment_reply_comment_id" ON "sns_story_comment_reply" USING btree (
  "comment_id" ASC NULLS LAST,
  "comment_reply_show_flag" ASC NULLS LAST,
  "comment_reply_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_comment_reply
-- ----------------------------
ALTER TABLE "sns_story_comment_reply" ADD CONSTRAINT "sns_story_comment_reply_pkey" PRIMARY KEY ("comment_reply_id");

-- ----------------------------
-- Indexes structure for table sns_story_comment_reply_helpful
-- ----------------------------
CREATE INDEX "story_comment_reply_helpful_goods_evaluation_comment_ibfk_1" ON "sns_story_comment_reply_helpful" USING btree (
  "comment_reply_id" ASC NULLS LAST
);
CREATE INDEX "story_comment_reply_helpful_goods_evaluation_comment_ibfk_2" ON "sns_story_comment_reply_helpful" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_comment_reply_helpful
-- ----------------------------
ALTER TABLE "sns_story_comment_reply_helpful" ADD CONSTRAINT "sns_story_comment_reply_helpful_pkey" PRIMARY KEY ("comment_reply_helpful_id");

-- ----------------------------
-- Primary Key structure for table sns_story_forward
-- ----------------------------
ALTER TABLE "sns_story_forward" ADD CONSTRAINT "sns_story_forward_pkey" PRIMARY KEY ("forward_id");

-- ----------------------------
-- Indexes structure for table sns_story_like
-- ----------------------------
CREATE INDEX "story_like_story_id" ON "sns_story_like" USING btree (
  "story_id" ASC NULLS LAST,
  "user_id" ASC NULLS LAST,
  "like_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_like
-- ----------------------------
ALTER TABLE "sns_story_like" ADD CONSTRAINT "sns_story_like_pkey" PRIMARY KEY ("like_id");

-- ----------------------------
-- Indexes structure for table sns_story_timeline
-- ----------------------------
CREATE INDEX "story_timeline_user_id" ON "sns_story_timeline" USING btree (
  "user_id" ASC NULLS LAST,
  "timeline_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sns_story_timeline
-- ----------------------------
ALTER TABLE "sns_story_timeline" ADD CONSTRAINT "sns_story_timeline_pkey" PRIMARY KEY ("timeline_id");

-- ----------------------------
-- Indexes structure for table sys_access_history
-- ----------------------------
CREATE INDEX "access_history_access_browser_name" ON "sys_access_history" USING btree (
  "access_browser_name" ASC NULLS LAST
);
CREATE INDEX "access_history_access_country" ON "sys_access_history" USING btree (
  "access_country" ASC NULLS LAST,
  "access_province" ASC NULLS LAST,
  "access_city" ASC NULLS LAST,
  "access_county" ASC NULLS LAST
);
CREATE INDEX "access_history_access_from" ON "sys_access_history" USING btree (
  "access_from" ASC NULLS LAST
);
CREATE INDEX "access_history_access_lang" ON "sys_access_history" USING btree (
  "access_lang" ASC NULLS LAST
);
CREATE INDEX "access_history_access_os" ON "sys_access_history" USING btree (
  "access_os" ASC NULLS LAST
);
CREATE INDEX "access_history_access_spider" ON "sys_access_history" USING btree (
  "access_spider" ASC NULLS LAST
);
CREATE INDEX "access_history_access_type" ON "sys_access_history" USING btree (
  "access_type" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_access_history
-- ----------------------------
ALTER TABLE "sys_access_history" ADD CONSTRAINT "sys_access_history_pkey" PRIMARY KEY ("access_id");

-- ----------------------------
-- Primary Key structure for table sys_config_base
-- ----------------------------
ALTER TABLE "sys_config_base" ADD CONSTRAINT "sys_config_base_pkey" PRIMARY KEY ("config_key");

-- ----------------------------
-- Indexes structure for table sys_config_type
-- ----------------------------
CREATE INDEX "config_type_index_name" ON "sys_config_type" USING btree (
  "config_type_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_config_type
-- ----------------------------
ALTER TABLE "sys_config_type" ADD CONSTRAINT "sys_config_type_pkey" PRIMARY KEY ("config_type_id");

-- ----------------------------
-- Indexes structure for table sys_contract_type
-- ----------------------------
CREATE INDEX "contract_type_contract_type_enable" ON "sys_contract_type" USING btree (
  "contract_type_enable" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_contract_type
-- ----------------------------
ALTER TABLE "sys_contract_type" ADD CONSTRAINT "sys_contract_type_pkey" PRIMARY KEY ("contract_type_id");

-- ----------------------------
-- Indexes structure for table sys_crontab_base
-- ----------------------------
CREATE INDEX "crontab_base_crontab_enable" ON "sys_crontab_base" USING btree (
  "crontab_enable" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_crontab_base
-- ----------------------------
ALTER TABLE "sys_crontab_base" ADD CONSTRAINT "sys_crontab_base_pkey" PRIMARY KEY ("crontab_id");

-- ----------------------------
-- Primary Key structure for table sys_currency_base
-- ----------------------------
ALTER TABLE "sys_currency_base" ADD CONSTRAINT "sys_currency_base_pkey" PRIMARY KEY ("currency_id");

-- ----------------------------
-- Indexes structure for table sys_dict_base
-- ----------------------------
CREATE INDEX "dict_base_name" ON "sys_dict_base" USING btree (
  "dict_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_dict_base
-- ----------------------------
ALTER TABLE "sys_dict_base" ADD CONSTRAINT "sys_dict_base_pkey" PRIMARY KEY ("dict_id");

-- ----------------------------
-- Indexes structure for table sys_dict_item
-- ----------------------------
CREATE UNIQUE INDEX "dict_item_title" ON "sys_dict_item" USING btree (
  "dict_item_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_dict_item
-- ----------------------------
ALTER TABLE "sys_dict_item" ADD CONSTRAINT "sys_dict_item_pkey" PRIMARY KEY ("dict_item_id");

-- ----------------------------
-- Indexes structure for table sys_district_base
-- ----------------------------
CREATE INDEX "district_base_district_parent_id" ON "sys_district_base" USING btree (
  "district_name" ASC NULLS LAST,
  "district_level" ASC NULLS LAST
);
CREATE INDEX "district_base_upid" ON "sys_district_base" USING btree (
  "district_parent_id" ASC NULLS LAST,
  "district_sort" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_district_base
-- ----------------------------
ALTER TABLE "sys_district_base" ADD CONSTRAINT "sys_district_base_pkey" PRIMARY KEY ("district_id");

-- ----------------------------
-- Indexes structure for table sys_express_base
-- ----------------------------
CREATE INDEX "express_base_express_name" ON "sys_express_base" USING btree (
  "express_enable" ASC NULLS LAST,
  "express_order" ASC NULLS LAST
);
CREATE INDEX "express_base_express_name_2" ON "sys_express_base" USING btree (
  "express_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_express_base
-- ----------------------------
ALTER TABLE "sys_express_base" ADD CONSTRAINT "sys_express_base_pkey" PRIMARY KEY ("express_id");

-- ----------------------------
-- Indexes structure for table sys_feedback_base
-- ----------------------------
CREATE INDEX "feedback_base_plantform_feedback_ibfk_1" ON "sys_feedback_base" USING btree (
  "feedback_category_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_feedback_base
-- ----------------------------
ALTER TABLE "sys_feedback_base" ADD CONSTRAINT "sys_feedback_base_pkey" PRIMARY KEY ("feedback_id");

-- ----------------------------
-- Primary Key structure for table sys_feedback_category
-- ----------------------------
ALTER TABLE "sys_feedback_category" ADD CONSTRAINT "sys_feedback_category_pkey" PRIMARY KEY ("feedback_category_id");

-- ----------------------------
-- Primary Key structure for table sys_feedback_type
-- ----------------------------
ALTER TABLE "sys_feedback_type" ADD CONSTRAINT "sys_feedback_type_pkey" PRIMARY KEY ("feedback_type_id");

-- ----------------------------
-- Primary Key structure for table sys_filter_keyword
-- ----------------------------
ALTER TABLE "sys_filter_keyword" ADD CONSTRAINT "sys_filter_keyword_pkey" PRIMARY KEY ("filter_id");

-- ----------------------------
-- Indexes structure for table sys_ip_ban
-- ----------------------------
CREATE INDEX "ip_ban_ban_ip" ON "sys_ip_ban" USING btree (
  "ban_lock_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_ip_ban
-- ----------------------------
ALTER TABLE "sys_ip_ban" ADD CONSTRAINT "sys_ip_ban_pkey" PRIMARY KEY ("ban_ip");

-- ----------------------------
-- Indexes structure for table sys_lang_meta
-- ----------------------------
CREATE INDEX "lang_meta_data_id" ON "sys_lang_meta" USING btree (
  "data_id" ASC NULLS LAST,
  "meta_key" ASC NULLS LAST
);
CREATE INDEX "lang_meta_meta_key" ON "sys_lang_meta" USING btree (
  "meta_key" ASC NULLS LAST
);
CREATE INDEX "lang_meta_meta_ori" ON "sys_lang_meta" USING btree (
  "meta_ori" ASC NULLS LAST,
  "store_id" ASC NULLS LAST,
  "meta_key" ASC NULLS LAST,
  "table_name" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_lang_meta
-- ----------------------------
ALTER TABLE "sys_lang_meta" ADD CONSTRAINT "sys_lang_meta_pkey" PRIMARY KEY ("meta_id");

-- ----------------------------
-- Primary Key structure for table sys_lang_standard
-- ----------------------------
ALTER TABLE "sys_lang_standard" ADD CONSTRAINT "sys_lang_standard_pkey" PRIMARY KEY ("zh_CN");

-- ----------------------------
-- Indexes structure for table sys_log_action
-- ----------------------------
CREATE INDEX "log_action_log_date" ON "sys_log_action" USING btree (
  "log_date" ASC NULLS LAST
);
CREATE INDEX "log_action_player_id" ON "sys_log_action" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_log_action
-- ----------------------------
ALTER TABLE "sys_log_action" ADD CONSTRAINT "sys_log_action_pkey" PRIMARY KEY ("log_id");

-- ----------------------------
-- Indexes structure for table sys_log_error
-- ----------------------------
CREATE INDEX "log_error_log_date" ON "sys_log_error" USING btree (
  "log_error_date" ASC NULLS LAST
);
CREATE INDEX "log_error_log_error_name" ON "sys_log_error" USING btree (
  "log_error_name" ASC NULLS LAST
);
CREATE INDEX "log_error_log_error_type" ON "sys_log_error" USING btree (
  "log_error_type" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_log_error
-- ----------------------------
ALTER TABLE "sys_log_error" ADD CONSTRAINT "sys_log_error_pkey" PRIMARY KEY ("log_error_id");

-- ----------------------------
-- Indexes structure for table sys_market_category
-- ----------------------------
CREATE INDEX "market_category_category_name" ON "sys_market_category" USING btree (
  "category_name" ASC NULLS LAST
);
CREATE INDEX "market_category_category_order" ON "sys_market_category" USING btree (
  "category_order" ASC NULLS LAST
);
CREATE INDEX "market_category_category_parent_id" ON "sys_market_category" USING btree (
  "category_parent_id" ASC NULLS LAST,
  "category_order" ASC NULLS LAST,
  "category_is_enable" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_market_category
-- ----------------------------
ALTER TABLE "sys_market_category" ADD CONSTRAINT "sys_market_category_pkey" PRIMARY KEY ("market_category_id");

-- ----------------------------
-- Indexes structure for table sys_material_base
-- ----------------------------
CREATE INDEX "material_base_gallery_id" ON "sys_material_base" USING btree (
  "gallery_id" ASC NULLS LAST,
  "material_type" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_material_base
-- ----------------------------
ALTER TABLE "sys_material_base" ADD CONSTRAINT "sys_material_base_pkey" PRIMARY KEY ("material_id");

-- ----------------------------
-- Primary Key structure for table sys_material_gallery
-- ----------------------------
ALTER TABLE "sys_material_gallery" ADD CONSTRAINT "sys_material_gallery_pkey" PRIMARY KEY ("gallery_id");

-- ----------------------------
-- Indexes structure for table sys_message_template
-- ----------------------------
CREATE INDEX "message_template_message_type" ON "sys_message_template" USING btree (
  "message_type" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_message_template
-- ----------------------------
ALTER TABLE "sys_message_template" ADD CONSTRAINT "sys_message_template_pkey" PRIMARY KEY ("message_id");

-- ----------------------------
-- Indexes structure for table sys_number_seq
-- ----------------------------
CREATE UNIQUE INDEX "number_seq_prefix" ON "sys_number_seq" USING btree (
  "prefix" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_number_seq
-- ----------------------------
ALTER TABLE "sys_number_seq" ADD CONSTRAINT "sys_number_seq_pkey" PRIMARY KEY ("prefix");

-- ----------------------------
-- Primary Key structure for table sys_option_base
-- ----------------------------
ALTER TABLE "sys_option_base" ADD CONSTRAINT "sys_option_base_pkey" PRIMARY KEY ("option_id");

-- ----------------------------
-- Indexes structure for table sys_page_base
-- ----------------------------
CREATE INDEX "page_base_page_type" ON "sys_page_base" USING btree (
  "page_type" ASC NULLS LAST,
  "page_index" ASC NULLS LAST
);
CREATE INDEX "page_base_store_id" ON "sys_page_base" USING btree (
  "app_id" ASC NULLS LAST,
  "store_id" ASC NULLS LAST,
  "page_type" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_page_base
-- ----------------------------
ALTER TABLE "sys_page_base" ADD CONSTRAINT "sys_page_base_pkey" PRIMARY KEY ("page_id");

-- ----------------------------
-- Primary Key structure for table sys_page_category_nav
-- ----------------------------
ALTER TABLE "sys_page_category_nav" ADD CONSTRAINT "sys_page_category_nav_pkey" PRIMARY KEY ("category_nav_id");

-- ----------------------------
-- Primary Key structure for table sys_page_mobile_nav
-- ----------------------------
ALTER TABLE "sys_page_mobile_nav" ADD CONSTRAINT "sys_page_mobile_nav_pkey" PRIMARY KEY ("category_id");

-- ----------------------------
-- Indexes structure for table sys_page_module
-- ----------------------------
CREATE INDEX "page_module_page_id" ON "sys_page_module" USING btree (
  "page_id" ASC NULLS LAST,
  "pm_enable" ASC NULLS LAST,
  "pm_order" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_page_module
-- ----------------------------
ALTER TABLE "sys_page_module" ADD CONSTRAINT "sys_page_module_pkey" PRIMARY KEY ("pm_id");

-- ----------------------------
-- Indexes structure for table sys_page_pc_nav
-- ----------------------------
CREATE INDEX "page_pc_nav_nav_enable" ON "sys_page_pc_nav" USING btree (
  "nav_enable" ASC NULLS LAST,
  "nav_order" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_page_pc_nav
-- ----------------------------
ALTER TABLE "sys_page_pc_nav" ADD CONSTRAINT "sys_page_pc_nav_pkey" PRIMARY KEY ("nav_id");

-- ----------------------------
-- Indexes structure for table sys_page_user_form
-- ----------------------------
CREATE INDEX "page_user_form_page_id" ON "sys_page_user_form" USING btree (
  "page_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_page_user_form
-- ----------------------------
ALTER TABLE "sys_page_user_form" ADD CONSTRAINT "sys_page_user_form_pkey" PRIMARY KEY ("user_form_id");

-- ----------------------------
-- Primary Key structure for table sys_plantform_notice
-- ----------------------------
ALTER TABLE "sys_plantform_notice" ADD CONSTRAINT "sys_plantform_notice_pkey" PRIMARY KEY ("notice_id");

-- ----------------------------
-- Indexes structure for table sys_user_reg_source
-- ----------------------------
CREATE INDEX "user_reg_source_access_os" ON "sys_user_reg_source" USING btree (
  "user_reg_num" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_user_reg_source
-- ----------------------------
ALTER TABLE "sys_user_reg_source" ADD CONSTRAINT "sys_user_reg_source_pkey" PRIMARY KEY ("user_reg_id");

-- ----------------------------
-- Indexes structure for table sys_wechat_tplmsg
-- ----------------------------
CREATE INDEX "wechat_tplmsg_erpbuilder_base_customer_ibfk_1" ON "sys_wechat_tplmsg" USING btree (
  "tplmsg_type_id" ASC NULLS LAST
);
CREATE INDEX "wechat_tplmsg_store_id" ON "sys_wechat_tplmsg" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table sys_wechat_tplmsg
-- ----------------------------
ALTER TABLE "sys_wechat_tplmsg" ADD CONSTRAINT "sys_wechat_tplmsg_pkey" PRIMARY KEY ("tplmsg_id");

-- ----------------------------
-- Indexes structure for table trade_chain_code
-- ----------------------------
CREATE INDEX "chain_code_chain_code" ON "trade_chain_code" USING btree (
  "chain_code" ASC NULLS LAST
);
CREATE INDEX "chain_code_chain_id" ON "trade_chain_code" USING btree (
  "chain_id" ASC NULLS LAST
);
CREATE INDEX "chain_code_store_id" ON "trade_chain_code" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "chain_code_user_id" ON "trade_chain_code" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_chain_code
-- ----------------------------
ALTER TABLE "trade_chain_code" ADD CONSTRAINT "trade_chain_code_pkey" PRIMARY KEY ("order_id");

-- ----------------------------
-- Indexes structure for table trade_distribution_generated_commission
-- ----------------------------
CREATE UNIQUE INDEX "distribution_generated_commission_user_id" ON "trade_distribution_generated_commission" USING btree (
  "user_id" ASC NULLS LAST,
  "user_parent_id" ASC NULLS LAST,
  "ugc_level" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_distribution_generated_commission
-- ----------------------------
ALTER TABLE "trade_distribution_generated_commission" ADD CONSTRAINT "trade_distribution_generated_commission_pkey" PRIMARY KEY ("ugc_id");

-- ----------------------------
-- Indexes structure for table trade_distribution_order
-- ----------------------------
CREATE INDEX "distribution_order_order_id" ON "trade_distribution_order" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "distribution_order_user_id" ON "trade_distribution_order" USING btree (
  "user_id" ASC NULLS LAST,
  "uo_level" ASC NULLS LAST,
  "uo_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_distribution_order
-- ----------------------------
ALTER TABLE "trade_distribution_order" ADD CONSTRAINT "trade_distribution_order_pkey" PRIMARY KEY ("uo_id");

-- ----------------------------
-- Indexes structure for table trade_distribution_order_item
-- ----------------------------
CREATE INDEX "distribution_order_item_user_id" ON "trade_distribution_order_item" USING btree (
  "user_id" ASC NULLS LAST,
  "uoi_level" ASC NULLS LAST,
  "uoi_time" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_distribution_order_item
-- ----------------------------
ALTER TABLE "trade_distribution_order_item" ADD CONSTRAINT "trade_distribution_order_item_pkey" PRIMARY KEY ("uoi_id");

-- ----------------------------
-- Indexes structure for table trade_order_base
-- ----------------------------
CREATE INDEX "order_base_buyer_user_id" ON "trade_order_base" USING btree (
  "buyer_id" ASC NULLS LAST,
  "order_state_id" ASC NULLS LAST
);
CREATE INDEX "order_base_order_state_id" ON "trade_order_base" USING btree (
  "order_state_id" ASC NULLS LAST
);
CREATE INDEX "order_base_store_id" ON "trade_order_base" USING btree (
  "store_id" ASC NULLS LAST,
  "order_state_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_base
-- ----------------------------
ALTER TABLE "trade_order_base" ADD CONSTRAINT "trade_order_base_pkey" PRIMARY KEY ("order_id");

-- ----------------------------
-- Indexes structure for table trade_order_comment
-- ----------------------------
CREATE INDEX "order_comment_goods_evaluation_ibfk_2" ON "trade_order_comment" USING btree (
  "user_id" ASC NULLS LAST
);
CREATE UNIQUE INDEX "order_comment_order_id" ON "trade_order_comment" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "order_comment_store_id" ON "trade_order_comment" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_comment
-- ----------------------------
ALTER TABLE "trade_order_comment" ADD CONSTRAINT "trade_order_comment_pkey" PRIMARY KEY ("order_id");

-- ----------------------------
-- Primary Key structure for table trade_order_data
-- ----------------------------
ALTER TABLE "trade_order_data" ADD CONSTRAINT "trade_order_data_pkey" PRIMARY KEY ("order_id");

-- ----------------------------
-- Primary Key structure for table trade_order_delivery_address
-- ----------------------------
ALTER TABLE "trade_order_delivery_address" ADD CONSTRAINT "trade_order_delivery_address_pkey" PRIMARY KEY ("order_id");

-- ----------------------------
-- Indexes structure for table trade_order_info
-- ----------------------------
CREATE INDEX "order_info_buyer_user_id" ON "trade_order_info" USING btree (
  "buyer_id" ASC NULLS LAST,
  "order_state_id" ASC NULLS LAST,
  "kind_id" ASC NULLS LAST
);
CREATE INDEX "order_info_kind_id" ON "trade_order_info" USING btree (
  "kind_id" ASC NULLS LAST
);
CREATE INDEX "order_info_order_state_id" ON "trade_order_info" USING btree (
  "order_state_id" ASC NULLS LAST
);
CREATE INDEX "order_info_store_id" ON "trade_order_info" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "order_info_store_id_2" ON "trade_order_info" USING btree (
  "store_id" ASC NULLS LAST,
  "order_state_id" ASC NULLS LAST,
  "order_is_paid" ASC NULLS LAST,
  "update_time" ASC NULLS LAST
);
CREATE INDEX "order_info_store_id_3" ON "trade_order_info" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_info
-- ----------------------------
ALTER TABLE "trade_order_info" ADD CONSTRAINT "trade_order_info_pkey" PRIMARY KEY ("order_id");

-- ----------------------------
-- Indexes structure for table trade_order_invoice
-- ----------------------------
CREATE INDEX "order_invoice_user_id" ON "trade_order_invoice" USING btree (
  "user_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_invoice
-- ----------------------------
ALTER TABLE "trade_order_invoice" ADD CONSTRAINT "trade_order_invoice_pkey" PRIMARY KEY ("order_invoice_id");

-- ----------------------------
-- Indexes structure for table trade_order_item
-- ----------------------------
CREATE INDEX "order_item_buyer_id" ON "trade_order_item" USING btree (
  "buyer_id" ASC NULLS LAST
);
CREATE INDEX "order_item_item_id" ON "trade_order_item" USING btree (
  "item_id" ASC NULLS LAST
);
CREATE INDEX "order_item_order_id" ON "trade_order_item" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "order_item_store_id" ON "trade_order_item" USING btree (
  "store_id" ASC NULLS LAST,
  "buyer_id" ASC NULLS LAST,
  "product_id" ASC NULLS LAST
);
CREATE INDEX "order_item_store_id_2" ON "trade_order_item" USING btree (
  "store_id" ASC NULLS LAST,
  "order_item_evaluation_status" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_item
-- ----------------------------
ALTER TABLE "trade_order_item" ADD CONSTRAINT "trade_order_item_pkey" PRIMARY KEY ("order_item_id");


-- ----------------------------
-- Indexes structure for table trade_order_return
-- ----------------------------
CREATE INDEX "order_return_buyer_user_id" ON "trade_order_return" USING btree (
  "buyer_user_id" ASC NULLS LAST
);
CREATE INDEX "order_return_order_id" ON "trade_order_return" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "order_return_store_id" ON "trade_order_return" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_return
-- ----------------------------
ALTER TABLE "trade_order_return" ADD CONSTRAINT "trade_order_return_pkey" PRIMARY KEY ("return_id");

-- ----------------------------
-- Indexes structure for table trade_order_return_item
-- ----------------------------
CREATE INDEX "order_return_item_order_id" ON "trade_order_return_item" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "order_return_item_order_item_id" ON "trade_order_return_item" USING btree (
  "order_item_id" ASC NULLS LAST
);
CREATE INDEX "order_return_item_return_id" ON "trade_order_return_item" USING btree (
  "return_id" ASC NULLS LAST
);
CREATE INDEX "order_return_item_return_state_id" ON "trade_order_return_item" USING btree (
  "return_state_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_return_item
-- ----------------------------
ALTER TABLE "trade_order_return_item" ADD CONSTRAINT "trade_order_return_item_pkey" PRIMARY KEY ("order_return_item_id");

-- ----------------------------
-- Primary Key structure for table trade_order_return_reason
-- ----------------------------
ALTER TABLE "trade_order_return_reason" ADD CONSTRAINT "trade_order_return_reason_pkey" PRIMARY KEY ("return_reason_id");

-- ----------------------------
-- Indexes structure for table trade_order_state_log
-- ----------------------------
CREATE INDEX "order_state_log_order_id" ON "trade_order_state_log" USING btree (
  "order_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_order_state_log
-- ----------------------------
ALTER TABLE "trade_order_state_log" ADD CONSTRAINT "trade_order_state_log_pkey" PRIMARY KEY ("order_state_log_id");

-- ----------------------------
-- Indexes structure for table trade_user_cart
-- ----------------------------
CREATE INDEX "user_cart_user_cart_ibfk_1" ON "trade_user_cart" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "user_cart_user_cart_ibfk_3" ON "trade_user_cart" USING btree (
  "item_id" ASC NULLS LAST
);
CREATE INDEX "user_cart_user_id" ON "trade_user_cart" USING btree (
  "user_id" ASC NULLS LAST
);
CREATE UNIQUE INDEX "user_cart_user_id_2" ON "trade_user_cart" USING btree (
  "user_id" ASC NULLS LAST,
  "item_id" ASC NULLS LAST,
  "activity_id" ASC NULLS LAST
);
CREATE INDEX "user_cart_user_id_3" ON "trade_user_cart" USING btree (
  "user_id" ASC NULLS LAST,
  "store_id" ASC NULLS LAST,
  "item_id" ASC NULLS LAST,
  "activity_id" ASC NULLS LAST
);

-- ----------------------------
-- Primary Key structure for table trade_user_cart
-- ----------------------------
ALTER TABLE "trade_user_cart" ADD CONSTRAINT "trade_user_cart_pkey" PRIMARY KEY ("cart_id");

-- ----------------------------
-- Foreign Keys structure for table pt_product_assist_item
-- ----------------------------
ALTER TABLE "pt_product_assist_item" ADD CONSTRAINT "pt_product_assist_item_ibfk_1" FOREIGN KEY ("assist_id") REFERENCES "pt_product_assist" ("assist_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table pt_product_comment_helpful
-- ----------------------------
ALTER TABLE "pt_product_comment_helpful" ADD CONSTRAINT "pt_product_comment_helpful_ibfk_1" FOREIGN KEY ("comment_id") REFERENCES "pt_product_comment" ("comment_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table pt_product_index
-- ----------------------------
ALTER TABLE "pt_product_index" ADD CONSTRAINT "pt_product_index_ibfk_1" FOREIGN KEY ("product_state_id") REFERENCES "pt_product_state" ("product_state_id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "pt_product_index" ADD CONSTRAINT "pt_product_index_ibfk_2" FOREIGN KEY ("product_verify_id") REFERENCES "pt_product_verify" ("product_verify_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table pt_product_info
-- ----------------------------
ALTER TABLE "pt_product_info" ADD CONSTRAINT "pt_product_info_ibfk_1" FOREIGN KEY ("product_id") REFERENCES "pt_product_base" ("product_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table pt_product_item
-- ----------------------------
ALTER TABLE "pt_product_item" ADD CONSTRAINT "pt_product_item_ibfk_1" FOREIGN KEY ("product_id") REFERENCES "pt_product_base" ("product_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table pt_product_log
-- ----------------------------
ALTER TABLE "pt_product_log" ADD CONSTRAINT "pt_product_log_ibfk_1" FOREIGN KEY ("product_id") REFERENCES "pt_product_base" ("product_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table pt_product_spec_item
-- ----------------------------
ALTER TABLE "pt_product_spec_item" ADD CONSTRAINT "pt_product_spec_item_ibfk_1" FOREIGN KEY ("spec_id") REFERENCES "pt_product_spec" ("spec_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table pt_product_valid_period
-- ----------------------------
ALTER TABLE "pt_product_valid_period" ADD CONSTRAINT "pt_product_valid_period_ibfk_1" FOREIGN KEY ("product_id") REFERENCES "pt_product_base" ("product_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table shop_store_analytics
-- ----------------------------
ALTER TABLE "shop_store_analytics" ADD CONSTRAINT "shop_store_analytics_ibfk_1" FOREIGN KEY ("store_id") REFERENCES "shop_store_base" ("store_id") ON DELETE NO ACTION ON UPDATE NO ACTION;

-- ----------------------------
-- Foreign Keys structure for table sys_feedback_base
-- ----------------------------
ALTER TABLE "sys_feedback_base" ADD CONSTRAINT "sys_feedback_base_ibfk_1" FOREIGN KEY ("feedback_category_id") REFERENCES "sys_feedback_category" ("feedback_category_id") ON DELETE NO ACTION ON UPDATE NO ACTION;


DROP TABLE IF EXISTS "shop_activity_groupbooking";
-- 创建shop_activity_groupbooking表
CREATE TABLE shop_activity_groupbooking (
    gb_id SERIAL8 PRIMARY KEY,
    user_id int8 NOT NULL DEFAULT 0,
    activity_id INT NOT NULL,
    gb_datetime TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    gb_endtime TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    gb_enable int2 NOT NULL DEFAULT 2,
    gb_amount_quantity INT NOT NULL,
    gb_quantity INT NOT NULL,
    version INT NOT NULL DEFAULT 0
) ;

-- 创建索引
CREATE INDEX shop_activity_groupbooking_activity_id ON shop_activity_groupbooking (activity_id, gb_enable, gb_amount_quantity, gb_id);

-- 添加列注释
COMMENT ON COLUMN shop_activity_groupbooking.gb_id IS '拼团编号';
COMMENT ON COLUMN shop_activity_groupbooking.user_id IS '创建团用户编号';
COMMENT ON COLUMN shop_activity_groupbooking.activity_id IS '拼团活动编号';
COMMENT ON COLUMN shop_activity_groupbooking.gb_datetime IS '开团时间';
COMMENT ON COLUMN shop_activity_groupbooking.gb_endtime IS '团结算时间';
COMMENT ON COLUMN shop_activity_groupbooking.gb_enable IS '拼团状态(ENUM):1-成功;2-进程中;0-失败';
COMMENT ON COLUMN shop_activity_groupbooking.gb_amount_quantity IS '参团总人数';
COMMENT ON COLUMN shop_activity_groupbooking.gb_quantity IS '成团有效数量';
COMMENT ON COLUMN shop_activity_groupbooking.version IS '版本';
COMMENT ON TABLE "shop_activity_groupbooking" IS '形成的拼团';




DROP TABLE IF EXISTS "shop_activity_groupbooking_history";
-- 创建shop_activity_groupbooking_history表
CREATE TABLE shop_activity_groupbooking_history (
    gbh_id SERIAL8 PRIMARY KEY,
    user_id int8 NOT NULL DEFAULT 0,
    activity_id INT NOT NULL,
    gbh_time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    order_id VARCHAR(20) NOT NULL DEFAULT '',
    gb_id INT NOT NULL,
    gbh_flag int2 NOT NULL DEFAULT 0,
    gb_enable int2 NOT NULL DEFAULT 2
) ;

-- 创建索引
CREATE INDEX shop_activity_groupbooking_history_activity_id ON shop_activity_groupbooking_history (activity_id);

-- 添加列注释
COMMENT ON COLUMN shop_activity_groupbooking_history.gbh_id IS '拼团记录编号';
COMMENT ON COLUMN shop_activity_groupbooking_history.user_id IS '用户编号';
COMMENT ON COLUMN shop_activity_groupbooking_history.activity_id IS '团购活动编号';
COMMENT ON COLUMN shop_activity_groupbooking_history.gbh_time IS '参加团购时间';
COMMENT ON COLUMN shop_activity_groupbooking_history.order_id IS '拼团订单';
COMMENT ON COLUMN shop_activity_groupbooking_history.gb_id IS '参团的编号';
COMMENT ON COLUMN shop_activity_groupbooking_history.gbh_flag IS '是否支付(BOOL):0-未支付;1-已支付';
COMMENT ON COLUMN shop_activity_groupbooking_history.gb_enable IS '拼团状态(ENUM):1-成功;2-进程中;0-失败';
COMMENT ON TABLE "shop_activity_groupbooking" IS '拼团记录表';