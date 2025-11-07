package user

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/logic/pt/product"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUser struct{}

func init() {
	service.RegisterUser(New())
}

func New() *sUser {
	return &sUser{}
}

// GetPermissions 权限
func (s *sUser) GetPermissions(ctx context.Context) (out []string, err error) {
	return service.BizCtx().GetPermissions(ctx), nil
}

// MyInfo 登录用户信息
func (s *sUser) MyInfo(ctx context.Context) (out *model.MyInfoVo, err error) {
	loginUser := service.BizCtx().GetUser(ctx)

	// 获取用户基本信息
	var userBase = &entity.UserBase{}
	userBase, err = service.UserBase().Get(ctx, loginUser.UserId)
	if err != nil {
		return nil, err
	}
	if userBase == nil {
		return nil, gerror.NewCode(code.AuthTokenExpire, "Token失效，请重新登录")
	}
	if userBase.UserSalt != loginUser.UserSalt {
		return nil, gerror.NewCode(code.AuthTokenExpire, "Token失效，请重新登录")
	}

	//用户信息
	userInfo, errUserInfo := dao.UserInfo.Get(ctx, loginUser.UserId)
	if errUserInfo != nil {
		return nil, errUserInfo
	}
	if userInfo == nil {
		return nil, gerror.New("用户不存在")
	}
	// 判断当前用户状态
	if userInfo.UserState == consts.UserStateLocking {
		return nil, gerror.New("您的账号已被禁用,请联系管理员")
	}
	out = &model.MyInfoVo{
		StoreState: consts.StoreStateNoAudit,
		StoreCert:  consts.StoreCertNoCert,
		OpenId:     loginUser.OpenId,
	}
	out.Env = g.Cfg().MustGetWithEnv(ctx, "ENVIRONMENT").String()
	out.UserInfo = *userInfo
	if loginUser.OpenId != "" {
		wxBind, _ := dao.UserBindConnect.FindOne(ctx, nil, &do.UserBindConnect{
			BindType:   consts.WEIXIN,
			BindOpenid: loginUser.OpenId,
			UserId:     loginUser.UserId,
			BindActive: true,
		})
		out.IsBindWechat = wxBind != nil
	}
	if loginUser.StoreId == 0 {
		return out, nil
	}

	out.Role = loginUser.Roles

	storeBase, errStoreBase := service.StoreBase().Get(ctx, loginUser.StoreId)
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	if storeBase == nil {
		return nil, gerror.NewCode(code.StoreNoExists)
	}
	out.StoreBase = storeBase

	storeInfo, errStoreInfo := service.StoreInfo().Get(ctx, loginUser.StoreId)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}
	if storeInfo == nil {
		return nil, gerror.NewCode(code.StoreNoExists)
	}
	out.StoreState = model.StoreStateEnum(storeInfo.StoreStateId)
	out.StoreCert = model.StoreCertEnum(storeInfo.StoreCertId)
	out.IsEnableAudit = storeInfo.IsEnableAudit
	out.VisibleScope = model.VisibleScopeEnum(storeInfo.VisibleScope)

	storeEmployee, errStoreEmployee := dao.StoreEmployee.FindOne(ctx, &do.StoreEmployeeListInput{
		Where: do.StoreEmployee{UserId: loginUser.UserId, StoreId: loginUser.StoreId},
	})
	if errStoreEmployee != nil {
		return nil, errStoreEmployee
	}
	out.Employee = storeEmployee

	q := &do.UserRoleCompanyListInput{}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: "ur." + dao.UserRoleCompany.Columns().UserId, Val: loginUser.UserId, Symbol: ml.EQ,
	})
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: "sb." + dao.StoreBase.Columns().StoreType,
		Val:    []model.StoreTypeEnum{consts.StoreTypeBuyerGroup, consts.StoreTypeSeller},
		Symbol: ml.IN,
	})

	stat, errStat := dao.UserRoleCompany.StatEmployeeBindStore(ctx, q)
	if errStat != nil {
		return nil, errStat
	}
	if len(stat) > 0 {
		out.Bind = *stat[0]
	}

	// 查询该账号所有的绑定
	userRoleCompany, errUserRoleCompany := service.UserRoleCompany().Find(ctx, &do.UserRoleCompanyListInput{
		Where: do.UserRoleCompany{UserId: loginUser.UserId},
	})
	if errUserRoleCompany != nil {
		return nil, errUserRoleCompany
	}

	storeIds := make([]uint, 0)
	roleIds := make([]int64, 0)
	for _, v := range userRoleCompany {
		storeIds = append(storeIds, v.StoreId)
		roleIds = append(roleIds, v.RoleId)
	}

	if loginUser.StoreType != consts.StoreTypeSeller {
		//采购商有单个门店，和集团的切换需求
		moreStore, errByUser := service.StoreBase().GetMyStoreListByUser(ctx)
		if errByUser != nil {
			return nil, errByUser
		}
		if len(moreStore.Items) > 0 {
			for _, item := range moreStore.Items {
				storeIds = append(storeIds, item.StoreId)
			}
		}
	}

	// 绑定的所有店铺
	storeList, errStoreBase := service.StoreBase().Gets(ctx, storeIds)
	if errStoreBase != nil {
		return nil, errStat
	}
	out.AllStoreBase = storeList
	// 绑定的所有角色
	storeRoles, errStoreRole := service.StoreRole().Gets(ctx, roleIds)
	if errStoreRole != nil {
		return nil, errStoreRole
	}
	out.AllRole = storeRoles
	return out, nil
}

