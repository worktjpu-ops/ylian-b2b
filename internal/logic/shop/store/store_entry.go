package store

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/logic/sys/optlog"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sStoreEntry struct{}

func init() {
	service.RegisterStoreEntry(NewStoreEntry())
}

func NewStoreEntry() *sStoreEntry {
	return &sStoreEntry{}
}

// SaveEntryCache 供应商入驻缓存
func (s *sStoreEntry) SaveEntryCache(ctx context.Context, userId uint, in *model.SellerStoreEntryInput) error {
	b, errMarshal := json.Marshal(in)
	if errMarshal != nil {
		return errMarshal
	}

	return service.StoreCache().Save(ctx, &do.StoreCache{
		Key:   fmt.Sprintf("%d:CacheEntry", userId),
		Cache: string(b),
	})
}

// GetEntryCache 供应商入驻缓存
func (s *sStoreEntry) GetEntryCache(ctx context.Context, userId uint) (*model.SellerStoreEntryInput, error) {
	out := &model.SellerStoreEntryInput{}
	res, err := service.StoreCache().Get(ctx, fmt.Sprintf("%d:CacheEntry", userId))
	if err != nil {
		return nil, err
	}
	if res == nil || res.Cache == "" {
		return out, nil
	}

	if err := json.Unmarshal([]byte(res.Cache), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SellerAddEntry 供应商首次入驻
func (s *sStoreEntry) SellerAddEntry(ctx context.Context, in *model.SellerStoreEntryInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.UserId == 0 {
			return gerror.NewCode(code.StoreEntryFail, "用户编号不能为空")
		}
		num, errUserRoleCompany := dao.UserRoleCompany.Count(ctx, &do.UserRoleCompanyListInput{
			Where: do.UserRoleCompany{
				UserId: in.UserId,
			},
		})
		if errUserRoleCompany != nil {
			return errUserRoleCompany
		}
		if num > 0 {
			return gerror.NewCode(code.StoreEntryFail, "用户已入驻")
		}
		// 新增店铺
		in.StoreCreateInput.StoreType = consts.StoreTypeSeller
		in.StoreCreateInput.OwnerUserId = in.UserId
		storeId, errDoCreate := service.StoreBase().DoCreate(ctx, &in.StoreCreateInput)
		if errDoCreate != nil {
			return errDoCreate
		}
		in.StoreId = storeId
		info, errUserInfo := service.UserInfo().Get(ctx, in.UserId)
		if errUserInfo != nil {
			return errUserInfo
		}
		// 新增店铺员工
		employeeIn := &model.EmployeeAddInput{
			UserId:      in.UserId,
			UserType:    consts.UserTypeSeller,
			UserName:    info.UserAccount,
			Phone:       info.UserMobile,
			StoreId:     storeId,
			CountryCode: info.UserIntl,
			EmployeeNo:  "",
		}
		if err := service.Register().DoBindUserToStore(ctx, employeeIn, &in.StoreCreateInput); err != nil {
			return err
		}
		// 更新入驻信息
		storeInfo := &do.StoreInfo{
			StoreId:        storeId,
			StoreStateId:   consts.StoreStateWaitAudit,
			StoreCertId:    consts.StoreCertWaitCert,
			CreatorStoreId: storeId,
		}

		if errStoreInfo := s.editStoreInfo(ctx, storeInfo, in); errStoreInfo != nil {
			return errStoreInfo
		}
		if errStoreInfo := s.dealCollaboration(ctx, in); errStoreInfo != nil {
			return errStoreInfo
		}

		if err := service.UserDeliveryAddress().MoveAddressToStore(ctx, in.Collaboration.ShippingAddressIdList, in.UserId, storeId); err != nil {
			return err
		}
		optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjSellerAddEntry)
		optLog.WithObjStoreId(storeId)
		optLog.WithObj(func() []*model.OptMsg {
			return []*model.OptMsg{
				{Field: "StoreId", From: 0, To: storeId, Opt: consts.OptAdd, Msg: "新建入驻"},
			}
		})
		if errSuccess := optLog.Success(); errSuccess != nil {
			return errSuccess
		}
		return nil
	})
	return errTx
}

