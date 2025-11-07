--ALTER TABLE "public"."trade_order_base" ADD COLUMN "seller_id" int8 NOT NULL DEFAULT 0;
--COMMENT ON COLUMN "public"."trade_order_base"."seller_id" IS '供应商制单人';
--
--ALTER TABLE "public"."trade_order_base" ADD COLUMN "seller_nickname" varchar(50) NOT NULL DEFAULT '';
--COMMENT ON COLUMN "public"."trade_order_base"."seller_nickname" IS '卖家昵称';
--
--ALTER TABLE "public"."trade_order_base" ADD COLUMN "employee_id" int8 NOT NULL DEFAULT 0;
--COMMENT ON COLUMN "public"."trade_order_base"."employee_id" IS '供应商业务员';
--
--ALTER TABLE "public"."trade_order_base" ADD COLUMN "employee_nickname" varchar(50) NOT NULL DEFAULT '';
--COMMENT ON COLUMN "public"."trade_order_base"."employee_nickname" IS '业务员昵称';
--
---- ----------------------------
---- 跟新历史数据 trade_order_base
---- ----------------------------
--update trade_order_base set store_name = xx.store_name,seller_nickname = xx.user_nickname from (
--    SELECT
--        sb.store_name,
--        ui.user_nickname,
--        x.store_id,
--        x.user_id
--    FROM
--    (
--        SELECT
--            ur.store_id,
--            ( ARRAY_AGG ( ur.user_id ) ),
--            ( ARRAY_AGG ( ur.user_id ) ) [ 1 ] AS user_id
--        FROM account_user_role_company AS ur
--        INNER JOIN shop_store_role AS sr ON sr.role_id = ur.role_id
--        WHERE  sr.role_key = 'Admin'
--        GROUP BY ur.store_id
--        ORDER BY ur.store_id ASC
--    ) AS x
--    INNER JOIN account_user_info AS ui ON ui.user_id = x.user_id
--    INNER JOIN shop_store_base AS sb on sb.store_id = x.store_id
--) as xx where trade_order_base.store_id = xx.store_id
--
---- ----------------------------
---- Table structure for trade_pick_return
---- ----------------------------
--DROP TABLE IF EXISTS "trade_pick_return";
--CREATE TABLE "trade_pick_return" (
--  "pick_return_id" varchar(50) NOT NULL DEFAULT '',
--  "order_id" varchar(50) NOT NULL DEFAULT '',
--  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
--  "state" varchar(100) NOT NULL DEFAULT '',
--  "store_id" int8 NOT NULL,
--  "buyer_store_id" int8 NOT NULL,
--  "seller_id" int8 NOT NULL DEFAULT 0,
--  "employee_id" int8 NOT NULL DEFAULT 0,
--  "address" text NOT NULL DEFAULT '{}',
--  "remark" text NOT NULL DEFAULT '',
--  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
--  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
--  PRIMARY KEY ("pick_return_id")
--)
--;
--COMMENT ON COLUMN "trade_pick_return"."pick_return_id" IS '出库退单编号';
--COMMENT ON COLUMN "trade_pick_return"."order_id" IS '订单编号';
--COMMENT ON COLUMN "trade_pick_return"."stock_bill_id" IS '出库单编号';
--COMMENT ON COLUMN "trade_pick_return"."state" IS '审核状态：pending 待审核，success 已审核，fail 不通过';
--COMMENT ON COLUMN "trade_pick_return"."store_id" IS '卖家店铺';
--COMMENT ON COLUMN "trade_pick_return"."buyer_store_id" IS '买家店铺';
--COMMENT ON COLUMN "trade_pick_return"."seller_id" IS '卖家编号';
--COMMENT ON COLUMN "trade_pick_return"."employee_id" IS '业务员';
--COMMENT ON COLUMN "trade_pick_return"."address" IS '地址';
--COMMENT ON COLUMN "trade_pick_return"."remark" IS '备注';
--COMMENT ON TABLE "trade_pick_return" IS '出库退单表';
--
--
--DROP TABLE IF EXISTS "trade_pick_return_item";
--CREATE TABLE "trade_pick_return_item" (
--  "id" SERIAL8 NOT NULL,
--  "pick_return_id" varchar(50) NOT NULL DEFAULT '',
--  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
--  "order_id" varchar(50) NOT NULL DEFAULT '',
--  "order_item_id" int8 NOT NULL DEFAULT 0,
--  "state" varchar(100) NOT NULL DEFAULT '',
--  "store_id" int8 NOT NULL,
--  "stock_bill_item_id" int8 NOT NULL,
--  "product_id" int8 NOT NULL DEFAULT 0,
--  "item_id" int8 NOT NULL DEFAULT 0,
--  "unit_id" int4 NOT NULL DEFAULT 0,
--  "item_name" varchar(100) NOT NULL DEFAULT '',
--  "quantity" int8 NOT NULL DEFAULT 1,
--  "price" numeric(10,2) NOT NULL DEFAULT 0,
--  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
--  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
--  PRIMARY KEY ("id")
--)
--;
--COMMENT ON COLUMN "trade_pick_return_item"."id" IS '出库退单详情编号';
--COMMENT ON COLUMN "trade_pick_return_item"."pick_return_id" IS '出库退单编号';
--COMMENT ON COLUMN "trade_pick_return_item"."stock_bill_id" IS '出库单编号';
--COMMENT ON COLUMN "trade_pick_return_item"."order_id" IS '订单编号';
--COMMENT ON COLUMN "trade_pick_return_item"."order_item_id" IS '订单项编号';
--COMMENT ON COLUMN "trade_pick_return_item"."state" IS '审核状态：pending 待审核，success 已审核，fail 不通过';
--COMMENT ON COLUMN "trade_pick_return_item"."store_id" IS '店铺编号';
--COMMENT ON COLUMN "trade_pick_return_item"."product_id" IS '产品编号';
--COMMENT ON COLUMN "trade_pick_return_item"."item_id" IS '货品编号';
--COMMENT ON COLUMN "trade_pick_return_item"."unit_id" IS '单位编号';
--COMMENT ON COLUMN "trade_pick_return_item"."item_name" IS '商品名称';
--COMMENT ON COLUMN "trade_pick_return_item"."quantity" IS '商品数量';
--COMMENT ON COLUMN "trade_pick_return_item"."price" IS '单价';
--COMMENT ON TABLE "trade_pick_return_item" IS '出库退单详情表';
--
--
--ALTER TABLE "public"."trade_order_info" ALTER COLUMN "src_order_id" SET DEFAULT 'buyer';
--update trade_order_info set src_order_id = 'buyer' where src_order_id = '';
--
--ALTER TABLE "public"."trade_order_info" RENAME COLUMN "salesperson_id" TO "warehouse_id";
--COMMENT ON COLUMN "public"."trade_order_info"."warehouse_id" IS '订单优先发货仓库，发货时可以选择其他仓库';


