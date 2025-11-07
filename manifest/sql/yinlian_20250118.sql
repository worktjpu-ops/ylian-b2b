-- ----------------------------
-- Table structure for pay_user_bank_card
-- ----------------------------
DROP TABLE IF EXISTS "pay_store_bank_card";
CREATE TABLE "pay_store_bank_card" (
  "bank_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0,
  "user_id" int8 NOT NULL DEFAULT 0,
  "card_no" varchar(10) NOT NULL DEFAULT '',
  "bank_name" varchar(20) NOT NULL DEFAULT '',
  "card_name" varchar(50) NOT NULL DEFAULT '',
  "card_code" varchar(50) NOT NULL DEFAULT '',
  "card_address" varchar(30) NOT NULL DEFAULT '',
  "card_mobile" varchar(20) NOT NULL DEFAULT '',
  "province_id" int8 NOT NULL DEFAULT 0,
  "city_id" int8 NOT NULL DEFAULT 0,
  "bing_time" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "is_unbind" bool NOT NULL DEFAULT false,
  "settlement_account_type_id" int4 NOT NULL DEFAULT 1004,
  "type_id" varchar(20) NOT NULL DEFAULT '',
  "is_default" bool NOT NULL DEFAULT false,
  "enable" bool NOT NULL DEFAULT true,
  "initial_balance" numeric(16,2) NOT NULL DEFAULT 0,
  "account_balance" numeric(16,2) NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("bank_id")
)
;
COMMENT ON COLUMN "pay_store_bank_card"."bank_id" IS '卡编号';
COMMENT ON COLUMN "pay_store_bank_card"."store_id" IS '用户编号';
COMMENT ON COLUMN "pay_store_bank_card"."user_id" IS '操作用户';
COMMENT ON COLUMN "pay_store_bank_card"."card_no" IS '自定义账户编码';
COMMENT ON COLUMN "pay_store_bank_card"."card_name" IS '卡号账户名称';
COMMENT ON COLUMN "pay_store_bank_card"."bank_name" IS '银行名称';
COMMENT ON COLUMN "pay_store_bank_card"."card_code" IS '银行卡卡号';
COMMENT ON COLUMN "pay_store_bank_card"."card_address" IS '开户支行名称';
COMMENT ON COLUMN "pay_store_bank_card"."card_mobile" IS '银行预留手机号';
COMMENT ON COLUMN "pay_store_bank_card"."province_id" IS '开户省份编号';
COMMENT ON COLUMN "pay_store_bank_card"."city_id" IS '开户城市编号';
COMMENT ON COLUMN "pay_store_bank_card"."bing_time" IS '银行卡绑定时间';
COMMENT ON COLUMN "pay_store_bank_card"."is_unbind" IS '是否解绑';
COMMENT ON COLUMN "pay_store_bank_card"."settlement_account_type_id" IS '账户类别(ENUM):1001-微信;1002-支付宝;1003-现金;1004-银行';
COMMENT ON COLUMN "pay_store_bank_card"."type_id" IS '卡的类型编号，online，offline';
COMMENT ON COLUMN "pay_store_bank_card"."is_default" IS '用户当前所选默认提现卡';
COMMENT ON COLUMN "pay_store_bank_card"."enable" IS '是否可用(BOOL):1-启用;0-禁用';
COMMENT ON COLUMN "pay_store_bank_card"."initial_balance" IS '初始余额';
COMMENT ON COLUMN "pay_store_bank_card"."account_balance" IS '账户余额';
COMMENT ON TABLE "pay_store_bank_card" IS '店铺账户表';

ALTER TABLE "public"."pay_yeepay_merchant"
  ADD COLUMN "application_info" text NOT NULL DEFAULT '';

COMMENT ON COLUMN "public"."pay_yeepay_merchant"."application_info" IS '申请原始信息';



--UPDATE pay_consume_trade set trade_discount =0 where trade_is_paid = 3010;


