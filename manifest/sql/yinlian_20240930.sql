-- ----------------------------
-- Indexes structure for table pt_product_item
-- ----------------------------
ALTER TABLE "pt_product_item" ADD item_min_sale_quantity int8 NOT NULL DEFAULT 1;
COMMENT ON COLUMN "public"."pt_product_item"."item_min_sale_quantity" IS '起售数量';

ALTER TABLE pt_product_index DROP COLUMN product_assist_data;
ALTER TABLE pt_product_info DROP COLUMN product_uniqid;


-- ALTER TABLE "pt_product_spec_item" ADD CONSTRAINT "pt_product_spec_item_pkey" PRIMARY KEY ("spec_item_id");