-- ----------------------------
-- Table structure for shop_store_pay_activity
-- ----------------------------
DROP TABLE IF EXISTS "public"."shop_store_pay_activity";
CREATE TABLE "public"."shop_store_pay_activity" (
  "pay_activity_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0,
  "payment_type_id" int2 NOT NULL,
  "cash_discount" numeric(20,2) NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

  PRIMARY KEY ("pay_activity_id")
)
;
COMMENT ON COLUMN "public"."shop_store_pay_activity"."pay_activity_id" IS '支付活动编号';
COMMENT ON COLUMN "public"."shop_store_pay_activity"."store_id" IS '店铺编号';
COMMENT ON COLUMN "public"."shop_store_pay_activity"."payment_type_id" IS '支付方式';
COMMENT ON COLUMN "public"."shop_store_pay_activity"."cash_discount" IS '现金折扣';
COMMENT ON COLUMN "public"."shop_store_pay_activity"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."shop_store_pay_activity"."updated_at" IS '更新时间';
COMMENT ON TABLE "public"."shop_store_pay_activity" IS '支付折扣表';


-- 更新 yop 历史
ALTER TABLE "public"."pay_yop_history"
  ADD COLUMN "trace_id" varchar(64) NOT NULL DEFAULT '';

ALTER TABLE "public"."pay_consume_deposit"
  ALTER COLUMN "currency_id" SET DEFAULT 86;

COMMENT ON COLUMN "public"."pay_yop_history"."trace_id" IS '请求 id';


-- ----------------------------
-- Table structure for pay_yeepay_trade_divide
-- ----------------------------
DROP TABLE IF EXISTS "pay_yeepay_trade_divide";
CREATE TABLE "pay_yeepay_trade_divide"
(
  "pid"                     SERIAL8     NOT NULL,
  "store_id"                int8        NOT NULL DEFAULT 0,
  "order_id"                varchar(50) NOT NULL DEFAULT '',
  "divide_request_id"       varchar(32) NOT NULL DEFAULT '',
  "merchant_no"             varchar(32) NOT NULL DEFAULT '',
  "amount"                  numeric(10,2) NOT NULL DEFAULT 0,
  "divide_detail_no"        varchar(32) NOT NULL DEFAULT '',
  "divide_detail"           json        NOT NULL DEFAULT '{}',
  "status"                  varchar(16) NOT NULL DEFAULT '',
  "yop_create_date"         varchar(24) NOT NULL DEFAULT '',
  "yop_divide_success_date" varchar(24) NOT NULL DEFAULT '',
  "created_at"              timestamp   NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at"              timestamp   NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("pid")
)
;
COMMENT ON COLUMN "pay_yeepay_trade_divide"."pid" IS '自增 id';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."store_id" IS '店铺 id';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."order_id" IS '订单 id';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."divide_request_id" IS '商户分账请求号';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."merchant_no" IS '商户号';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."amount" IS '商户分账金额';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."divide_detail_no" IS '易宝分账明细单号';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."divide_detail" IS '分账详情 divideDetailNo:易宝分账明细单号 ledgerNo  分账接收方编号 amount 分账金额 divideDetailDesc 分账说明';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."status" IS '分账状态';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."yop_create_date" IS '分账申请时间';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."yop_divide_success_date" IS '分账完成时间';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."created_at" IS '创建时间';
COMMENT ON COLUMN "pay_yeepay_trade_divide"."updated_at" IS '更新时间';
COMMENT ON TABLE "pay_yeepay_trade_divide" IS '易宝交易分账';

-- 更新钱包
ALTER TABLE "public"."pay_store_resource" RENAME COLUMN "user_sp" TO "account_book_no";

ALTER TABLE "public"."pay_store_resource" RENAME COLUMN "user_sp_frozen" TO "yop_account_book_no";

ALTER TABLE "public"."pay_store_resource"
  ADD COLUMN "yop_balance" numeric(64,2) NOT NULL DEFAULT 0,
  ADD COLUMN "yop_freeze_balance" numeric(64,2) NOT NULL DEFAULT 0,
ALTER COLUMN "account_book_no" TYPE varchar(64) USING "account_book_no"::varchar(64),
  ALTER COLUMN "account_book_no" SET DEFAULT '',
  ALTER COLUMN "yop_account_book_no" TYPE varchar(64) USING "yop_account_book_no"::varchar(64),
  ALTER COLUMN "yop_account_book_no" SET DEFAULT '';

COMMENT ON COLUMN "public"."pay_store_resource"."account_book_no" IS '一个 uuid 氢钱包地址';
COMMENT ON COLUMN "public"."pay_store_resource"."yop_account_book_no" IS '易宝氢钱包地址';
COMMENT ON COLUMN "public"."pay_store_resource"."yop_balance" IS '易宝氢钱包可用余额';
COMMENT ON COLUMN "public"."pay_store_resource"."yop_freeze_balance" IS '易宝氢钱包冻结金额';



