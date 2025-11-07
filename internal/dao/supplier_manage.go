package dao

import (
	"context"
	"math"

	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

// internalSupplierManageDao is internal type for wrapping internal DAO implements.
type internalSupplierManageDao = *internal.SupplierManageDao

// supplierMangeDao is the data access object for table shop_store_base.
// You can define custom methods on it to extend its functionality as you wish.
type supplierManageDao struct {
	internalSupplierManageDao
}

var (
	// SupplierManage is globally public accessible object for table shop_store_base operations.
	SupplierManage = supplierManageDao{
		internal.NewSupplierManageDao(),
	}
)

// List 查询数据记录
func (dao *supplierManageDao) ListBaseAndInfo(ctx context.Context, in *model.SupplierManageListInput) (out *model.SupplierManageListOutput, err error) {

	//in.WhereLike
	storeNameLike := "%" + in.StoreNameLike + "%"

	sub := dao.DB().Model("shop_store_base sb").Safe().Ctx(ctx).
		InnerJoin("shop_store_info si", "sb.store_id = si.store_id").
		Fields("sb.store_id, sb.store_name, store_address, company_contacter, company_phone, company_business_license, store_logo, company_nature, company_type, store_type, store_province_id, store_province, store_city_id, store_city, store_county_id, store_county, company_exp_info, store_state_id, store_is_open, is_enable_audit").
		Where("sb.store_type = 2 and sb.store_name like ?", storeNameLike)

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out = &model.SupplierManageListOutput{
		Items: make([]*model.SupplierManage, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	sub2 := dao.DB().Model("? as A", sub).Safe().Ctx(ctx).Group("store_id")
	// 查询记录总数
	count, err1 := sub2.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	sub = ml.BuildOrder(sub, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			sub = ml.BuildOrder(sub, it.Sidx, it.Sort)
		}
	}

	// 分页
	sub = sub.Page(in.Page, in.Size)

	if err := sub.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}
