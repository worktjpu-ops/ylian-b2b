-- ----------------------------
-- Table structure for shop_store_setup
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_setup";
CREATE TABLE "shop_store_setup" (
  "store_id" int8 NOT NULL,
  "is_enable_audit" bool NOT NULL DEFAULT false,
  "order_process" text NOT NULL DEFAULT '',
  "return_process" text NOT NULL DEFAULT '',
  "order_full_pay_audit" bool NOT NULL DEFAULT false,
  "order_full_pay_finance" bool NOT NULL DEFAULT false,
  "split_order" bool NOT NULL DEFAULT false,
  "shipped_expired" int4 NOT NULL DEFAULT 72,
  "shipped_will_expired" int4 NOT NULL DEFAULT 24,
  "friend_apply_audit" bool NOT NULL DEFAULT false,
  "is_wts" bool NOT NULL DEFAULT true,
   PRIMARY KEY ("store_id")
)
;
COMMENT ON COLUMN "shop_store_setup"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_setup"."is_enable_audit" IS '是否开启审核功能';
COMMENT ON COLUMN "shop_store_setup"."order_process" IS '订单流程';
COMMENT ON COLUMN "shop_store_setup"."return_process" IS '退货流程';
COMMENT ON COLUMN "shop_store_setup"."order_full_pay_audit" IS '订单支付全款时自动审核通过';
COMMENT ON COLUMN "shop_store_setup"."order_full_pay_finance" IS '订单支付全款时自动审核通过';
COMMENT ON COLUMN "shop_store_setup"."split_order" IS '是否自动拆单';
COMMENT ON COLUMN "shop_store_setup"."shipped_expired" IS '订单发货超时';
COMMENT ON COLUMN "shop_store_setup"."shipped_will_expired" IS '订单发货即将超时';
COMMENT ON COLUMN "shop_store_setup"."friend_apply_audit" IS '好友申请自动通过';
COMMENT ON COLUMN "shop_store_setup"."is_wts" IS '是否开启wts';
COMMENT ON TABLE "shop_store_setup" IS '店铺配置表';


ALTER TABLE "public"."trade_order_logistics" ADD COLUMN "stock_bill_id" varchar(50) NOT NULL DEFAULT '';
COMMENT ON COLUMN "public"."trade_order_logistics"."stock_bill_id" IS '出库单编号';

DROP TABLE IF EXISTS "stock_supplier";
CREATE TABLE "stock_supplier" (
  "supplier_id" SERIAL8 NOT NULL,
  "store_id" int8 NOT NULL DEFAULT 0, -- 所属店铺
  "user_id" int8 NOT NULL DEFAULT 0, -- 创建人
  "name" varchar(50) not null default '', -- 供应商名称
  "code" varchar(30) not null default '', -- 供应商编码
  "status" boolean not null default false, -- 状态启用禁用
  "province_id" int8 NOT NULL DEFAULT 0, -- 地址信息
  "province" varchar(50) NOT NULL DEFAULT '',
  "city_id" int8 NOT NULL DEFAULT 0,
  "city" varchar(50) NOT NULL DEFAULT '',
  "county_id" int8 NOT NULL DEFAULT 0,
  "county" varchar(50) NOT NULL DEFAULT '',
  "address" varchar(50) NOT NULL DEFAULT '',
  contact varchar(30) NOT NULL DEFAULT '',
  contact_number varchar(30) NOT NULL DEFAULT '',
  wechat varchar(30) NOT NULL DEFAULT '',
  qq_number varchar(30) NOT NULL DEFAULT '',
  email varchar(30) NOT NULL DEFAULT '',
  "is_supply_all_product" boolean NOT NULL DEFAULT false, -- 是否供应所有商品
  "supply_product_count" int NOT NULL DEFAULT 0, -- 供应商品数量
  "remark" varchar(500) NOT NULL DEFAULT '', -- 备注
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("supplier_id")
)
;

