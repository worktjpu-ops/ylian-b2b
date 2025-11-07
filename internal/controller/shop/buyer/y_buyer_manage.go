package buyer

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop/buyer"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	YlBuyerManage = cYlBuyerManage{}
)

type cYlBuyerManage struct{}

// List 分类
func (c *cYlBuyerManage) List(ctx context.Context, req *buyer.YlBuyerManageListReq) (res buyer.YlBuyerManageListRes, err error) {
	input := do.BuyerManageListInput{}

	if err := gconv.Scan(req, &input); err != nil {
		//return nil, err
		//return // err
	}

	//bran.ox
	input.StoreNameLike = req.StoreName

	/*if !g.IsEmpty(req.StoreName) {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.SupplierManage.Columns().StoreName,
			Val:    "%" + req.StoreName + "%",
			Symbol: ml.LIKE,
		})
	}*/

	var result, errSrv = service.BuyerManage().List(ctx, &input)

	if errSrv != nil {
		//return nil, errSrv
		//return
	}

	if err := gconv.Scan(result, &res); err != nil {
		//return nil, err
		//return
	}

	return
}

// Statistics 分类
func (c *cYlBuyerManage) Statistics(ctx context.Context, req *buyer.YlBuyerManageStatisticsReq) (
	res *buyer.YlBuyerManageStatisticsRes, err error) {
	input := model.StoreStatisticsInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.BuyerManage().Statistics(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*buyer.YlBuyerManageStatisticsRes)(result)

	return
}

// Add 新增采购商
//func (c *cYlBuyerManage) Add(ctx context.Context, req *buyer.YlBuyerManageAddReq) (res *buyer.YlBuyerManageAddRes, err error) {

//	input := do.BuyerManage{}
//	if err := gconv.Scan(req, &input); err != nil {
//		return nil, err
//	}

//	var result, errSrv = service.BuyerManage().Add(ctx, &input)

//	if errSrv != nil {
//		return nil, errSrv
//	}

//	res = &buyer.YlBuyerManageAddRes{
//		StoreId: result,
//	}

//	return
//}

// Edit 编辑采购商
func (c *cYlBuyerManage) Edit(ctx context.Context, req *buyer.YlBuyerManageEditReq) (res *buyer.YlBuyerManageEditRes, err error) {

	res = &buyer.YlBuyerManageEditRes{
		AffectedRow: 0,
	}
	in := do.BuyerManage{}
	if err := gconv.Scan(req, &in); err != nil {
		return res, err
	}

	err = dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		store := &do.StoreBase{
			StoreName: in.StoreName,
			StoreLogo: in.StoreLogo,
		}
		_, errStoreBase := dao.StoreBase.Edit(ctx, in.StoreId, store)
		if errStoreBase != nil {
			return errStoreBase
		}

		storeInfo := &do.StoreInfo{
			StoreId: in.StoreId,
		}
		if errScan := gconv.Scan(in, &storeInfo); errScan != nil {
			return errScan
		}
		if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
			return errStoreInfo
		}

		res = &buyer.YlBuyerManageEditRes{
			AffectedRow: 1,
		}

		return nil
	})
	return
}

//func (c *cYlBuyerManage) Edit(ctx context.Context, req *buyer.YlBuyerManageEditReq) (res *buyer.YlBuyerManageEditRes, err error) {

//	input := do.BuyerManage{}
//	if err := gconv.Scan(req, &input); err != nil {
//		return nil, err
//	}

//	var result, errSrv = service.BuyerManage().Edit(ctx, &input)

//	if errSrv != nil {
//		return nil, errSrv
//	}

//	res = &buyer.YlBuyerManageEditRes{
//		AffectedRow: result,
//	}

//	return
//}