// SellerEditEntry 供应商重新入驻
func (s *sStoreEntry) SellerEditEntry(ctx context.Context, in *model.SellerStoreEntryInput) (err error) {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.StoreId == 0 {
			return gerror.NewCode(code.StoreEntryFail, "店铺编号不能为空")
		}
		// 缓存旧的入驻信息
		info, err1 := service.StoreInfo().Get(ctx, in.StoreId)
		if err1 != nil {
			return err1
		}
		if model.StoreCertEnum(info.StoreCertId) != consts.StoreCertNoCert && model.StoreCertEnum(info.StoreCertId) != consts.StoreCertCertPassed {
			return gerror.NewCode(code.StoreEntryFail, "入驻审核中，不能重新入驻")
		}
		old, errGetMySellerEntry := s.GetMySellerEntry(ctx, in.StoreId)
		if errGetMySellerEntry != nil {
			return errGetMySellerEntry
		}
		b, errMarshal := json.Marshal(old.SellerStoreEntryInput)
		if errMarshal != nil {
			return errMarshal
		}
		cache := &do.StoreCache{
			Key:   fmt.Sprintf("%d:ReEntry", in.StoreId),
			Cache: string(b),
		}
		if err := service.StoreCache().Save(ctx, cache); err != nil {
			return err
		}
		// 更新入驻信息
		storeInfo := &do.StoreInfo{
			StoreId:      in.StoreId,
			StoreStateId: consts.StoreStateWaitAudit,
			StoreCertId:  consts.StoreCertWaitReCert,
		}
		if model.StoreCertEnum(info.StoreCertId) == consts.StoreCertNoCert {
			storeInfo.StoreCertId = consts.StoreCertWaitCert
		}

		if errStoreInfo := s.editStoreInfo(ctx, storeInfo, in); errStoreInfo != nil {
			return errStoreInfo
		}
		if errStoreInfo := s.editStoreBase(ctx, in); errStoreInfo != nil {
			return errStoreInfo
		}
		if errStoreInfo := s.dealCollaboration(ctx, in); errStoreInfo != nil {
			return errStoreInfo
		}

		optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjSellerAddEntry)
		optLog.WithObjStoreId(in.StoreId)
		optLog.WithObj(func() []*model.OptMsg {
			return s.handlerEditEntryOptLog(ctx, &old.SellerStoreEntryInput, in)
		})
		if errSuccess := optLog.Success(); errSuccess != nil {
			return errSuccess
		}
		return nil
	})
	return errTx
}

// editStoreBase 编辑店铺信息
func (s *sStoreEntry) editStoreBase(ctx context.Context, in *model.SellerStoreEntryInput) error {
	store := &do.StoreBase{
		StoreName: in.StoreName,
		StoreLogo: in.StoreLogo,
	}

	if _, err := dao.StoreBase.Edit(ctx, in.StoreId, store); err != nil {
		return err
	}

	return nil
}

// editStoreInfo 编辑店铺信息
func (s *sStoreEntry) editStoreInfo(ctx context.Context, storeInfo *do.StoreInfo, in *model.SellerStoreEntryInput) error {
	if errScan := gconv.Scan(in, &storeInfo); errScan != nil {
		return errScan
	}
	in.AuditEnterprise.ShortName = in.AuditEnterprise.SignName
	in.AuditEnterprise.ContactName = in.AuditEnterprise.LegalName
	in.AuditEnterprise.ContactLicenceNo = in.AuditEnterprise.LegalLicenceNo

	storeInfo.CompanyExpInfo = gconv.String(in.AuditEnterprise)
	storeInfo.CompanyLegalPerson = in.AuditEnterprise.LegalName
	storeInfo.CompanyIdcard = in.AuditEnterprise.LegalLicenceNo
	storeInfo.CompanyBusinessLicense = in.AuditEnterprise.OpenAccountLicenceUrl

	if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
		return errStoreInfo
	}

	return nil
}

