package store

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gvalid"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/logic/sys/optlog"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
	"yinglianai.com/utility/fyexcel"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreCustomer struct{}

func init() {
	service.RegisterStoreCustomer(NewStoreCustomer())
}

func NewStoreCustomer() *sStoreCustomer {
	return &sStoreCustomer{}
}

// Get 查询一条记录
func (s *sStoreCustomer) Get(ctx context.Context, id any) (out *entity.StoreCustomer, err error) {
	var entities []*entity.StoreCustomer
	entities, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		return entities[0], nil
	}

	return nil, nil
}

// Gets 读取多条兑换码
func (s *sStoreCustomer) Gets(ctx context.Context, id any) (list []*entity.StoreCustomer, err error) {
	list, err = dao.StoreCustomer.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreCustomer) Find(ctx context.Context, in *do.StoreCustomerListInput) (out []*entity.StoreCustomer, err error) {
	out, err = dao.StoreCustomer.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreCustomer) List(ctx context.Context, in *do.StoreCustomerListInput) (out *do.StoreCustomerListOutput, err error) {
	out, err = dao.StoreCustomer.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreCustomer) Add(ctx context.Context, in *do.StoreCustomer) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreCustomer.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreCustomer) Edit(ctx context.Context, in *do.StoreCustomer) (affected int64, err error) {
	_, err = dao.StoreCustomer.Edit(ctx, in.StoreId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除一条记录模式
func (s *sStoreCustomer) Remove(ctx context.Context, id any) (affected int64, err error) {
	errTX := dao.StoreCustomer.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		c, err := s.Get(ctx, id)
		if err != nil {
			return err
		}

		_, errStoreCustomerTag := dao.StoreCustomerTag.RemoveWhere(ctx, &do.StoreCustomerTagListInput{
			Where: do.StoreCustomerTag{
				BuyerStoreId: c.BuyerStoreId,
				StoreId:      c.StoreId,
			},
		})
		if errStoreCustomerTag != nil {
			return errStoreCustomerTag
		}
		_, errStoreProtocolPrice := dao.StoreProtocolPrice.RemoveWhere(ctx, &do.StoreProtocolPriceListInput{
			Where: do.StoreProtocolPrice{
				BuyerStoreId: c.BuyerStoreId,
				StoreId:      c.StoreId,
			},
		})
		if errStoreProtocolPrice != nil {
			return errStoreProtocolPrice
		}

		affected, err = dao.StoreCustomer.Remove(ctx, id)
		if err != nil {
			return err
		}
		return nil
	})

	return affected, errTX
}

// BatchRemove 删除多条记录模式
func (s *sStoreCustomer) BatchRemove(ctx context.Context, id any) (affected int64, err error) {
	errTX := dao.StoreCustomer.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// To do， 考虑删除关联记录
		affected, err = dao.StoreCustomer.Remove(ctx, id)
		if err != nil {
			return err
		}
		return nil
	})

	return affected, errTX
}

// GetBuyerStoreIdsOfSeller 获取供应商绑定的采购商店铺ID
func (s *sStoreCustomer) GetBuyerStoreIdsOfSeller(ctx context.Context, sellerStoreId uint) ([]uint, error) {
	// 检查是否已绑定
	storeCustomer, errStoreCustomer := s.Find(ctx, &do.StoreCustomerListInput{
		Where: do.StoreCustomer{
			StoreId: sellerStoreId,
		},
	})
	out := make([]uint, 0)
	if errStoreCustomer != nil {
		g.Log().Errorf(ctx, "GetSellerStoreIdsOfBuyer err:%+v", errStoreCustomer)
		return out, errStoreCustomer
	}
	for i := range storeCustomer {
		out = append(out, storeCustomer[i].BuyerStoreId)
	}
	return out, nil
}

// GetSellerStoreIdsOfBuyer 获取采购商绑定的供应商店铺ID
func (s *sStoreCustomer) GetSellerStoreIdsOfBuyer(ctx context.Context, buyerStoreId uint) ([]uint, error) {
	// 检查是否已绑定
	storeCustomer, errStoreCustomer := s.Find(ctx, &do.StoreCustomerListInput{
		Where: do.StoreCustomer{
			BuyerStoreId: buyerStoreId,
		},
	})
	out := make([]uint, 0)
	if errStoreCustomer != nil {
		g.Log().Errorf(ctx, "GetSellerStoreIdsOfBuyer err:%+v", errStoreCustomer)
		return out, errStoreCustomer
	}
	for i := range storeCustomer {
		out = append(out, storeCustomer[i].StoreId)
	}
	return out, nil
}

// GetSellerStoreIdsOfBuyerFromCtx 获取采购商绑定的供应商店铺ID，根据当前登录者
func (s *sStoreCustomer) GetSellerStoreIdsOfBuyerFromCtx(ctx context.Context) ([]uint, error) {
	if service.BizCtx().GetStoreId(ctx) > 0 {
		return s.GetSellerStoreIdsOfBuyer(ctx, service.BizCtx().GetStoreId(ctx))
	}

	g.Log().Debug(ctx, "用户未登录，不能够获取采购商绑定的供应商店铺ID")
	out := make([]uint, 0)
	share, errStoreShareCode := service.StoreShareCode().GetStoreIdFromCtx(ctx)
	if errStoreShareCode != nil {
		return out, errStoreShareCode
	}
	if share != nil {
		out = append(out, share.StoreId)
	}
	return out, nil
}

// InjectSellerStoreIdsOfBuyerFromCtx 获取采购商绑定的供应商店铺ID，根据当前登录者
func (s *sStoreCustomer) InjectSellerStoreIdsOfBuyerFromCtx(ctx context.Context, query *[]*ml.WhereExt, field string) {
	ids, errStoreShareBind := s.GetSellerStoreIdsOfBuyerFromCtx(ctx)
	if errStoreShareBind != nil {
		panic(errStoreShareBind)
	}
	if len(ids) > 0 {
		g.Log().Debugf(ctx, "InjectSellerStoreIdsOfBuyerFromCtx:%+v", ids)
		*query = append(*query, &ml.WhereExt{
			Column: field,
			Val:    ids,
			Symbol: ml.IN,
		})
	} else {
		g.Log().Debugf(ctx, "InjectSellerStoreIdsOfBuyerFromCtx:%+v", []int{-1})
		*query = append(*query, &ml.WhereExt{
			Column: field,
			Val:    []int{-1},
			Symbol: ml.EQ,
		})
	}
}

