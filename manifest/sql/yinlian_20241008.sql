-- ----------------------------
-- 添加用户类型，区分账号
-- ----------------------------
ALTER TABLE "account_user_base" ADD user_type varchar(10) NOT NULL DEFAULT 'b';
COMMENT ON COLUMN "public"."account_user_base"."user_type" IS '用户类型';

ALTER TABLE "account_user_info" ADD user_type varchar(10) NOT NULL DEFAULT 'b';
COMMENT ON COLUMN "public"."account_user_info"."user_type" IS '用户类型';

ALTER TABLE "account_user_bind_connect" ADD user_type varchar(10) NOT NULL DEFAULT 'b';
COMMENT ON COLUMN "public"."account_user_bind_connect"."user_type" IS '用户类型';

update account_user_base set user_type ='s' where user_id in (
    select a.user_id from account_user_role_company as a INNER JOIN shop_store_base as b on a.store_id =b.store_id where b.store_type=2
);

update account_user_info set user_type ='s' where user_id in (
    select a.user_id from account_user_role_company as a INNER JOIN shop_store_base as b on a.store_id =b.store_id where b.store_type=2
);

update account_user_bind_connect set user_type ='s' where user_id in (
    select a.user_id from account_user_role_company as a INNER JOIN shop_store_base as b on a.store_id =b.store_id where b.store_type=2
);


ALTER TABLE shop_store_customer RENAME COLUMN customer_store_id TO buyer_store_id;
ALTER TABLE shop_store_customer RENAME COLUMN share_user_id TO buyer_id;
ALTER TABLE shop_store_customer RENAME COLUMN created_user_id TO seller_id;

ALTER TABLE shop_store_share_code RENAME COLUMN user_id TO seller_id;

ALTER TABLE shop_store_share_record RENAME COLUMN user_id TO buyer_id;

-- ----------------------------
-- 颖链后台管理员
-- ----------------------------
update account_user_base set user_type ='a' where user_id =10001;
update account_user_info set user_type ='a' where user_id =10001;
update account_user_bind_connect set user_type ='a' where user_id =10001;
INSERT INTO "public"."shop_store_role" ("role_id", "role_name", "role_key", "store_id", "resource", "buildin", "role_sort") VALUES (1000, '超级管理员', 'Admin', 0, '["res:Super:r","res:Super:c","res:Super:u","res:Super:d"]', 't', 10);
INSERT INTO "public"."account_user_role_company" ("store_id", "store_group_id", "user_id", "role_id") VALUES ( 0, 0, 10001, 1000);


-- ----------------------------
-- 客户申请表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_customer_apply";
CREATE TABLE "shop_store_customer_apply" (
  "apply_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "seller_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL,
  "buyer_id" int8 NOT NULL DEFAULT 0,
  "apply_type" varchar(20) NOT NULL,
  "apply_state" int4 NOT NULL DEFAULT 10,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("apply_id")
)
;
COMMENT ON COLUMN "shop_store_customer_apply"."apply_id" IS '申请编号';
COMMENT ON COLUMN "shop_store_customer_apply"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_customer_apply"."seller_id" IS '供应商用户';
COMMENT ON COLUMN "shop_store_customer_apply"."buyer_store_id" IS '采购商编号';
COMMENT ON COLUMN "shop_store_customer_apply"."buyer_id" IS '采购商用户';
COMMENT ON COLUMN "shop_store_customer_apply"."apply_type" IS '申请类型：b2s 采购商申请; s2b 供应商申请';
COMMENT ON COLUMN "shop_store_customer_apply"."apply_state" IS '申请状态： 10 申请中; 20 已同意; 30 已拒绝';
COMMENT ON TABLE "shop_store_customer_apply" IS '客户申请表';

CREATE INDEX "shop_store_customer_apply_store_id" ON "shop_store_customer_apply" USING btree (
  "store_id" ASC NULLS LAST
);
CREATE INDEX "shop_store_customer_apply_buyer_store_id" ON "shop_store_customer_apply" USING btree (
  "buyer_store_id" ASC NULLS LAST
);

