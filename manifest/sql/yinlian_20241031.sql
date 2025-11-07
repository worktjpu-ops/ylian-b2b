-- ----------------------------
-- shop_store_admin_tag 颖链后台供应商/采购商标签表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_admin_tag";
CREATE TABLE "shop_store_admin_tag" (
    "tag_id" SERIAL8 NOT NULL,           -- 标签序号，唯一键，不允许为空
    "tag_name" VARCHAR(200) NOT NULL DEFAULT '',              -- 标签名称，不允许为空
    "tag_state" bool NOT NULL DEFAULT true,                  -- 标签状态，不允许为空
    "store_type" int2 NOT NULL DEFAULT 1,                 -- 区分是采购商还是供应商，不允许为空 枚举值
    "created_at" TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,             -- 创建时间，不允许为空
    "updated_at" TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,             -- 更新时间，不允许为空
    PRIMARY KEY ("tag_id")
);
COMMENT ON COLUMN "shop_store_admin_tag"."tag_id" IS '标签序号';
COMMENT ON COLUMN "shop_store_admin_tag"."tag_name" IS '标签名称';
COMMENT ON COLUMN "shop_store_admin_tag"."tag_state" IS '标签状态(BOOL)： true-启用中 false-已禁用';
COMMENT ON COLUMN "shop_store_admin_tag"."store_type" IS '标签类型(ENUM)： 1-采购商店铺; 2-供应商店铺';
COMMENT ON TABLE "shop_store_admin_tag" IS '颖链后台供应商/采购商标签表';

-- ----------------------------
-- 创建 shop_store_admin_user_tag 颖链后台供应商/采购商标签关系表
-- ----------------------------
DROP TABLE IF EXISTS "shop_store_admin_user_tag";
CREATE TABLE "shop_store_admin_user_tag" (
    "store_id" int8 NOT NULL,                     -- 供应商/采购商的ID，唯一键的一部分，不允许为空
    "tag_id" int8 NOT NULL,                      -- 标签序号，唯一键的一部分，不允许为空
    "created_at" TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,            -- 创建时间，不允许为空
    "updated_at" TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,             -- 更新时间，不允许为空
    PRIMARY KEY ("store_id", "tag_id")              -- 联合主键 (store_id, tag_id)
);
COMMENT ON COLUMN "shop_store_admin_user_tag"."store_id" IS '供应商/采购商的ID';
COMMENT ON COLUMN "shop_store_admin_user_tag"."tag_id" IS '标签序号';
COMMENT ON TABLE "shop_store_admin_user_tag" IS '颖链后台供应商/采购商标签关系表';