-- ----------------------------
-- Table structure for trade_pick_return
-- ----------------------------
DROP TABLE IF EXISTS "trade_pick_return";
CREATE TABLE "trade_pick_return" (
  "pick_return_id" varchar(50) NOT NULL DEFAULT '',
  "state" int2 NOT NULL DEFAULT 100,
  "receive_state" int2 NOT NULL DEFAULT 100,
  "pay_state" int2 NOT NULL DEFAULT 100,
  "return_subtotal" numeric(10,2) NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL,
  "buyer_store_id" int8 NOT NULL,
  "seller_id" int8 NOT NULL DEFAULT 0,
  "employee_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "address" text NOT NULL DEFAULT '',
  "remark" text NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("pick_return_id")
)
;
COMMENT ON COLUMN "trade_pick_return"."pick_return_id" IS '出库退单编号';
COMMENT ON COLUMN "trade_pick_return"."state" IS '审核状态：100 待审核，200 已审核，300 不通过';
COMMENT ON COLUMN "trade_pick_return"."receive_state" IS '收货状态：100 未收货，200 部分收货，300 已收货';
COMMENT ON COLUMN "trade_pick_return"."pay_state" IS '退款状态：100 未退款，200 部分退款，300 已退款';
COMMENT ON COLUMN "trade_pick_return"."return_subtotal" IS '退单金额';
COMMENT ON COLUMN "trade_pick_return"."store_id" IS '卖家店铺';
COMMENT ON COLUMN "trade_pick_return"."buyer_store_id" IS '买家店铺';
COMMENT ON COLUMN "trade_pick_return"."seller_id" IS '卖家编号';
COMMENT ON COLUMN "trade_pick_return"."employee_id" IS '业务员';
COMMENT ON COLUMN "trade_pick_return"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_pick_return"."stock_bill_id" IS '出库单编号';
COMMENT ON COLUMN "trade_pick_return"."address" IS '地址';
COMMENT ON COLUMN "trade_pick_return"."remark" IS '备注';
COMMENT ON TABLE "trade_pick_return" IS '出库退单表';

-- ----------------------------
-- Table structure for trade_pick_return_item
-- ----------------------------
DROP TABLE IF EXISTS "trade_pick_return_item";
CREATE TABLE "trade_pick_return_item" (
  "id" SERIAL8 NOT NULL,
  "pick_return_id" varchar(50) NOT NULL DEFAULT '',
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL,
  "stock_bill_item_id" int8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "unit_id" int4 NOT NULL DEFAULT 0,
  "item_name" varchar(100) NOT NULL DEFAULT '',
  "quantity" numeric(10,2) NOT NULL DEFAULT 0,
  "price" numeric(10,2) NOT NULL DEFAULT 0,
  "remark" text NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "trade_pick_return_item"."id" IS '出库退单详情编号';
COMMENT ON COLUMN "trade_pick_return_item"."pick_return_id" IS '出库退单编号';
COMMENT ON COLUMN "trade_pick_return_item"."stock_bill_id" IS '出库单编号';
COMMENT ON COLUMN "trade_pick_return_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_pick_return_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_pick_return_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "trade_pick_return_item"."item_id" IS '货品编号';
COMMENT ON COLUMN "trade_pick_return_item"."unit_id" IS '单位编号';
COMMENT ON COLUMN "trade_pick_return_item"."item_name" IS '商品名称';
COMMENT ON COLUMN "trade_pick_return_item"."quantity" IS '商品数量';
COMMENT ON COLUMN "trade_pick_return_item"."price" IS '单价';
COMMENT ON TABLE "trade_pick_return_item" IS '出库退单详情表';

-- ----------------------------
-- 支持多备注
-- ----------------------------
ALTER TABLE "public"."trade_order_note" RENAME COLUMN "order_id" TO "obj_id";
COMMENT ON COLUMN "public"."trade_order_note"."obj_id" IS '对象编号';