// BuyerMyStat 登录用户信息
func (s *sUser) BuyerMyStat(ctx context.Context) (out *model.BuyerMyStatVo, err error) {
	out = &model.BuyerMyStatVo{}
	if service.BizCtx().GetStoreId(ctx) == 0 {
		return out, nil
	}

	// 收藏采购商家数量
	favBuyerNum, errFavBuyerNum := dao.StoreFavorites.Ctx(ctx).
		Where(dao.StoreFavorites.Columns().StoreId, service.BizCtx().GetStoreId(ctx)).
		WhereIn(dao.StoreFavorites.Columns().FStoreType, []model.StoreTypeEnum{
			consts.StoreTypeBuyerGroup,
			consts.StoreTypeBuyer,
		}).Count()
	if errFavBuyerNum != nil {
		return nil, errFavBuyerNum
	}
	// 收藏供应商家数量
	favSellerNum, errFavSellerNum := dao.StoreFavorites.Ctx(ctx).
		Where(dao.StoreFavorites.Columns().StoreId, service.BizCtx().GetStoreId(ctx)).
		Where(dao.StoreFavorites.Columns().FStoreType, consts.StoreTypeSeller).
		Count()
	if errFavSellerNum != nil {
		return nil, errFavSellerNum
	}
	out.FavBuyerNum = favBuyerNum
	out.FavSellerNum = favSellerNum

	// 收藏商品Spu数量
	inputSpuList := &model.BuyerSpuListInput{
		BuyerStoreId:            service.BizCtx().GetStoreId(ctx),
		IsFilerFavoritesProduct: true,
	}

	favSpuNum, errFavSpuNum := product.NewBuyerSpuListLogic(inputSpuList).GetSpuCount(ctx)
	if errFavSpuNum != nil {
		return nil, errFavSpuNum
	}
	out.FavSpuNum = favSpuNum

	// 浏览记录
	productBrowseNum, errProductBrowseNum := dao.UserProductBrowse.Ctx(ctx).
		Where(dao.UserProductBrowse.Columns().BrowseUserId, service.BizCtx().GetUserId(ctx)).
		Count()
	if errProductBrowseNum != nil {
		return nil, errProductBrowseNum
	}
	out.ProductBrowseNum = productBrowseNum

	// 账户余额
	storeResource, storeErr := dao.StoreResource.GetBuyerResource(ctx, service.BizCtx().GetStoreId(ctx))
	if storeErr != nil {
		return nil, storeErr
	}
	out.UserMoney = storeResource.YopBalance

	subQuery := dao.OrderInfo.Ctx(ctx).
		Fields(dao.OrderInfo.Columns().OrderId).
		Where(dao.OrderInfo.Columns().BuyerStoreId, service.BizCtx().GetStoreId(ctx)).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_CREDIT).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)

	accountPayable, err := dao.OrderData.Ctx(ctx).WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		WhereGT(dao.OrderData.Columns().RepayAmount, 0).
		Sum(dao.OrderData.Columns().RepayAmount)

	//accountPayable, err := dao.ConsumeTrade.Ctx(ctx).WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
	//	Where(dao.ConsumeTrade.Columns().TradePaidTime, 0).
	//	Sum(dao.ConsumeTrade.Columns().OrderPaymentAmount)
	if err != nil {
		return nil, err
	}
	out.AccountPayable = accountPayable
	out.BankCardNum = 0

	// 待付款订单
	waitPayOrderNum, errWaitPayOrderNum := dao.OrderBase.Ctx(ctx).
		Where(dao.OrderBase.Columns().BuyerStoreId, service.BizCtx().GetStoreId(ctx)).
		WhereIn(dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_WAIT_PAY}).
		Count()
	if errWaitPayOrderNum != nil {
		return nil, errWaitPayOrderNum
	}
	out.WaitPayOrderNum = waitPayOrderNum

	// 待发货订单
	waitShippingOrderNum, errWaitShippingOrderNum := dao.OrderBase.Ctx(ctx).
		Where(dao.OrderBase.Columns().BuyerStoreId, service.BizCtx().GetStoreId(ctx)).
		WhereIn(dao.OrderBase.Columns().OrderStateId, []uint{
			consts.ORDER_STATE_PICKING,
			consts.ORDER_STATE_WAIT_SHIPPING,
			consts.ORDER_STATE_WAIT_PAID,
			consts.ORDER_STATE_WAIT_REVIEW,
			consts.ORDER_STATE_WAIT_FINANCE_REVIEW,
		}).Count()
	if errWaitShippingOrderNum != nil {
		return nil, errWaitShippingOrderNum
	}
	out.WaitShippingOrderNum = waitShippingOrderNum

	// 待收货订单
	waitReceiveOrderNum, errWaitReceiveOrderNum := dao.OrderBase.Ctx(ctx).
		Where(dao.OrderBase.Columns().BuyerStoreId, service.BizCtx().GetStoreId(ctx)).
		WhereIn(dao.OrderBase.Columns().OrderStateId, []uint{
			consts.ORDER_STATE_SHIPPED,
		}).Count()
	if errWaitReceiveOrderNum != nil {
		return nil, errWaitReceiveOrderNum
	}
	out.WaitReceiveOrderNum = waitReceiveOrderNum

	return out, nil
}

