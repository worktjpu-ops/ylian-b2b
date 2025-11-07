DROP TABLE IF EXISTS "shop_store_fee";
CREATE TABLE "shop_store_fee" (
  "id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "srv_id" varchar(50) NOT NULL,
  "state" int2 NOT NULL DEFAULT 10,
  "detail" jsonb  NOT NULL DEFAULT '{}',
  "is_trial" bool NOT NULL DEFAULT false,
  "start_at" int8 NOT NULL DEFAULT 0,
  "end_at" int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "shop_store_fee"."id" IS '主键';
COMMENT ON COLUMN "shop_store_fee"."store_id" IS '供应商编码';
COMMENT ON COLUMN "shop_store_fee"."srv_id" IS '服务ID: 付费服务：平台使用费 PlatformFee；平台基础服务费 BaseSrvFee；诚信经营保证金 DepositFee';
COMMENT ON COLUMN "shop_store_fee"."state" IS '状态：10 可用;20 作废';
COMMENT ON COLUMN "shop_store_fee"."detail" IS '配置详情';
COMMENT ON COLUMN "shop_store_fee"."is_trial" IS '是否试用';
COMMENT ON COLUMN "shop_store_fee"."start_at" IS '生效日期';
COMMENT ON COLUMN "shop_store_fee"."end_at" IS '截止日期';
COMMENT ON TABLE "shop_store_fee" IS '付费服务表';
