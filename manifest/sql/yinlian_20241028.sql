-- ----------------------------
-- trade_order_data 订单data表
-- ----------------------------
ALTER TABLE "trade_order_data" ADD "pay_discount_ratio" int2 NOT NULL DEFAULT 100;
COMMENT ON COLUMN "public"."trade_order_data"."pay_discount_ratio" IS '支付优惠折扣比例，XX折，95%即为95. （1-100）0-255';

ALTER TABLE "trade_order_data" ADD "platform_commission_ratio" numeric(10,6) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_data"."platform_commission_ratio" IS '颖链平台手续费比例';

ALTER TABLE "trade_order_data" ADD "epay_commission_ratio" numeric(10,6) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_data"."epay_commission_ratio" IS '四方支付平台手续费比例（比如易宝）';

-- ----------------------------
-- trade_order_return 订单退款退货主表
-- ----------------------------
ALTER TABLE "trade_order_return" ADD "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP;
COMMENT ON COLUMN "public"."trade_order_return"."created_at" IS '创建时间';

ALTER TABLE "trade_order_return" ADD "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP;
COMMENT ON COLUMN "public"."trade_order_return"."updated_at" IS '更新时间';

COMMENT ON COLUMN "public"."trade_order_return"."return_state_id" IS '卖家处理状态(ENUM): 3100-【客户】提交退单;3110-审核通过;3211-颖链自动审核通过;3120-审核不通过;3130-【客户】买家取消';
-- ----------------------------
-- trade_order_return_item 订单退款退货item表
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_return_item";
CREATE TABLE "trade_order_return_item" (
  "order_return_item_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "return_id" varchar(50) NOT NULL DEFAULT '',
  "order_item_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "store_id" int8 NOT NULL DEFAULT 0,
  "buyer_user_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "return_item_num" int4 NOT NULL DEFAULT 0,
  "return_state_id"int4 NOT NULL DEFAULT 3105,
  "return_reason_id" int4 NOT NULL DEFAULT 0,
  "return_item_note" varchar(255) NOT NULL DEFAULT '',
  "return_item_store_remark" varchar(255) NOT NULL DEFAULT '',
  "return_item_subtotal" numeric(10,2) NOT NULL DEFAULT 0,
  "return_item_commision_fee" numeric(10,2) NOT NULL DEFAULT 0,
  "return_item_image" varchar(1024) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("order_return_item_id")
)
;
COMMENT ON COLUMN "trade_order_return_item"."order_return_item_id" IS '编号';
COMMENT ON COLUMN "trade_order_return_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_return_item"."return_id" IS '退单号';
COMMENT ON COLUMN "trade_order_return_item"."order_item_id" IS '订单项目编号';
COMMENT ON COLUMN "trade_order_return_item"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "trade_order_return_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "trade_order_return_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_order_return_item"."buyer_user_id" IS '买家编号';
COMMENT ON COLUMN "trade_order_return_item"."buyer_store_id" IS '买家是否有店铺';
COMMENT ON COLUMN "trade_order_return_item"."return_item_num" IS '退货商品数量';
COMMENT ON COLUMN "trade_order_return_item"."return_item_store_remark" IS '商家备注';
COMMENT ON COLUMN "trade_order_return_item"."return_reason_id" IS '退款理由';
COMMENT ON COLUMN "trade_order_return_item"."return_item_note" IS '退货申请原因';
COMMENT ON COLUMN "trade_order_return_item"."return_item_subtotal" IS '退款总额';
COMMENT ON COLUMN "trade_order_return_item"."return_item_commision_fee" IS '退款佣金总额';
COMMENT ON COLUMN "trade_order_return_item"."return_item_image" IS '退款凭据(DOT)';
COMMENT ON COLUMN "trade_order_return_item"."return_state_id" IS '卖家处理状态(ENUM): 3100-【客户】提交退单;3110-审核通过;3211-颖链自动审核通过;3120-审核不通过;3130-【客户】买家取消';
COMMENT ON TABLE "trade_order_return_item" IS '订单退货详情表';

-- ----------------------------
-- Indexes structure for table trade_order_return_item
-- ----------------------------
CREATE INDEX "order_return_item_order_id" ON "trade_order_return_item" USING btree (
  "order_id" ASC NULLS LAST
);
CREATE INDEX "order_return_item_order_item_id" ON "trade_order_return_item" USING btree (
  "order_item_id" ASC NULLS LAST
);
CREATE INDEX "order_return_item_return_id" ON "trade_order_return_item" USING btree (
  "return_id" ASC NULLS LAST
);
CREATE INDEX "order_return_item_return_state_id" ON "trade_order_return_item" USING btree (
  "return_state_id" ASC NULLS LAST
);

-- ----------------------------
-- trade_order_base 订单主表
-- ----------------------------
ALTER TABLE "trade_order_base" ADD "return_state_id" int4 NOT NULL DEFAULT 10;
COMMENT ON COLUMN "public"."trade_order_base"."return_state_id" IS '售后状态（未申请售后-10; 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;）';

