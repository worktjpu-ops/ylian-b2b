-- ----------------------------
-- Table structure for account_user_role_company
-- ----------------------------
DROP TABLE IF EXISTS "public"."sys_opt_log";
CREATE TABLE "public"."sys_opt_log" (
  "id" SERIAL8 NOT NULL,
  "opt_store_id" int8 NOT NULL,
  "opt_store_type"  int2 NOT NULL,
  "opt_user_id" int8 NOT NULL,
  "opt_obj" varchar(50) NOT NULL,
  "obj_store_id" int8 NOT NULL,
  "assoc_obj" varchar(50) NOT NULL DEFAULT '',
  "assoc_id" int8 NOT NULL DEFAULT 0,
  "opt_result" int8 NOT NULL DEFAULT 0,
  "opt_err_msg" text NOT NULL DEFAULT '',
  "opt_msg" text NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "public"."sys_opt_log"."id" IS '操作日志ID';
COMMENT ON COLUMN "public"."sys_opt_log"."opt_store_id" IS '操作人员所属店铺/门店/集团';
COMMENT ON COLUMN "public"."sys_opt_log"."opt_store_type" IS '店铺类型';
COMMENT ON COLUMN "public"."sys_opt_log"."opt_user_id" IS '操作用户';
COMMENT ON COLUMN "public"."sys_opt_log"."opt_obj" IS '操作对象：buyer_cert 采购商认证；seller_cert 供应商认证；admin_audit 认证审核；protocol_price 协议价';
COMMENT ON COLUMN "public"."sys_opt_log"."obj_store_id" IS '对象所属';
COMMENT ON COLUMN "public"."sys_opt_log"."assoc_obj" IS '关联的对象: ref sys_opt_log.opt_obj';
COMMENT ON COLUMN "public"."sys_opt_log"."assoc_id" IS '关联对象ID: ref sys_opt_log.id';
COMMENT ON COLUMN "public"."sys_opt_log"."opt_result" IS '操作结果；0 成功，1 失败';
COMMENT ON COLUMN "public"."sys_opt_log"."opt_err_msg" IS '操作错误信息';
COMMENT ON COLUMN "public"."sys_opt_log"."opt_msg" IS '操作信息';
COMMENT ON TABLE "public"."sys_opt_log" IS '操作日志表';

-- ----------------------------
-- shop_store_info 认证状态
-- ----------------------------
ALTER TABLE "public"."shop_store_info" ALTER COLUMN "store_state_id" SET DEFAULT 3210;
COMMENT ON COLUMN "public"."shop_store_info"."store_state_id" IS '店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过';

ALTER TABLE "shop_store_info" ADD "store_cert_id" int4 NOT NULL DEFAULT 3210;
COMMENT ON COLUMN "public"."shop_store_info"."store_cert_id" IS '店铺资料认证状态(ENUM): 3210-未认证;   3220-认证中 ;  3230-已认证';

ALTER TABLE "shop_store_info" ADD "audit_remark" text NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."shop_store_info"."audit_remark" IS '审核备注';

ALTER TABLE "public"."shop_store_info" RENAME COLUMN "store_close_hours" TO "wx_chat";
COMMENT ON COLUMN "public"."shop_store_info"."wx_chat" IS '微信';

ALTER TABLE "public"."shop_store_info" RENAME COLUMN "store_opening_hours" TO "follower";
COMMENT ON COLUMN "public"."shop_store_info"."follower" IS '跟进人';

ALTER TABLE "public"."shop_store_info" ALTER COLUMN "store_address" TYPE varchar(255);

update shop_store_info set store_cert_id =3210 where store_state_id = 3210;
update shop_store_info set store_cert_id =3220 where store_state_id = 3220;
update shop_store_info set store_cert_id =3210 where store_state_id = 3230;
update shop_store_info set store_cert_id =3230 where store_state_id = 3240;

-- ----------------------------
-- shop_store_info 认证状态
-- ----------------------------
ALTER TABLE "shop_store_tag" ADD "free_state" int2 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "shop_store_tag"."free_state" IS '权益类型：0 无；10 包邮';

-- ----------------------------
-- shop_store_cert_cache 入驻/认证信息缓存表
-- ----------------------------
DROP TABLE IF EXISTS "public"."shop_store_cache";
CREATE TABLE "public"."shop_store_cache" (
  "key" varchar(100) NOT NULL,
  "cache" json NOT NULL DEFAULT '{}',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("key")
)
;
COMMENT ON COLUMN "public"."shop_store_cache"."key" IS '缓存key';
COMMENT ON COLUMN "public"."shop_store_cache"."cache" IS '缓存数据';
COMMENT ON TABLE "public"."shop_store_cache" IS 'shop_store_cert_cache';

-- ----------------------------
-- 合作城市
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_co_city";
CREATE TABLE "shop_store_co_city" (
  "co_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "province_id" int8 NOT NULL DEFAULT 0,
  "province" varchar(50) NOT NULL DEFAULT '',
  "city_id" int8 NOT NULL DEFAULT 0,
  "city" varchar(50) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("co_id")
)
;
COMMENT ON COLUMN "shop_store_co_city"."co_id" IS '合作城市编号';
COMMENT ON COLUMN "shop_store_co_city"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_co_city"."province_id" IS '省编号';
COMMENT ON COLUMN "shop_store_co_city"."province" IS '省份';
COMMENT ON COLUMN "shop_store_co_city"."city_id" IS '市编号';
COMMENT ON COLUMN "shop_store_co_city"."city" IS '市';
COMMENT ON TABLE "shop_store_co_city" IS '合作城市表';

-- ----------------------------
-- 合作城市
-- ----------------------------
DROP TABLE IF EXISTS "sys_co_city";
CREATE TABLE "sys_co_city" (
  "co_id" SERIAL8 NOT NULL,
  "province_id" int8 NOT NULL DEFAULT 0,
  "province" varchar(50) NOT NULL DEFAULT '',
  "city_id" int8 NOT NULL DEFAULT 0,
  "city" varchar(50) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("co_id")
)
;
COMMENT ON COLUMN "sys_co_city"."co_id" IS '合作城市编号';
COMMENT ON COLUMN "sys_co_city"."province_id" IS '省编号';
COMMENT ON COLUMN "sys_co_city"."province" IS '省份';
COMMENT ON COLUMN "sys_co_city"."city_id" IS '市编号';
COMMENT ON COLUMN "sys_co_city"."city" IS '市';
COMMENT ON TABLE "sys_co_city" IS '合作城市表';

INSERT INTO "public"."sys_co_city" ("co_id", "province_id", "province", "city_id", "city", "created_at", "updated_at") VALUES (1, 440000, '广东省', 440300, '深圳市', '2024-10-28 07:11:32.491316', '2024-10-28 07:11:32.491316');
INSERT INTO "public"."sys_co_city" ("co_id", "province_id", "province", "city_id", "city", "created_at", "updated_at") VALUES (2, 500000, '重庆市', 500100, '重庆市', '2024-11-02 07:01:48.23148', '2024-11-02 07:01:48.23148');


-- ----------------------------
-- 经营品类
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_bus_category";
CREATE TABLE "shop_store_bus_category" (
  "co_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "category_id" int8 NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("co_id")
)
;
COMMENT ON COLUMN "shop_store_bus_category"."co_id" IS '合作城市编号';
COMMENT ON COLUMN "shop_store_bus_category"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_bus_category"."category_id" IS '经营平类编号';
COMMENT ON TABLE "shop_store_bus_category" IS '经营品类表';


-- ----------------------------
-- 用户地址
-- ----------------------------
DROP TABLE IF EXISTS "account_user_delivery_address";
CREATE TABLE "account_user_delivery_address" (
  "ss_id" SERIAL8 NOT NULL,
  "user_id"int8 NOT NULL DEFAULT 0,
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
  "ss_is_default" bool NOT NULL DEFAULT false,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("ss_id")
)
;
COMMENT ON COLUMN "account_user_delivery_address"."ss_id" IS '地址编号';
COMMENT ON COLUMN "account_user_delivery_address"."user_id" IS '所属账号';
COMMENT ON COLUMN "account_user_delivery_address"."ss_name" IS '联系人';
COMMENT ON COLUMN "account_user_delivery_address"."ss_intl" IS '国家编码';
COMMENT ON COLUMN "account_user_delivery_address"."ss_mobile" IS '手机号码';
COMMENT ON COLUMN "account_user_delivery_address"."ss_telephone" IS '联系电话';
COMMENT ON COLUMN "account_user_delivery_address"."ss_contacter" IS '联系人(未启用)';
COMMENT ON COLUMN "account_user_delivery_address"."ss_postalcode" IS '邮编';
COMMENT ON COLUMN "account_user_delivery_address"."ss_province_id" IS '省编号';
COMMENT ON COLUMN "account_user_delivery_address"."ss_province" IS '省份';
COMMENT ON COLUMN "account_user_delivery_address"."ss_city_id" IS '市编号';
COMMENT ON COLUMN "account_user_delivery_address"."ss_city" IS '市';
COMMENT ON COLUMN "account_user_delivery_address"."ss_county_id" IS '县';
COMMENT ON COLUMN "account_user_delivery_address"."ss_county" IS '县区';
COMMENT ON COLUMN "account_user_delivery_address"."ss_address" IS '详细地址:不必重复填写地区';
COMMENT ON COLUMN "account_user_delivery_address"."ss_tag_name" IS '地址标签(ENUM):1001-家里;1002-公司';
COMMENT ON COLUMN "account_user_delivery_address"."ss_longitude" IS '经度';
COMMENT ON COLUMN "account_user_delivery_address"."ss_latitude" IS '纬读';
COMMENT ON COLUMN "account_user_delivery_address"."created_at" IS '添加时间';
COMMENT ON COLUMN "account_user_delivery_address"."updated_at" IS '更新时间';
COMMENT ON COLUMN "account_user_delivery_address"."ss_is_default" IS '默认地址(ENUM):0-否;1-是';
COMMENT ON COLUMN "account_user_delivery_address"."ss_type" IS '地址类型(ENUM):2-发货地址;1-收获地址';
COMMENT ON TABLE "account_user_delivery_address" IS '地址表';
CREATE INDEX "user_delivery_address_user_id" ON "account_user_delivery_address" USING btree (
  "user_id" ASC NULLS LAST,
  "ss_is_default" ASC NULLS LAST
);

-- ----------------------------
-- 会员价表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_member_price";
CREATE TABLE "shop_store_member_price" (
  "id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "tag_id" int8 NOT NULL,
  "item_id" int8 NOT NULL,
  "product_id" int8 NOT NULL,
  "seller_id" int8 NOT NULL,
  "member_price" numeric(10,2) NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "shop_store_member_price"."id" IS '会员价编号';
COMMENT ON COLUMN "shop_store_member_price"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_member_price"."seller_id" IS '供应商用户';
COMMENT ON COLUMN "shop_store_member_price"."tag_id" IS '客户标签编号';
COMMENT ON COLUMN "shop_store_member_price"."product_id" IS '商品S编号';
COMMENT ON COLUMN "shop_store_member_price"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "shop_store_member_price"."member_price" IS '协议价';
COMMENT ON TABLE "shop_store_member_price" IS '会员价表';

CREATE INDEX "shop_store_member_price_store_id" ON "shop_store_member_price" USING btree (
  "store_id" ASC NULLS LAST
);