COMMENT ON COLUMN "stock_supplier"."supplier_id" IS '供应商 id';
COMMENT ON COLUMN "stock_supplier"."store_id" IS '所属店铺';
COMMENT ON COLUMN "stock_supplier"."user_id" IS '创建人';
COMMENT ON COLUMN "stock_supplier"."name" IS '供应商名称';
COMMENT ON COLUMN "stock_supplier"."code" IS '供应商编码';
COMMENT ON COLUMN "stock_supplier"."status" IS '状态是否启用';
COMMENT ON COLUMN "stock_supplier"."province_id" IS '省份 id';
COMMENT ON COLUMN "stock_supplier"."province" IS '省份名字';
COMMENT ON COLUMN "stock_supplier"."city_id" IS '城市 id';
COMMENT ON COLUMN "stock_supplier"."city" IS '城市名字';
COMMENT ON COLUMN "stock_supplier"."county_id" IS '区县 id';
COMMENT ON COLUMN "stock_supplier"."county" IS '区县';
COMMENT ON COLUMN "stock_supplier"."address" IS '详细地址';
COMMENT ON COLUMN "stock_supplier"."contact" IS '联系人';
COMMENT ON COLUMN "stock_supplier"."contact_number" IS '联系电话';
COMMENT ON COLUMN "stock_supplier"."wechat" IS '微信号';
COMMENT ON COLUMN "stock_supplier"."qq_number" IS 'QQ号';
COMMENT ON COLUMN "stock_supplier"."email" IS '电子邮箱';
COMMENT ON COLUMN "stock_supplier"."is_supply_all_product" IS '是否供应所有商品';
COMMENT ON COLUMN "stock_supplier"."supply_product_count" IS '供应商品数量';
COMMENT ON COLUMN "stock_supplier"."remark" IS '备注';
COMMENT ON COLUMN "stock_supplier"."created_at" IS '创建时间';
COMMENT ON COLUMN "stock_supplier"."updated_at" IS '更新时间';
COMMENT ON TABLE "stock_supplier" IS '卖家的供应商';

DROP TABLE IF EXISTS "stock_supply_product";
CREATE TABLE "stock_supply_product" (
  "sp_id" SERIAL8 NOT NULL,
  "supplier_id" int8 NOT NULL DEFAULT 0, -- 所属供应商
  "store_id" int8 NOT NULL DEFAULT 0, -- 所属店铺
  "product_id" int8 NOT NULL DEFAULT 0, -- spu id
  "item_id" int8 NOT NULL DEFAULT 0, -- sku id
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("sp_id")
)
;
COMMENT ON COLUMN "stock_supply_product"."sp_id" IS 'id';
COMMENT ON COLUMN "stock_supply_product"."supplier_id" IS '供应商 id';
COMMENT ON COLUMN "stock_supply_product"."store_id" IS '店铺 id';
COMMENT ON COLUMN "stock_supply_product"."product_id" IS 'SPK id';
COMMENT ON COLUMN "stock_supply_product"."item_id" IS 'SKU id';
COMMENT ON COLUMN "stock_supply_product"."created_at" IS '创建时间';
COMMENT ON COLUMN "stock_supply_product"."updated_at" IS '更新时间';
COMMENT ON TABLE "stock_supply_product" IS '供应商供应商品关系表';

DROP TABLE IF EXISTS "stock_supply_product_unit";
CREATE TABLE "stock_supply_product_unit" (
   "unit_id" SERIAL8 NOT NULL,
   "unit_name" varchar(50) NOT NULL,
   "item_id" int8 NOT NULL DEFAULT 0,
   "product_id" int8 NOT NULL DEFAULT 0,
   "store_id" int8 NOT NULL DEFAULT 0,
   "is_base" bool NOT NULL DEFAULT false,
   "unit_price" numeric(10,2) NOT NULL DEFAULT 0,
   "unit_rate" int2 NOT NULL DEFAULT 1,
   "item_barcode" varchar(50) NOT NULL DEFAULT '',
   PRIMARY KEY ("unit_id")
)
;
COMMENT ON COLUMN "stock_supply_product_unit"."unit_id" IS '单位编码';
COMMENT ON COLUMN "stock_supply_product_unit"."item_id" IS '商品SKU编号';
COMMENT ON COLUMN "stock_supply_product_unit"."product_id" IS '产品编号';
COMMENT ON COLUMN "stock_supply_product_unit"."store_id" IS '店铺编号';
COMMENT ON COLUMN "stock_supply_product_unit"."is_base" IS '是否基础单位';
COMMENT ON COLUMN "stock_supply_product_unit"."unit_price" IS '价格';
COMMENT ON COLUMN "stock_supply_product_unit"."unit_rate" IS '单位转化关系';
COMMENT ON COLUMN "stock_supply_product_unit"."item_barcode" IS '条形码';
COMMENT ON TABLE "stock_supply_product_unit" IS '供应商供应商品单位表';

