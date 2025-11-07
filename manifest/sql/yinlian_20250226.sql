-- ----------------------------
-- Table structure for pay_consume_withdraw
-- ----------------------------
DROP TABLE IF EXISTS "pay_consume_withdraw";
CREATE TABLE "pay_consume_withdraw" (
  "withdraw_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT 0,
  "other_refund_no" varchar(50) NOT NULL DEFAULT '',
  "request_amount" numeric(12,2) NOT NULL DEFAULT 0,
  "receive_amount" DECIMAL(12,2) NOT NULL DEFAULT 0,
  "fee_amount" numeric(12,2) NOT NULL DEFAULT 0,
  "fee_rate" DECIMAL(6,5) NOT NULL DEFAULT 0,
  "mobile" varchar(255) NOT NULL DEFAULT '',
  "state" int4 NOT NULL DEFAULT 10,
  "remark" varchar(255) NOT NULL DEFAULT '',
  "fund_account_id" bigint NOT NULL DEFAULT 0,
  "bank_name" varchar(50) NOT NULL DEFAULT '',
  "card_name" varchar(50) NOT NULL DEFAULT '',
  "card_code" varchar(32) NOT NULL DEFAULT '',
  "card_type" varchar(30) NOT NULL DEFAULT '',
  "bank_head_code" varchar(30) NOT NULL DEFAULT '',
  "bank_branch_code" varchar(30) NOT NULL DEFAULT '',
  "receive_type" varchar(50) NOT NULL DEFAULT 'REAL_TIME',
  "request_id" varchar(50) NOT NULL DEFAULT '',
  "request_time" timestamp,
  "operator_user_id" int8 NOT NULL DEFAULT 0,
  "operator_time" timestamp,
  "operator_remark" varchar(255) NOT NULL DEFAULT '',
  "channel_state" varchar(50) DEFAULT '',
  "channel_fail_reason" varchar(255) DEFAULT '',
  "mode" int2 NOT NULL DEFAULT 1,
  "notify" json DEFAULT '{}',
  "version" int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  primary key(withdraw_id)
)
;
COMMENT ON COLUMN "pay_consume_withdraw"."withdraw_id" IS '编号';
COMMENT ON COLUMN "pay_consume_withdraw"."user_id" IS '用户编号';
COMMENT ON COLUMN "pay_consume_withdraw"."store_id" IS '所属店铺';
COMMENT ON COLUMN "pay_consume_withdraw"."order_id" IS '关联订单 id';
COMMENT ON COLUMN "pay_consume_withdraw"."other_refund_no" IS '关联退款单号';
COMMENT ON COLUMN "pay_consume_withdraw"."request_amount" IS '申请金额';
COMMENT ON COLUMN "pay_consume_withdraw"."receive_amount" IS '到账金额';
COMMENT ON COLUMN "pay_consume_withdraw"."fee_amount" IS '手续费金额';
COMMENT ON COLUMN "pay_consume_withdraw"."fee_rate" IS '手续费';
COMMENT ON COLUMN "pay_consume_withdraw"."mobile" IS '联系手机';
COMMENT ON COLUMN "pay_consume_withdraw"."state" IS '提现状态(ENUM):10 待审核 20 审核通过 30 审核拒绝 40 打款处理中 50 打款成功 60 打款失败 70 已取消';
COMMENT ON COLUMN "pay_consume_withdraw"."remark" IS '用户备注';
COMMENT ON COLUMN "pay_consume_withdraw"."fund_account_id" IS '资金账户 id';
COMMENT ON COLUMN "pay_consume_withdraw"."bank_name" IS '银行名称';
COMMENT ON COLUMN "pay_consume_withdraw"."card_name" IS '开户名称';
COMMENT ON COLUMN "pay_consume_withdraw"."card_code" IS '银行账户';
COMMENT ON COLUMN "pay_consume_withdraw"."card_type" IS '银行卡类型 DEBIT_CARD:借记卡 CREDIT_CARD:贷记卡 QUASI_CREDIT_CARD:准贷卡 PASSBOOK:存折 UNIT_SETTLE_CARD:单位结算卡 PUBLIC_CARD:对公卡';
COMMENT ON COLUMN "pay_consume_withdraw"."bank_head_code" IS '总行编码';
COMMENT ON COLUMN "pay_consume_withdraw"."bank_branch_code" IS '支行编码';
COMMENT ON COLUMN "pay_consume_withdraw"."receive_type" IS '到账类型 REAL_TIME:实时到账 TWO_HOUR: 2 小时到账 NEXT_DAY: 次日到账';
COMMENT ON COLUMN "pay_consume_withdraw"."request_id" IS '请求号';
COMMENT ON COLUMN "pay_consume_withdraw"."request_time" IS '请求时间';
COMMENT ON COLUMN "pay_consume_withdraw"."operator_user_id" IS '审核人员';
COMMENT ON COLUMN "pay_consume_withdraw"."operator_time" IS '审核时间';
COMMENT ON COLUMN "pay_consume_withdraw"."operator_remark" IS '审核备注';
COMMENT ON COLUMN "pay_consume_withdraw"."channel_state" IS '提现渠道状态';
COMMENT ON COLUMN "pay_consume_withdraw"."channel_fail_reason" IS '提现渠道失败原因';
COMMENT ON COLUMN "pay_consume_withdraw"."mode" IS '提现方式(ENUM):1-店铺余额提现;2-氢钱包退款';
COMMENT ON COLUMN "pay_consume_withdraw"."notify" IS '通知内容';
COMMENT ON COLUMN "pay_consume_withdraw"."version" IS '乐观锁';
COMMENT ON TABLE "pay_consume_withdraw" IS '提现申请表';