// dealCollaboration 处理合作信息
func (s *sStoreEntry) dealCollaboration(ctx context.Context, in *model.SellerStoreEntryInput) error {
	if len(in.Collaboration.CityIdList) > 0 {
		for i := range in.Collaboration.CityIdList {
			in.Collaboration.CityIdList[i].CoId = 0
			in.Collaboration.CityIdList[i].StoreId = in.StoreId
		}
		if err := service.StoreCoCity().Save(ctx, in.Collaboration.CityIdList); err != nil {
			return err
		}
	}
	busCategory := make([]*entity.StoreBusCategory, 0)
	if len(in.Collaboration.CategoryIdList) > 0 {
		for _, v := range in.Collaboration.CategoryIdList {
			busCategory = append(busCategory, &entity.StoreBusCategory{
				CoId:       0,
				StoreId:    in.StoreId,
				CategoryId: v,
			})
		}
		if err := service.StoreBusCategory().Save(ctx, busCategory); err != nil {
			return err
		}
	}

	return nil
}

func (s *sStoreEntry) cmpField(a, b interface{}, fields map[string]string, optMsg *[]*model.OptMsg) {
	// 获取两个对象的反射值
	at := reflect.TypeOf(a)
	bt := reflect.TypeOf(b)
	for i := 0; i < at.NumField(); i++ {
		fieldJson := at.Field(i).Tag.Get("json")
		if at.Field(i).Type.Kind() == reflect.Slice || bt.Field(i).Type.Kind() == reflect.Slice ||
			at.Field(i).Type.Kind() == reflect.Map || bt.Field(i).Type.Kind() == reflect.Map ||
			at.Field(i).Type.Kind() == reflect.Pointer || bt.Field(i).Type.Kind() == reflect.Pointer {
			continue
		}
		if at.Field(i).Type.Kind() == reflect.Struct && bt.Field(i).Type.Kind() == reflect.Struct {
			s.cmpField(reflect.ValueOf(a).Field(i).Interface(), reflect.ValueOf(b).Field(i).Interface(), fields, optMsg)
		} else {
			if v, ok := fields[fieldJson]; ok {
				if reflect.ValueOf(a).Field(i).Interface() == reflect.ValueOf(b).Field(i).Interface() {
					continue
				}

				*optMsg = append(*optMsg, &model.OptMsg{
					Field: fieldJson,
					From:  reflect.ValueOf(a).Field(i).Interface(),
					To:    reflect.ValueOf(b).Field(i).Interface(),
					Opt:   consts.OptUpdate,
					Msg:   "修改" + v,
				})
			}
		}
	}
}

// handlerEditEntryOptLog 操作日志
func (s *sStoreEntry) handlerEditEntryOptLog(ctx context.Context, oldVal, newVal *model.SellerStoreEntryInput) []*model.OptMsg {
	h := make([]*model.OptMsg, 0)

	fields := map[string]string{
		"company_phone":     "业务负责人姓名",
		"company_contacter": "联系电话",
		"wx_chat":           "联系微信号",

		"store_name":      "店铺名称",
		"store_logo":      "店铺Logo/门头照",
		"store_county_id": "公司区域",
		"store_address":   "所在地址",

		"legal_licence_type":      "证件类型",
		"legal_licence_front_url": "法人身份证人像面照片",
		"legal_licence_back_url":  "法人身份证非人像面照片",
		"legal_name":              "法人姓名",
		"legal_licence_no":        "法人证件号码",
		"contact_mobile":          "法人联系电话",
		"sign_type":               "公司类型",
		"tax_type":                "纳税类别",
		"licence_url":             "营业执照",
		"licence_no":              "统一社会信用码",
		"sign_name":               "企业名称",

		"bank_account_type":        "账户类型",
		"bank_account_name":        "账户名称",
		"bank_card_no":             "账户号码",
		"bank_code":                "开户银行",
		"bank_branch_code":         "支行名称",
		"open_account_licence_url": "开户许可照",
		"invoice_type":             "发票类型",
		"contact_email":            "联系人邮箱",
	}
	s.cmpField(*oldVal, *newVal, fields, &h)
	return h
}

// DoSellerReEntryAuditPassed 供应商重新入驻通过，清理
func (s *sStoreEntry) DoSellerReEntryAuditPassed(ctx context.Context, storeId uint) error {
	return service.StoreCache().Remove(ctx, fmt.Sprintf("%d:ReEntry", storeId))
}

