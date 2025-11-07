DROP TABLE IF EXISTS "shop_store_employee_scope";
CREATE TABLE "shop_store_employee_scope"
(
    "id"             SERIAL8      NOT NULL,
    "store_id" int8         NOT NULL,
    "user_id"        int8         NOT NULL,
    "scope_obj"      varchar(20) NOT NULL DEFAULT 'customer',
    "scope_val"      int8        NOT NULL,
    "created_at"     timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"     timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);
COMMENT ON COLUMN "shop_store_employee_scope"."id" IS '主键';
COMMENT ON COLUMN "shop_store_employee_scope"."user_id" IS '员工编码';
COMMENT ON COLUMN "shop_store_employee_scope"."store_id" IS '供应商编码';
COMMENT ON COLUMN "shop_store_employee_scope"."scope_obj" IS '范围对象';
COMMENT ON COLUMN "shop_store_employee_scope"."scope_val" IS '范围值';
COMMENT ON TABLE "shop_store_employee_scope" IS '供应商员工可见范围表';


INSERT INTO "public"."pt_product_group" ("store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable", "is_built_in") VALUES (0, 0, '蔬菜', '', 7, 't',  't');
INSERT INTO "public"."pt_product_group" ("store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable", "is_built_in") VALUES ( 0, 0, '饮品', '', 3, 't', 't');
INSERT INTO "public"."pt_product_group" ("store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable", "is_built_in") VALUES ( 0, 0, '预制菜', '', 4, 't',  't');
INSERT INTO "public"."pt_product_group" ("store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable", "is_built_in") VALUES ( 0, 0, '冻货', '', 5, 't', 't');
INSERT INTO "public"."pt_product_group" ("store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable", "is_built_in") VALUES ( 0, 0, '包材设备', '', 2, 't',  't');
INSERT INTO "public"."pt_product_group" ("store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable", "is_built_in") VALUES ( 0, 0, '鲜货', '', 6, 't',  't');
INSERT INTO "public"."pt_product_group" ("store_id", "group_parent_id", "group_name", "group_image", "group_sort", "group_is_enable", "is_built_in") VALUES ( 0, 0, '其他', '', 1, 't',  't');
