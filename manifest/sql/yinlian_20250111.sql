ALTER TABLE "public"."trade_order_base" ADD COLUMN "seller_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_base"."seller_id" IS '供应商制单人';

ALTER TABLE "public"."trade_order_base" ADD COLUMN "seller_nickname" varchar(50) NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."trade_order_base"."seller_nickname" IS '卖家昵称';

ALTER TABLE "public"."trade_order_base" ADD COLUMN "employee_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_base"."employee_id" IS '供应商业务员';

ALTER TABLE "public"."trade_order_base" ADD COLUMN "employee_nickname" varchar(50) NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."trade_order_base"."employee_nickname" IS '业务员昵称';

ALTER TABLE "public"."trade_order_info" ALTER COLUMN "order_type" SET DEFAULT 100;
update trade_order_info set order_type = 100 where order_type=0;

ALTER TABLE "public"."trade_order_info" ADD COLUMN "suggest_warehouse_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_info"."suggest_warehouse_id" IS '订单优先发货仓库，发货时可以选择其他仓库';

ALTER TABLE "public"."trade_order_info" ADD COLUMN "expected_delivery_time" timestamp(6);
COMMENT ON COLUMN "public"."trade_order_info"."expected_delivery_time" IS '期望发货时间';

ALTER TABLE "public"."shop_store_shipping_address" ADD COLUMN "customer_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."shop_store_shipping_address"."customer_id" IS '客户编码';
COMMENT ON COLUMN "public"."shop_store_shipping_address"."ss_type" IS '地址类型(ENUM):1-发货地址，2-收获地址，20-客户收货地址';

ALTER TABLE "public"."trade_order_data" ALTER COLUMN "buyer_mobile" TYPE varchar(20);
ALTER TABLE "public"."trade_order_info" ALTER COLUMN "order_title" TYPE text;
-- ----------------------------
-- 跟新历史数据 trade_order_base
-- ----------------------------
update trade_order_base set store_name = xx.store_name,seller_nickname = xx.user_nickname from (
    SELECT
        sb.store_name,
        ui.user_nickname,
        x.store_id,
        x.user_id
    FROM
    (
        SELECT
            ur.store_id,
            ( ARRAY_AGG ( ur.user_id ) ),
            ( ARRAY_AGG ( ur.user_id ) ) [ 1 ] AS user_id
        FROM account_user_role_company AS ur
        INNER JOIN shop_store_role AS sr ON sr.role_id = ur.role_id
        WHERE  sr.role_key = 'Admin'
        GROUP BY ur.store_id
        ORDER BY ur.store_id ASC
    ) AS x
    INNER JOIN account_user_info AS ui ON ui.user_id = x.user_id
    INNER JOIN shop_store_base AS sb on sb.store_id = x.store_id
) as xx where trade_order_base.store_id = xx.store_id;

-- ----------------------------
-- Table structure for trade_pick_return
-- ----------------------------
DROP TABLE IF EXISTS "trade_pick_return";
CREATE TABLE "trade_pick_return" (
  "pick_return_id" varchar(50) NOT NULL DEFAULT '',
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "state" varchar(100) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "seller_id" int8 NOT NULL DEFAULT 0,
  "employee_id" int8 NOT NULL DEFAULT 0,
  "address" text NOT NULL DEFAULT '{}',
  "remark" text NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("pick_return_id")
)
;
COMMENT ON COLUMN "trade_pick_return"."pick_return_id" IS '出库退单编号';
COMMENT ON COLUMN "trade_pick_return"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_pick_return"."stock_bill_id" IS '出库单编号';
COMMENT ON COLUMN "trade_pick_return"."state" IS '审核状态：pending 待审核，success 已审核，fail 不通过';
COMMENT ON COLUMN "trade_pick_return"."store_id" IS '卖家店铺';
COMMENT ON COLUMN "trade_pick_return"."buyer_store_id" IS '买家店铺';
COMMENT ON COLUMN "trade_pick_return"."seller_id" IS '卖家编号';
COMMENT ON COLUMN "trade_pick_return"."employee_id" IS '业务员';
COMMENT ON COLUMN "trade_pick_return"."address" IS '地址';
COMMENT ON COLUMN "trade_pick_return"."remark" IS '备注';
COMMENT ON TABLE "trade_pick_return" IS '出库退单表';


DROP TABLE IF EXISTS "trade_pick_return_item";
CREATE TABLE "trade_pick_return_item" (
  "id" SERIAL8 NOT NULL,
  "pick_return_id" varchar(50) NOT NULL DEFAULT '',
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_item_id" int8 NOT NULL DEFAULT 0,
  "state" varchar(100) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL,
  "stock_bill_item_id" int8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "unit_id" int4 NOT NULL DEFAULT 0,
  "item_name" varchar(100) NOT NULL DEFAULT '',
  "quantity" int8 NOT NULL DEFAULT 1,
  "price" numeric(10,2) NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "trade_pick_return_item"."id" IS '出库退单详情编号';
COMMENT ON COLUMN "trade_pick_return_item"."pick_return_id" IS '出库退单编号';
COMMENT ON COLUMN "trade_pick_return_item"."stock_bill_id" IS '出库单编号';
COMMENT ON COLUMN "trade_pick_return_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_pick_return_item"."order_item_id" IS '订单项编号';
COMMENT ON COLUMN "trade_pick_return_item"."state" IS '审核状态：pending 待审核，success 已审核，fail 不通过';
COMMENT ON COLUMN "trade_pick_return_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_pick_return_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "trade_pick_return_item"."item_id" IS '货品编号';
COMMENT ON COLUMN "trade_pick_return_item"."unit_id" IS '单位编号';
COMMENT ON COLUMN "trade_pick_return_item"."item_name" IS '商品名称';
COMMENT ON COLUMN "trade_pick_return_item"."quantity" IS '商品数量';
COMMENT ON COLUMN "trade_pick_return_item"."price" IS '单价';
COMMENT ON TABLE "trade_pick_return_item" IS '出库退单详情表';