// DoSellerReEntryAuditFailed 供应商重新入驻不通过，回滚
func (s *sStoreEntry) DoSellerReEntryAuditFailed(ctx context.Context, storeId uint) error {
	cache, errCache := service.StoreCache().Get(ctx, fmt.Sprintf("%d:ReEntry", storeId))
	if errCache != nil {
		return errCache
	}
	if cache == nil {
		return gerror.NewCode(code.StoreAuditFail, "没有找到回滚信息")
	}
	in := &model.SellerStoreEntryInput{}

	if err := json.Unmarshal([]byte(cache.Cache), &in); err != nil {
		return err
	}
	// 回滚入驻信息
	storeInfo := &do.StoreInfo{
		StoreId:     in.StoreId,
		StoreCertId: consts.StoreCertCertPassed,
	}

	if errStoreInfo := s.editStoreInfo(ctx, storeInfo, in); errStoreInfo != nil {
		return errStoreInfo
	}
	if errStoreInfo := s.dealCollaboration(ctx, in); errStoreInfo != nil {
		return errStoreInfo
	}

	return nil
}

// GetMySellerEntry 获取供应商入驻信息
func (s *sStoreEntry) GetMySellerEntry(ctx context.Context, storeId uint) (*model.SellerStoreEntryOutput, error) {
	// 缓存旧的入驻信息
	info, err1 := service.StoreInfo().Get(ctx, storeId)
	if err1 != nil {
		return nil, err1
	}
	base, err2 := service.StoreBase().Get(ctx, storeId)
	if err2 != nil {
		return nil, err2
	}
	out := &model.SellerStoreEntryOutput{}
	if errScan := gconv.Scan(base, &out); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(info, &out); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(info.CompanyExpInfo, &out.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	out.Collaboration = model.Collaboration{
		CityIdList:            make([]*entity.StoreCoCity, 0),
		CategoryIdList:        make([]int64, 0),
		ShippingAddressIdList: make([]int64, 0),
	}
	coCity, errStoreCoCity := service.StoreCoCity().Find(ctx, &do.StoreCoCityListInput{
		Where: do.StoreCoCity{
			StoreId: storeId,
		},
	})
	if errStoreCoCity != nil {
		return nil, errStoreCoCity
	}
	if len(coCity) > 0 {
		out.Collaboration.CityIdList = coCity
	}

	busCategory, errStoreBusCategory := service.StoreBusCategory().Find(ctx, &do.StoreBusCategoryListInput{
		Where: do.StoreBusCategory{
			StoreId: storeId,
		},
	})
	if errStoreBusCategory != nil {
		return nil, errStoreBusCategory
	}
	if len(busCategory) > 0 {
		for _, v := range busCategory {
			out.Collaboration.CategoryIdList = append(out.Collaboration.CategoryIdList, v.CategoryId)
		}
	}

	shippingAddress, errStoreShippingAddress := service.StoreShippingAddress().Find(ctx, &do.StoreShippingAddressListInput{
		Where: do.StoreShippingAddress{
			StoreId: storeId,
		},
	})
	if errStoreShippingAddress != nil {
		return nil, errStoreShippingAddress
	}
	if len(shippingAddress) > 0 {
		for _, v := range shippingAddress {
			out.Collaboration.ShippingAddressIdList = append(out.Collaboration.ShippingAddressIdList, gconv.Int64(v.SsId))
		}
	}

	bank, err := dao.YeepayBank.FindOne(ctx, &do.YeepayBankListInput{Where: do.YeepayBank{BankCode: out.AuditEnterprise.BankCode}})
	if err != nil {
		return nil, err
	}
	if bank != nil {
		out.YeepayBank = bank
	}
	return out, nil
}

// GetEntryRecordList 分页读取
func (s *sStoreEntry) GetEntryRecordList(ctx context.Context, in *do.StoreInfoListInput) (*do.StoreInfoListOutput, error) {
	return nil, nil
}

// 采购商相关的代码

// GetMyBuyerEntry 获取采购商入驻信息
func (s *sStoreEntry) GetMyBuyerEntry(ctx context.Context, storeId uint) (*model.BuyerStoreEntryOutput, error) {
	// 缓存旧的入驻信息
	info, err1 := service.StoreInfo().Get(ctx, storeId)
	if err1 != nil {
		return nil, err1
	}
	base, err2 := service.StoreBase().Get(ctx, storeId)
	if err2 != nil {
		return nil, err2
	}
	out := &model.BuyerStoreEntryOutput{}
	if errScan := gconv.Scan(info, &out); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(base, &out); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(info.CompanyExpInfo, &out.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	return out, nil
}

// BuyerEditEntry 采购商重新入驻
func (s *sStoreEntry) BuyerEditEntry(ctx context.Context, in *model.BuyerStoreEntryInput) (err error) {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.StoreId == 0 {
			return gerror.NewCode(code.StoreEntryFail, "店铺编号不能为空")
		}
		// 缓存旧的入驻信息
		info, err1 := service.StoreInfo().Get(ctx, in.StoreId)
		if err1 != nil {
			return err1
		}
		old := model.SellerStoreEntryInput{}
		if errScan := gconv.Scan(info, &old); errScan != nil {
			return errScan
		}
		if errScan := gconv.Scan(info.CompanyExpInfo, &old.AuditEnterprise); errScan != nil {
			return errScan
		}
		cache := &do.StoreCache{
			Key:   fmt.Sprintf("%d:ReEntry", in.StoreId),
			Cache: gconv.String(old),
		}
		if err := service.StoreCache().Save(ctx, cache); err != nil {
			return err
		}
		// 更新入驻信息
		storeInfo := &do.StoreInfo{
			StoreId:      in.StoreId,
			StoreStateId: consts.StoreStateWaitAudit,
			StoreCertId:  consts.StoreCertWaitReCert,
		}

		if errStoreInfo := s.editBuyerStoreInfoSimple(ctx, storeInfo, in); errStoreInfo != nil {
			return errStoreInfo
		}

		optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjBuyerCert)
		optLog.WithObjStoreId(in.StoreId)
		optLog.WithObj(func() []*model.OptMsg {
			return make([]*model.OptMsg, 0)
		})
		if errSuccess := optLog.Success(); errSuccess != nil {
			return errSuccess
		}
		return nil
	})
	return errTx
}

