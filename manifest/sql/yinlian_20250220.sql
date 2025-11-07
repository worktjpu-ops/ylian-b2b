-- ----------------------------
-- Table structure for invoicing_stocktaking_base
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_stocktaking_base";
CREATE TABLE "invoicing_stocktaking_base" (
    "audit_id" varchar(50) NOT NULL DEFAULT '',
    "warehouse_id" int4 NOT NULL DEFAULT 0,
    "warehouse_amount" numeric(20,6) NOT NULL DEFAULT 0,
    "audit_amount" numeric(20,6) NOT NULL DEFAULT 0,
    "difference_profit_amount" numeric(20,6) NOT NULL DEFAULT 0,
    "audit_status" int2 NOT NULL DEFAULT 0,
    "audit_remark" varchar(500) NOT NULL DEFAULT '',
    "store_id"int8 NOT NULL DEFAULT 0,
    "creator_user_id" int8 NOT NULL DEFAULT 0,
    "audit_user_id" int8 NOT NULL DEFAULT 0,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("audit_id")
)
;
COMMENT ON COLUMN "invoicing_stocktaking_base"."audit_id" IS '库存盘点编号';
COMMENT ON COLUMN "invoicing_stocktaking_base"."warehouse_id" IS '仓库编号';
COMMENT ON COLUMN "invoicing_stocktaking_base"."warehouse_amount" IS '库存金额';
COMMENT ON COLUMN "invoicing_stocktaking_base"."audit_amount" IS '盘点金额';
COMMENT ON COLUMN "invoicing_stocktaking_base"."difference_profit_amount" IS '盈亏金额';
COMMENT ON COLUMN "invoicing_stocktaking_base"."audit_status" IS '审核状态：0-待审核，1-已审核，2-已作废';
COMMENT ON COLUMN "invoicing_stocktaking_base"."audit_remark" IS '备注';
COMMENT ON COLUMN "invoicing_stocktaking_base"."store_id" IS '所属店铺';
COMMENT ON COLUMN "invoicing_stocktaking_base"."creator_user_id" IS '制单人';
COMMENT ON COLUMN "invoicing_stocktaking_base"."audit_user_id" IS '审核人';
COMMENT ON TABLE "invoicing_stocktaking_base" IS '库存盘点表';

-- ----------------------------
-- Table structure for invoicing_stocktaking_item
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_stocktaking_item";
CREATE TABLE "invoicing_stocktaking_item" (
    "audit_item_id" SERIAL8 NOT NULL,
    "audit_id" varchar(50) NOT NULL DEFAULT '',
    "product_id" int8 NOT NULL DEFAULT 0,
    "item_id" int8 NOT NULL DEFAULT 0,
    "unit_id" int4 NOT NULL DEFAULT 0,
    "warehouse_id" int4 NOT NULL DEFAULT 0,
    "warehouse_quantity" numeric(10,2) NOT NULL DEFAULT 0,
    "audit_quantity" numeric(10,2) NOT NULL DEFAULT 0,
    "difference_quantity" numeric(10,2) NOT NULL DEFAULT 0,
    "cost_unit_price" numeric(20,6) NOT NULL DEFAULT 0,
    "difference_profit_amount" numeric(20,6) NOT NULL DEFAULT 0,
    "audit_remark" varchar(500) NOT NULL DEFAULT '',
    "store_id"int8 NOT NULL DEFAULT 0,
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("audit_item_id")
)
;
COMMENT ON COLUMN "invoicing_stocktaking_item"."audit_item_id" IS '库存盘点商品单号';
COMMENT ON COLUMN "invoicing_stocktaking_item"."audit_id" IS '库存盘点编号';
COMMENT ON COLUMN "invoicing_stocktaking_item"."product_id" IS '商品编号（冗余）';
COMMENT ON COLUMN "invoicing_stocktaking_item"."item_id" IS 'SKU';
COMMENT ON COLUMN "invoicing_stocktaking_item"."unit_id" IS '商品单位id（冗余）';
COMMENT ON COLUMN "invoicing_stocktaking_item"."warehouse_id" IS '仓库编号';
COMMENT ON COLUMN "invoicing_stocktaking_item"."warehouse_quantity" IS '库存数量';
COMMENT ON COLUMN "invoicing_stocktaking_item"."audit_quantity" IS '盘点数量';
COMMENT ON COLUMN "invoicing_stocktaking_item"."difference_quantity" IS '盈亏数量';
COMMENT ON COLUMN "invoicing_stocktaking_item"."cost_unit_price" IS '成本单价';
COMMENT ON COLUMN "invoicing_stocktaking_item"."difference_profit_amount" IS '盈亏金额';
COMMENT ON COLUMN "invoicing_stocktaking_item"."audit_remark" IS '备注';
COMMENT ON COLUMN "invoicing_stocktaking_item"."store_id" IS '所属店铺';
COMMENT ON TABLE "invoicing_stocktaking_item" IS '商品SKU库存盘点表';