// BatchBindStore 绑定采购商到供应商店铺
func (s *sStoreCustomer) BatchBindStore(ctx context.Context, in *model.BatchBindBuyerInput) error {
	storeBase, errStoreBase := service.StoreBase().Find(ctx, &model.StoreBaseListInput{
		Where: do.StoreBase{
			StoreId: in.BuyerStoreIds,
		},
	})
	if errStoreBase != nil {
		return errStoreBase
	}
	if storeBase == nil || len(storeBase) != len(in.BuyerStoreIds) {
		return gerror.NewCode(code.CustomerAddFail, "客户不存在")
	}
	// 获取卖家在客户可见范围内的可见类型
	mpScope, errScope := service.StoreCustomerScope().GetSellerVisibleScopeTypeMp(ctx, in.StoreId, in.BuyerStoreIds)
	if errScope != nil {
		return errScope
	}
	for i := range storeBase {
		if model.StoreTypeEnum(storeBase[i].StoreType) == consts.StoreTypeSeller {
			return gerror.NewCode(code.CustomerAddFail, "所选客户类型错误")
		}
		if _, ok := mpScope[storeBase[i].StoreId]; !ok {
			return gerror.NewCode(code.CustomerAddFail, "供应商不在客户可见范围内，不能建立合作关系")
		}
	}

	// 检查是否已绑定
	storeCustomer, errStoreCustomer := service.StoreCustomer().Find(ctx, &do.StoreCustomerListInput{
		Where: do.StoreCustomer{
			StoreId:      in.StoreId,
			BuyerStoreId: in.BuyerStoreIds,
		},
	})
	if errStoreCustomer != nil {
		return errStoreCustomer
	}
	storeCustomerMp := make(map[uint]*entity.StoreCustomer, len(storeCustomer))
	if storeCustomer != nil && len(storeCustomer) > 0 {
		for _, item := range storeCustomer {
			storeCustomerMp[item.BuyerStoreId] = item
		}
	}

	for i := range storeBase {
		d := &do.StoreCustomer{
			BuyerStoreId:   storeBase[i].StoreId,
			StoreId:        in.StoreId,
			CustomerSource: in.Scene,
			SellerId:       in.SellerId,
			BuyerId:        in.BuyerId,
			SalesMandId:    in.SellerId,
			ShareCode:      in.ShareCode,
			VisibleScope:   mpScope[storeBase[i].StoreId],
		}
		if _, ok := storeCustomerMp[storeBase[i].StoreId]; ok {
			g.Log().Debugf(ctx, "店铺[%v]已绑定: %s", d.BuyerStoreId, d.StoreId)
			continue
		}
		if _, err := dao.StoreCustomer.Add(ctx, d); err != nil {
			return err
		}
	}

	return nil
}