ALTER TABLE "public"."shop_store_info" ADD COLUMN "creator_store_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."shop_store_info"."creator_store_id" IS '注册者实体ID（自主注册-回填store_id; 代注册-回填代注册者store_id; 颖链后台注册-回填0）';

ALTER TABLE "public"."shop_store_info" ADD COLUMN "certifier_store_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."shop_store_info"."certifier_store_id" IS '认证者实体ID（第三方认证-回填代认证者store_id; 颖链后台认证-回填0）';


ALTER TABLE "public"."pt_product_group" ADD COLUMN "is_built_in" bool NOT NULL DEFAULT false;
COMMENT ON COLUMN "public"."pt_product_group"."is_built_in" IS '是否内置分组';
INSERT INTO "public"."pt_product_group" ( "store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable",  "is_built_in") SELECT store_id,0, '通用', '', 100, 't', 't' from shop_store_base where store_id not in (SELECT store_id from pt_product_group where group_name = '通用' and is_built_in = true);

-- ----------------------------
-- Table structure for shop_store_config
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_config";
CREATE TABLE "shop_store_config" (
 "key" varchar(50) NOT NULL DEFAULT '',
 "my_store_id" int8 NOT NULL DEFAULT 0,
 "customer_store_id" int8 NOT NULL DEFAULT 0,
 "title" varchar(50) NOT NULL DEFAULT '',
 "datatype" varchar(255) NOT NULL DEFAULT 'text',
 "options" varchar(255) NOT NULL DEFAULT '',
 "value" text NOT NULL DEFAULT '',
 "default_value" text NOT NULL DEFAULT '',
 "type" varchar(10) NOT NULL DEFAULT 's2b',
 "note" varchar(255) NOT NULL DEFAULT '',
 "sort" int4 NOT NULL DEFAULT 255,
 "enable" bool NOT NULL DEFAULT true,
 "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 PRIMARY KEY ("key","my_store_id","customer_store_id")
)
;
COMMENT ON COLUMN "shop_store_config"."key" IS '配置编码';
COMMENT ON COLUMN "shop_store_config"."my_store_id" IS '配置者store_id; 配置者为颖链时store_id为0';
COMMENT ON COLUMN "shop_store_config"."customer_store_id" IS '被配置者store_id';
COMMENT ON COLUMN "shop_store_config"."title" IS '配置标题';
COMMENT ON COLUMN "shop_store_config"."datatype" IS '配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择';
COMMENT ON COLUMN "shop_store_config"."options" IS '配置项';
COMMENT ON COLUMN "shop_store_config"."value" IS '配置值';
COMMENT ON COLUMN "shop_store_config"."default_value" IS '默认配置值';
COMMENT ON COLUMN "shop_store_config"."type" IS '所属分类:s2b-供应商对采购商的配置; b2s-采购商对供应商的配置; y2s-颖链对供应商的配置; y2b-颖链对采购商的配置';
COMMENT ON COLUMN "shop_store_config"."note" IS '配置注释';
COMMENT ON COLUMN "shop_store_config"."sort" IS '配置排序:从小到大';
COMMENT ON COLUMN "shop_store_config"."enable" IS '是否启用(BOOL):0-禁用;1-启用';
COMMENT ON TABLE "shop_store_config" IS '店铺通用参数设置表';

