-- 新增虚拟门店颖链
INSERT INTO "public"."shop_store_base" ("store_id", "store_name", "store_type") VALUES (1000, '颖链',  3);

INSERT INTO "public"."shop_store_info" ("store_id", "store_state_id", "is_enable_audit", "store_cert_id","creator_store_id", "certifier_store_id", "owner_user_id")
VALUES (1000, 3240, 't', 3230, 1000, 1000, 1000);

UPDATE "public"."shop_store_role" SET "store_id" = 1000,"role_key"='YlSuper' WHERE "role_id" = 1000;


INSERT INTO "public"."shop_store_employee" ("store_id", "user_id", "store_group_id", "employee_no") VALUES (1000, 10001, 0, 'YL0001');

UPDATE "public"."account_user_role_company" SET "store_id" = 1000 WHERE "user_id" = 10001;


INSERT INTO "public"."shop_store_role" ("role_name", "role_key", "store_id", "resource", "buildin", "role_sort") VALUES ('高级管理员', 'YlAdmin', 1000, '[]', 't', 20);
INSERT INTO "public"."shop_store_role" ("role_name", "role_key", "store_id", "resource", "buildin", "role_sort") VALUES ('供应商管理员', 'YlSellerManager', 1000, '[]', 't', 30);
INSERT INTO "public"."shop_store_role" ("role_name", "role_key", "store_id", "resource", "buildin", "role_sort") VALUES ('采购商管理员', 'YlBuyerManager', 1000, '[]', 't', 40);
INSERT INTO "public"."shop_store_role" ("role_name", "role_key", "store_id", "resource", "buildin", "role_sort") VALUES ('打单管理员', 'YlOrder', 1000, '[]', 't', 50);
INSERT INTO "public"."shop_store_role" ("role_name", "role_key", "store_id", "resource", "buildin", "role_sort") VALUES ('商品管理员', 'YlProduct', 1000, '[]', 't', 60);
INSERT INTO "public"."shop_store_role" ("role_name", "role_key", "store_id", "resource", "buildin", "role_sort") VALUES ('销售', 'YlSale', 1000, '[]', 't', 70);