ALTER TABLE "public"."invoicing_stock_bill" ADD COLUMN "supplier_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."invoicing_stock_bill"."supplier_id" IS '供应商 id';

ALTER TABLE "public"."invoicing_stock_bill_item" ADD COLUMN "supplier_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."invoicing_stock_bill_item"."supplier_id" IS '供应商 id';

------------------------
-- Table structure for sys_log_action
-- ----------------------------
DROP TABLE IF EXISTS "sys_log_action";
CREATE TABLE "sys_log_action" (
  "log_id" SERIAL8 NOT NULL,
  "user_id" int8 NOT NULL DEFAULT 0,
  "user_account" varchar(100) NOT NULL DEFAULT '',
  "username" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "action_id" varchar(50) NOT NULL DEFAULT '',
  "action_type_id" varchar(50) NOT NULL DEFAULT '',
  "desc" varchar(1024) NOT NULL DEFAULT '',
  "related_id" varchar(50) NOT NULL DEFAULT '',
  "ext" json NOT NULL DEFAULT '{}',
  "url" varchar(1024) NOT NULL DEFAULT '',
  "method" varchar(10) NOT NULL DEFAULT '',
  "request" text NOT NULL DEFAULT '',
  "response" text NOT NULL DEFAULT '',
  "ip" INET NOT NULL DEFAULT '0.0.0.0',
  "result" bool NOT NULL DEFAULT false,
  "trace_id" varchar(50) NOT NULL DEFAULT '',
  "action_time" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "sys_log_action"."log_id" IS '日志编号';
COMMENT ON COLUMN "sys_log_action"."user_id" IS '用户 id';
COMMENT ON COLUMN "sys_log_action"."user_account" IS '用户账号';
COMMENT ON COLUMN "sys_log_action"."username" IS '用户名';
COMMENT ON COLUMN "sys_log_action"."store_id" IS '店铺 id';
COMMENT ON COLUMN "sys_log_action"."action_id" IS '行为id，如新增，编辑等';
COMMENT ON COLUMN "sys_log_action"."action_type_id" IS '操作类型，订单，商品等';
COMMENT ON COLUMN "sys_log_action"."desc" IS '操作描述';
COMMENT ON COLUMN "sys_log_action"."related_id" IS '关联id';
COMMENT ON COLUMN "sys_log_action"."ext" IS '扩展内容，json 格式';
COMMENT ON COLUMN "sys_log_action"."url" IS '请求 url';
COMMENT ON COLUMN "sys_log_action"."method" IS '请求方法';
COMMENT ON COLUMN "sys_log_action"."request" IS '请求内容';
COMMENT ON COLUMN "sys_log_action"."response" IS '响应内容';
COMMENT ON COLUMN "sys_log_action"."ip" IS '操作 IP';
COMMENT ON COLUMN "sys_log_action"."result" IS '操作结果，是否成功';
COMMENT ON COLUMN "sys_log_action"."trace_id" IS '跟踪 id';
COMMENT ON COLUMN "sys_log_action"."action_time" IS '记录时间';
COMMENT ON COLUMN "sys_log_action"."created_at" IS '创建时间';
COMMENT ON COLUMN "sys_log_action"."updated_at" IS '更新时间';
COMMENT ON TABLE "sys_log_action" IS '操作行为（审计）日志表';

-- 更新仓库电话默认值
ALTER TABLE invoicing_warehouse_base
  ALTER COLUMN "phone" SET DEFAULT '';

UPDATE invoicing_warehouse_base set phone='' where phone = '0';