// SellerMyStat 登录用户信息
func (s *sUser) SellerMyStat(ctx context.Context) (out *model.SellerMyStatVo, err error) {
	out = &model.SellerMyStatVo{}
	storeId := service.BizCtx().GetStoreId(ctx)

	balance, err := dao.StoreBankCard.GetOnlineBalance(ctx, storeId)
	if err != nil {
		return nil, err
	}
	if balance == nil {
		return nil, gerror.New("账户异常，请联系客服")
	}
	out.IncomeAmount, _ = decimal.NewFromFloat(balance.Balance).Add(decimal.NewFromFloat(balance.FrozenBalance)).Float64()
	out.Balance = balance.Balance
	out.FrozenBalance = balance.FrozenBalance
	// 已支付，但未结算的
	subQuery := dao.OrderInfo.Ctx(ctx).
		Fields(dao.OrderInfo.Columns().OrderId).
		Where(dao.OrderInfo.Columns().StoreId, storeId).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_ONLINE).
		Where(dao.OrderInfo.Columns().OrderIsPaid, consts.ORDER_PAID_STATE_YES)

	out.WaitSettlementAmount, err = dao.ConsumeTrade.Ctx(ctx).
		WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
		Sum(dao.ConsumeTrade.Columns().TradeAmount)
	//
	//subQuery2 := dao.OrderInfo.Ctx(ctx).
	//	Fields(dao.OrderInfo.Columns().OrderId).
	//	Where(dao.OrderInfo.Columns().StoreId, storeId).
	//	Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
	//	Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_CREDIT).
	//	Where(dao.OrderInfo.Columns().OrderIsPaid, consts.ORDER_PAID_STATE_YES)
	//out.AccountsReceivable, err = dao.ConsumeTrade.Ctx(ctx).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery2).
	//	Sum(dao.ConsumeTrade.Columns().TradePaymentAmount)

	subQuery2 := dao.OrderInfo.Ctx(ctx).
		Fields(dao.OrderInfo.Columns().OrderId).
		Where(dao.OrderInfo.Columns().StoreId, storeId).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_CREDIT).
		Where(dao.OrderInfo.Columns().OrderIsPaid, consts.ORDER_PAID_STATE_YES).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)
	out.AccountsReceivable, err = dao.OrderData.Ctx(ctx).
		WhereIn(dao.OrderData.Columns().OrderId, subQuery2).
		Sum(dao.OrderData.Columns().RepayAmount)

	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *sUser) UserEdit(ctx context.Context, userinfo *do.UserInfo) (affected int64, err error) {

	if userinfo.UserNickname != "" {
		// 查询是否存在相同昵称的用户
		existUser, err := dao.UserInfo.FindOne(ctx, &do.UserInfoListInput{
			Where: do.UserInfo{
				UserNickname: userinfo.UserNickname,
			},
		})
		if err != nil {
			return 0, nil
		}

		//如果存在且不是当前用户，则抛出异常
		if existUser != nil && existUser.UserId != userinfo.UserId {
			return 0, gerror.New("昵称已存在")
		}
	}

	if _, err := dao.UserInfo.Edit(ctx, userinfo.UserId, userinfo); err != nil {
		return 0, err
	}

	return 0, err
}

