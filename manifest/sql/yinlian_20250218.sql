-- 更新多账户
ALTER TABLE "public"."pay_store_bank_card" RENAME COLUMN "account_balance" TO "balance";

ALTER TABLE "public"."pay_store_bank_card"
  ADD COLUMN "frozen_balance" numeric(16,2) NOT NULL DEFAULT 0,
  ADD COLUMN "version" int8 NOT NULL DEFAULT 0;

COMMENT ON COLUMN "public"."pay_store_bank_card"."frozen_balance" IS '账户冻结余额';

COMMENT ON COLUMN "public"."pay_store_bank_card"."version" IS '乐观锁';

-- 更新 record
ALTER TABLE "public"."pay_consume_record"
  ADD COLUMN "fund_account_id" int8 NOT NULL DEFAULT 0,
  ADD COLUMN "before_balance" numeric(16,2) NOT NULL DEFAULT 0,
  ADD COLUMN "after_balance" numeric(16,2) NOT NULL DEFAULT 0,
  ADD COLUMN "before_frozen_balance" numeric(16,2) NOT NULL DEFAULT 0,
  ADD COLUMN "after_frozen_balance" numeric(16,2) NOT NULL DEFAULT 0;

COMMENT ON COLUMN "public"."pay_consume_record"."fund_account_id" IS '账户 id';
COMMENT ON COLUMN "public"."pay_consume_record"."before_balance" IS '更新前可用余额';
COMMENT ON COLUMN "public"."pay_consume_record"."after_balance" IS '更新后可用余额';
COMMENT ON COLUMN "public"."pay_consume_record"."before_frozen_balance" IS '更新前冻结余额';
COMMENT ON COLUMN "public"."pay_consume_record"."after_frozen_balance" IS '更新后冻结余额';


INSERT INTO "public"."sys_config_base" ("config_key", "config_title", "config_datatype", "config_value", "config_note",  "config_enable") VALUES
('fee.balance_pay_fee', '余额支付手续费', 'number',  '0.0023', '支付渠道手续费', 't'),
('fee.bank_pay_fee', '银行转账支付手续费', 'number',  '0.0023', '支付渠道手续费', 't'),
('fee.alipay_h5_pay_fee', '支付宝H5手续费', 'number',  '0.0023', '支付渠道手续费', 't'),
('fee.wx_h5_pay_fee', '微信H5手续费', 'number',  '0.0023', '支付渠道手续费', 't'),
('fee.wx_b2b_pay_fee', '微信B2B手续费', 'number',  '0.0025', '支付渠道手续费', 't'),
('fee.wx_b2c_pay_fee', '微信B2C手续费', 'number',  '0.006', '支付渠道手续费', 't');