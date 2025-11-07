ALTER TABLE pt_product_item_unit ALTER COLUMN unit_rate TYPE numeric(10,2);
ALTER TABLE pt_product_item ALTER COLUMN item_quantity TYPE numeric(10,2);
ALTER TABLE pt_product_item ALTER COLUMN item_quantity_frozen TYPE numeric(10,2);
ALTER TABLE pt_product_item ALTER COLUMN item_warn_quantity TYPE numeric(10,2);
ALTER TABLE pt_product_item ALTER COLUMN item_warn_quantity TYPE numeric(10,2);


ALTER TABLE pt_product_index ALTER COLUMN product_quantity TYPE numeric(10,2);
ALTER TABLE pt_product_index ALTER COLUMN product_warn_quantity TYPE numeric(10,2);


ALTER TABLE trade_order_item ALTER COLUMN order_item_quantity TYPE numeric(10,2);
ALTER TABLE trade_order_item ALTER COLUMN order_item_return_num TYPE numeric(10,2);
ALTER TABLE trade_order_item ALTER COLUMN order_item_return_agree_num TYPE numeric(10,2);

ALTER TABLE trade_order_data ALTER COLUMN order_return_num TYPE numeric(10,2);


ALTER TABLE invoicing_warehouse_item ALTER COLUMN quantity TYPE numeric(10,2);
ALTER TABLE invoicing_warehouse_item ALTER COLUMN lock_quantity TYPE numeric(10,2);
ALTER TABLE invoicing_warehouse_item ALTER COLUMN quantity_min TYPE numeric(10,2);
ALTER TABLE invoicing_warehouse_item ALTER COLUMN quantity_max TYPE numeric(10,2);


ALTER TABLE invoicing_stock_bill_item ALTER COLUMN bill_item_quantity TYPE numeric(10,2);
ALTER TABLE invoicing_stock_bill_item ALTER COLUMN warehouse_item_quantity TYPE numeric(10,2);

ALTER TABLE trade_order_logistics_item ALTER COLUMN quantity TYPE numeric(10,2);

ALTER TABLE trade_order_item_receive ALTER COLUMN order_item_quantity TYPE numeric(10,2);
ALTER TABLE trade_order_item_receive ALTER COLUMN receive_quantity TYPE numeric(10,2);


ALTER TABLE shop_store_cart_item ALTER COLUMN cart_quantity TYPE numeric(10,2);

ALTER TABLE trade_order_return_item ALTER COLUMN return_item_num TYPE numeric(10,2);


-- ----------------------------
-- Table structure for pt_product_tag
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_tag";
CREATE TABLE "pt_product_tag" (
  "id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL,
  "tag_name" varchar(255) NOT NULL DEFAULT '',
  "tag_sort" int4 NOT NULL DEFAULT 50,
  "enable" bool NOT NULL DEFAULT true,
  "build_in" bool NOT NULL DEFAULT false,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "pt_product_tag"."id" IS '标签编号';
COMMENT ON COLUMN "pt_product_tag"."store_id" IS '店铺编号';
COMMENT ON COLUMN "pt_product_tag"."tag_name" IS '标签名称';
COMMENT ON COLUMN "pt_product_tag"."tag_sort" IS '排序';
COMMENT ON COLUMN "pt_product_tag"."enable" IS '是否启用';
COMMENT ON COLUMN "pt_product_tag"."build_in" IS '是否内置';
COMMENT ON TABLE "pt_product_tag" IS '商品标签表';

INSERT INTO "public"."pt_product_tag" ("store_id", "tag_name", "tag_sort", "enable", "build_in", "created_at", "updated_at") VALUES (0, '优品上新', 50, 't', 't', '2024-12-13 10:31:24.688151', '2024-12-13 10:31:24.688151');
INSERT INTO "public"."pt_product_tag" ("store_id", "tag_name", "tag_sort", "enable", "build_in", "created_at", "updated_at") VALUES (0, '全网热卖', 50, 't', 't', '2024-12-13 10:31:37.962619', '2024-12-13 10:31:37.962619');
INSERT INTO "public"."pt_product_tag" ("store_id", "tag_name", "tag_sort", "enable", "build_in", "created_at", "updated_at") VALUES (0, '清仓优惠', 50, 't', 't', '2024-12-13 10:31:51.113205', '2024-12-13 10:31:51.113205');
UPDATE "public"."pt_product_unit" SET  "unit_sort" = 1000 - unit_sort WHERE unit_build_in = true;
-- ----------------------------
-- Table structure for pt_product_bind_tag
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_bind_tag";
CREATE TABLE "pt_product_bind_tag" (
  "product_id" int8 NOT NULL,
  "tag_id" int8 NOT NULL,
   PRIMARY KEY ("product_id","tag_id")
)
;
COMMENT ON COLUMN "pt_product_bind_tag"."product_id" IS '商品编码';
COMMENT ON COLUMN "pt_product_bind_tag"."tag_id" IS '标签编码';
COMMENT ON TABLE "pt_product_tag" IS '商品标签绑定表';

-- ----------------------------
-- Table structure for pt_product_item_group
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_item_group";
CREATE TABLE "pt_product_item_group" (
  "item_id" int8 NOT NULL,
  "group_id" int8 NOT NULL,
   PRIMARY KEY ("item_id","group_id")
)
;
COMMENT ON COLUMN "pt_product_item_group"."item_id" IS '商品编码';
COMMENT ON COLUMN "pt_product_item_group"."group_id" IS '标签编码';
COMMENT ON TABLE "pt_product_item_group" IS '商品分组绑定表';

-- ----------------------------
-- Table structure for trade_order_logistics_address
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_note";
CREATE TABLE "trade_order_note" (
  "id" SERIAL8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_account" varchar(100) NOT NULL DEFAULT '',
  "note" text NOT NULL DEFAULT '',
  "note_type" varchar(20) NOT NULL DEFAULT 'b_note',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "trade_order_note"."id" IS '发货地址编号';
COMMENT ON COLUMN "trade_order_note"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_note"."store_id" IS '店铺编号';
COMMENT ON COLUMN "trade_order_note"."user_id" IS '用户编号';
COMMENT ON COLUMN "trade_order_note"."user_account" IS '用户账号';
COMMENT ON COLUMN "trade_order_note"."note" IS '备注留言';
COMMENT ON COLUMN "trade_order_note"."note_type" IS '类型： b_note:买家留言，s_note:卖家备注';
COMMENT ON TABLE "trade_order_note" IS '订单留言备注表';



-- ALTER TABLE pt_product_index DROP COLUMN product_tags;


--ALTER TABLE "public"."trade_order_info" RENAME COLUMN "create_time" TO "b_note_num";
--ALTER TABLE trade_order_info ALTER COLUMN b_note_num TYPE int2;
--COMMENT ON COLUMN "public"."trade_order_info"."b_note_num" IS '留言次数';
--
--ALTER TABLE "public"."trade_order_info" RENAME COLUMN "update_time" TO "s_note_num";
--ALTER TABLE trade_order_info ALTER COLUMN s_note_num TYPE int2;
--COMMENT ON COLUMN "public"."trade_order_info"."s_note_num" IS '备注次数';

ALTER TABLE "public"."trade_order_info" ADD COLUMN "b_note_num" int2 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_info"."b_note_num" IS '留言次数';

ALTER TABLE "public"."trade_order_info" ADD COLUMN "s_note_num" int2 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."trade_order_info"."s_note_num" IS '备注次数';