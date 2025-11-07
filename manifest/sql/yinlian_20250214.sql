-- ----------------------------
-- pt_product_item_unit
-- ----------------------------
ALTER TABLE "public"."pt_product_item_unit" ADD COLUMN "is_sale_default" bool NOT NULL DEFAULT false;
COMMENT ON COLUMN "public"."pt_product_item_unit"."is_sale_default" IS '分销默认单位';

ALTER TABLE "public"."pt_product_item_unit" ADD COLUMN "is_purchase_default" bool NOT NULL DEFAULT false;
COMMENT ON COLUMN "public"."pt_product_item_unit"."is_purchase_default" IS '采购默认单位';

ALTER TABLE "public"."pt_product_item_unit" ADD COLUMN "cost_price" numeric(10,2) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."pt_product_item_unit"."cost_price" IS '成本价';

ALTER TABLE "public"."pt_product_item_unit" ADD COLUMN "max_sale_price" numeric(10,2) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."pt_product_item_unit"."max_sale_price" IS '最高售价';

ALTER TABLE "public"."pt_product_item_unit" ADD COLUMN "min_sale_price" numeric(10,2) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."pt_product_item_unit"."min_sale_price" IS '最低售价';



ALTER TABLE "public"."pt_product_item" ADD COLUMN "item_short" varchar(255) NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."pt_product_item"."item_short" IS '简称';

ALTER TABLE "public"."pt_product_item" ADD COLUMN "freight_type" int2 NOT NULL DEFAULT 200;
COMMENT ON COLUMN "public"."pt_product_item"."freight_type" IS '运费类型 (ENUM):100-包邮;200-到付';

ALTER TABLE "public"."pt_product_item" ADD COLUMN "verify_inventory_id" int2 NOT NULL DEFAULT 10;
COMMENT ON COLUMN "public"."pt_product_item"."verify_inventory_id" IS '校验库存 10 跟随系统设置; 20 校验库存; 30 不校验库存';

ALTER TABLE "public"."pt_product_item" ADD COLUMN "minor_info" text NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."pt_product_item"."minor_info" IS '辅助信息';


update pt_product_item set verify_inventory_id = 10, freight_type = 200, item_short=item_name;

-- ----------------------------
-- Table structure for shop_store_fee_apply
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_fee_apply";
CREATE TABLE "shop_store_fee_apply" (
  "apply_id" varchar(50) NOT NULL,
  "store_id" int8 NOT NULL,
  "admin_id" int8 NOT NULL DEFAULT 0,
  "apply_from" varchar(50) NOT NULL,
  "state" int2 NOT NULL DEFAULT 10,
  "cfg" text NOT NULL DEFAULT '',
  "is_soft_trial" bool NOT NULL DEFAULT false,
  "sale_price" numeric(10,2) NOT NULL DEFAULT 0,
  "pay_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "apply_at" timestamp(6),
  "audit_at" timestamp(6),
  "pay_at" timestamp(6),
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   PRIMARY KEY ("apply_id")
)
;
COMMENT ON COLUMN "shop_store_fee_apply"."apply_id" IS '主键';
COMMENT ON COLUMN "shop_store_fee_apply"."store_id" IS '供应商编码';
COMMENT ON COLUMN "shop_store_fee_apply"."admin_id" IS '操作管理员';
COMMENT ON COLUMN "shop_store_fee_apply"."apply_from" IS '申请来源：颖链客服申请 y2y,供应商申请 s2y';
COMMENT ON COLUMN "shop_store_fee_apply"."state" IS '状态：10 待审核;20 通过;30 不通过';
COMMENT ON COLUMN "shop_store_fee_apply"."cfg" IS '付费订阅详情： StoreConfigFeeOutput';
COMMENT ON COLUMN "shop_store_fee_apply"."is_soft_trial" IS '是否包含pc软件订阅试用';
COMMENT ON COLUMN "shop_store_fee_apply"."sale_price" IS '售价';
COMMENT ON COLUMN "shop_store_fee_apply"."pay_amount" IS '实付金额';
COMMENT ON COLUMN "shop_store_fee_apply"."apply_at" IS '申请日期';
COMMENT ON COLUMN "shop_store_fee_apply"."audit_at" IS '审核日期';
COMMENT ON COLUMN "shop_store_fee_apply"."pay_at" IS '支付日期';
COMMENT ON TABLE "shop_store_fee_apply" IS '合作供应商付费申请表';

-- 数据升级
INSERT INTO "public"."shop_store_config" ( "key", "customer_store_id", "title", "datatype", "value", "type", "note" ) SELECT
    'fee.default_account_max' AS "key",
    store_id AS customer_store_id,
    '默认最大账号数' AS title,
    'number' AS datatype,
    '5' AS "value",
    'y2y' AS "type",
    '费用订阅' AS note
FROM
  shop_store_base
WHERE
  store_type = 2
  AND store_id NOT IN ( SELECT customer_store_id FROM shop_store_config WHERE "key" = 'fee.default_account_max' );