// UnBatchBindStore 解除绑定采购商到供应商店铺
func (s *sStoreCustomer) UnBatchBindStore(ctx context.Context, in *model.BatchBindBuyerInput) error {
	errTx := dao.StoreCustomer.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		storeBase, errStoreBase := service.StoreBase().Find(ctx, &model.StoreBaseListInput{
			Where: do.StoreBase{
				StoreId: in.BuyerStoreIds,
			},
		})
		if errStoreBase != nil {
			return errStoreBase
		}
		if storeBase == nil || len(storeBase) != len(in.BuyerStoreIds) {
			return gerror.NewCode(code.CustomerAddFail, "客户不存在")
		}
		for i := range storeBase {
			if model.StoreTypeEnum(storeBase[i].StoreType) == consts.StoreTypeSeller {
				return gerror.NewCode(code.CustomerAddFail, "所选客户类型错误")
			}
		}

		// 检查已绑定的客户
		storeCustomer, errStoreCustomer := service.StoreCustomer().Find(ctx, &do.StoreCustomerListInput{
			Where: do.StoreCustomer{
				StoreId:      in.StoreId,
				BuyerStoreId: in.BuyerStoreIds,
			},
		})
		if errStoreCustomer != nil {
			return errStoreCustomer
		}

		customerId := gdb.ListItemValuesUnique(storeCustomer, "CustomerId")

		_, errRemove := service.StoreCustomer().BatchRemove(ctx, customerId)
		if errRemove != nil {
			return errRemove
		}

		infoMp, err := service.StoreInfo().GetStoreInfoVoMap(ctx, in.BuyerStoreIds)
		if err != nil {
			return err
		}
		ids := make([]uint, 0)
		for storeId, info := range infoMp {
			if info.CertifierStoreId != in.StoreId {
				continue
			}
			ids = append(ids, storeId)
		}
		if len(ids) > 0 {
			_, err = dao.StoreCustomer.EditWhere(ctx,
				&do.StoreCustomerListInput{Where: do.StoreCustomer{BuyerStoreId: in.BuyerStoreIds}},
				&do.StoreCustomer{VisibleScope: consts.VisibleScopeAll},
			)
			if err != nil {
				return err
			}

			_, err = dao.StoreInfo.EditWhere(ctx,
				&do.StoreInfoListInput{Where: do.StoreInfo{StoreId: ids}},
				&do.StoreInfo{VisibleScope: consts.VisibleScopeAll},
			)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return errTx
}

// PreViewAtTxt 预览
func (s *sStoreCustomer) PreViewAtTxt(ctx context.Context, in *model.CustomerTxtAddInput) (*model.CustomerTxtAddOutput, error) {
	rows := gstr.Split(gstr.Trim(in.Content), "\n")
	txtData := make([]*model.CustomerTxtAddVo, 0, len(rows))
	if len(rows) > 500 {
		return nil, gerror.NewCode(code.CustomerAddFail, "单次仅支持识别500个")
	}
	for i, row := range rows {
		if row == "" {
			continue
		}

		vo := &model.CustomerTxtAddVo{
			Err:   make([]string, 0),
			Row:   row,
			Index: i,
		}
		txtData = append(txtData, vo)

		cols := strings.Fields(row)
		vo.StoreName = gstr.Trim(cols[0])
		if len(cols) < 3 {
			vo.Err = append(vo.Err, "格式错误")
			continue
		}
		vo.StoreTypeName = gstr.Trim(cols[1])
		vo.Phone = gstr.Trim(cols[2])
		if len(cols) >= 4 {
			vo.CompanyContacter = gstr.Trim(cols[3])
		}
		if vo.StoreTypeName == "门店" {
			vo.StoreType = consts.StoreTypeBuyer
		} else if vo.StoreTypeName == "集团" {
			vo.StoreType = consts.StoreTypeBuyerGroup
		} else {
			vo.Err = append(vo.Err, "客户属性错误")
			continue
		}
		if err := g.Validator().Data(vo).Run(ctx); err != nil {
			vo.Err = append(vo.Err, err.(gvalid.Error).Strings()...)
			continue
		}
	}
	out := &model.CustomerTxtAddOutput{
		Data:       make([]*model.CustomerTxtAddVo, 0),
		SuccessNum: 0,
		FailNum:    0,
	}
	for _, item := range txtData {
		if len(item.Err) > 0 {
			out.FailNum++
			if in.IsOnlyErr {
				out.Data = append(out.Data, item)
			}
		} else {
			out.SuccessNum++
		}
		if !in.IsOnlyErr {
			out.Data = append(out.Data, item)
		}
	}

	return out, nil
}

// AddCustomerAtTxt 新增
func (s *sStoreCustomer) AddCustomerAtTxt(ctx context.Context, in *model.CustomerTxtAddInput) (*model.CustomerTxtAddOutput, error) {
	rows := gstr.Split(gstr.Trim(in.Content), "\n")
	txtData := make([]*model.CustomerTxtAddVo, 0, len(rows))
	if len(rows) > 500 {
		return nil, gerror.NewCode(code.CustomerAddFail, "单次仅支持识别500个")
	}
	for i, row := range rows {
		if row == "" {
			continue
		}

		vo := &model.CustomerTxtAddVo{
			Err:   make([]string, 0),
			Row:   row,
			Index: i,
		}
		txtData = append(txtData, vo)

		cols := strings.Fields(row)
		vo.StoreName = gstr.Trim(cols[0])
		if len(cols) < 3 {
			vo.Err = append(vo.Err, "格式错误")
			continue
		}
		vo.StoreTypeName = gstr.Trim(cols[1])
		vo.Phone = gstr.Trim(cols[2])
		if len(cols) >= 4 {
			vo.CompanyContacter = gstr.Trim(cols[3])
		}
		if vo.StoreTypeName == "门店" {
			vo.StoreType = consts.StoreTypeBuyer
		} else if vo.StoreTypeName == "集团" {
			vo.StoreType = consts.StoreTypeBuyerGroup
		} else {
			vo.Err = append(vo.Err, "客户属性错误")
			continue
		}
		if err := g.Validator().Data(vo).Run(ctx); err != nil {
			vo.Err = append(vo.Err, err.(gvalid.Error).Strings()...)
			continue
		}
		add := &model.CustomerAddInput{}
		if err := gconv.Scan(vo, &add); err != nil {
			vo.Err = append(vo.Err, err.Error())
			continue
		}

		add.IsCert = false
		add.StoreId = in.StoreId
		add.SellerId = in.SellerId
		if err := s.AddCustomer(ctx, add); err != nil {
			vo.Err = append(vo.Err, err.Error())
		}
	}
	out := &model.CustomerTxtAddOutput{
		Data:       make([]*model.CustomerTxtAddVo, 0),
		SuccessNum: 0,
		FailNum:    0,
	}
	for _, item := range txtData {
		if len(item.Err) > 0 {
			out.FailNum++
			if in.IsOnlyErr {
				out.Data = append(out.Data, item)
			}
		} else {
			out.SuccessNum++
		}
		if !in.IsOnlyErr {
			out.Data = append(out.Data, item)
		}
	}

	return out, nil
}

// AddCustomer 新增
func (s *sStoreCustomer) AddCustomer(ctx context.Context, in *model.CustomerAddInput) error {
	bindConnect, errUserBindConnect := service.UserBindConnect().GetByBindId(ctx, in.Phone, consts.UserTypeBuyer)

	if errUserBindConnect != nil {
		return errUserBindConnect
	}
	if bindConnect != nil {
		return gerror.NewCode(code.CustomerRepeatAdd)
	}
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjBuyerCreate)
		r := &model.StoreRegisterInput{
			RegisterInput: model.RegisterInput{
				Phone:       in.Phone,
				CountryCode: in.CountryCode,
				UserType:    consts.UserTypeBuyer,
			},
			StoreCreateInput: model.StoreCreateInput{
				StoreName:        in.StoreName,
				StoreType:        in.StoreType,
				CompanyPhone:     in.Phone,
				CompanyIntl:      in.CountryCode,
				CompanyContacter: in.CompanyContacter,
				OtherContacter:   in.OtherContacter,
				StoreNumber:      in.StoreNumber,
				StoreProvinceId:  in.StoreAddress.ProvinceId,
				StoreProvince:    in.StoreAddress.Province,
				StoreCityId:      in.StoreAddress.CityId,
				StoreCity:        in.StoreAddress.City,
				StoreCountyId:    in.StoreAddress.CountyId,
				StoreCounty:      in.StoreAddress.County,
				StoreAddress:     in.StoreAddress.Address,
				CreatorStoreId:   in.StoreId,
			},
		}
		_, storeId, err := service.Register().DoStoreRegister(ctx, r)
		if err != nil {
			return err
		}
		optLog.WithObjStoreId(storeId)
		optLog.WithObj(func() []*model.OptMsg {
			return []*model.OptMsg{
				{Field: "StoreId", From: 0, To: storeId, Opt: consts.OptAdd, Msg: "新建合作商"},
			}
		})
		if errSuccess := optLog.Success(); errSuccess != nil {
			return errSuccess
		}

		errBind := s.BatchBindStore(ctx, &model.BatchBindBuyerInput{
			StoreId:       in.StoreId,
			SellerId:      in.SellerId,
			BuyerStoreIds: []uint{storeId},
			VisibleScope:  consts.VisibleScopeAll,
			Scene:         "Create",
		})
		if errBind != nil {
			return errBind
		}
		if in.IsCert {
			a := &model.CustomerCertEditInput{
				StoreId:      in.StoreId,
				BuyerStoreId: storeId,
				SellerCustomerCert: model.SellerCustomerCert{
					LegalLicenceFrontUrl:   in.Cert.LegalLicenceFrontUrl,
					LegalLicenceBackUrl:    in.Cert.LegalLicenceBackUrl,
					CompanyLegalPerson:     in.Cert.CompanyLegalPerson,
					CompanyIdcard:          in.Cert.CompanyIdcard,
					CompanyBusinessLicense: in.Cert.CompanyBusinessLicense,
					CompanyDoorheadPhoto:   in.Cert.CompanyDoorheadPhoto,
				},
			}
			errAudit := s.DoEditCertInfo(ctx, a)
			if errAudit != nil {
				return errAudit
			}
			in.SetVisibleScope.BuyerStoreIds = []uint{storeId}
			in.SetVisibleScope.StoreId = in.StoreId
			if err := service.StoreCustomerScope().Save(ctx, in.SetVisibleScope); err != nil {
				return err
			}
		}

		if !g.IsEmpty(in.StoreAddress) && !g.IsEmpty(in.StoreAddress.CityId) &&
			!g.IsEmpty(in.StoreAddress.Address) && !g.IsEmpty(in.CompanyContacter) && !g.IsEmpty(in.Phone) {
			// 把地址，写到默认收货地址里面
			addressInput := do.StoreShippingAddress{}
			addressInput.SsType = consts.SS_TYPE_DELIVERY
			addressInput.StoreId = storeId
			addressInput.SsAddress = in.StoreAddress.Address
			addressInput.SsIsDefault = true
			addressInput.SsProvince = in.StoreAddress.Province
			addressInput.SsProvinceId = in.StoreAddress.ProvinceId
			addressInput.SsCity = in.StoreAddress.City
			addressInput.SsCityId = in.StoreAddress.CityId
			addressInput.SsCounty = in.StoreAddress.County
			addressInput.SsCountyId = in.StoreAddress.CountyId
			//addressInput.SsIntl = in.CompanyIntl
			addressInput.SsTagName = "公司" //默认公司
			addressInput.SsName = in.CompanyContacter
			addressInput.SsMobile = in.Phone
			var _, errAdd = service.StoreShippingAddress().Add(ctx, &addressInput)

			if errAdd != nil {
				return errAdd
			}
		}
		if !g.IsEmpty(in.SecondDeliveryAddress) {
			// 把其它地址，写到备选收货地址里面
			secondAddressInput := do.StoreShippingAddress{}
			secondAddressInput.SsType = consts.SS_TYPE_DELIVERY
			secondAddressInput.StoreId = storeId
			secondAddressInput.SsAddress = in.SecondDeliveryAddress.Address
			secondAddressInput.SsIsDefault = false
			secondAddressInput.SsProvince = in.SecondDeliveryAddress.Province
			secondAddressInput.SsProvinceId = in.SecondDeliveryAddress.ProvinceId
			secondAddressInput.SsCity = in.SecondDeliveryAddress.City
			secondAddressInput.SsCityId = in.SecondDeliveryAddress.CityId
			secondAddressInput.SsCounty = in.SecondDeliveryAddress.County
			secondAddressInput.SsCountyId = in.SecondDeliveryAddress.CountyId
			//secondAddressInput.SsIntl = in.CompanyIntl
			secondAddressInput.SsTagName = "公司" //默认公司
			secondAddressInput.SsName = in.CompanyContacter
			secondAddressInput.SsMobile = in.Phone
			var _, errAdd = service.StoreShippingAddress().Add(ctx, &secondAddressInput)

			if errAdd != nil {
				return errAdd
			}
		}

		// 创建额外信息的配置项
		errCredit := service.StoreConfig().CreateCreditAmount(ctx, &model.StoreConfigEditInput{
			MyStoreId:       in.StoreId,
			CustomerStoreId: storeId,
			Value:           fmt.Sprintf("%f", in.CreditAmount),
		})
		if errCredit != nil {
			return errCredit
		}
		errSettlementType := service.StoreConfig().CreateSettlementType(ctx, &model.StoreConfigEditInput{
			MyStoreId:       in.StoreId,
			CustomerStoreId: storeId,
			Value:           in.SettlementType,
		})
		if errSettlementType != nil {
			return errSettlementType
		}
		orderAudit := "0"
		if in.OrderAutoAudit == true {
			orderAudit = "1"
		}
		errOrderAudit := service.StoreConfig().CreateOrderAutoAudit(ctx, &model.StoreConfigEditInput{
			MyStoreId:       in.StoreId,
			CustomerStoreId: storeId,
			Value:           orderAudit,
		})
		if errOrderAudit != nil {
			return errOrderAudit
		}

		// 绑定标签
		if !g.IsEmpty(in.TagIds) {
			var errSrv = service.StoreTag().BindTagToCustomer(ctx, in.StoreId, in.TagIds, storeId)
			if errSrv != nil {
				return errSrv
			}
		}

		return nil
	})

	return errTx
}