// editBuyerStoreInfo 编辑店铺信息
func (s *sStoreEntry) editBuyerStoreInfo(ctx context.Context, storeInfo *do.StoreInfo, in *model.BuyerStoreEntryInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		store := &do.StoreBase{
			StoreName: in.StoreName,
			StoreLogo: in.StoreLogo,
		}
		_, errStoreBase := dao.StoreBase.Edit(ctx, in.StoreId, store)
		if errStoreBase != nil {
			return errStoreBase
		}

		in.AuditEnterprise.ContactName = in.AuditEnterprise.LegalName
		in.AuditEnterprise.ContactLicenceNo = in.AuditEnterprise.LegalLicenceNo

		storeInfo.CompanyExpInfo = gconv.String(in.AuditEnterprise)
		storeInfo.CompanyLegalPerson = in.AuditEnterprise.LegalName
		storeInfo.CompanyIdcard = in.AuditEnterprise.LegalLicenceNo
		storeInfo.CompanyBusinessLicense = in.AuditEnterprise.LicenceUrl //in.AuditEnterprise.OpenAccountLicenceUrl
		storeInfo.CompanyPhone = in.AuditEnterprise.ContactMobile
		storeInfo.CompanyDoorheadPhoto = in.AuditEnterprise.CompanyDoorheadPhoto
		storeInfo.StoreProvinceId = in.StoreProvinceId
		storeInfo.StoreProvince = in.StoreProvince
		storeInfo.StoreCityId = in.StoreCityId
		storeInfo.StoreCity = in.StoreCity
		storeInfo.StoreCountyId = in.StoreCountyId
		storeInfo.StoreCounty = in.StoreCounty
		storeInfo.StoreAddress = in.StoreAddress
		storeInfo.CompanyContacter = in.CompanyContacter
		storeInfo.WxChat = in.WxChat
		storeInfo.Follower = in.Follower

		if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
			return errStoreInfo
		}
		return nil
	})
	return errTx
}

