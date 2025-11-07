package supplier

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop/supplier"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	YlSupplierManage = cYlSupplierManage{}
)

type cYlSupplierManage struct{}

// List 分类
func (c *cYlSupplierManage) List(ctx context.Context, req *supplier.YlSupplierManageListReq) (res supplier.YlSupplierManageListRes, err error) {
	input := model.SupplierManageListInput{}

	if err := gconv.Scan(req, &input); err != nil {
		//return nil, err
		//return // err
	}

	input.StoreNameLike = req.StoreName
	input.TagNameLike = req.TagName

	/*if !g.IsEmpty(req.StoreName) {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.SupplierManage.Columns().StoreName,
			Val:    "%" + req.StoreName + "%",
			Symbol: ml.LIKE,
		})
	}*/

	var result, errSrv = service.SupplierManage().List(ctx, &input)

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
func (c *cYlSupplierManage) Statistics(ctx context.Context, req *supplier.YlSupplierManageStatisticsReq) (
	res *supplier.YlSupplierManageStatisticsRes, err error) {
	input := model.StoreStatisticsInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.SupplierManage().Statistics(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*supplier.YlSupplierManageStatisticsRes)(result)

	return
}

// Tag 分类
func (c *cYlSupplierManage) Tag(ctx context.Context, req *supplier.YlSupplierManageTagReq) (res supplier.YlSupplierManageTagRes, err error) {
	input := model.TagManageInput{}

	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.SupplierManage().Tag(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

// TagList 获取供应商标签列表
func (c *cYlSupplierManage) TagList(ctx context.Context, req *supplier.YlSupplierManageTagListReq) (res *supplier.YlSupplierManageTagListRes, err error) {
	input := model.TagListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errList = service.StoreTag().GetListForAdmin(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

// Edit 编辑供应商
func (c *cYlSupplierManage) Edit(ctx context.Context, req *supplier.YlSupplierManageEditReq) (res *supplier.YlSupplierManageEditRes, err error) {

	res = &supplier.YlSupplierManageEditRes{
		AffectedRow: 0,
	}
	in := do.SupplierManage{}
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

		res = &supplier.YlSupplierManageEditRes{
			AffectedRow: 1,
		}

		return nil
	})
	return
}

// YeePaySubmit 供应商易宝支付的审核提交
func (c *cYlSupplierManage) YeePaySubmit(ctx context.Context, req *supplier.YlSupplierManageYeePaySubmitReq) (res *supplier.YlSupplierManageYeePaySubmitRes, err error) {
	res = &supplier.YlSupplierManageYeePaySubmitRes{
		SubmitResult: gerror.New("请使用新接口提交审核"),
	}

	return
}

// YeePaySync 供应商易宝支付的审核提交
func (c *cYlSupplierManage) YeePaySync(ctx context.Context, req *supplier.YlSupplierManageYeePaySyncReq) (res *supplier.YlSupplierManageYeePaySyncRes, err error) {
	res = &supplier.YlSupplierManageYeePaySyncRes{
		SyncResult: gerror.New("请使用新接口获取数据"),
	}
	return
}

// YeePayStatus 供应商易宝支付的状态获取
func (c *cYlSupplierManage) YeePayStatus(ctx context.Context, req *supplier.YlSupplierManageYeePayStatusReq) (res *supplier.YlSupplierManageYeePayStatusRes, err error) {

	var merchant entity.YeepayMerchant
	err = dao.YeepayMerchant.Ctx(ctx).Where(dao.YeepayMerchant.Columns().StoreId, req.StoreId).Scan(&merchant)

	res = &supplier.YlSupplierManageYeePayStatusRes{
		MerId:               merchant.MerId,
		StoreId:             merchant.StoreId,
		UserId:              merchant.UserId,
		MerchantNo:          merchant.MerchantNo,
		ApplicationNo:       merchant.ApplicationNo,
		RequestNo:           merchant.RequestNo,
		ApplicationStatus:   merchant.ApplicationStatus,
		AgreementSignUrl:    merchant.AgreementSignUrl,
		ProgressDescription: merchant.ProgressDescription,
		AuditOpinion:        merchant.AuditOpinion,
		MerchantStatus:      merchant.MerchantStatus,
		ReasonList:          merchant.ReasonList,
		NotifyText:          merchant.NotifyText,
	}

	return
}

// AccountDisable 供应商主体账号禁用
func (c *cYlSupplierManage) AccountDisable(ctx context.Context, req *supplier.YlSupplierManageDisableReq) (res *supplier.YlSupplierManageDisableRes, err error) {

	// 查询供应商所有的user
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

	// 供应商的主体store设置为禁用状态，store_is_open变更为false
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

	res = &supplier.YlSupplierManageDisableRes{
		AffectedUsers: UserIds,
	}

	return res, nil
}

// AccountEnable 供应商主体账号启用
func (c *cYlSupplierManage) AccountEnable(ctx context.Context, req *supplier.YlSupplierManageEnableReq) (res *supplier.YlSupplierManageEnableRes, err error) {

	// 查询供应商所有的user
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

	// 供应商的主体store设置为启用状态，store_is_open变更为true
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

	res = &supplier.YlSupplierManageEnableRes{
		AffectedUsers: UserIds,
	}

	return res, nil
}

// BatchBindStore 采购商与供应商建立绑定关系（合作关系）
func (c *cYlSupplierManage) BatchBindStore(ctx context.Context, req *supplier.YlSupplierManageBindStoreReq) (res *supplier.YlSupplierManageBindStoreRes, err error) {

	input := model.BatchBindBuyerInput{
		StoreId:       req.StoreId,
		BuyerStoreIds: req.BuyerStoreIds,
		SellerId:      0, //
		Scene:         "YlBind",
	}

	errBindStore := service.StoreCustomer().BatchBindStore(ctx, &input)

	res = &supplier.YlSupplierManageBindStoreRes{
		BindResult: errBindStore,
	}

	return
}

// GetDiscount 获取供应商活动折扣信息
func (c *cYlSupplierManage) GetDiscount(ctx context.Context, req *supplier.YlSupplierManageGetDiscountReq) (res *supplier.YlSupplierManageGetDiscountRes, err error) {

	out, err := service.StorePayActivity().Find(ctx, &do.StorePayActivityListInput{
		Where: do.StorePayActivity{
			StoreId: req.StoreId,
		},
	})

	if err != nil {
		return res, err
	}

	if len(out) > 0 {
		cashDiscount := out[0].CashDiscount

		res = &supplier.YlSupplierManageGetDiscountRes{
			CashDiscount: cashDiscount,
		}
	}

	return
}

// SetDiscount 设置供应商活动折扣信息
func (c *cYlSupplierManage) SetDiscount(ctx context.Context, req *supplier.YlSupplierManageSetDiscountReq) (res *supplier.YlSupplierManageSetDiscountRes, err error) {

	//先查询该供应商已有设置记录
	old, err := service.StorePayActivity().Find(ctx, &do.StorePayActivityListInput{
		Where: do.StorePayActivity{
			StoreId: req.StoreId,
		},
	})

	if err != nil {
		return res, err
	}

	//存在，取第一个，这块逻辑待梳理
	if len(old) > 0 {

		payActivityId := old[0].PayActivityId

		_, err = service.StorePayActivity().Edit(ctx, &do.StorePayActivity{
			StoreId:       req.StoreId,
			PaymentTypeId: req.PaymentTypeId,
			CashDiscount:  req.CashDiscount,
			PayActivityId: payActivityId,
		})

	} else { //不存在，则新增
		_, err = service.StorePayActivity().Add(ctx, &do.StorePayActivity{
			StoreId:       req.StoreId,
			PaymentTypeId: req.PaymentTypeId,
			CashDiscount:  req.CashDiscount,
		})
	}

	res = &supplier.YlSupplierManageSetDiscountRes{
		CashDiscount: req.CashDiscount,
	}

	return
}

// Audit 供应商主体账号审核
func (c *cYlSupplierManage) Audit(ctx context.Context, req *supplier.YlSupplierManageAuditReq) (res *supplier.YlSupplierManageAuditRes, err error) {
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

	res = &supplier.YlSupplierManageAuditRes{}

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

// YeepayBackList 易宝支付总行编码列表
func (c *cYlSupplierManage) YeepayBackList(ctx context.Context, req *supplier.YlSupplierYeepayBackListReq) (res *supplier.YlSupplierYeepayBackListRes, err error) {

	query := &do.YeepayBankListInput{}
	if errScan := gconv.Scan(req, &query); errScan != nil {
		return nil, errScan
	}
	if !g.IsEmpty(req.Search) {
		query.WhereLike = append(query.WhereLike, &ml.WhereExt{
			Column: dao.YeepayBank.Columns().BankName,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(req.BankCode) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.YeepayBank.Columns().BankCode,
			Val:    req.BankCode,
			Symbol: ml.EQ,
		})
	}
	var result, errSrv = service.YeepayBank().List(ctx, query)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}