// EditCustomer 编辑
func (s *sStoreCustomer) EditCustomer(ctx context.Context, in *model.CustomerEditInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjBuyerCreate)

		errEdit := service.StoreBase().Edit(ctx, &model.StoreEditInput{
			StoreId:   in.BuyerStoreId,
			StoreName: in.StoreName,
			//StoreType:        in.StoreType,
			CompanyPhone:     in.Phone,
			CompanyIntl:      in.CountryCode,
			CompanyContacter: in.CompanyContacter,
			OtherContacter:   in.OtherContacter,
			StoreNumber:      in.StoreNumber,
			StoreProvinceId:  in.StoreAddress.ProvinceId,
			StoreProvince:    in.StoreAddress.Province,
			StoreCityId:      in.StoreAddress.CityId,
			StoreCity:        in.StoreAddress.City,
			StoreCountyId:    in.StoreAddress.CountyId,
			StoreCounty:      in.StoreAddress.County,
			StoreAddress:     in.StoreAddress.Address,
		})
		if errEdit != nil {
			return errEdit
		}

		// 设置额外信息
		errCredit := service.StoreConfig().SetCreditAmount(ctx, &model.StoreConfigEditInput{
			MyStoreId:       in.StoreId,
			CustomerStoreId: in.BuyerStoreId,
			Value:           fmt.Sprintf("%f", in.CreditAmount),
		})
		if errCredit != nil {
			return errCredit
		}
		errSettlementType := service.StoreConfig().SetSettlementType(ctx, &model.StoreConfigEditInput{
			MyStoreId:       in.StoreId,
			CustomerStoreId: in.BuyerStoreId,
			Value:           in.SettlementType,
		})
		if errSettlementType != nil {
			return errSettlementType
		}
		orderAudit := "0"
		if in.OrderAutoAudit == true {
			orderAudit = "1"
		}
		errOrderAudit := service.StoreConfig().SetOrderAutoAudit(ctx, &model.StoreConfigEditInput{
			MyStoreId:       in.StoreId,
			CustomerStoreId: in.BuyerStoreId,
			Value:           orderAudit,
		})
		if errOrderAudit != nil {
			return errOrderAudit
		}

		optLog.WithObjStoreId(in.BuyerStoreId)
		optLog.WithObj(func() []*model.OptMsg {
			return []*model.OptMsg{
				{Field: "StoreId", From: 0, To: in.BuyerStoreId, Opt: consts.OptUpdate, Msg: "编辑合作商"},
			}
		})
		if errSuccess := optLog.Success(); errSuccess != nil {
			return errSuccess
		}

		// 绑定标签
		if !g.IsEmpty(in.TagIds) {
			var errSrv = service.StoreTag().BindTagToCustomer(ctx, in.StoreId, in.TagIds, in.BuyerStoreId)
			if errSrv != nil {
				return errSrv
			}
		}

		return nil
	})

	return errTx
}

// DoEditCertInfo 新增
func (s *sStoreCustomer) DoEditCertInfo(ctx context.Context, in *model.CustomerCertEditInput) error {
	info, errInfo := service.StoreInfo().Get(ctx, in.StoreId)
	if errInfo != nil {
		return errInfo
	}
	optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjBuyerCert).WithObjStoreId(in.BuyerStoreId)

	oldData, errGetCertInfo := s.GetCertInfo(ctx, in.StoreId, in.BuyerStoreId)
	if errGetCertInfo != nil {
		return errGetCertInfo
	}

	storeInfo := &do.StoreInfo{
		StoreId:                in.BuyerStoreId,
		StoreStateId:           consts.StoreStateWaitAudit,
		StoreCertId:            consts.StoreCertWaitCert,
		CompanyLegalPerson:     in.CompanyLegalPerson,
		CompanyIdcard:          in.CompanyIdcard,
		CompanyBusinessLicense: in.CompanyBusinessLicense,
		CompanyDoorheadPhoto:   in.CompanyDoorheadPhoto,
		CertifierStoreId:       in.StoreId,
	}
	if model.StoreCertEnum(info.StoreCertId) == consts.StoreCertCertPassed {
		storeInfo.StoreCertId = consts.StoreCertWaitReCert
	}

	extInfo := model.AuditBuyerStore{
		LegalName:            in.CompanyLegalPerson,
		LegalLicenceType:     "ID_CARD",
		LegalLicenceNo:       in.CompanyIdcard,
		LegalLicenceFrontUrl: in.LegalLicenceFrontUrl,
		LegalLicenceBackUrl:  in.LegalLicenceBackUrl,
	}

	storeInfo.CompanyExpInfo = gconv.String(extInfo)

	if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
		return errStoreInfo
	}
	newData, errGetCertInfo2 := s.GetCertInfo(ctx, in.StoreId, in.BuyerStoreId)
	if errGetCertInfo2 != nil {
		return errGetCertInfo2
	}
	optLog.WithObj(func() []*model.OptMsg {
		return s.HandlerCertInfoOptLog(ctx, oldData, newData)
	})
	if errSuccess := optLog.Success(); errSuccess != nil {
		return errSuccess
	}

	if info.IsEnableAudit {
		auditIn := &model.StoreAuditInput{
			StoreId:     in.BuyerStoreId,
			State:       consts.StoreStateAuditPassed,
			AuditRemark: "",
		}
		if err := service.StoreInfo().AuditState(ctx, auditIn); err != nil {
			return err
		}
	}
	return nil
}

