-- ----------------------------
-- trade_order_data 订单data表
-- ----------------------------
ALTER TABLE "pt_product_spec_item" ADD "spec_build_in" bool NOT NULL DEFAULT false;
COMMENT ON COLUMN "public"."pt_product_spec_item"."spec_build_in" IS '是否内置';

UPDATE pt_product_spec_item set spec_build_in = true where store_id=0;


CREATE UNIQUE INDEX "trade_order_return_refund_return_id_idx" ON "public"."trade_order_return_refund" USING btree (
  "return_id"
);

UPDATE pt_product_index set  product_inventory_lock =1001 where  product_inventory_lock =1002;
UPDATE trade_order_item set  order_item_inventory_lock =1001 where  order_item_inventory_lock =1002;

-- ----------------------------
-- trade_order_info 订单info表
-- ----------------------------
ALTER TABLE "trade_order_info" ADD "credit_repay_status" int4 NOT NULL DEFAULT 10;
COMMENT ON COLUMN "public"."trade_order_info"."credit_repay_status" IS '还款状态（不需要还款-10; 需要还款-20;  已经还款-30;）';

ALTER TABLE "trade_order_info" ADD "credit_repay_time" timestamp(6) NOT NULL DEFAULT to_timestamp(0);
COMMENT ON COLUMN "public"."trade_order_info"."credit_repay_time" IS '还款时间';

--UPDATE trade_order_info set  credit_repay_status = 20 where payment_type_id = 1303;

UPDATE trade_order_info set credit_repay_status = 30  where order_id in (select order_id from pay_consume_trade where trade_paid_time != 0 and  order_id in (select order_id from trade_order_info where payment_type_id = 1303));

UPDATE trade_order_info set credit_repay_status = 20  where order_id in (select order_id from pay_consume_trade where trade_paid_time = 0 and  order_id in (select order_id from trade_order_info where payment_type_id = 1303));


-- ----------------------------
-- trade_order_data 订单data表
-- ----------------------------
ALTER TABLE "trade_order_data" ADD "trade_amount" numeric(10,2) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_data"."trade_amount" IS '供应商实收额 = 总金额 - 平台佣金';

ALTER TABLE "trade_order_data" ADD "repay_amount" numeric(10,2) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_data"."repay_amount" IS '应还金额 = 总金额 - 已退款';

UPDATE trade_order_data set repay_amount = 0  where order_id in (select order_id from pay_consume_trade where trade_paid_time != 0 and  order_id in (select order_id from trade_order_info where payment_type_id = 1303));

UPDATE trade_order_data set repay_amount = order_item_amount  where order_id in (select order_id from pay_consume_trade where trade_paid_time = 0 and  order_id in (select order_id from trade_order_info where payment_type_id = 1303));

UPDATE trade_order_data set  trade_amount = order_item_amount - order_commission_fee;

-- ----------------------------
-- trade_order_return_refund 售后单退款记录表
-- ----------------------------
ALTER TABLE "trade_order_return_refund" ADD "ctr_id" varchar(50) NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."trade_order_return_refund"."ctr_id" IS '退款相关的ctr_id';