// editBuyerStoreInfoSimple 编辑店铺信息(修改少量部分认证信息)
func (s *sStoreEntry) editBuyerStoreInfoSimple(ctx context.Context, storeInfo *do.StoreInfo, in *model.BuyerStoreEntryInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		store := &do.StoreBase{
			StoreName: in.StoreName,
		}
		_, errStoreBase := dao.StoreBase.Edit(ctx, in.StoreId, store)
		if errStoreBase != nil {
			return errStoreBase
		}

		in.AuditEnterprise.ContactName = in.AuditEnterprise.LegalName
		in.AuditEnterprise.ContactLicenceNo = in.AuditEnterprise.LegalLicenceNo

		storeInfo.CompanyExpInfo = gconv.String(in.AuditEnterprise)
		storeInfo.CompanyLegalPerson = in.AuditEnterprise.LegalName
		storeInfo.CompanyIdcard = in.AuditEnterprise.LegalLicenceNo
		storeInfo.CompanyBusinessLicense = in.AuditEnterprise.LicenceUrl //in.AuditEnterprise.OpenAccountLicenceUrl
		//storeInfo.CompanyPhone = in.AuditEnterprise.ContactMobile
		storeInfo.CompanyDoorheadPhoto = in.AuditEnterprise.CompanyDoorheadPhoto
		storeInfo.StoreProvinceId = in.StoreProvinceId
		storeInfo.StoreProvince = in.StoreProvince
		storeInfo.StoreCityId = in.StoreCityId
		storeInfo.StoreCity = in.StoreCity
		storeInfo.StoreCountyId = in.StoreCountyId
		storeInfo.StoreCounty = in.StoreCounty
		storeInfo.StoreAddress = in.StoreAddress

		if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
			return errStoreInfo
		}
		return nil
	})
	return errTx
}

// SaveBuyerEntryCache 采购商入驻缓存
func (s *sStoreEntry) SaveBuyerEntryCache(ctx context.Context, userId uint, in *model.BuyerStoreEntryInput) error {
	return service.StoreCache().Save(ctx, &do.StoreCache{
		Key:   fmt.Sprintf("%d:CacheEntry", userId),
		Cache: gconv.String(in),
	})
}

// GetBuyerEntryCache 采购商入驻缓存
func (s *sStoreEntry) GetBuyerEntryCache(ctx context.Context, userId uint) (*model.BuyerStoreEntryInput, error) {
	res, err := service.StoreCache().Get(ctx, fmt.Sprintf("%d:CacheEntry", userId))
	if err != nil {
		return nil, err
	}
	out := &model.BuyerStoreEntryInput{}
	if err := gconv.Struct(res.Cache, out); err != nil {
		return nil, err
	}
	return out, nil
}