// EditCertInfo 新增
func (s *sStoreCustomer) EditCertInfo(ctx context.Context, in *model.CustomerCertEditInput) error {
	buyerStoreIds, err := s.GetBuyerStoreIdsOfSeller(ctx, in.StoreId)
	if err != nil {
		return err
	}
	if !array.InArray(buyerStoreIds, in.BuyerStoreId) {
		return gerror.NewCode(code.CustomerNoExists)
	}

	errTX := dao.StoreInfo.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return s.DoEditCertInfo(ctx, in)
	})

	return errTX
}

// HandlerCertInfoOptLog 操作日志
func (s *sStoreCustomer) HandlerCertInfoOptLog(ctx context.Context, oldData, newData *model.CustomerCertInfo) []*model.OptMsg {
	h := make([]*model.OptMsg, 0)
	if oldData.CompanyLegalPerson != newData.CompanyLegalPerson {
		h = append(h, &model.OptMsg{
			Field: "CompanyLegalPerson",
			From:  oldData.CompanyLegalPerson,
			To:    newData.CompanyLegalPerson,
			Opt:   consts.OptUpdate,
			Msg:   "修改法人姓名",
		})
	}
	if oldData.CompanyIdcard != newData.CompanyIdcard {
		h = append(h, &model.OptMsg{
			Field: "CompanyIdcard",
			From:  oldData.CompanyIdcard,
			To:    newData.CompanyIdcard,
			Opt:   consts.OptUpdate,
			Msg:   "修改法人身份证",
		})
	}
	if oldData.CompanyBusinessLicense != newData.CompanyBusinessLicense {
		h = append(h, &model.OptMsg{
			Field: "CompanyBusinessLicense",
			From:  oldData.CompanyBusinessLicense,
			To:    newData.CompanyBusinessLicense,
			Opt:   consts.OptUpdate,
			Msg:   "修改营业执照",
		})
	}
	if oldData.CompanyDoorheadPhoto != newData.CompanyDoorheadPhoto {
		h = append(h, &model.OptMsg{
			Field: "CompanyDoorheadPhoto",
			From:  oldData.CompanyDoorheadPhoto,
			To:    newData.CompanyDoorheadPhoto,
			Opt:   consts.OptUpdate,
			Msg:   "修改门头照",
		})
	}
	return h
}

// GetCertInfo 获取认证信息
func (s *sStoreCustomer) GetCertInfo(ctx context.Context, storeId, buyerStoreId uint) (*model.CustomerCertInfo, error) {
	buyerStoreIds, err := s.GetBuyerStoreIdsOfSeller(ctx, storeId)
	if err != nil {
		return nil, err
	}
	if !array.InArray(buyerStoreIds, buyerStoreId) {
		return nil, gerror.NewCode(code.CustomerNoExists)
	}

	info, errStoreInfo := service.StoreInfo().Get(ctx, buyerStoreId)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}
	if info == nil {
		return nil, nil
	}
	out := &model.CustomerCertInfo{
		StoreInfo: *info,
		ExpInfo:   &model.AuditBuyerStore{},
	}
	if err := json.Unmarshal([]byte(info.CompanyExpInfo), &out.ExpInfo); err != nil {
		return nil, err
	}

	q := &model.OptLogListInput{
		Where: do.OptLog{
			ObjStoreId: buyerStoreId,
			OptObj: []model.OptObjEnum{
				consts.OptObjAdminAudit,
			},
		},
	}
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.OptLog.Columns().CreatedAt,
	})
	q.Size = 1
	op, errOptLog := service.OptLog().Find(ctx, q)
	if errOptLog != nil {
		return nil, errOptLog
	}
	if len(op) > 0 {
		out.LastAuditStoreType = model.StoreTypeEnum(op[0].OptStoreType)
	}
	return out, nil
}

// GetCertRecordList 获取认证记录
func (s *sStoreCustomer) GetCertRecordList(ctx context.Context, in *model.CustomerCertRecordListInput) (*model.CustomerCertRecordListOutput, error) {
	q := &model.OptLogListInput{
		BaseList: in.BaseList,
		Where: do.OptLog{
			ObjStoreId: in.BuyerStoreId,
			OptObj: []model.OptObjEnum{
				consts.OptObjBuyerCert,
				consts.OptObjBuyerCreate,
			},
		},
	}
	res, err := service.OptLog().List(ctx, q)
	if err != nil {
		return nil, err
	}
	out := &model.CustomerCertRecordListOutput{
		Items:   make([]*model.CustomerCertRecordVo, 0),
		Page:    res.Page,
		Total:   res.Total,
		Records: res.Records,
		Size:    res.Size,
	}
	if err := gconv.Scan(res.Items, &out.Items); err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}
	storeIds := make([]uint, 0)
	uerIds := make([]uint64, 0)
	logIds := make([]int64, 0)
	for _, item := range out.Items {
		storeIds = append(storeIds, item.OptStoreId)
		uerIds = append(uerIds, item.OptUserId)
		if item.AssocId > 0 {
			logIds = append(logIds, item.AssocId)
		}
	}
	storeMp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	user, errUser := service.UserInfo().Gets(ctx, uerIds)
	if errUser != nil {
		return nil, errUser
	}
	log, errLog := service.OptLog().Gets(ctx, logIds)
	if errLog != nil {
		return nil, errLog
	}
	for _, item := range out.Items {
		if err := json.Unmarshal([]byte(item.OptMsg), &item.OptMsgVo); err != nil {
			return nil, err
		}
		if _, ok := storeMp[item.OptStoreId]; ok {
			item.OptStore = storeMp[item.OptStoreId]
		}
		for _, u := range user {
			if u.UserId == uint(item.OptUserId) {
				item.OptUserAccount = u.UserAccount
				break
			}
		}
		for _, l := range log {
			if l.Id == item.AssocId {
				item.AuditOptLog = l
				if err := json.Unmarshal([]byte(item.AuditOptLog.OptMsg), &item.AuditOptMsgVo); err != nil {
					return nil, err
				}
				break
			}
		}
	}

	return out, nil
}

