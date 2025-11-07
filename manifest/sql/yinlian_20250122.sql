-- Table structure for shop_store_report
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_report";
CREATE TABLE "shop_store_report" (
    "report_id" SERIAL8 NOT NULL,
    "report_name" varchar(30) NOT NULL DEFAULT '自定义报表名字（默认）',
    "report_key" varchar(30) NOT NULL DEFAULT '',
    "store_id" int8 NOT NULL DEFAULT 0,
    "query_conditions" json NOT NULL DEFAULT '{}',
    "created_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("report_id")
)
;
COMMENT ON COLUMN "shop_store_report"."report_id" IS '自定义报表编号';
COMMENT ON COLUMN "shop_store_report"."report_name" IS '自定报表名字';
COMMENT ON COLUMN "shop_store_report"."report_key" IS '自定义报表key，决定了报表类型和调用函数';
COMMENT ON COLUMN "shop_store_report"."store_id" IS '店铺编号';
COMMENT ON COLUMN "shop_store_report"."query_conditions" IS '自定义查询条件';
COMMENT ON COLUMN "shop_store_report"."created_at" IS '创建时间';
COMMENT ON COLUMN "shop_store_report"."updated_at" IS '更新时间';
COMMENT ON TABLE "shop_store_report" IS '用户自定义报表';