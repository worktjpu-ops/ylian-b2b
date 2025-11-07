-- ----------------------------
-- Table structure for invoicing_warehouse_base
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_warehouse_base";
CREATE TABLE "invoicing_warehouse_base" (
  "id" SERIAL8 NOT NULL,
  "number" varchar(60) NOT NULL DEFAULT '',
  "name" varchar(120) NOT NULL DEFAULT '',
  "type_id" int4 NOT NULL DEFAULT 0,
  "enable" int2 NOT NULL DEFAULT 1,
  "is_default" int2 NOT NULL DEFAULT 1,
  "province_id" int8 NOT NULL DEFAULT 0,
  "province" varchar(50) NOT NULL DEFAULT '',
  "city_id" int8 NOT NULL DEFAULT 0,
  "city" varchar(50) NOT NULL DEFAULT '',
  "county_id" int8 NOT NULL DEFAULT 0,
  "county" varchar(50) NOT NULL DEFAULT '',
  "address" varchar(50) NOT NULL DEFAULT '',
  "contact" varchar(20) NOT NULL DEFAULT '',
  "phone" varchar(20) NOT NULL DEFAULT '',
  "delivery_type" int2 NOT NULL DEFAULT 1,
  "delivery_ids" varchar(255) NOT NULL DEFAULT '',
  "store_id"int8 NOT NULL DEFAULT 0,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "invoicing_warehouse_base"."id" IS '仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."number" IS '仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."name" IS '仓库名称';
COMMENT ON COLUMN "invoicing_warehouse_base"."address" IS '仓库地址';
COMMENT ON COLUMN "invoicing_warehouse_base"."type_id" IS '仓库类型编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."enable" IS '仓库是否启用(BOOL):0-禁用;1-启用';
COMMENT ON COLUMN "invoicing_warehouse_base"."is_default" IS '仓库是否默认(BOOL):0-非默认;1-默认仓库';
COMMENT ON COLUMN "invoicing_warehouse_base"."contact" IS '仓库联系人';
COMMENT ON COLUMN "invoicing_warehouse_base"."phone" IS '仓库联系方式';
COMMENT ON COLUMN "invoicing_warehouse_base"."delivery_type" IS '发货属性(ENUM):1-发货仓库; 0-备货仓库';
COMMENT ON COLUMN "invoicing_warehouse_base"."delivery_ids" IS '备货仓库编号(DOT)如果为发货仓库绑定的备货仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_base"."store_id" IS '所属店铺';
COMMENT ON COLUMN "invoicing_warehouse_base"."province_id" IS '省份 id';
COMMENT ON COLUMN "invoicing_warehouse_base"."province" IS '省份名字';
COMMENT ON COLUMN "invoicing_warehouse_base"."city_id" IS '城市 id';
COMMENT ON COLUMN "invoicing_warehouse_base"."city" IS '城市名字';
COMMENT ON COLUMN "invoicing_warehouse_base"."county_id" IS '区县 id';
COMMENT ON COLUMN "invoicing_warehouse_base"."county" IS '区县';
COMMENT ON COLUMN "invoicing_warehouse_base"."address" IS '详细地址';
COMMENT ON TABLE "invoicing_warehouse_base" IS '仓库表';

-- ----------------------------
-- Table structure for invoicing_warehouse_item
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_warehouse_item";
CREATE TABLE "invoicing_warehouse_item" (
  "id" SERIAL8 NOT NULL,
  "product_id" int8 NOT NULL DEFAULT 0,
  "unit_id" int4 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "category_id" int8 NOT NULL DEFAULT 0,
  "warehouse_id" int4 NOT NULL DEFAULT 0,
  "cost" numeric(20,6) NOT NULL DEFAULT 0,
  "quantity" int8 NOT NULL DEFAULT 0,
  "lock_quantity" int8 NOT NULL DEFAULT 0,
  "quantity_min" int4 NOT NULL DEFAULT 0,
  "quantity_max" int4 NOT NULL DEFAULT 0,
  "store_id"int8 NOT NULL DEFAULT 0,
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "invoicing_warehouse_item"."id" IS '仓库商品编号';
COMMENT ON COLUMN "invoicing_warehouse_item"."product_id" IS '商品编号（冗余）';
COMMENT ON COLUMN "invoicing_warehouse_item"."unit_id" IS '商品单位id（冗余）';
COMMENT ON COLUMN "invoicing_warehouse_item"."item_id" IS 'SKU';
COMMENT ON COLUMN "invoicing_warehouse_item"."category_id" IS '所属分类';
COMMENT ON COLUMN "invoicing_warehouse_item"."warehouse_id" IS '仓库编号';
COMMENT ON COLUMN "invoicing_warehouse_item"."cost" IS '成本';
COMMENT ON COLUMN "invoicing_warehouse_item"."quantity" IS '数量';
COMMENT ON COLUMN "invoicing_warehouse_item"."lock_quantity" IS '锁定库存:实际库存-锁定库存=可售库存	';
COMMENT ON COLUMN "invoicing_warehouse_item"."quantity_min" IS '最小库存';
COMMENT ON COLUMN "invoicing_warehouse_item"."quantity_max" IS '最大库存';
COMMENT ON COLUMN "invoicing_warehouse_item"."store_id" IS '所属店铺';
COMMENT ON TABLE "invoicing_warehouse_item" IS '商品SKU存放详情表';

-- ----------------------------
-- Table structure for invoicing_stock_bill
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_stock_bill";
CREATE TABLE "invoicing_stock_bill" (
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "bill_type_id" int4 NOT NULL DEFAULT 0,
  "transport_type_id" int4 NOT NULL DEFAULT 0,
  "warehouse_id" int8 NOT NULL DEFAULT 0,
  "employee_id" int8 NOT NULL DEFAULT 0,
  "admin_id" int8 NOT NULL DEFAULT 0,
  "stock_bill_other_money" numeric(20,6) NOT NULL DEFAULT 0,
  "stock_bill_amount" numeric(20,6) NOT NULL DEFAULT 0,
  "stock_bill_src_id" varchar(50) NOT NULL DEFAULT '',
  "state" int NOT NULL DEFAULT 10,
  "state_remark" varchar(255) NOT NULL DEFAULT '',
  "bill_remark" varchar(255) NOT NULL DEFAULT '',
  "stock_bill_date" timestamp(6) NOT NULL,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
   PRIMARY KEY ("stock_bill_id")
)
;
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_id" IS '购货(退货)单编号';
COMMENT ON COLUMN "invoicing_stock_bill"."store_id" IS '所属店铺';
COMMENT ON COLUMN "invoicing_stock_bill"."order_id" IS '源单号码:一个订单一个出入库记录可以拆单';
COMMENT ON COLUMN "invoicing_stock_bill"."bill_type_id" IS '业务类别purchase_type_id, sale_type_id(ENUM):2750-入库;2700-出库;2855-采购订单;2850-销售订单';
COMMENT ON COLUMN "invoicing_stock_bill"."transport_type_id" IS '库存类型(ENUM): StockTransportTypeId';
COMMENT ON COLUMN "invoicing_stock_bill"."warehouse_id" IS '所属仓库';
COMMENT ON COLUMN "invoicing_stock_bill"."employee_id" IS '经办人';
COMMENT ON COLUMN "invoicing_stock_bill"."admin_id" IS '制单人';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_other_money" IS '其它金额';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_amount" IS '单据金额';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_src_id" IS '关联编号';
COMMENT ON COLUMN "invoicing_stock_bill"."state" IS '状态: 10-待审核;20-已审核；30-已删除；40-作废';
COMMENT ON COLUMN "invoicing_stock_bill"."state_remark" IS '状态备注';
COMMENT ON COLUMN "invoicing_stock_bill"."bill_remark" IS '单据备注';
COMMENT ON COLUMN "invoicing_stock_bill"."stock_bill_date" IS '单据日期';
COMMENT ON TABLE "invoicing_stock_bill" IS '商品出入库单据表';


-- ----------------------------
-- Table structure for invoicing_stock_bill_item
-- ----------------------------
DROP TABLE IF EXISTS "invoicing_stock_bill_item";
CREATE TABLE "invoicing_stock_bill_item" (
  "stock_bill_item_id" SERIAL8 NOT NULL,
  "stock_bill_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL DEFAULT 0,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_item_id" int8 NOT NULL DEFAULT 0,
  "category_id" int8 NOT NULL DEFAULT 0,
  "product_id" int8 NOT NULL DEFAULT 0,
  "item_id" int8 NOT NULL DEFAULT 0,
  "unit_id" int4 NOT NULL DEFAULT 0,
  "item_name" varchar(100) NOT NULL DEFAULT '',
  "state" int NOT NULL DEFAULT 10,
  "bill_item_quantity" int8 NOT NULL DEFAULT 1,
  "bill_item_unit_price" numeric(10,2) NOT NULL DEFAULT 0,
  "bill_item_subtotal" numeric(16,2) NOT NULL DEFAULT 0,
  "warehouse_id" int8 NOT NULL DEFAULT 0,
  "warehouse_item_quantity" int8 NOT NULL DEFAULT 0,
  "bill_type_id" int4 NOT NULL DEFAULT 0,
  "transport_type_id" int4 NOT NULL DEFAULT 0,
  "bill_item_remark" varchar(255) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("stock_bill_item_id")
)
;
COMMENT ON COLUMN "invoicing_stock_bill_item"."stock_bill_item_id" IS '编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."stock_bill_id" IS '订单编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."store_id" IS '店铺编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."order_id" IS '源单号码';
COMMENT ON COLUMN "invoicing_stock_bill_item"."order_item_id" IS '订单商品表编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."category_id" IS '产品分类';
COMMENT ON COLUMN "invoicing_stock_bill_item"."product_id" IS '产品编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."item_id" IS '货品编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."unit_id" IS '单位编号';
COMMENT ON COLUMN "invoicing_stock_bill_item"."item_name" IS '商品名称';
COMMENT ON COLUMN "invoicing_stock_bill_item"."state" IS '状态: 10-待审核;20-已审核；30-已删除；40-作废';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_quantity" IS '商品数量';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_unit_price" IS '单价';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_subtotal" IS '小计';
COMMENT ON COLUMN "invoicing_stock_bill_item"."warehouse_id" IS '所属仓库';
COMMENT ON COLUMN "invoicing_stock_bill_item"."warehouse_item_quantity" IS '库存量';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_type_id" IS '业务类别(ENUM):2750-入库;2700-出库';
COMMENT ON COLUMN "invoicing_stock_bill_item"."transport_type_id" IS '库存类型(ENUM): StockTransportTypeId';
COMMENT ON COLUMN "invoicing_stock_bill_item"."bill_item_remark" IS '备注';
COMMENT ON TABLE "invoicing_stock_bill_item" IS '出入库单据item表';

-- ----------------------------
-- Table structure for trade_order_logistics_address
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_logistics_address";
CREATE TABLE "trade_order_logistics_address" (
  "id" SERIAL8 NOT NULL,
  "address_type" varchar(50) NOT NULL DEFAULT 'shipping',
  "logistic_id" varchar(50) NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "name" varchar(100) NOT NULL DEFAULT '',
  "intl" varchar(6) NOT NULL DEFAULT '+86',
  "mobile" varchar(20) NOT NULL DEFAULT '',
  "telephone" varchar(30) NOT NULL DEFAULT '',
  "province_id" int8 NOT NULL DEFAULT 0,
  "province" varchar(50) NOT NULL DEFAULT '',
  "city_id" int8 NOT NULL DEFAULT 0,
  "city" varchar(50) NOT NULL DEFAULT '',
  "county_id" int8 NOT NULL DEFAULT 0,
  "county" varchar(50) NOT NULL DEFAULT '',
  "address" varchar(255) NOT NULL DEFAULT '',
  "postalcode" varchar(30) NOT NULL DEFAULT '',
  PRIMARY KEY ("id")
)
;
COMMENT ON COLUMN "trade_order_logistics_address"."id" IS '发货地址编号';
COMMENT ON COLUMN "trade_order_logistics_address"."address_type" IS '地址类型：shipping 发货地址；return 退货地址';
COMMENT ON COLUMN "trade_order_logistics_address"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_logistics_address"."name" IS '联系人';
COMMENT ON COLUMN "trade_order_logistics_address"."intl" IS '国家编码';
COMMENT ON COLUMN "trade_order_logistics_address"."mobile" IS '手机号码';
COMMENT ON COLUMN "trade_order_logistics_address"."telephone" IS '联系电话';
COMMENT ON COLUMN "trade_order_logistics_address"."province_id" IS '省编号';
COMMENT ON COLUMN "trade_order_logistics_address"."province" IS '省份';
COMMENT ON COLUMN "trade_order_logistics_address"."city_id" IS '市编号';
COMMENT ON COLUMN "trade_order_logistics_address"."city" IS '市';
COMMENT ON COLUMN "trade_order_logistics_address"."county_id" IS '县';
COMMENT ON COLUMN "trade_order_logistics_address"."county" IS '县区';
COMMENT ON COLUMN "trade_order_logistics_address"."address" IS '详细地址';
COMMENT ON COLUMN "trade_order_logistics_address"."postalcode" IS '邮政编码';
COMMENT ON TABLE "trade_order_logistics_address" IS '物流地址表';

-- ----------------------------
-- Table structure for trade_order_logistics
-- ----------------------------
DROP TABLE IF EXISTS "trade_order_logistics";
CREATE TABLE "trade_order_logistics" (
  "logistic_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "logistic_state" varchar(100) NOT NULL DEFAULT '',
  "delivery_type_id" int2 NOT NULL DEFAULT 0,
  "express_num" varchar(200) NOT NULL DEFAULT '',
  "express_id" int4 NOT NULL DEFAULT 0,
  "express_name" varchar(200) NOT NULL DEFAULT '',
  "logistics_srv" varchar(200) NOT NULL DEFAULT 'kuaidi100',
  "logistics_state" int2 NOT NULL DEFAULT 0,
  "logistics_remark" text NOT NULL DEFAULT '',
  "other" text NOT NULL DEFAULT '{}',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("logistic_id")
)
;
COMMENT ON COLUMN "trade_order_logistics"."logistic_id" IS '出货单编号';
COMMENT ON COLUMN "trade_order_logistics"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_logistics"."logistic_state" IS '出货单状态：pending 待发货，shipped 已发货，cancel 废弃';
COMMENT ON COLUMN "trade_order_logistics"."delivery_type_id" IS '配送方式';
COMMENT ON COLUMN "trade_order_logistics"."express_id" IS '快递编号';
COMMENT ON COLUMN "trade_order_logistics"."express_num" IS '快递单号';
COMMENT ON COLUMN "trade_order_logistics"."express_name" IS '快递名称';
COMMENT ON COLUMN "trade_order_logistics"."logistics_srv" IS '物流查询服务公司：快递100';
COMMENT ON COLUMN "trade_order_logistics"."logistics_state" IS '物流状态';
COMMENT ON COLUMN "trade_order_logistics"."logistics_remark" IS '物流备注';
COMMENT ON TABLE "trade_order_logistics" IS '订单发货物流信息表';

DROP TABLE IF EXISTS "trade_order_logistics_item";
CREATE TABLE "trade_order_logistics_item" (
  "logistics_item_id" SERIAL8 NOT NULL,
  "logistic_id" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL,
  "order_id" varchar(50) NOT NULL DEFAULT '',
  "order_item_id" int8 NOT NULL ,
  "logistic_state" varchar(100) NOT NULL DEFAULT '',
  "remark" text NOT NULL DEFAULT '',
  "shipping_type" varchar(200) NOT NULL DEFAULT 'all',
  "quantity" int8 NOT NULL DEFAULT 0,
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("logistics_item_id")
)
;
COMMENT ON COLUMN "trade_order_logistics_item"."logistics_item_id" IS '物流详情编号';
COMMENT ON COLUMN "trade_order_logistics_item"."logistic_id" IS '出货单编号';
COMMENT ON COLUMN "trade_order_logistics_item"."order_id" IS '订单编号';
COMMENT ON COLUMN "trade_order_logistics_item"."order_item_id" IS '订单项编号';
COMMENT ON COLUMN "trade_order_logistics_item"."logistic_state" IS '出货单状态：pending 待发货，shipped 已发货，cancel 废弃';
COMMENT ON COLUMN "trade_order_logistics_item"."remark" IS '备注';
COMMENT ON COLUMN "trade_order_logistics_item"."shipping_type" IS '发货类型：all 全部发货；part 部分发货';
COMMENT ON COLUMN "trade_order_logistics_item"."quantity" IS '发货数量';
COMMENT ON TABLE "trade_order_logistics_item" IS '订单发货物流信息详情表';


-- ----------------------------
-- Table structure for trade_logistics_map_sub
-- ----------------------------
DROP TABLE IF EXISTS "trade_logistics_map_sub";
CREATE TABLE "trade_logistics_map_sub" (
  "logistic_id" varchar(50) NOT NULL,
  "number" varchar(200) NOT NULL,
  "store_id" int8 NOT NULL,
  "key" varchar(200) NOT NULL,
  "company" varchar(200) NOT NULL,
  "from" varchar(200) NOT NULL,
  "to" varchar(200) NOT NULL,
  "callbackurl" varchar(200) NOT NULL,
  "salt" varchar(50) NOT NULL DEFAULT '',
  "phone" varchar(50) NOT NULL DEFAULT '',
  "mapConfigKey" varchar(50) NOT NULL DEFAULT '',
  "resultv2" varchar(50) NOT NULL DEFAULT '5',
  "return_code" varchar(50) NOT NULL DEFAULT '',
  "message" varchar(200) NOT NULL DEFAULT '',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("logistic_id")
)
;
COMMENT ON COLUMN "trade_logistics_map_sub"."logistic_id" IS '出货单编号';
COMMENT ON COLUMN "trade_logistics_map_sub"."store_id" IS '发放人店铺编号';
COMMENT ON COLUMN "trade_logistics_map_sub"."key" IS '授权码';
COMMENT ON COLUMN "trade_logistics_map_sub"."company" IS '订阅的快递公司的编码';
COMMENT ON COLUMN "trade_logistics_map_sub"."number" IS '快递单号';
COMMENT ON COLUMN "trade_logistics_map_sub"."from" IS '寄件地址';
COMMENT ON COLUMN "trade_logistics_map_sub"."to" IS '收件地址';
COMMENT ON COLUMN "trade_logistics_map_sub"."callbackurl" IS '回调接口';
COMMENT ON COLUMN "trade_logistics_map_sub"."salt" IS '签名用随机字符串';
COMMENT ON COLUMN "trade_logistics_map_sub"."phone" IS '收寄件人的移动电话号码';
COMMENT ON COLUMN "trade_logistics_map_sub"."mapConfigKey" IS '地图轨迹模板id';
COMMENT ON COLUMN "trade_logistics_map_sub"."resultv2" IS '表示开通行政区域解析功能。空：关闭（默认），3：开通行政区域解析功能以及物流轨迹增加物流状态名称 5: 开通行政解析功能以及物流轨迹增加物流高级状态名称、状态值并且返回出发、目的及当前城市信息';
COMMENT ON COLUMN "trade_logistics_map_sub"."return_code" IS '返回状态码';
COMMENT ON TABLE "trade_logistics_map_sub" IS '地图轨迹订阅';


-- ----------------------------
-- Table structure for trade_logistics_map_poll
-- ----------------------------
DROP TABLE IF EXISTS "trade_logistics_map_poll";
CREATE TABLE "trade_logistics_map_poll" (
  "logistic_id" varchar(50) NOT NULL,
  "nu" varchar(50) NOT NULL DEFAULT '',
  "store_id" int8 NOT NULL,
  "xstatus" varchar(200) NOT NULL,
  "xbillstatus" varchar(200) NOT NULL,
  "xmessage" varchar(200) NOT NULL DEFAULT '',
  "message" varchar(200) NOT NULL DEFAULT '',
  "state" int2 NOT NULL DEFAULT 0,
  "status" int2 NOT NULL DEFAULT 0,
  "condition" varchar(50) NOT NULL DEFAULT '',
  "ischeck" int2 NOT NULL DEFAULT 0,
  "com" varchar(50) NOT NULL DEFAULT '',
  "trail_url" text NOT NULL DEFAULT '',
  "arrival_time" varchar(50) NOT NULL DEFAULT '',
  "total_time" varchar(50) NOT NULL DEFAULT '5',
  "remain_time" varchar(50) NOT NULL DEFAULT '',
  "is_loop" bool NOT NULL DEFAULT false,
  "route_info" json NOT NULL DEFAULT '{}',
  "data" json NOT NULL DEFAULT '{}',
  "param" json NOT NULL DEFAULT '{}',
  "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("logistic_id")
)
;

COMMENT ON COLUMN "trade_logistics_map_poll"."store_id" IS '发放人店铺编号';
COMMENT ON COLUMN "trade_logistics_map_poll"."xstatus" IS '监控状态:polling:监控中，shutdown:结束，abort:中止，updateall：重新推送';
COMMENT ON COLUMN "trade_logistics_map_poll"."xbillstatus" IS '包括got、sending、check三个状态';
COMMENT ON COLUMN "trade_logistics_map_poll"."xmessage" IS '监控状态相关消息';
COMMENT ON COLUMN "trade_logistics_map_poll"."message" IS '消息体';
COMMENT ON COLUMN "trade_logistics_map_poll"."state" IS '快递单当前状态，默认为0在途，1揽收，2疑难，3签收，4退签，5派件，8清关，14拒签等10个主状态';
COMMENT ON COLUMN "trade_logistics_map_poll"."status" IS '通讯状态';
COMMENT ON COLUMN "trade_logistics_map_poll"."ischeck" IS '是否签收标记，0未签收，1已签收，请忽略，明细状态请参考state字段';
COMMENT ON COLUMN "trade_logistics_map_poll"."com" IS '快递公司编码,一律用小写字母';
COMMENT ON COLUMN "trade_logistics_map_poll"."nu" IS '单号';
COMMENT ON COLUMN "trade_logistics_map_poll"."trail_url" IS '轨迹地图链接';
COMMENT ON COLUMN "trade_logistics_map_poll"."arrival_time" IS '预计到达时间';
COMMENT ON COLUMN "trade_logistics_map_poll"."total_time" IS '平均耗时';
COMMENT ON COLUMN "trade_logistics_map_poll"."remain_time" IS '到达还需多少时间';
COMMENT ON COLUMN "trade_logistics_map_poll"."is_loop" IS '是否存在环路';
COMMENT ON TABLE "trade_logistics_map_poll" IS '地图轨迹推送';

-- ----------------------------
-- 购物清单
-- ----------------------------
ALTER TABLE "public"."trade_order_info" RENAME COLUMN "order_erp_id" TO "state_process";
ALTER TABLE "public"."trade_order_info" ALTER COLUMN "state_process" SET DEFAULT '[]';
COMMENT ON COLUMN "public"."trade_order_info"."state_process" IS '订单状态流程配置';

-- 更新超级管理员权限
UPDATE "public"."shop_store_role" SET "resource" = '["res:Super","res:Super:r","res:Super:c","res:Super:u","res:Super:d"]' WHERE "role_id" = 1000;


update pt_product_item set unit_id = pt_product_item_unit.unit_id from pt_product_item_unit where is_base =true and pt_product_item.item_id =pt_product_item_unit.item_id ;

update trade_order_info set state_process = '[2010,2011,2013,2020,2030,2040,2060]' where state_process ='';

ALTER TABLE trade_order_state_log ALTER COLUMN order_state_note TYPE  text;

update sys_config_base set config_value = '2010,2011,2013,2030,2040,2060,2020' where config_key ='sc_order_process';