// GetCustomerDetail 客户详情
func (s *sStoreCustomer) GetCustomerDetail(ctx context.Context, storeId, buyerStoreId uint) (*model.SellerCustomerDetail, error) {
	out := &model.SellerCustomerDetail{
		ScopeTag:         make([]*entity.StoreTag, 0),
		VisibleScopeList: make([]*model.CustomerVisibleScopeVo, 0),
	}
	in := &model.SearchCustomerListInput{
		StoreId:      storeId,
		BuyerStoreId: buyerStoreId,
	}
	list, err := s.GetListForSeller(ctx, in)
	if err != nil {
		return nil, err
	}
	if len(list.Items) == 0 {
		return nil, nil
	}
	errScan := gconv.Scan(list.Items[0], out)
	if errScan != nil {
		return nil, errScan
	}
	// 赊账额度
	creditAmount, errCredit := service.StoreConfig().GetCreditAmount(ctx, &model.StoreConfigInput{
		MyStoreId:       in.StoreId,
		CustomerStoreId: in.BuyerStoreId,
	})
	if errCredit != nil {
		return nil, errCredit
	}
	// 结算方式
	settlementType, errSettlement := service.StoreConfig().GetSettlementType(ctx, &model.StoreConfigInput{
		MyStoreId:       in.StoreId,
		CustomerStoreId: in.BuyerStoreId,
	})
	if errSettlement != nil {
		return nil, errSettlement
	}
	// 订单自动审核的开关
	orderAutoAudit, errOrderAutoAudit := service.StoreConfig().GetOrderAutoAudit(ctx, &model.StoreConfigInput{
		MyStoreId:       in.StoreId,
		CustomerStoreId: in.BuyerStoreId,
	})
	if errOrderAutoAudit != nil {
		return nil, errOrderAutoAudit
	}
	out.CreditAmount = creditAmount
	out.SettlementType = settlementType
	out.OrderAutoAudit = orderAutoAudit

	// 业务员
	out.SalesmanName = list.Items[0].SalesmanName
	// 客户来源（注册来源）
	out.RegisterSource = list.Items[0].RegisterSource

	// 其它收货地址
	addressList, errList := service.StoreShippingAddress().GetList(ctx, &model.StoreAddressListInput{
		StoreId:     buyerStoreId,
		SsIsDefault: false,
	})
	if errList != nil {
		return nil, errList
	}

	if len(addressList.Items) > 0 {
		out.SecondDeliveryAddress.ProvinceId = int64(addressList.Items[0].SsProvinceId)
		out.SecondDeliveryAddress.Province = addressList.Items[0].SsProvince
		out.SecondDeliveryAddress.CityId = int64(addressList.Items[0].SsCityId)
		out.SecondDeliveryAddress.City = addressList.Items[0].SsCity
		out.SecondDeliveryAddress.CountyId = int64(addressList.Items[0].SsCountyId)
		out.SecondDeliveryAddress.County = addressList.Items[0].SsCounty
		out.SecondDeliveryAddress.Address = addressList.Items[0].SsAddress
	}

	mpCustomerScope, errCustomerScope := service.StoreCustomerScope().GetCustomerVisibleScopeMp(ctx, out.StoreId, []uint{out.BuyerStoreId})
	if errCustomerScope != nil {
		return nil, errCustomerScope
	}
	if v, ok := mpCustomerScope[out.BuyerStoreId]; ok {
		out.VisibleScopeList = v
	}

	return out, nil
}

func (s *sStoreCustomer) buildCustomerListQuery(ctx context.Context, in *model.SearchCustomerListInput) (*do.StoreCustomerListInput, error) {
	query := &do.StoreCustomerListInput{
		BaseList: in.BaseList,
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	if !g.IsEmpty(in.StoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.BuyerStoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().BuyerStoreId,
			Val:    in.BuyerStoreId,
			Symbol: ml.IN,
		})
	}
	// 客户来源
	if !g.IsEmpty(in.CustomerFromType) || in.CustomerFromType != "" {
		subQuery := dao.StoreInfo.Ctx(ctx).
			Fields(
				dao.StoreInfo.Columns().StoreId,
			)
		if in.CustomerFromType == "register_by_me" {
			subQuery = subQuery.
				Where(dao.StoreInfo.Columns().CreatorStoreId, in.StoreId)
		} else if in.CustomerFromType == "self_register" {
			subQuery = subQuery.
				Where("creator_store_id = store_id or creator_store_id = 0")
			//Where("creator_store_id = store_id") creator_store_id为0的，暂定归类到自主注册的
		} else {
			//others_store_register
			subQuery = subQuery.
				WhereNotIn(dao.StoreInfo.Columns().CreatorStoreId, in.StoreId).
				Where("creator_store_id != 0").
				Where("creator_store_id != store_id")
		}
		buyerStore := make([]*model.StoreBaseVo, 0)

		if err := subQuery.Scan(&buyerStore); err != nil {
			return nil, err
		}
		buyerStoreIds := gdb.ListItemValuesUnique(buyerStore, "StoreId")

		if len(buyerStore) > 0 {
			query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
				Column: "sc." + dao.StoreCustomer.Columns().BuyerStoreId,
				Val:    buyerStoreIds,
				Symbol: ml.IN,
			})
		} else {
			query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
				Column: "sc." + dao.StoreCustomer.Columns().BuyerStoreId,
				Val:    -1,
				Symbol: ml.IN,
			})
		}
	}
	// 业务员
	if !g.IsEmpty(in.SalesmanIds) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().SalesManId,
			Val:    in.SalesmanIds,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.BuyerStoreCert) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "si." + dao.StoreInfo.Columns().StoreCertId,
			Val:    in.BuyerStoreCert,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.StoreType) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    in.StoreType,
			Symbol: ml.IN,
		})
	}
	// 客户标签
	if !g.IsEmpty(in.TagIds) {
		tagList, errTag := dao.StoreCustomerTag.Find(ctx, &do.StoreCustomerTagListInput{
			Where: do.StoreCustomerTag{
				TagId:   in.TagIds,
				StoreId: in.StoreId,
			},
		})
		if errTag != nil {
			return nil, errTag
		}
		buyerStoreIds := gdb.ListItemValuesUnique(tagList, "BuyerStoreId")
		if buyerStoreIds == nil || len(buyerStoreIds) == 0 {
			buyerStoreIds = append(buyerStoreIds, -1)
		}
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().BuyerStoreId,
			Val:    buyerStoreIds,
			Symbol: ml.IN,
		})
	}
	if in.Search != "" {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder()
				m = m.WhereOr(
					q.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("si."+dao.StoreInfo.Columns().StoreNumber, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyLegalPerson, "%"+in.Search+"%"),
				)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	return query, nil
}

