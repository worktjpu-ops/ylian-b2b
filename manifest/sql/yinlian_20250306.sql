ALTER TABLE "public"."shop_store_customer" ADD COLUMN "visible_scope" varchar(20) NOT NULL DEFAULT 'ALL';
COMMENT ON COLUMN "public"."shop_store_customer"."visible_scope" IS '可见范围：ALL 全部可见;SELF 独享;GROUP 共享';

ALTER TABLE "public"."shop_store_info" ADD COLUMN "visible_scope" varchar(20) NOT NULL DEFAULT 'ALL';
COMMENT ON COLUMN "public"."shop_store_info"."visible_scope" IS '可见范围：ALL 全部可见;SELF 独享;GROUP 共享';


-- ----------------------------
-- Table structure for shop_store_customer_scope
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_customer_scope";
CREATE TABLE "shop_store_customer_scope" (
  "scope_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "scope_obj" varchar(20) NOT NULL DEFAULT 'store',
  "scope_val" int8 NOT NULL,
   PRIMARY KEY ("scope_id")
)
;
COMMENT ON COLUMN "shop_store_customer_scope"."scope_id" IS '主键';
COMMENT ON COLUMN "shop_store_customer_scope"."store_id" IS '供应商编码';
COMMENT ON COLUMN "shop_store_customer_scope"."buyer_store_id" IS '客户编码';
COMMENT ON COLUMN "shop_store_customer_scope"."scope_obj" IS '可见范围对象：tag 标签；store 店铺';
COMMENT ON COLUMN "shop_store_customer_scope"."scope_val" IS '可见范围对象值';
COMMENT ON TABLE "shop_store_customer_scope" IS '供应商客户可见范围';


ALTER TABLE "public"."shop_store_info" ADD COLUMN "other_contacter" varchar(50) NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."shop_store_info"."other_contacter" IS '其他联系人';