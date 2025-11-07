ALTER TABLE "public"."invoicing_warehouse_item"
  ADD COLUMN "zone_code" varchar(30) NOT NULL DEFAULT '',
  ADD COLUMN "row_num" varchar(30) NOT NULL DEFAULT '',
  ADD COLUMN "shelf_num" varchar(30) NOT NULL DEFAULT '',
  ADD COLUMN "column_num" varchar(30) NOT NULL DEFAULT '',
  ADD COLUMN "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ADD COLUMN "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP;

COMMENT ON COLUMN "public"."invoicing_warehouse_item"."zone_code" IS '区域代码';
COMMENT ON COLUMN "public"."invoicing_warehouse_item"."row_num" IS '排号（横向）';
COMMENT ON COLUMN "public"."invoicing_warehouse_item"."shelf_num" IS '层号（纵向）';
COMMENT ON COLUMN "public"."invoicing_warehouse_item"."column_num" IS '列号（深度）';