// AccountDisable 采购商主体账号禁用
func (c *cYlBuyerManage) AccountDisable(ctx context.Context, req *buyer.YlBuyerManageDisableReq) (res *buyer.YlBuyerManageDisableRes, err error) {

	// 查询采购商所有的user
	userRoleCompany, errUserRoleCompany := service.UserRoleCompany().Find(ctx, &do.UserRoleCompanyListInput{
		Where: do.UserRoleCompany{
			StoreId: req.StoreId,
		},
	})
	if errUserRoleCompany != nil {
		return res, errUserRoleCompany
	}
	if userRoleCompany == nil || len(userRoleCompany) == 0 {
		return res, nil
	}

	// 采购商的主体store设置为禁用状态，store_is_open变更为false
	errStoreBase := service.StoreBase().DisableStore(ctx, req.StoreId)

	if errStoreBase != nil {
		return res, errStoreBase
	}

	UserIds := make([]uint, 0)
	for _, item := range userRoleCompany {
		UserIds = append(UserIds, item.UserId)
		_, errEditUserInfo := service.UserInfo().Edit(ctx, &do.UserInfo{
			UserId:    item.UserId,
			UserState: 0,
		})
		if errEditUserInfo != nil {
			return res, errEditUserInfo
		}
	}

	res = &buyer.YlBuyerManageDisableRes{
		AffectedUsers: UserIds,
	}

	return res, nil
}

// AccountEnable 采购商主体账号启用
func (c *cYlBuyerManage) AccountEnable(ctx context.Context, req *buyer.YlBuyerManageEnableReq) (res *buyer.YlBuyerManageEnableRes, err error) {

	// 查询采购商所有的user
	userRoleCompany, errUserRoleCompany := service.UserRoleCompany().Find(ctx, &do.UserRoleCompanyListInput{
		Where: do.UserRoleCompany{
			StoreId: req.StoreId,
		},
	})
	if errUserRoleCompany != nil {
		return res, errUserRoleCompany
	}
	if userRoleCompany == nil || len(userRoleCompany) == 0 {
		return res, nil
	}

	// 采购商的主体store设置为启用状态，store_is_open变更为true
	errStoreBase := service.StoreBase().EnableStore(ctx, req.StoreId)

	if errStoreBase != nil {
		return res, errStoreBase
	}

	UserIds := make([]uint, 0)
	for _, item := range userRoleCompany {
		UserIds = append(UserIds, item.UserId)
		_, errEditUserInfo := service.UserInfo().Edit(ctx, &do.UserInfo{
			UserId:    item.UserId,
			UserState: 1,
		})
		if errEditUserInfo != nil {
			return res, errEditUserInfo
		}
	}

	res = &buyer.YlBuyerManageEnableRes{
		AffectedUsers: UserIds,
	}

	return res, nil
}

// BaseList 分类
func (c *cYlBuyerManage) BaseList(ctx context.Context, req *buyer.YlBuyerBaseListReq) (res buyer.YlBuyerBaseListRes, err error) {
	query := &model.StoreBaseListInput{}
	if !g.IsEmpty(req.Search) {
		query.WhereLike = append(query.WhereLike, &ml.WhereExt{
			Column: dao.StoreBase.Columns().StoreName,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}

	//暂时先支持门店性质的采购商
	query.Where.StoreType = consts.StoreTypeBuyer

	var result, errSrv = service.StoreBase().Find(ctx, query)

	if errSrv != nil {
		return nil, errSrv
	}

	res = result

	return res, nil
}

// Audit 采购商主体账号审核
func (c *cYlBuyerManage) Audit(ctx context.Context, req *buyer.YlBuyerManageAuditReq) (res *buyer.YlBuyerManageAuditRes, err error) {
	if req.AuditState == uint(consts.StoreStateAuditPassed) {
		auditIn := &model.StoreAuditInput{
			StoreId:     req.StoreId,
			State:       consts.StoreStateAuditPassed,
			AuditRemark: "颖链后台审核通过",
		}
		if err := service.StoreInfo().AuditState(ctx, auditIn); err != nil {
			return nil, err
		}
	}

	res = &buyer.YlBuyerManageAuditRes{}

	if req.AuditState == uint(consts.StoreStateAuditFailed) {
		auditIn := &model.StoreAuditInput{
			StoreId:     req.StoreId,
			State:       consts.StoreStateAuditFailed,
			AuditRemark: "颖链后台审核不通过",
		}
		if err := service.StoreInfo().AuditState(ctx, auditIn); err != nil {
			return nil, err
		}
	}

	return res, nil
}