-- ----------------------------
-- 协议价表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_protocol_price";
CREATE TABLE "shop_store_protocol_price" (
  "id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "item_id" int8 NOT NULL,
  "product_id" int8 NOT NULL,
  "seller_id" int8 NOT NULL,
  "protocol_price" numeric(10,2) NOT NULL DEFAULT 0,
  "protocol_no" varchar(50) NOT NULL,
  "protocol_state" int4 NOT NULL DEFAULT 10,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "shop_store_protocol_price"."id" IS '协议编号';
COMMENT ON COLUMN "shop_store_protocol_price"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_protocol_price"."seller_id" IS '供应商用户';
COMMENT ON COLUMN "shop_store_protocol_price"."buyer_store_id" IS '采购商编号';
COMMENT ON COLUMN "shop_store_protocol_price"."product_id" IS '商品S编号';
COMMENT ON COLUMN "shop_store_protocol_price"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "shop_store_protocol_price"."protocol_price" IS '协议价';
COMMENT ON COLUMN "shop_store_protocol_price"."protocol_no" IS '协议标识';
COMMENT ON COLUMN "shop_store_protocol_price"."protocol_state" IS '协议状态： 10 使用中; 20 已废除';
COMMENT ON TABLE "shop_store_protocol_price" IS '协议价表';

CREATE INDEX "shop_store_protocol_price_store_id" ON "shop_store_protocol_price" USING btree (
  "store_id" ASC NULLS LAST
);

-- ----------------------------
-- 协议价记录表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_protocol_record";
CREATE TABLE "shop_store_protocol_record" (
  "id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "seller_id" int8 NOT NULL,
  "content" json NOT NULL DEFAULT '{}',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "shop_store_protocol_record"."id" IS '协议价记录编号';
COMMENT ON COLUMN "shop_store_protocol_record"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_protocol_record"."seller_id" IS '供应商用户';
COMMENT ON COLUMN "shop_store_protocol_record"."buyer_store_id" IS '采购商编号';
COMMENT ON COLUMN "shop_store_protocol_record"."content" IS '记录';
COMMENT ON TABLE "shop_store_protocol_record" IS '协议价记录表';
-- ----------------------------
-- 客户标签表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_tag";
CREATE TABLE "shop_store_tag" (
  "tag_id" SERIAL8 NOT NULL,
  "tag_name" varchar(50) NOT NULL,
  "store_id" int8 NOT NULL,
  "seller_id" int8 NOT NULL DEFAULT 0,
  "tag_state" int2 NOT NULL DEFAULT 10,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("tag_id")
)
;
COMMENT ON COLUMN "shop_store_tag"."tag_id" IS '分组编号';
COMMENT ON COLUMN "shop_store_tag"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_tag"."seller_id" IS '供应商用户';
COMMENT ON COLUMN "shop_store_tag"."tag_name" IS '分组名称';
COMMENT ON COLUMN "shop_store_tag"."tag_state" IS '标签状态： 10启用中 20已禁用';
COMMENT ON TABLE "shop_store_tag" IS '客户申请表';

CREATE INDEX "shop_store_tag_store_id" ON "shop_store_tag" USING btree (
  "store_id" ASC NULLS LAST
);
-- ----------------------------
-- 客户标签关系表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_customer_tag";
CREATE TABLE "shop_store_customer_tag" (
  "store_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "tag_id" int8 NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("store_id","buyer_store_id","tag_id")
)
;
COMMENT ON COLUMN "shop_store_customer_tag"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_customer_tag"."buyer_store_id" IS '采购商编号';
COMMENT ON COLUMN "shop_store_customer_tag"."tag_id" IS '分组编号';
COMMENT ON TABLE "shop_store_customer_tag" IS '客户标签关系表';

-- ----------------------------
-- 商品sku发布范围表
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_release_scope";
CREATE TABLE "pt_product_release_scope" (
  "item_scope_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "item_id" int8 NOT NULL,
  "product_id" int8 NOT NULL,
  "scope_opt" varchar(20) NOT NULL DEFAULT 'IN',
  "scope_obj" varchar(20) NOT NULL DEFAULT 'tag',
  "scope_val" int8 NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("item_scope_id")
)
;
COMMENT ON COLUMN "pt_product_release_scope"."item_scope_id" IS '商品sku发布范围编号';
COMMENT ON COLUMN "pt_product_release_scope"."store_id" IS '供应商编号';
COMMENT ON COLUMN "pt_product_release_scope"."product_id" IS '商品S编号';
COMMENT ON COLUMN "pt_product_release_scope"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "pt_product_release_scope"."scope_opt" IS '可见范围运算：IN 当前分组可见；NOT 当前分组不可见';
COMMENT ON COLUMN "pt_product_release_scope"."scope_obj" IS '可见范围对象：tag 标签；store 店铺';
COMMENT ON COLUMN "pt_product_release_scope"."scope_val" IS '可见范围对象值';
COMMENT ON TABLE "pt_product_release_scope" IS '商品sku发布范围表';

CREATE INDEX "pt_product_release_scope_item_id" ON "pt_product_release_scope" USING btree (
  "item_id" ASC NULLS LAST,
  "store_id" ASC NULLS LAST
);

-- 更新赊账支付类型 4 为 1404
UPDATE pay_consume_deposit set payment_channel_id = 1404 WHERE payment_channel_id = 4;
UPDATE pay_consume_record set payment_channel_id = 1404 WHERE payment_channel_id = 4;
UPDATE pay_consume_trade set payment_channel_id = 1404 WHERE payment_channel_id = 4;
-- 更新余额支付类型 1 为 1406
UPDATE pay_consume_deposit set payment_channel_id = 1406 WHERE payment_channel_id = 1;
UPDATE pay_consume_record set payment_channel_id = 1406 WHERE payment_channel_id = 1;
UPDATE pay_consume_trade set payment_channel_id = 1406 WHERE payment_channel_id = 1;

-- ----------------------------
-- 店铺表
-- ----------------------------
ALTER TABLE "shop_store_info" ADD is_enable_audit bool NOT NULL DEFAULT false;
COMMENT ON COLUMN "public"."shop_store_info"."is_enable_audit" IS '是否开启审核功能';