// listLeftJoinStoreBase 分页读取
func (s *sStoreCustomer) listLeftJoinStoreBase(ctx context.Context, in *do.StoreCustomerListInput, p *model.SearchCustomerListInput) (out *do.StoreCustomerListOutput, err error) {
	m := dao.StoreCustomer.Ctx(ctx).As("sc")
	if !g.IsEmpty(p.Search) || !g.IsEmpty(p.StoreType) {
		m = m.InnerJoin(dao.StoreBase.Table(), "sb", "sb.store_id = sc.buyer_store_id")
	}
	if !g.IsEmpty(p.Search) || !g.IsEmpty(p.BuyerStoreCert) {
		m = m.InnerJoin(dao.StoreInfo.Table(), "si", "si.store_id = sc.buyer_store_id")
	}
	if !service.BizCtx().HasAllResource(ctx) {
		m = m.InnerJoin(dao.StoreEmployeeScope.Table(), "es", "es.scope_val = sc.buyer_store_id").
			Where("es."+dao.StoreEmployeeScope.Columns().UserId, service.BizCtx().GetUserId(ctx)).
			Where("es."+dao.StoreEmployeeScope.Columns().StoreId, service.BizCtx().GetStoreId(ctx))
	}

	m = m.Where(in.Where).OmitNil()
	m = ml.BuildWhere(m, in.WhereLike, in.WhereExt)

	out = &do.StoreCustomerListOutput{
		Items: make([]*entity.StoreCustomer, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := m.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	m = ml.BuildOrder(m, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			m = ml.BuildOrder(m, it.Sidx, it.Sort)
		}
	}

	// 分页
	m = m.Page(in.Page, in.Size).Fields("sc.*")

	// 对象转换
	if err := m.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// GetAllSimpleCustomerForSeller 读取全部客户
func (s *sStoreCustomer) GetAllSimpleCustomerForSeller(ctx context.Context, in *model.SimpleCustomerInput) ([]*model.SimpleCustomer, error) {
	res := make([]*model.SimpleCustomer, 0)

	m := dao.StoreCustomer.Ctx(ctx).As("sc").
		InnerJoin(dao.StoreBase.Table(), "sb", "sb.store_id = sc.buyer_store_id").
		InnerJoin(dao.StoreInfo.Table(), "si", "si.store_id = sc.buyer_store_id").
		Where("sc."+dao.StoreCustomer.Columns().StoreId, in.StoreId).
		OrderDesc("sc."+dao.StoreCustomer.Columns().CreatedAt).
		Fields(
			"sb."+dao.StoreBase.Columns().StoreId,
			"sb."+dao.StoreBase.Columns().StoreName,
			"sb."+dao.StoreBase.Columns().StoreLogo,
			"sb."+dao.StoreBase.Columns().StoreType,
			"si."+dao.StoreInfo.Columns().CompanyPhone,
			"si."+dao.StoreInfo.Columns().CompanyContacter,
			"si."+dao.StoreInfo.Columns().CompanyIntl,
		)

	if in.Search != "" {
		m = m.Where(
			g.Model().Builder().
				WhereOrLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.Search+"%"),
		)
	}
	err := m.Scan(&res)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// GetListForSeller 分页读取
func (s *sStoreCustomer) GetListForSeller(ctx context.Context, in *model.SearchCustomerListInput) (*model.SearchCustomerListOutput, error) {
	query, errQuery := s.buildCustomerListQuery(ctx, in)
	if errQuery != nil {
		return nil, errQuery
	}

	res, err := s.listLeftJoinStoreBase(ctx, query, in)
	if err != nil {
		return nil, err
	}

	out := &model.SearchCustomerListOutput{
		Items:   make([]*model.SearchCustomerVo, 0),
		Page:    res.Page,
		Total:   res.Total,
		Records: res.Records,
		Size:    res.Size,
	}
	if len(res.Items) == 0 {
		return out, nil
	}
	buyerStoreIds := make([]uint, 0)
	for i := range res.Items {
		vo := model.SearchCustomerVo{
			StoreCustomer:     *res.Items[i],
			VisibleScopeList:  make([]*model.CustomerVisibleScopeVo, 0),
			BelongToEmployees: make([]*model.BelongToEmployee, 0),
		}
		out.Items = append(out.Items, &vo)
		buyerStoreIds = append(buyerStoreIds, vo.BuyerStoreId)
	}
	mp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, buyerStoreIds)
	if errStoreBase != nil {
		return nil, errStoreBase
	}

	mpStoreInfo, errStoreInfo := service.StoreInfo().GetStoreInfoVoMap(ctx, buyerStoreIds)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}

	tagMp, errMp := service.StoreTag().GetCustomerTagMap(ctx, in.StoreId, buyerStoreIds)
	if errMp != nil {
		return nil, errMp
	}

	salesmanIds := make([]uint, 0)
	for i := range out.Items {
		out.Items[i].ScopeTag = make([]*entity.StoreTag, 0)
		if _, ok := mp[out.Items[i].BuyerStoreId]; ok {
			out.Items[i].BuyerStore = mp[out.Items[i].BuyerStoreId]
		}
		if _, ok := mpStoreInfo[out.Items[i].BuyerStoreId]; ok {
			out.Items[i].BuyerStoreInfo = mpStoreInfo[out.Items[i].BuyerStoreId]
		}
		if _, ok := tagMp[out.Items[i].BuyerStoreId]; ok {
			out.Items[i].ScopeTag = tagMp[out.Items[i].BuyerStoreId]
		}
		salesmanIds = append(salesmanIds, out.Items[i].StoreCustomer.SalesManId)
	}

	mpUserInfo, errUserInfo := service.UserInfo().GetUserInfoMap(ctx, salesmanIds)
	if errUserInfo != nil {
		return nil, errUserInfo
	}

	for i := range out.Items {
		// 注册来源，转换
		if out.Items[i].BuyerStoreInfo.CreatorStoreId == uint(out.Items[i].BuyerStoreInfo.StoreId) {
			out.Items[i].RegisterSource = "自主注册"
		} else if out.Items[i].BuyerStoreInfo.CreatorStoreId == in.StoreId {
			out.Items[i].RegisterSource = "本店代注册"
		} else if out.Items[i].BuyerStoreInfo.CreatorStoreId == 0 {
			out.Items[i].RegisterSource = "自主注册"
		} else {
			out.Items[i].RegisterSource = "其它店铺代注册"
		}
		// 业务员
		if _, ok := mpUserInfo[out.Items[i].SalesManId]; ok {
			out.Items[i].SalesmanName = mpUserInfo[out.Items[i].SalesManId].UserNickname
		}
	}
	if in.IsShowVisibleScope {
		mpCustomerScope, errCustomerScope := service.StoreCustomerScope().GetCustomerVisibleScopeMp(ctx, in.StoreId, buyerStoreIds)
		if errCustomerScope != nil {
			return nil, errCustomerScope
		}
		for i := range out.Items {
			if _, ok := mpCustomerScope[out.Items[i].BuyerStoreId]; ok {
				out.Items[i].VisibleScopeList = mpCustomerScope[out.Items[i].BuyerStoreId]
			}
		}
	}
	if err := s.injectBelongToEmployees(ctx, in, out); err != nil {
		return nil, err
	}

	return out, nil
}
func (s *sStoreCustomer) injectBelongToEmployees(ctx context.Context, in *model.SearchCustomerListInput, out *model.SearchCustomerListOutput) error {
	cids := gdb.ListItemValuesUnique(out.Items, "BuyerStoreId")

	m := dao.StoreEmployeeScope.Ctx(ctx).As("es").Where("es."+dao.StoreEmployeeScope.Columns().ScopeVal, cids)
	if !g.IsEmpty(in.StoreId) {
		m = m.Where("es."+dao.StoreEmployeeScope.Columns().StoreId, in.StoreId)
	}
	err := m.InnerJoin(dao.UserInfo.Table(), "ui", "ui."+dao.UserInfo.Columns().UserId+"=es."+dao.StoreEmployeeScope.Columns().UserId).
		Fields("ui.*,es.scope_val as buyer_store_id").
		ScanList(&out.Items, "BelongToEmployees", "BuyerStoreId:BuyerStoreId")

	if err != nil {
		return err
	}
	return nil
}