// ReBindMobileForce 强制重新绑定手机号，无需验证码及token
func (s *sUser) ReBindMobileForce(ctx context.Context, user *entity.UserBase, userIntl string, phone string) error {
	// 检查新手机号
	userBindConnect, errFindUserBindConnect := service.UserBindConnect().GetByBindId(ctx, phone, model.UserTypeEnum(user.UserType))
	if errFindUserBindConnect != nil {
		return errFindUserBindConnect
	}
	if userBindConnect != nil {
		return gerror.NewCode(code.RegisterNewPhoneHasUsed)
	}

	errTX := dao.UserBindConnect.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除旧手机绑定
		_, errUserBindConnect := dao.UserBindConnect.RemoveWhere(ctx, nil, do.UserBindConnect{UserId: user.UserId, BindType: consts.MOBILE})
		if errUserBindConnect != nil {
			return errUserBindConnect
		}

		// 绑定新手机号
		bind := do.UserBindConnect{
			BindId:     phone,
			BindType:   consts.MOBILE,
			UserId:     user.UserId,
			BindOpenid: phone,
			BindActive: true,
		}
		_, errAddUserBindConnect := service.UserBindConnect().Add(ctx, &bind)
		if errAddUserBindConnect != nil {
			return errAddUserBindConnect
		}

		_, errEditUserBase := dao.UserBase.EditWhere(ctx,
			&do.UserBaseListInput{Where: do.UserBase{UserId: user.UserId}},
			&do.UserBase{UserAccount: phone},
		)
		if errEditUserBase != nil {
			return errEditUserBase
		}

		_, errEditUserInfo := dao.UserInfo.EditWhere(ctx,
			&do.UserInfoListInput{Where: do.UserInfo{UserId: user.UserId}},
			&do.UserInfo{
				UserAccount: phone,
				UserMobile:  phone,
				UserIntl:    userIntl,
			},
		)
		if errEditUserInfo != nil {
			return errEditUserInfo
		}
		return nil
	})
	if errTX != nil {
		g.Log().Error(ctx, "ReBindMobile", errTX)
		return errTX
	}

	return nil
}

