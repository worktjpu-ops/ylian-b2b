DROP TABLE IF EXISTS "trade_wallet_order";
CREATE TABLE "trade_wallet_order" (
    "pid" SERIAL8 NOT NULL,
    "store_id" int8 NOT NULL DEFAULT 0,
    "user_id" int8 NOT NULL DEFAULT 0,
    "trade_type_id" int4 NOT NULL DEFAULT 0,
    "order_id" varchar(50) NOT NULL DEFAULT '',
    "recharge_level_id" int8 NOT NULL DEFAULT 0,
    "recharge_is_paid" int4 NOT NULL DEFAULT 3010,
    "recharge_pay_time" timestamp NOT NULL DEFAULT to_timestamp(0),
    "amount"  numeric(10,2) NOT NULL DEFAULT 0,
    "title" varchar(50) NOT NULL DEFAULT '',
    "withdraw_state" int4 NOT NULL DEFAULT 10,
    "withdraw_pay_time" timestamp NOT NULL DEFAULT to_timestamp(0),

    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("pid")
)
;
COMMENT ON COLUMN "trade_wallet_order"."pid" IS '自增 id';
COMMENT ON COLUMN "trade_wallet_order"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_wallet_order"."user_id" IS '用户编号';
COMMENT ON COLUMN "trade_wallet_order"."trade_type_id" IS '1203-充值; 1204-提现;';
COMMENT ON COLUMN "trade_wallet_order"."recharge_level_id" IS '充值编号';
COMMENT ON COLUMN "trade_wallet_order"."recharge_is_paid" IS '付款状态(ENUM):3010-未付款;3013-已付款';
COMMENT ON COLUMN "trade_wallet_order"."recharge_pay_time" IS '支付完成时间';
COMMENT ON COLUMN "trade_wallet_order"."amount" IS '交易金额';
COMMENT ON COLUMN "trade_wallet_order"."title" IS '标题';
COMMENT ON COLUMN "trade_wallet_order"."withdraw_state" IS '提现状态(ENUM):10-等待处理;20-已批准;30-被拒绝;40-正在处理中,50:已完成 60 失败 70 已取消';
COMMENT ON COLUMN "trade_wallet_order"."withdraw_pay_time" IS '提现完成时间';
COMMENT ON COLUMN "trade_wallet_order"."created_at" IS '创建时间';
COMMENT ON COLUMN "trade_wallet_order"."updated_at" IS '更新时间';
COMMENT ON TABLE "trade_wallet_order" IS '钱包充值提现记录';

DROP TABLE IF EXISTS "pay_wallet_withdraw_record";
CREATE TABLE "pay_wallet_withdraw_record" (
    "pid" SERIAL8 NOT NULL,
    "store_id" int8 NOT NULL DEFAULT 0,
    "withdraw_id" varchar(50) NOT NULL DEFAULT '',
    "order_id" varchar(50) NOT NULL DEFAULT '',
    "refund_request_id" varchar(50) NOT NULL DEFAULT '',
    "other_refund_no" varchar(50) NOT NULL DEFAULT '',
    "amount"  numeric(10,2) NOT NULL DEFAULT 0,
    "state" int4 NOT NULL DEFAULT 0,
    "ext_info" text NOT NULL DEFAULT '',
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("pid")
)
;
COMMENT ON COLUMN "pay_wallet_withdraw_record"."pid" IS '自增 id';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."withdraw_id" IS '提现申请号';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."order_id" IS '原订单 id';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."refund_request_id" IS '请求 id';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."other_refund_no" IS '其他退款单号';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."amount" IS '交易金额';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."state" IS '提现状态(ENUM):10-等待处理;20-已批准;30-被拒绝;40-正在处理中,50:已完成 60 失败 70 已取消';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."ext_info" IS '扩展信息';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."created_at" IS '创建时间';
COMMENT ON COLUMN "pay_wallet_withdraw_record"."updated_at" IS '更新时间';
COMMENT ON TABLE "pay_wallet_withdraw_record" IS '钱包提现原路退回记录';