// ExportListForSeller 分页读取
func (s *sStoreCustomer) ExportListForSeller(ctx context.Context, in *model.SearchCustomerListInput) error {
	sheetName := "Sheet1"
	customerListTable := fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{Header: "客户名称", ColWidth: 25},
			{Header: "客户编码", ColWidth: 25},
			{Header: "联系人", ColWidth: 25},
			{Header: "联系电话", ColWidth: 25},
			{Header: "客户标签", ColWidth: 30},
			{Header: "认证状态", ColWidth: 20},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
		IsExport:     true,
	}
	export := fyexcel.NewTableExport(customerListTable)
	in.Page = 1
	in.Size = 10000
	list, errList := service.StoreCustomer().GetListForSeller(ctx, in)
	if errList != nil {
		return errList
	}
	storeCertMsg := map[model.StoreCertEnum]string{
		consts.StoreCertNoCert:     "未认证",
		consts.StoreCertWaitCert:   "认证中", //初次认证中
		consts.StoreCertWaitReCert: "认证中", //重新认证中
		consts.StoreCertCertPassed: "已认证", //已认证
	}
	if len(list.Items) > 0 {
		rows := make([][]interface{}, 0, len(list.Items))
		for _, v := range list.Items {
			tags := make([]string, 0)
			if len(v.ScopeTag) > 0 {
				for i := range v.ScopeTag {
					tags = append(tags, v.ScopeTag[i].TagName)
				}
			}
			certMsg := "未认证"
			if msg, ok := storeCertMsg[model.StoreCertEnum(v.BuyerStoreInfo.StoreCertId)]; ok {
				certMsg = msg
			}
			rows = append(rows, []interface{}{
				v.BuyerStore.StoreName,
				v.BuyerStoreInfo.StoreNumber,
				v.BuyerStoreInfo.CompanyContacter,
				v.BuyerStoreInfo.CompanyPhone,
				gstr.Join(tags, "，"),
				certMsg,
			})
		}
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "customer_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// DownloadTpl 下载模板
func (s *sStoreCustomer) DownloadTpl(ctx context.Context) error {
	return NewSellerCustomerImportLogic().DownloadTpl(ctx)
}

// ImportCustomer 导入客户信息
func (s *sStoreCustomer) ImportCustomer(ctx context.Context) (*model.SellerImportOutput, error) {
	return NewSellerCustomerImportLogic().Import(ctx)
}

// ExportCertTpl 下载认证模板
func (s *sStoreCustomer) ExportCertTpl(ctx context.Context, in *model.SearchCustomerListInput) error {
	return NewCustomerCertImportLogic().DownloadTpl(ctx, in)
}

// ImportCustomerCert 导入认证信息
func (s *sStoreCustomer) ImportCustomerCert(ctx context.Context) (*model.SellerImportOutput, error) {
	return NewCustomerCertImportLogic().Import(ctx)
}

func (s *sStoreCustomer) buildCustomerListQueryForBuyer(ctx context.Context, in *model.BuyerCustomerListInput) (*do.StoreCustomerListInput, error) {
	query := &do.StoreCustomerListInput{
		BaseList: in.BaseList,
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	//if !g.IsEmpty(in.SellerStoreId) {
	//	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
	//		Column: "sc." + dao.StoreCustomer.Columns().StoreId,
	//		Val:    in.SellerStoreId,
	//		Symbol: ml.IN,
	//	})
	//}
	if !g.IsEmpty(in.BuyerStoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().BuyerStoreId,
			Val:    in.BuyerStoreId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.BuyerStoreCert) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "si." + dao.StoreInfo.Columns().StoreCertId,
			Val:    in.BuyerStoreCert,
			Symbol: ml.IN,
		})
	}
	if in.Search != "" {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder()
				m = m.WhereOr(
					q.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%"),
				)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	return query, nil

}

// GetListForBuyer 分页读取
func (s *sStoreCustomer) GetListForBuyer(ctx context.Context, in *model.BuyerCustomerListInput) (*model.BuyerCustomerListOutput, error) {
	query, errQuery := s.buildCustomerListQueryForBuyer(ctx, in)
	if errQuery != nil {
		return nil, errQuery
	}

	res, err := s.listLeftJoinStoreBaseForBuyer(ctx, query, in)
	if err != nil {
		return nil, err
	}

	out := &model.BuyerCustomerListOutput{
		Items:   make([]*model.BuyerCustomerVo, 0),
		Page:    res.Page,
		Total:   res.Total,
		Records: res.Records,
		Size:    res.Size,
	}
	if len(res.Items) == 0 {
		return out, nil
	}
	sellerStoreIds := make([]uint, 0)
	for i := range res.Items {
		vo := model.BuyerCustomerVo{
			StoreCustomer: *res.Items[i],
		}
		out.Items = append(out.Items, &vo)
		sellerStoreIds = append(sellerStoreIds, vo.StoreId)
	}
	mp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, sellerStoreIds)
	if errStoreBase != nil {
		return nil, errStoreBase
	}

	mpStoreInfo, errStoreInfo := service.StoreInfo().GetStoreInfoVoMap(ctx, sellerStoreIds)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}

	for i := range out.Items {
		if _, ok := mp[out.Items[i].StoreId]; ok {
			out.Items[i].SellerStore = mp[out.Items[i].StoreId]
		}
		if _, ok := mpStoreInfo[out.Items[i].StoreId]; ok {
			out.Items[i].SellerStoreInfo = mpStoreInfo[out.Items[i].StoreId]
		}
	}
	return out, nil
}

// listLeftJoinStoreBaseForBuyer 分页读取
func (s *sStoreCustomer) listLeftJoinStoreBaseForBuyer(ctx context.Context, in *do.StoreCustomerListInput, p *model.BuyerCustomerListInput) (out *do.StoreCustomerListOutput, err error) {
	query := dao.StoreCustomer.Ctx(ctx).As("sc")
	if !g.IsEmpty(p.Search) {
		query = query.InnerJoin(dao.StoreBase.Table(), "sb", "sb.store_id = sc.store_id")
	}
	if !g.IsEmpty(p.Search) || !g.IsEmpty(p.BuyerStoreCert) {
		query = query.InnerJoin(dao.StoreInfo.Table(), "si", "si.store_id = sc.store_id")
	}

	query = query.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.StoreCustomerListOutput{
		Items: make([]*entity.StoreCustomer, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 分页
	query = query.Page(in.Page, in.Size).Fields("sc.*")

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}
