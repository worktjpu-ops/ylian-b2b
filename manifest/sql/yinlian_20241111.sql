-- ----------------------------
-- spu可见范围
-- ----------------------------
ALTER TABLE "public"."pt_product_release_scope" ALTER COLUMN "item_id" SET DEFAULT 0;

ALTER TABLE pt_product_index DROP COLUMN product_sale_time;
ALTER TABLE pt_product_index DROP COLUMN product_add_time;
ALTER TABLE "pt_product_index" ADD COLUMN "sale_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE "public"."pt_product_index" RENAME COLUMN "type_id" TO "group_id";
COMMENT ON COLUMN "public"."pt_product_index"."group_id" IS '自定义分组ID';
UPDATE pt_product_index set group_id = 0;
-- ----------------------------
-- pt_product_spec_item
-- ----------------------------
ALTER TABLE "pt_product_item"  RENAME COLUMN "color_id" TO "unit_id";
COMMENT ON COLUMN "public"."pt_product_item"."unit_id" IS '单位ID';
UPDATE pt_product_item set unit_id = 0;

-- ----------------------------
-- pt_product_unit 商品单位表
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_unit";
CREATE TABLE "pt_product_unit" (
  "unit_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0,
  "unit_name" varchar(255) NOT NULL DEFAULT '',
  "unit_sort" int4 NOT NULL DEFAULT 50,
  "unit_enable" bool NOT NULL DEFAULT true,
  "unit_build_in" bool NOT NULL DEFAULT false,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   PRIMARY KEY ("unit_id")
)
;
COMMENT ON COLUMN "pt_product_unit"."unit_id" IS '规格值编号';
COMMENT ON COLUMN "pt_product_unit"."store_id" IS '店铺编码';
COMMENT ON COLUMN "pt_product_unit"."unit_name" IS '单位名称';
COMMENT ON COLUMN "pt_product_unit"."unit_sort" IS '排序';
COMMENT ON COLUMN "pt_product_unit"."unit_enable" IS '是否启用';
COMMENT ON TABLE "pt_product_unit" IS '商品单位表';


INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (1, 0, '克', 10, 't', 't', '2024-11-13 07:58:02.811647', '2024-11-13 07:58:02.811647');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (2, 0, '千克', 20, 't', 't', '2024-11-13 07:58:02.830281', '2024-11-13 07:58:02.830281');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (3, 0, '袋', 30, 't', 't', '2024-11-13 07:58:02.845259', '2024-11-13 07:58:02.845259');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (4, 0, '桶', 40, 't', 't', '2024-11-13 07:58:02.85952', '2024-11-13 07:58:02.85952');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (5, 0, '板', 50, 't', 't', '2024-11-13 07:58:02.873772', '2024-11-13 07:58:02.873772');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (6, 0, '箱', 60, 't', 't', '2024-11-13 07:58:02.887296', '2024-11-13 07:58:02.887296');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (7, 0, '个', 70, 't', 't', '2024-11-13 07:58:02.901532', '2024-11-13 07:58:02.901532');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (8, 0, '瓶', 80, 't', 't', '2024-11-13 07:58:02.916509', '2024-11-13 07:58:02.916509');
INSERT INTO "public"."pt_product_unit" ("unit_id", "store_id", "unit_name", "unit_sort", "unit_enable", "unit_build_in", "created_at", "updated_at") VALUES (9, 0, '件', 90, 't', 't', '2024-11-13 07:58:02.930004', '2024-11-13 07:58:02.930004');

-- ----------------------------
-- 商品单位表
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_spec" CASCADE;
DROP SEQUENCE IF EXISTS pt_product_spec_spec_id_seq;
CREATE SEQUENCE pt_product_spec_spec_id_seq START WITH 1002 INCREMENT BY 1;
CREATE TABLE "pt_product_spec" (
  "spec_id" SERIAL8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "spec_name" varchar(20) NOT NULL DEFAULT '',
  PRIMARY KEY ("spec_id")
)
;
COMMENT ON COLUMN "pt_product_spec"."spec_id" IS '规格编号';
COMMENT ON COLUMN "pt_product_spec"."product_id" IS '商品编号';
COMMENT ON COLUMN "pt_product_spec"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_spec"."spec_name" IS '规格名称';
COMMENT ON TABLE "pt_product_spec" IS '商品规格表';

-- ----------------------------
-- 商品规格值表
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_spec_item";
CREATE TABLE "pt_product_spec_item" (
  "spec_item_id" SERIAL8 NOT NULL,
  "item_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "spec_id" int4 NOT NULL DEFAULT 0,
  "spec_item_name" varchar(255) NOT NULL DEFAULT '',
  PRIMARY KEY ("spec_item_id")
)
;
COMMENT ON COLUMN "pt_product_spec_item"."spec_item_id" IS '规格值编号';
COMMENT ON COLUMN "pt_product_spec_item"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "pt_product_spec_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_spec_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_spec_item"."spec_id" IS '规格编号';
COMMENT ON COLUMN "pt_product_spec_item"."spec_item_name" IS '规格值名称';
COMMENT ON TABLE "pt_product_spec_item" IS '商品规格值表';