ALTER TABLE "public"."shop_store_customer" ADD COLUMN "salesman_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."shop_store_customer"."salesman_id" IS '业务员（负责维护和管理这个客户的人，默认是供应商管理员）';


-- ----------------------------
-- Table structure for pt_product_spu_group
-- ----------------------------
DROP TABLE IF EXISTS "pt_product_item_group";
DROP TABLE IF EXISTS "pt_product_spu_group";
CREATE TABLE "pt_product_spu_group" (
  "product_id" int8 NOT NULL,
  "group_id" int8 NOT NULL,
   PRIMARY KEY ("product_id","group_id")
)
;
COMMENT ON COLUMN "pt_product_spu_group"."product_id" IS '商品编码';
COMMENT ON COLUMN "pt_product_spu_group"."group_id" IS '标签编码';
COMMENT ON TABLE "pt_product_spu_group" IS '商品分组绑定表';

INSERT INTO "public"."pt_product_spu_group" ( "product_id","group_id") select product_id, group_id from pt_product_index where product_id not in (SELECT product_id from pt_product_spu_group) and group_id != 0;

-- ----------------------------
-- Table structure for stock_supplier_order
-- ----------------------------
DROP TABLE IF EXISTS stock_supplier_order;
CREATE TABLE stock_supplier_order (
  pri_id SERIAL PRIMARY KEY,
  order_id varchar(50) NOT NULL DEFAULT '',
  order_title VARCHAR(50) NOT NULL DEFAULT '',  -- 订单标题
  user_id INT8 NOT NULL DEFAULT 0,  -- 买家编号
  store_id INT8 NOT NULL DEFAULT 0,  -- 买家编号
  order_time TIMESTAMP NOT NULL DEFAULT '1970-01-01 00:00:00',  -- 下单时间
  order_amount DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
  order_discount numeric(20,2) NOT NULL DEFAULT 0,
  other_money numeric(20,2) NOT NULL DEFAULT 0,
  settled_amount numeric(20,2) NOT NULL DEFAULT 0,
  enable bool NOT NULL DEFAULT true, -- 是否有效
  state INT4 NOT NULL DEFAULT 0,  -- 采购状态:同订单一样
  pay_state INT4 NOT NULL DEFAULT 0,  -- 付款状态:未付款，部分付款，全部付款
  pay_time TIMESTAMP NOT NULL DEFAULT '1970-01-01 00:00:00',
  supplier_id int8 NOT NULL DEFAULT 0,  -- 供应商id
  supplier_name VARCHAR(50) NOT NULL DEFAULT '',  -- 供应商名称
  warehouse_id int8 NOT NULL DEFAULT 0,
  warehouse_state INT4 NOT NULL DEFAULT 0,  -- 入库状态 未入库，部分入库，全部入库
  delivery_time TIMESTAMP NOT NULL DEFAULT '1970-01-01 00:00:00',
  complete_time INT NOT NULL DEFAULT 0,  -- 订单完成时间
  province VARCHAR(50) NOT NULL DEFAULT '',  -- 货品所在地
  city VARCHAR(50) NOT NULL DEFAULT '',  -- 市
  county VARCHAR(50) NOT NULL DEFAULT '',  -- 县区
  province_id INT NOT NULL DEFAULT 0,  -- 省编号
  city_id INT NOT NULL DEFAULT 0,  -- 市编号
  county_id INT NOT NULL DEFAULT 0,
  address varchar(50) NOT NULL DEFAULT '',
  contact varchar(30) NOT NULL DEFAULT '',
  contact_number varchar(30) NOT NULL DEFAULT '',
  remark varchar(500) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE stock_supplier_order IS '采购订单';
COMMENT ON COLUMN stock_supplier_order.pri_id IS '自增 id';
COMMENT ON COLUMN stock_supplier_order.order_id IS '采购订单编号';
COMMENT ON COLUMN stock_supplier_order.order_title IS '订单标题';
COMMENT ON COLUMN stock_supplier_order.user_id IS '操作 id';
COMMENT ON COLUMN stock_supplier_order.store_id IS '采购的店铺';
COMMENT ON COLUMN stock_supplier_order.order_time IS '下单时间';
COMMENT ON COLUMN stock_supplier_order.order_amount IS '订单费用';
COMMENT ON COLUMN stock_supplier_order.order_discount IS '商品优惠';
COMMENT ON COLUMN stock_supplier_order.other_money IS '其他费用';
COMMENT ON COLUMN stock_supplier_order.settled_amount IS '已结算金额';
COMMENT ON COLUMN stock_supplier_order.enable IS '是否有效';
COMMENT ON COLUMN stock_supplier_order.state IS '采购状态:同订单一样';
COMMENT ON COLUMN stock_supplier_order.pay_state IS '付款状态:未付款，部分付款，全部付款';
COMMENT ON COLUMN stock_supplier_order.pay_time IS '支付时间';
COMMENT ON COLUMN stock_supplier_order.supplier_id IS '供应商id';
COMMENT ON COLUMN stock_supplier_order.supplier_name IS '所属供应商';
COMMENT ON COLUMN stock_supplier_order.warehouse_id IS '仓库 id';
COMMENT ON COLUMN stock_supplier_order.warehouse_state IS '未入库，部分入库，全部入库';
COMMENT ON COLUMN stock_supplier_order.delivery_time IS '交货时间';
COMMENT ON COLUMN stock_supplier_order.complete_time IS '供应商名称';
COMMENT ON COLUMN stock_supplier_order.province IS '省份';
COMMENT ON COLUMN stock_supplier_order.city IS '市';
COMMENT ON COLUMN stock_supplier_order.county IS '县区';
COMMENT ON COLUMN stock_supplier_order.province_id IS '省编号';
COMMENT ON COLUMN stock_supplier_order.city_id IS '市编号';
COMMENT ON COLUMN stock_supplier_order.county_id IS '县';
COMMENT ON COLUMN stock_supplier_order.address IS '详细地址';
COMMENT ON COLUMN stock_supplier_order.contact IS '联系人';
COMMENT ON COLUMN stock_supplier_order.contact_number IS '联系电话';
COMMENT ON COLUMN stock_supplier_order.remark IS '备注';

DROP TABLE IF EXISTS "stock_supply_order_item";
-- ----------------------------
-- Table structure for stock_supplier_order_item
-- ----------------------------
DROP TABLE IF EXISTS "stock_supplier_order_item";
CREATE TABLE "stock_supplier_order_item" (
 "order_item_id" SERIAL8 NOT NULL PRIMARY KEY,
 "order_id" varchar(50) NOT NULL DEFAULT '',
 "supplier_id" int8 NOT NULL DEFAULT 0,
 "store_id" int8 NOT NULL DEFAULT 0,
 "product_id" int8 NOT NULL DEFAULT 0,
 "product_name" varchar(100) NOT NULL DEFAULT '',
 "item_id" int8 NOT NULL DEFAULT 0,
 "item_name" varchar(100) NOT NULL DEFAULT '',
 "unit_id" int8 NOT NULL DEFAULT 0,
 "category_id" int8 NOT NULL DEFAULT 0,
 "unit_price" numeric(10,2) NOT NULL DEFAULT 0,
 "sale_price" numeric(10,2) NOT NULL DEFAULT 0,
 "quantity" numeric(10,2) NOT NULL DEFAULT 0,
 "sign_quantity" numeric(10,2) NOT NULL DEFAULT 0,
 "sign_pending_quantity" numeric(10,2) NOT NULL DEFAULT 0,
 "sign_sign_money" numeric(10,2) NOT NULL DEFAULT 0,
 "item_image" varchar(255) NOT NULL DEFAULT '',
 "return_num" int4 NOT NULL DEFAULT 0,
 "return_subtotal" numeric(10,2) NOT NULL DEFAULT 0,
 "return_agree_amount" numeric(10,2) NOT NULL DEFAULT 0,
 "amount" numeric(10,2) NOT NULL DEFAULT 0,
 "remark" varchar(100) NOT NULL DEFAULT '',
 "src_order_id" varchar(50) NOT NULL DEFAULT '',
 "return_agree_num" int4 NOT NULL DEFAULT 0,
 "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP
)
;
COMMENT ON COLUMN "stock_supplier_order_item"."order_item_id" IS '编号';
COMMENT ON COLUMN "stock_supplier_order_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "stock_supplier_order_item"."supplier_id" IS '供应商编号';
COMMENT ON COLUMN "stock_supplier_order_item"."store_id" IS '卖家店铺编号';
COMMENT ON COLUMN "stock_supplier_order_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "stock_supplier_order_item"."product_name" IS '商品名称';
COMMENT ON COLUMN "stock_supplier_order_item"."item_id" IS '货品编号';
COMMENT ON COLUMN "stock_supplier_order_item"."item_name" IS '商品名称';
COMMENT ON COLUMN "stock_supplier_order_item"."unit_id" IS '单位';
COMMENT ON COLUMN "stock_supplier_order_item"."category_id" IS '分类编号';
COMMENT ON COLUMN "stock_supplier_order_item"."unit_price" IS '商品价格单价';
COMMENT ON COLUMN "stock_supplier_order_item"."sale_price" IS '商品实际成交价单价';
COMMENT ON COLUMN "stock_supplier_order_item"."quantity" IS '商品数量';
COMMENT ON COLUMN "stock_supplier_order_item"."sign_quantity" IS '签收入库数量';
COMMENT ON COLUMN "stock_supplier_order_item"."sign_pending_quantity" IS '待签收数量';
COMMENT ON COLUMN "stock_supplier_order_item"."sign_sign_money" IS '商品数量';
COMMENT ON COLUMN "stock_supplier_order_item"."item_image" IS '商品图片';
COMMENT ON COLUMN "stock_supplier_order_item"."return_num" IS '退货数量';
COMMENT ON COLUMN "stock_supplier_order_item"."return_subtotal" IS '退款总额';
COMMENT ON COLUMN "stock_supplier_order_item"."return_agree_amount" IS '退款金额:同意额度';
COMMENT ON COLUMN "stock_supplier_order_item"."amount" IS '商品实际总金额: sale_price * quantity';
COMMENT ON COLUMN "stock_supplier_order_item"."remark" IS '备注';
COMMENT ON COLUMN "stock_supplier_order_item"."src_order_id" IS '来源订单';
COMMENT ON COLUMN "stock_supplier_order_item"."return_agree_num" IS '同意退货数量';
COMMENT ON TABLE "stock_supplier_order_item" IS '订单商品表';

DROP TABLE IF EXISTS "trade_stock_order_payment";
DROP TABLE IF EXISTS "trade_supplier_order_payment";
CREATE TABLE "trade_supplier_order_payment" (
 "pay_id" SERIAL8 NOT NULL,
 "store_id" int8 NOT NULL DEFAULT 0, -- 所属店铺
 "user_id" int8 NOT NULL DEFAULT 0, -- 操作用户
 "order_id" varchar(50) NOT NULL DEFAULT '', -- 订单 id
 "amount" numeric(20,2) NOT NULL DEFAULT 0, -- 支付金额
 "pay_time" TIMESTAMP NOT NULL DEFAULT '1970-01-01 00:00:00',  -- 付款时间
 "pay_type" varchar(50) NOT NULL DEFAULT '', -- 支付方式 现金，银行卡。。。
 "enable" bool NOT NULL DEFAULT true, -- 是否作废
 "remark" varchar(255) NOT NULL DEFAULT '', -- 备注
 "void_remark" varchar(255) NOT NULL DEFAULT '', -- 作废备注
 "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 PRIMARY KEY ("pay_id")
)
;
COMMENT ON COLUMN "trade_supplier_order_payment"."pay_id" IS 'id';
COMMENT ON COLUMN "trade_supplier_order_payment"."store_id" IS '所属店铺';
COMMENT ON COLUMN "trade_supplier_order_payment"."user_id" IS '操作用户';
COMMENT ON COLUMN "trade_supplier_order_payment"."order_id" IS '订单 id';
COMMENT ON COLUMN "trade_supplier_order_payment"."amount" IS '支付金额';
COMMENT ON COLUMN "trade_supplier_order_payment"."pay_time" IS '付款时间';
COMMENT ON COLUMN "trade_supplier_order_payment"."pay_type" IS '支付方式 现金，银行卡';
COMMENT ON COLUMN "trade_supplier_order_payment"."enable" IS '是否作废';
COMMENT ON COLUMN "trade_supplier_order_payment"."remark" IS '备注';
COMMENT ON COLUMN "trade_supplier_order_payment"."void_remark" IS '作废备注';
COMMENT ON COLUMN "trade_supplier_order_payment"."created_at" IS '创建时间';
COMMENT ON COLUMN "trade_supplier_order_payment"."updated_at" IS '更新时间';
COMMENT ON TABLE "trade_supplier_order_payment" IS '采购订单支付表';

ALTER TABLE "public"."shop_store_info" ADD COLUMN "owner_user_id" int8 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."shop_store_info"."owner_user_id" IS '店铺/门店/公司的所属者Owner，唯一主账号的user_id';

---- ----------------------------
---- 更新历史数据 shop_store_info（仅执行一次，不可多次执行）
---- ----------------------------
UPDATE shop_store_info
SET owner_user_id = account_user_role_company.user_id
    FROM account_user_role_company
WHERE shop_store_info.store_id = account_user_role_company.store_id
  AND account_user_role_company.role_id IN (
    SELECT role_id
    FROM shop_store_role
    WHERE role_key = 'Admin'
    );