--- 更新交易字段
ALTER TABLE "public"."pay_consume_trade"
  ADD COLUMN "payment_time" timestamp NOT NULL DEFAULT to_timestamp(0),
  ADD COLUMN "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ADD COLUMN "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP;

COMMENT ON COLUMN "public"."pay_consume_trade"."payment_time" IS '支付时间';
COMMENT ON COLUMN "public"."pay_consume_trade"."created_at" IS '创建时间';
COMMENT ON COLUMN "public"."pay_consume_trade"."updated_at" IS '更新时间';

-- ----------------------------
-- Indexes structure for table account_user_base
-- ----------------------------
ALTER TABLE "account_user_base" ADD deleted_at  timestamp(6) ;
COMMENT ON COLUMN "public"."account_user_base"."deleted_at" IS '是否删除：0 未删除；1 删除';

DROP INDEX IF EXISTS user_base_user_account;
CREATE INDEX "user_base_user_account" ON "account_user_base" USING btree (
  "user_account" ASC NULLS LAST
);

-- ----------------------------
-- Indexes structure for table account_user_bind_connect
-- ----------------------------
ALTER TABLE "account_user_bind_connect" ADD deleted_at  timestamp(6) ;
COMMENT ON COLUMN "public"."account_user_bind_connect"."deleted_at" IS '是否删除：0 未删除；1 删除';

DROP INDEX IF EXISTS "user_bind_connect_bind_type";
ALTER TABLE "account_user_bind_connect" DROP CONSTRAINT "account_user_bind_connect_pkey";
ALTER TABLE "account_user_bind_connect" ADD CONSTRAINT "account_user_bind_connect_pkey" PRIMARY KEY ("bind_id","user_id");

-- ----------------------------
-- Indexes structure for table account_user_bind_connect
-- ----------------------------
ALTER TABLE "shop_store_share_code" ADD expired_at timestamp(6);
COMMENT ON COLUMN "public"."shop_store_share_code"."expired_at" IS '过期时间';


-- ----------------------------
-- Table structure for pay_consume_repayment
-- ----------------------------
DROP TABLE IF EXISTS "pay_consume_repayment";
CREATE TABLE "pay_consume_repayment"
(
  "ctr_id"     varchar(35)   NOT NULL DEFAULT '',
  "order_ids"  varchar(1024) NOT NULL DEFAULT '',
  "ext_param"  varchar(1024) NOT NULL DEFAULT '',
  "created_at" timestamp     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "pay_consume_repayment"."ctr_id" IS '还款编号';
COMMENT ON COLUMN "pay_consume_repayment"."order_ids" IS '订单编号(DOT),最多支32 个';
COMMENT ON COLUMN "pay_consume_repayment"."ext_param" IS '预留字段，扩展参数';
COMMENT ON COLUMN "pay_consume_repayment"."created_at" IS '创建时间';
COMMENT ON COLUMN "pay_consume_repayment"."updated_at" IS '更新时间';
COMMENT ON TABLE "pay_consume_repayment" IS '还款关联订单表';

-- ----------------------------
-- Table structure for pt_product_spec_item
-- ----------------------------
DROP SEQUENCE IF EXISTS pt_product_spec_item_spec_item_id_seq2;
CREATE SEQUENCE pt_product_spec_item_spec_item_id_seq2 START WITH 1000 INCREMENT BY 1;
ALTER TABLE pt_product_spec_item ALTER COLUMN spec_item_id TYPE  int8;
ALTER TABLE pt_product_spec_item ALTER spec_item_id set NOT NULL ;
ALTER TABLE pt_product_spec_item ALTER spec_item_id set DEFAULT nextval('pt_product_spec_item_spec_item_id_seq2');

DELETE FROM pt_product_spec WHERE spec_id=1001;
INSERT INTO "public"."pt_product_spec" ("spec_id", "spec_name", "spec_remark", "spec_format", "spec_sort", "category_id", "spec_buildin") VALUES (1000, '单位', '', 'image', 0, 0, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (1, 0, 0, 1000, '克', 10, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (2, 0, 0, 1000, '千克', 20, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (3, 0, 0, 1000, '袋', 30, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (4, 0, 0, 1000, '桶', 40, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (5, 0, 0, 1000, '板', 50, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (6, 0, 0, 1000, '箱', 60, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (7, 0, 0, 1000, '个', 70, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (9, 0, 0, 1000, '瓶', 80, 't');
INSERT INTO "public"."pt_product_spec_item" ("spec_item_id", "store_id", "category_id", "spec_id", "spec_item_name", "spec_item_sort", "spec_item_enable") VALUES (10, 0, 0, 1000, '件', 90, 't');