-- ----------------------------
-- trade_order_item 订单item表
-- ----------------------------
ALTER TABLE "trade_order_item" ADD "return_state_id" int4 NOT NULL DEFAULT 10;
COMMENT ON COLUMN "public"."trade_order_item"."return_state_id" IS '售后状态（未申请售后-10; 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;）';

-- ----------------------------
-- trade_order_return_log 订单售后服务记录表（退款、退货、退换、维修）
-- ----------------------------
DROP TABLE IF EXISTS "public"."trade_order_return_log";
CREATE TABLE "public"."trade_order_return_log" (
    "return_log_id" SERIAL8 NOT NULL,
    "order_id" varchar(50) NOT NULL DEFAULT '',
    "return_id" varchar(50) NOT NULL DEFAULT '',
    "service_type_id" int2 NOT NULL DEFAULT 1,
    "store_type" int2 NOT NULL DEFAULT 1,
    "store_id" int8 NOT NULL DEFAULT 0,
    "user_id" int8 NOT NULL DEFAULT 0,
    "apply_state" int4 NOT NULL DEFAULT 10,
    "audit_remark" text NOT NULL DEFAULT '',
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("return_log_id")
)
;
COMMENT ON COLUMN "public"."trade_order_return_log"."return_log_id" IS '售后日志ID';
COMMENT ON COLUMN "public"."trade_order_return_log"."order_id" IS '订单ID';
COMMENT ON COLUMN "public"."trade_order_return_log"."return_id" IS '申请的return ID';
COMMENT ON COLUMN "public"."trade_order_return_log"."service_type_id" IS '服务类型(ENUM):1-退款;2-退货;3-换货;4-维修';
COMMENT ON COLUMN "public"."trade_order_return_log"."store_type" IS '店铺类型';
COMMENT ON COLUMN "public"."trade_order_return_log"."store_id" IS '店铺ID';
COMMENT ON COLUMN "public"."trade_order_return_log"."user_id" IS '用户ID';
COMMENT ON COLUMN "public"."trade_order_return_log"."apply_state" IS '申请状态，10 申请中; 20 已同意; 30 已拒绝';
COMMENT ON COLUMN "public"."trade_order_return_log"."audit_remark" IS '审核备注内容';
COMMENT ON COLUMN "public"."trade_order_return_log"."created_at" IS '创建时间';


-- ----------------------------
-- trade_order_return_refund 售后单退款记录表
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_return_refund";
CREATE TABLE "trade_order_return_refund" (
  "refund_id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "return_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "buyer_store_id" int8 NOT NULL DEFAULT 0,
  "return_refund_amount" numeric(10,2) NOT NULL DEFAULT 0,
  "ctc_id" varchar(50) NOT NULL DEFAULT '',
  "code" varchar(100) NOT NULL DEFAULT '',
  "message" varchar(255) NOT NULL DEFAULT '',
  "parent_merchant_no" varchar(255) NOT NULL DEFAULT '',
  "merchant_no" varchar(255) NOT NULL DEFAULT '',
  "refund_request_id" varchar(255) NOT NULL DEFAULT '',
  "unique_refund_no" varchar(255) NOT NULL DEFAULT '',
  "status" varchar(255) NOT NULL DEFAULT '',
  "refund_amount"  varchar(255) NOT NULL DEFAULT '',
  "refund_request_date" varchar(255) NOT NULL DEFAULT '',
  "refund_merchant_fee" varchar(255) NOT NULL DEFAULT '',
  "refund_account_detail" text NOT NULL DEFAULT '',
  "refund_cs_finish_date" varchar(255) NOT NULL DEFAULT '',
  "notify" text NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("refund_id")
)
;
COMMENT ON COLUMN "trade_order_return_refund"."refund_id" IS '编号';
COMMENT ON COLUMN "trade_order_return_refund"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_return_refund"."return_id" IS '退单号';
COMMENT ON COLUMN "trade_order_return_refund"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_order_return_refund"."buyer_store_id" IS '买家是否有店铺';
COMMENT ON COLUMN "trade_order_return_refund"."parent_merchant_no" IS '发起方商编';
COMMENT ON COLUMN "trade_order_return_refund"."merchant_no" IS '商户编号';
COMMENT ON COLUMN "trade_order_return_refund"."refund_request_id" IS '商户退款请求号';
COMMENT ON COLUMN "trade_order_return_refund"."unique_refund_no" IS '易宝退款订单号 商户退款请求对应在易宝的退款单号';
COMMENT ON COLUMN "trade_order_return_refund"."status" IS '退款订单状态 PROCESSING：退款处理中 SUCCESS：退款成功 FAILED：退款失败 CANCEL:退款关闭,商户通知易宝结束该笔退款后返回该状态 SUSPEND:退款中断,如需继续退款,请调用上送卡信息退款进行打款退款;如想结束退款,请调用结束退款来关闭退款订单 说明:调用申请极速退款、上送卡信息退款、结束退款前,请联系易宝提前开通相应的退款服务。';
COMMENT ON COLUMN "trade_order_return_refund"."refund_amount" IS '退款申请金额';
COMMENT ON COLUMN "trade_order_return_refund"."refund_request_date" IS '退款受理时间';
COMMENT ON COLUMN "trade_order_return_refund"."refund_merchant_fee" IS '退还商户手续费，在退款成功时返回';
COMMENT ON COLUMN "trade_order_return_refund"."refund_account_detail" IS '退款资金来源信息 debitAmount：扣账金额 accountType：扣账资金来源 扣账资金来源枚举值： FUND_ACCOUNT：资金账户余额 DIVIDE_ACCOUNT：分账账户余额 SETTLE_ACCOUNT：待结算账户余额 示例值：[{"accountType":"FUND_ACCOUNT","debitAmount":6.00}]';
COMMENT ON COLUMN "trade_order_return_refund"."refund_cs_finish_date" IS '扣账时间 格式：yyyy-MM-dd HH:mm:ss';
COMMENT ON TABLE "trade_order_return_refund" IS '订单退货详情表';


