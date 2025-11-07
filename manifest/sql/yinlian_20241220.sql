ALTER TABLE "public"."pt_product_item_unit" ADD COLUMN "is_sale" bool NOT NULL DEFAULT true;
COMMENT ON COLUMN "public"."pt_product_item_unit"."is_sale" IS '分销单位';

ALTER TABLE "public"."pt_product_item_unit" ADD COLUMN "is_purchase" bool NOT NULL DEFAULT true;
COMMENT ON COLUMN "public"."pt_product_item_unit"."is_purchase" IS '采购单位';