ALTER TABLE "public"."trade_supplier_order_payment"
  ADD COLUMN "fund_account_id" int8 NOT NULL DEFAULT 0,
  ADD COLUMN "record_id" int8 NOT NULL DEFAULT 0;

COMMENT ON COLUMN "public"."trade_supplier_order_payment"."fund_account_id" IS '资金账户 id';
COMMENT ON COLUMN "public"."trade_supplier_order_payment"."record_id" IS '记录 id';