UPDATE "public"."pay_recharge_level" SET "recharge_level_name" = '余额充值10000元', "recharge_level_img" = '', "recharge_level_value" = 10000, "recharge_level_gift" = '0.00', "recharge_level_validity" = 0, "recharge_level_rate" = '0.00', "recharge_level_time" = '2024-09-15 08:23:42.824846', "recharge_level_repeat" = 1, "recharge_level_description" = '', "recharge_level_duration" = '99.00' WHERE "recharge_level_id" = 6;
UPDATE "public"."pay_recharge_level" SET "recharge_level_name" = '余额充值500元', "recharge_level_img" = '', "recharge_level_value" = 500, "recharge_level_gift" = '0.00', "recharge_level_validity" = 0, "recharge_level_rate" = '0.00', "recharge_level_time" = '2024-09-15 08:22:15.824734', "recharge_level_repeat" = 1, "recharge_level_description" = '', "recharge_level_duration" = '99.00' WHERE "recharge_level_id" = 1;
UPDATE "public"."pay_recharge_level" SET "recharge_level_name" = '余额充值1000元', "recharge_level_img" = '', "recharge_level_value" = 1000, "recharge_level_gift" = '0.00', "recharge_level_validity" = 0, "recharge_level_rate" = '0.00', "recharge_level_time" = '2024-09-15 08:22:43.324586', "recharge_level_repeat" = 1, "recharge_level_description" = '', "recharge_level_duration" = '99.00' WHERE "recharge_level_id" = 2;
UPDATE "public"."pay_recharge_level" SET "recharge_level_name" = '余额充值2000元', "recharge_level_img" = '', "recharge_level_value" = 2000, "recharge_level_gift" = '0.00', "recharge_level_validity" = 0, "recharge_level_rate" = '0.00', "recharge_level_time" = '2024-09-15 08:22:54.5745', "recharge_level_repeat" = 1, "recharge_level_description" = '', "recharge_level_duration" = '99.00' WHERE "recharge_level_id" = 3;
UPDATE "public"."pay_recharge_level" SET "recharge_level_name" = '余额充值3000元', "recharge_level_img" = '', "recharge_level_value" = 3000, "recharge_level_gift" = '0.00', "recharge_level_validity" = 0, "recharge_level_rate" = '0.00', "recharge_level_time" = '2024-09-15 08:23:10.07673', "recharge_level_repeat" = 1, "recharge_level_description" = '', "recharge_level_duration" = '99.00' WHERE "recharge_level_id" = 4;
UPDATE "public"."pay_recharge_level" SET "recharge_level_name" = '余额充值5000元', "recharge_level_img" = '', "recharge_level_value" = 5000, "recharge_level_gift" = '0.00', "recharge_level_validity" = 0, "recharge_level_rate" = '0.00', "recharge_level_time" = '2024-09-15 08:23:19.074071', "recharge_level_repeat" = 1, "recharge_level_description" = '', "recharge_level_duration" = '99.00' WHERE "recharge_level_id" = 5;

-- 修复 item 表费率精度
ALTER TABLE "public"."trade_order_item"
ALTER COLUMN "order_item_commission_rate" TYPE numeric(6,4);

INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (1, '买多了/买错了/计划有变', 1);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (2, '信息填错', 2);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (3, '未按约定时间发货', 3);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (4, '快递一直未送达', 4);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (5, '商品质量问题', 5);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (6, '商品描述不符', 6);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (8, '商家发错商品', 8);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (7, '商品破损/少件', 7);
INSERT INTO "public"."trade_order_return_reason" ("return_reason_id", "return_reason_name", "return_reason_sort") VALUES (9, '其他', 9);