ALTER TABLE "trade_order_info" ADD "review_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP;
COMMENT ON COLUMN "public"."trade_order_info"."review_at" IS '订单审核时间';

ALTER TABLE "trade_order_info" ADD "finance_review_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP;
COMMENT ON COLUMN "public"."trade_order_info"."finance_review_at" IS '订单审核时间';


update trade_order_info set review_at =created_at;
update trade_order_info set finance_review_at =created_at;

update trade_order_info set review_at =trade_order_state_log.order_state_time from trade_order_state_log where trade_order_state_log.order_state_pre_id=2011 and trade_order_info.order_id = trade_order_state_log.order_id;
update trade_order_info set finance_review_at =trade_order_state_log.order_state_time from trade_order_state_log where trade_order_state_log.order_state_pre_id=2013 and trade_order_info.order_id = trade_order_state_log.order_id;

ALTER TABLE pt_product_item RENAME COLUMN item_warn_quantity TO item_min_quantity;
COMMENT ON COLUMN "public"."pt_product_item"."item_min_quantity" IS '最低安全库存';
ALTER TABLE "pt_product_item" ADD "item_max_quantity"  numeric(10,2) NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."pt_product_item"."item_max_quantity" IS '最高安全库存';