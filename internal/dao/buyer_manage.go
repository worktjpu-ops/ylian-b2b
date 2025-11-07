package dao

import (
	"context"
	"math"

	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// internalBuyerManageDao is internal type for wrapping internal DAO implements.
type internalBuyerManageDao = *internal.BuyerManageDao

// buyerMangeDao is the data access object for table shop_store_base.
// You can define custom methods on it to extend its functionality as you wish.
type buyerManageDao struct {
	internalBuyerManageDao
}

var (
	// BuyerManage is globally public accessible object for table shop_store_base operations.
	BuyerManage = buyerManageDao{
		internal.NewBuyerManageDao(),
	}
)

// List 查询数据记录
func (dao *buyerManageDao) ListBaseAndInfo(ctx context.Context, in *do.BuyerManageListInput) (out *do.BuyerManageListOutput, err error) {

	//in.WhereLike
	storeNameLike := "%" + in.StoreNameLike + "%"

	sub := dao.DB().Model("shop_store_base sb").Safe().Ctx(ctx).
		InnerJoin("shop_store_info si", "sb.store_id = si.store_id").
		Fields("sb.store_id, sb.store_name, store_address, company_contacter, company_phone, company_business_license, store_type, company_doorhead_photo, company_nature, company_type, company_exp_info, store_province_id, store_province, store_city_id, store_city, store_county_id, store_county, store_logo, store_state_id, store_is_open").
		Where("(sb.store_type = 1 or sb.store_type = 11) and sb.store_name like ?", storeNameLike) // and sb.store_name like %?%", "食品") Val:    "%" + req.StoreName + "%"

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out = &do.BuyerManageListOutput{
		Items: make([]*entity.BuyerManage, 0),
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

// Edit 编辑
//func (dao *buyerManageDao) EditBaseAndInfo(ctx context.Context, id any, in *do.BuyerManage) (int64, error) {
//	data := do.BuyerManage{}
//	if err := gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//	dataBase := do.BuyerBase{}
//	dataBase.StoreId = data.StoreId
//	dataBase.StoreName = data.StoreName
//	dataBase.StoreType = data.StoreType
//	dataBase.StoreLogo = data.StoreLogo

//	dataInfo := do.BuyerInfo{}
//	dataInfo.StoreId = data.StoreId
//	dataInfo.CompanyBusinessLicense = data.CompanyBusinessLicense
//	dataInfo.CompanyCode = data.CompanyCode
//	dataInfo.CompanyContacter = data.CompanyContacter
//	dataInfo.CompanyPhone = data.CompanyPhone
//	dataInfo.StoreAddress = data.StoreAddress

//	dataInfo.CompanyNature = data.CompanyNature
//	dataInfo.CompanyType = data.CompanyType
//	dataInfo.StoreProvinceId = data.StoreProvinceId
//	dataInfo.StoreProvince = data.StoreProvince
//	dataInfo.StoreCityId = data.StoreCityId
//	dataInfo.StoreCity = data.StoreCity
//	dataInfo.StoreCountyId = data.StoreCountyId
//	dataInfo.StoreCounty = data.StoreCounty
//	dataInfo.CompanyExpInfo = data.CompanyExpInfo
//	dataInfo.StoreStateId = data.StoreStateId

//	dataInfo.CompanyDoorHeadPhoto = data.CompanyDoorHeadPhoto

//FieldsEx(dao.Columns().Id)
//return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()

//	baseQuery, errInfo := dao.DB().Model("shop_store_base").Safe().Ctx(ctx).
//		Data(dataBase).FieldsEx("store_id").OmitNil().Where("store_id = ?", dataBase.StoreId).UpdateAndGetAffected()

//	infoQuery, errInfo := dao.DB().Model("shop_store_info").Safe().Ctx(ctx).
//		Data(dataInfo).FieldsEx("store_id").OmitNil().Where("store_id = ?", dataInfo.StoreId).UpdateAndGetAffected()

//	return baseQuery + infoQuery, errInfo
//}

// Add 添加
//func (dao *buyerManageDao) AddBaseAndInfo(ctx context.Context, id any, in *do.BuyerManage) (int64, error) {
//	data := do.BuyerManage{}
//	if err := gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//	dataBase := do.BuyerBase{}
//	dataBase.StoreId = data.StoreId
//	dataBase.StoreName = data.StoreName
//	dataBase.StoreType = 1

//	dataInfo := do.BuyerInfo{}
//	dataInfo.StoreId = data.StoreId
//	dataInfo.CompanyBusinessLicense = data.CompanyBusinessLicense
//	dataInfo.CompanyCode = data.CompanyCode
//	dataInfo.CompanyContacter = data.CompanyContacter
//	dataInfo.CompanyPhone = data.CompanyPhone
//	dataInfo.StoreAddress = data.StoreAddress

//	baseQuery, errInfo := dao.DB().Model("shop_store_base").Safe().Ctx(ctx).
//		Data(dataBase).FieldsEx("store_id").OmitNil().InsertAndGetId()

//	infoQuery, errInfo := dao.DB().Model("shop_store_info").Safe().Ctx(ctx).
//		Data(dataInfo).OmitNil().Where("store_id = ?", baseQuery).UpdateAndGetAffected()

//	if infoQuery == 0 {
//		infoQuery2, errInfo2 := dao.DB().Model("shop_store_info").Safe().Ctx(ctx).
//			Data(dataInfo).FieldsEx("store_id").OmitNil().InsertAndGetId()
//		if infoQuery2 != baseQuery {
//			dataInfo.StoreId = baseQuery
//			infoQuery3, errInfo3 := dao.DB().Model("shop_store_info").Safe().Ctx(ctx).
//				Data(dataInfo).OmitNil().Where("store_id = ?", infoQuery2).UpdateAndGetAffected()
//			return infoQuery3, errInfo3
//		}
//		return infoQuery2, errInfo2
//	}

//Data(dataInfo).FieldsEx("store_id").OmitNil().Where("store_id = ?", dataInfo.StoreId).UpdateAndGetAffected()

//	return infoQuery, errInfo
//}
