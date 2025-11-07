ALTER TABLE "public"."invoicing_stock_bill_item"
  ADD COLUMN "base_unit_id" int8 NOT NULL DEFAULT 0,
  ADD COLUMN "base_unit_quantity" numeric(10,2) NOT NULL DEFAULT 0,
  ALTER COLUMN "unit_id" TYPE int8 USING "unit_id"::int8;

COMMENT ON COLUMN "public"."invoicing_stock_bill_item"."base_unit_id" IS '基本单位 id';

COMMENT ON COLUMN "public"."invoicing_stock_bill_item"."base_unit_quantity" IS '基本单位数量';

ALTER TABLE "public"."stock_supplier_order"
  ADD COLUMN "order_type" int4 NOT NULL DEFAULT 10,
  ADD COLUMN "src_order_id" varchar(50) NOT NULL DEFAULT '';

COMMENT ON COLUMN "public"."stock_supplier_order"."order_type" IS '订单类型 采购订单10 采购退单 20';
COMMENT ON COLUMN "public"."stock_supplier_order"."src_order_id" IS '来源订单';

ALTER TABLE "public"."stock_supplier_order_item"
  ADD COLUMN "order_type" int4 NOT NULL DEFAULT 10;

COMMENT ON COLUMN "public"."stock_supplier_order_item"."order_type" IS '订单类型 采购订单10 采购退单 20';

DROP TABLE IF EXISTS "stock_transfer_bill";
CREATE TABLE "stock_transfer_bill" (
 "pri_id" SERIAL8 NOT NULL,
 "bill_id" varchar(50) NOT NULL DEFAULT '',
 "from_warehouse_id" int8 NOT NULL DEFAULT 0,
 "to_warehouse_id" int8 NOT NULL DEFAULT 0,
 "amount" numeric(16,2) NOT NULL DEFAULT 0,
 "remark" varchar(200) NOT NULL DEFAULT '',
 "approver_id" int8 NOT NULL DEFAULT 0,
 "approve_time" timestamp(6) DEFAULT NULL,
 "out_approver_id" int8 NOT NULL DEFAULT 0,
 "out_approve_time" timestamp(6) DEFAULT NULL,
 "creator_id" int8 NOT NULL DEFAULT 0,
 "store_id" int8 NOT NULL DEFAULT 0,
 "state" int4 NOT NULL DEFAULT 0,
 "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 PRIMARY KEY ("pri_id")
)
;

COMMENT ON COLUMN "stock_transfer_bill"."bill_id" IS '卡编号';
COMMENT ON COLUMN "stock_transfer_bill"."from_warehouse_id" IS '用户编号';
COMMENT ON COLUMN "stock_transfer_bill"."to_warehouse_id" IS '操作用户';
COMMENT ON COLUMN "stock_transfer_bill"."amount" IS '自定义账户编码';
COMMENT ON COLUMN "stock_transfer_bill"."remark" IS '卡号账户名称';
COMMENT ON COLUMN "stock_transfer_bill"."approver_id" IS '银行名称';
COMMENT ON COLUMN "stock_transfer_bill"."approve_time" IS '银行卡卡号';
COMMENT ON COLUMN "stock_transfer_bill"."out_approver_id" IS '开户支行名称';
COMMENT ON COLUMN "stock_transfer_bill"."out_approve_time" IS '银行预留手机号';
COMMENT ON COLUMN "stock_transfer_bill"."creator_id" IS '开户省份编号';
COMMENT ON COLUMN "stock_transfer_bill"."store_id" IS '店铺 id';
COMMENT ON COLUMN "stock_transfer_bill"."state" IS '状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废';
COMMENT ON TABLE "stock_transfer_bill" IS '转仓单';

-- ----------------------------
-- Table structure for stock_transfer_bill_item
-- ----------------------------
DROP TABLE IF EXISTS "stock_transfer_bill_item";
CREATE TABLE "stock_transfer_bill_item" (
 "bill_pri_id" SERIAL8 NOT NULL,
 "bill_id" varchar(50) NOT NULL DEFAULT '',
 "from_warehouse_id" int8 NOT NULL DEFAULT 0,
 "to_warehouse_id" int8 NOT NULL DEFAULT 0,
 "store_id" int8 NOT NULL DEFAULT 0,
 "category_id" int8 NOT NULL DEFAULT 0,
 "product_id" int8 NOT NULL DEFAULT 0,
 "item_id" int8 NOT NULL DEFAULT 0,
 "unit_id" int8 NOT NULL DEFAULT 0,
 "item_name" varchar(100) NOT NULL DEFAULT '',
 "state" int NOT NULL DEFAULT 10,
 "quantity" numeric(10,2) NOT NULL DEFAULT 1,
 "unit_price" numeric(10,2) NOT NULL DEFAULT 0,
 "subtotal" numeric(16,2) NOT NULL DEFAULT 0,
 "remark" varchar(255) NOT NULL DEFAULT '',
 "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 PRIMARY KEY ("bill_pri_id")
)
;
COMMENT ON COLUMN "stock_transfer_bill_item"."bill_id" IS '转仓单';
COMMENT ON COLUMN "stock_transfer_bill_item"."from_warehouse_id" IS '转出仓库';
COMMENT ON COLUMN "stock_transfer_bill_item"."to_warehouse_id" IS '转入仓库';
COMMENT ON COLUMN "stock_transfer_bill_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "stock_transfer_bill_item"."category_id" IS '产品分类';
COMMENT ON COLUMN "stock_transfer_bill_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "stock_transfer_bill_item"."item_id" IS '货品编号';
COMMENT ON COLUMN "stock_transfer_bill_item"."unit_id" IS '单位编号';
COMMENT ON COLUMN "stock_transfer_bill_item"."item_name" IS '商品名称';
COMMENT ON COLUMN "stock_transfer_bill_item"."state" IS '状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废';
COMMENT ON COLUMN "stock_transfer_bill_item"."quantity" IS '商品数量';
COMMENT ON COLUMN "stock_transfer_bill_item"."unit_price" IS '单价';
COMMENT ON COLUMN "stock_transfer_bill_item"."subtotal" IS '小计';
COMMENT ON COLUMN "stock_transfer_bill_item"."remark" IS '备注';
COMMENT ON TABLE "stock_transfer_bill_item" IS '转仓单单据item表';