-- ----------------------------
-- pt_product_item_spec sku单位表
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_item_unit";
CREATE TABLE "pt_product_item_unit" (
  "unit_id" SERIAL8 NOT NULL,
  "unit_name" varchar(50) NOT NULL,
  "item_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "is_base" bool NOT NULL DEFAULT false,
  "unit_price" numeric(10,2) NOT NULL DEFAULT 0,
  "unit_rate" int2 NOT NULL DEFAULT 1,
  "item_barcode" varchar(50) NOT NULL DEFAULT '',
  PRIMARY KEY ("unit_id")
)
;
COMMENT ON COLUMN "pt_product_item_unit"."unit_id" IS '单位编码';
COMMENT ON COLUMN "pt_product_item_unit"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "pt_product_item_unit"."product_id" IS '产品编号';
COMMENT ON COLUMN "pt_product_item_unit"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_item_unit"."is_base" IS '是否基础单位';
COMMENT ON COLUMN "pt_product_item_unit"."unit_price" IS '价格';
COMMENT ON COLUMN "pt_product_item_unit"."unit_rate" IS '单位转化关系';
COMMENT ON COLUMN "pt_product_item_unit"."item_barcode" IS '条形码';
COMMENT ON TABLE "pt_product_item_unit" IS 'sku单位表';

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
  "unit_id" int8 NOT NULL DEFAULT 0,
  "protocol_price" numeric(10,2) NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "shop_store_protocol_price"."id" IS '协议编号';
COMMENT ON COLUMN "shop_store_protocol_price"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_protocol_price"."buyer_store_id" IS '采购商编号';
COMMENT ON COLUMN "shop_store_protocol_price"."product_id" IS '商品S编号';
COMMENT ON COLUMN "shop_store_protocol_price"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "shop_store_protocol_price"."unit_id" IS '单位标识';
COMMENT ON COLUMN "shop_store_protocol_price"."protocol_price" IS '协议价';
COMMENT ON TABLE "shop_store_protocol_price" IS '协议价表';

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
  "unit_id" int8 NOT NULL DEFAULT 0,
  "member_price" numeric(10,2) NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "shop_store_member_price"."id" IS '会员价编号';
COMMENT ON COLUMN "shop_store_member_price"."store_id" IS '供应商编号';
COMMENT ON COLUMN "shop_store_member_price"."tag_id" IS '客户标签编号';
COMMENT ON COLUMN "shop_store_member_price"."product_id" IS '商品S编号';
COMMENT ON COLUMN "shop_store_member_price"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "shop_store_member_price"."unit_id" IS '单位编码';
COMMENT ON COLUMN "shop_store_member_price"."member_price" IS '协议价';
COMMENT ON TABLE "shop_store_member_price" IS '会员价表';
-- ----------------------------
-- 订单项详情表
-- ----------------------------
ALTER TABLE "public"."trade_order_item" RENAME COLUMN "order_give_id" TO "unit_id";
COMMENT ON COLUMN "public"."trade_order_item"."unit_id" IS '单位编码';

DROP TABLE IF EXISTS "trade_order_item_info";
CREATE TABLE "trade_order_item_info" (
  "order_item_id" int8 NOT NULL,
  "sku_spec" json NOT NULL DEFAULT '{}',
  "item_unit" json NOT NULL DEFAULT '{}',
  "unit_name" varchar(255) NOT NULL DEFAULT '',
  PRIMARY KEY ("order_item_id")
)
;
COMMENT ON COLUMN "trade_order_item_info"."order_item_id" IS '会员价编号';
COMMENT ON COLUMN "trade_order_item_info"."sku_spec" IS '商品规格';
COMMENT ON COLUMN "trade_order_item_info"."item_unit" IS '商品单位';
COMMENT ON COLUMN "trade_order_item_info"."unit_name" IS '单位名称';
COMMENT ON TABLE "trade_order_item_info" IS '订单项详情表';

-- ----------------------------
-- 购物清单
-- ----------------------------
ALTER TABLE "public"."shop_store_cart_item" ADD COLUMN "unit_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."shop_store_cart_item"."unit_id" IS '单位编码';
-- ----------------------------
-- SKU商家编码
-- ----------------------------
DROP SEQUENCE IF EXISTS pt_number_seq;
CREATE SEQUENCE pt_number_seq START WITH 1000000000 INCREMENT BY 1 CACHE 1;

DROP SEQUENCE IF EXISTS barcode_seq;
CREATE SEQUENCE barcode_seq START WITH 1000000000 INCREMENT BY 1 CACHE 1;

-- ----------------------------
-- shop_store_favorites_product 商品收藏表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_favorites_product";
CREATE TABLE "shop_store_favorites_product" (
    "product_id" int8 NOT NULL DEFAULT 0,
    "store_id" int8 NOT NULL DEFAULT 0,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("product_id", "store_id")
)
;
COMMENT ON COLUMN "shop_store_favorites_product"."product_id" IS '商品编号';
COMMENT ON COLUMN "shop_store_favorites_product"."store_id" IS '门店编号';
COMMENT ON TABLE "shop_store_favorites_product" IS '商品收藏表';



--DROP SEQUENCE IF EXISTS account_user_role_company_id_seq;
--CREATE SEQUENCE account_user_role_company_id_seq START WITH 5000 INCREMENT BY 1;
--ALTER TABLE account_user_role_company ALTER id set DEFAULT nextval('account_user_role_company_id_seq'::regclass)

ALTER TABLE "public"."shop_store_info" RENAME COLUMN "store_slogan" TO "store_number";
COMMENT ON COLUMN "public"."shop_store_info"."store_number" IS '客户编码';