// ReBindMobile 重新绑定手机号
func (s *sUser) ReBindMobile(ctx context.Context, user *entity.UserBase, userIntl string, phone string) (*model.LoginOutput, error) {
	errBind := s.ReBindMobileForce(ctx, user, userIntl, phone)
	if errBind != nil {
		return nil, errBind
	}
	// 登录
	login, err := service.Login().Login(ctx, user)
	if err != nil {
		return nil, err
	}

	return &login, nil
}

// SaveCertificate 保存用户认证信息
func (s *sUser) SaveCertificate(ctx context.Context, userInfo *do.UserInfo) (bool, error) {
	// 获取用户信息
	info, err := dao.UserInfo.Get(ctx, userInfo.UserId)
	if err != nil {
		return false, gerror.New(g.I18n().Translate(ctx, "用户信息不存在！"))
	}

	if info == nil {
		return false, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	// 检查用户认证状态
	if info.UserIsAuthentication != consts.USER_CERTIFICATION_VERIFY {
		// 更新用户信息
		_, err = dao.UserInfo.Edit(ctx, userInfo.UserId, userInfo)
		if err != nil {
			return false, gerror.New(g.I18n().Translate(ctx, "保存用户数据失败！"))
		}
	} else {
		return false, gerror.New(g.I18n().Translate(ctx, "已提交，请勿重复提交！"))
	}

	return true, nil
}

// SoftRemove 修改用户信息
func (s *sUser) SoftRemove(ctx context.Context, userId interface{}) error {
	errTX := dao.UserBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := service.UserBase().Remove(ctx, userId); err != nil {
			return err
		}
		_, errUserBindConnect := dao.UserBindConnect.RemoveWhere(ctx, nil, &do.UserBindConnect{UserId: userId})
		if errUserBindConnect != nil {
			return errUserBindConnect
		}
		_, err := service.UserInfo().Edit(ctx, &do.UserInfo{UserId: userId, UserState: consts.UserStateAbandoned})
		if err != nil {
			return err
		}
		return nil
	})
	if errTX != nil {
		return errTX
	}
	return nil
}

// WechatBind 绑定微信
func (s *sUser) WechatBind(ctx context.Context, in *model.UserWechatBindInput) error {
	login, err := service.MiniProgram().Login(ctx, in.Code)
	if err != nil {
		return err
	}
	bindRow, err := dao.UserBindConnect.FindOne(ctx, nil, &do.UserBindConnect{
		UserType:   in.UserType,
		BindOpenid: login.OpenID,
		BindType:   consts.WEIXIN,
	})
	if err != nil {
		return err
	}

	if bindRow != nil {
		if !bindRow.BindActive || in.UserId != bindRow.UserId {
			_, err = dao.UserBindConnect.Edit(ctx, bindRow.BindId, &do.UserBindConnect{
				UserId:      in.UserId,
				BindOpenid:  login.OpenID,
				BindUnionid: login.UnionID,
				BindTime:    gtime.Now(),
				BindActive:  true,
			})
			return err
		}
		return nil
	}

	_, err = dao.UserBindConnect.Add(ctx, &do.UserBindConnect{
		BindId:      login.OpenID,
		BindType:    consts.WEIXIN,
		UserId:      in.UserId,
		BindTime:    gtime.Now(),
		BindOpenid:  login.OpenID,
		BindUnionid: login.UnionID,
		BindActive:  true,
		UserType:    in.UserType,
	})
	return err
}

// WechatUnbind 解绑微信
func (s *sUser) WechatUnbind(ctx context.Context, in *model.UserWechatUnbindInput) error {
	_, err := dao.UserBindConnect.EditWhere(ctx, nil, &do.UserBindConnect{BindActive: false},
		&do.UserBindConnect{BindActive: true, BindOpenid: in.OpenId, UserType: in.UserType})
	return err
}