// BuyerAddEntry 采购商首次入驻
func (s *sStoreEntry) BuyerAddEntry(ctx context.Context, in *model.BuyerStoreEntryInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.UserId == 0 {
			return gerror.NewCode(code.StoreEntryFail, "用户编号不能为空")
		}
		in.StoreCreateInput.StoreType = consts.StoreTypeBuyer

		storeId := service.BizCtx().GetStoreId(ctx)
		// 供应商已导入采购商情况下使用已有店铺，否则新增 新门店
		if storeId == 0 {
			in.StoreCreateInput.OwnerUserId = in.UserId
			newStoreId, errDoCreate := service.StoreBase().DoCreate(ctx, &in.StoreCreateInput)
			if errDoCreate != nil {
				return errDoCreate
			}
			storeId = newStoreId
			//新注册的，则回填注册门店ID。 已存在的，则无需回填。
			storeInfo := &do.StoreInfo{
				StoreId:        storeId,
				CreatorStoreId: storeId,
			}
			if _, errStoreInfoEdit := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfoEdit != nil {
				return errStoreInfoEdit
			}
		}

		in.StoreId = storeId
		info, errUserInfo := service.UserInfo().Get(ctx, in.UserId)
		if errUserInfo != nil {
			return errUserInfo
		}
		// 新增店铺员工
		employeeIn := &model.EmployeeAddInput{
			UserId:      in.UserId,
			UserType:    consts.UserTypeBuyer,
			UserName:    info.UserAccount,
			Phone:       info.UserMobile,
			StoreId:     storeId,
			CountryCode: info.UserIntl,
			EmployeeNo:  "",
		}
		if err := service.Register().DoBindUserToStore(ctx, employeeIn, &in.StoreCreateInput); err != nil {
			return err
		}
		// 更新入驻信息
		storeInfo := &do.StoreInfo{
			StoreId:      storeId,
			StoreStateId: consts.StoreStateWaitAudit,
			StoreCertId:  consts.StoreCertWaitCert,
		}

		// 把地址，写到默认收货地址里面
		addressInput := do.StoreShippingAddress{}
		addressInput.SsType = consts.SS_TYPE_DELIVERY
		addressInput.StoreId = storeId
		addressInput.SsAddress = in.StoreAddress
		addressInput.SsIsDefault = true
		addressInput.SsProvince = in.StoreProvince
		addressInput.SsProvinceId = in.StoreProvinceId
		addressInput.SsCity = in.StoreCity
		addressInput.SsCityId = in.StoreCityId
		addressInput.SsCounty = in.StoreCounty
		addressInput.SsCountyId = in.StoreCountyId
		addressInput.SsIntl = in.CompanyIntl
		addressInput.SsTagName = "公司" //默认公司
		addressInput.SsName = in.CompanyContacter
		addressInput.SsMobile = in.AuditEnterprise.ContactMobile
		var _, errAdd = service.StoreShippingAddress().Add(ctx, &addressInput)

		if errAdd != nil {
			return errAdd
		}

		if errStoreInfo := s.editBuyerStoreInfo(ctx, storeInfo, in); errStoreInfo != nil {
			return errStoreInfo
		}
		optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjBuyerCreate)
		optLog.WithObjStoreId(storeId)
		optLog.WithObj(func() []*model.OptMsg {
			return []*model.OptMsg{
				{Field: "StoreId", From: 0, To: storeId, Opt: consts.OptAdd, Msg: "新建入驻"},
			}
		})
		if errSuccess := optLog.Success(); errSuccess != nil {
			return errSuccess
		}
		return nil
	})
	return errTx
}

// BuyerGroupAddEntry 采购商首次入驻（集团）
func (s *sStoreEntry) BuyerGroupAddEntry(ctx context.Context, in *model.BuyerStoreEntryInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.UserId == 0 {
			return gerror.NewCode(code.StoreEntryFail, "用户编号不能为空")
		}

		in.StoreCreateInput.StoreType = consts.StoreTypeBuyerGroup

		storeId := service.BizCtx().GetStoreId(ctx)
		// 新增店铺 或 供应商已导入采购商情况下使用已有集团
		if storeId == 0 {
			in.StoreCreateInput.OwnerUserId = in.UserId
			newStoreId, errDoCreate := service.StoreBase().DoCreate(ctx, &in.StoreCreateInput)
			if errDoCreate != nil {
				return errDoCreate
			}
			storeId = newStoreId
			//新注册的，则回填注册集团ID。 已存在的，则无需回填。
			storeInfo := &do.StoreInfo{
				StoreId:        storeId,
				CreatorStoreId: storeId,
			}
			if _, errStoreInfoEdit := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfoEdit != nil {
				return errStoreInfoEdit
			}
		}

		in.StoreId = storeId
		info, errUserInfo := service.UserInfo().Get(ctx, in.UserId)
		if errUserInfo != nil {
			return errUserInfo
		}
		// 新增店铺员工
		employeeIn := &model.EmployeeAddInput{
			UserId:      in.UserId,
			UserType:    consts.UserTypeBuyer,
			UserName:    info.UserAccount,
			Phone:       info.UserMobile,
			StoreId:     storeId,
			CountryCode: info.UserIntl,
			EmployeeNo:  "",
		}
		if err := service.Register().DoBindUserToStore(ctx, employeeIn, &in.StoreCreateInput); err != nil {
			return err
		}
		// 更新入驻信息
		storeInfo := &do.StoreInfo{
			StoreId:      storeId,
			StoreStateId: consts.StoreStateWaitAudit,
			StoreCertId:  consts.StoreCertWaitCert,
		}

		if errStoreInfo := s.editBuyerStoreInfo(ctx, storeInfo, in); errStoreInfo != nil {
			return errStoreInfo
		}

		return nil
	})
	return errTx
}
