package pay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/yeepay"
	yopconsts "yinglianai.com/utility/yeepay/consts"
)

func (s *sPaymentYop) ListMerchant(ctx context.Context, in *model.YopListMerchantInput) (out *model.YopListMerchantOutput, err error) {
	out = &model.YopListMerchantOutput{Items: make([]*model.YopMerchantVo, 0), Page: in.Page, Size: in.Size}
	err = dao.YeepayMerchant.Filter(ctx, &in.BaseList, in.Where).Page(in.Page, in.Size).Scan(&out.Items)
	if err != nil {
		return nil, err
	}
	storeInfo, err := service.StoreInfo().Get(ctx, in.Where.StoreId)
	if err != nil {
		return nil, err
	}
	if storeInfo == nil {
		return nil, gerror.New("店铺不存在")
	}
	for _, item := range out.Items {
		if item.ApplicationInfo != "" {
			err = json.Unmarshal([]byte(item.ApplicationInfo), &item.Merchant)
			if err != nil {
				return nil, err
			}
		} else {
			item.Merchant, err = s.getMerchantFromStoreInfo(storeInfo)
			if err != nil {
				return nil, err
			}
		}
	}
	if len(out.Items) == 0 {
		merchant, err := s.getMerchantFromStoreInfo(storeInfo)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, &model.YopMerchantVo{YeepayMerchant: &entity.YeepayMerchant{StoreId: storeInfo.StoreId}, Merchant: merchant})
		out.Records = 1
	}
	return
}

func (s *sPaymentYop) CreateMerchant(ctx context.Context, in *model.YopCreateMerchantInput) (merId int64, err error) {
	merchant := &do.YeepayMerchant{
		StoreId:         in.StoreId,
		UserId:          in.UserId,
		ApplicationInfo: gconv.String(in.Merchant),
	}
	return dao.YeepayMerchant.Add(ctx, merchant)
}

func (s *sPaymentYop) EditMerchant(ctx context.Context, in *model.YopEditMerchantInput) (affected int64, err error) {
	return dao.YeepayMerchant.Edit(ctx, in.MerId, &do.YeepayMerchant{
		ApplicationInfo: gconv.String(in.Merchant),
	})
}

func (s *sPaymentYop) getMerchantFromStoreInfo(storeInfo *entity.StoreInfo) (merchant *model.YopMerchant, err error) {
	if storeInfo == nil {
		return nil, gerror.New("店铺不存在")
	}
	err = json.Unmarshal([]byte(storeInfo.CompanyExpInfo), &merchant)
	if err != nil {
		return nil, err
	}
	merchant.ProvinceId = storeInfo.StoreProvinceId
	merchant.Province = storeInfo.StoreProvince
	merchant.CityId = storeInfo.StoreCityId
	merchant.City = storeInfo.StoreCity
	merchant.CountyId = storeInfo.StoreCountyId
	merchant.County = storeInfo.StoreCounty
	merchant.Address = storeInfo.StoreAddress
	return merchant, nil
}

func (s *sPaymentYop) GetMerchant(ctx context.Context, in *model.YopDetailMerchantInput) (out *model.YopDetailMerchantOutput, err error) {
	where := &do.YeepayMerchant{StoreId: in.StoreId}
	if in.MerId != 0 {
		where.MerId = in.MerId
	}
	err = dao.YeepayMerchant.Filter(ctx, nil, where).Scan(&out)
	if err != nil {
		return nil, err
	}

	if out == nil || out.ApplicationInfo == "" {
		if out == nil {
			out = &model.YopDetailMerchantOutput{YeepayMerchant: &entity.YeepayMerchant{StoreId: in.StoreId}}
		}
		storeInfo, err := service.StoreInfo().Get(ctx, in.StoreId)
		if err != nil {
			return nil, err
		}
		out.Merchant, err = s.getMerchantFromStoreInfo(storeInfo)
		if err != nil {
			return nil, err
		}
		return out, nil
	}
	err = json.Unmarshal([]byte(out.ApplicationInfo), &out.Merchant)
	if out == nil {
		return nil, gerror.New("数据错误")
	}
	return out, nil
}

func (s *sPaymentYop) SubmitAudit(ctx context.Context, in *model.YopSubmitAuditMerchantInput) (err error) {
	merchant, err := dao.YeepayMerchant.Get(ctx, in.MerId)
	if err != nil {
		return err
	}
	// 存在记录并且不等于驳回
	if merchant.ApplicationStatus != "" && merchant.ApplicationStatus != string(yeepay.ReviewBack) {
		return gerror.New("该店铺已提交审核")
	}
	var yopMerchant *model.YopMerchant
	if merchant.ApplicationInfo == "" {
		storeInfo, err := service.StoreInfo().Get(ctx, in.StoreId)
		if err != nil {
			return err
		}
		yopMerchant, err = s.getMerchantFromStoreInfo(storeInfo)
		if err != nil {
			return err
		}
	} else {
		err = json.Unmarshal([]byte(merchant.ApplicationInfo), &yopMerchant)
		if err != nil {
			return err
		}
	}

	needUploads := map[string]string{
		"licenceUrl":            yopMerchant.LicenceUrl,
		"openAccountLicenceUrl": yopMerchant.OpenAccountLicenceUrl,
		"legalLicenceFrontUrl":  yopMerchant.LegalLicenceFrontUrl,
		"legalLicenceBackUrl":   yopMerchant.LegalLicenceBackUrl,
	}
	for k, v := range needUploads {
		url, uploadErr := s.UploadFileFromUrl(ctx, v)
		if uploadErr != nil {
			return uploadErr
		}
		needUploads[k] = url
	}
	businessRole := yopconsts.ShareMerchant
	if yopMerchant.BusinessRole == yopconsts.ShareMerchant || yopMerchant.BusinessRole == yopconsts.SettledMerchant {
		businessRole = yopMerchant.BusinessRole
	}

	signType := yopconsts.SignTypeEnterprise
	if yopMerchant.SignType != "" {
		signType = yopMerchant.SignType
	}
	requestNo := strings.ReplaceAll(uuid.New().String(), "-", "")
	bm := g.Map{
		"requestNo":    requestNo,
		"businessRole": businessRole,
		// 商户主体信息
		"merchantSubjectInfo": g.Map{
			"signType":              signType,              // 商户签约类型
			"licenceNo":             yopMerchant.LicenceNo, // 商户证件编号
			"licenceUrl":            needUploads["licenceUrl"],
			"signName":              yopMerchant.SignName,                 // 商户签约名称
			"shortName":             yopMerchant.ShortName,                // 商户简称
			"openAccountLicenceUrl": needUploads["openAccountLicenceUrl"], // 开户许可证照片
		},
		// 商户法人信息
		"merchantCorporationInfo": g.Map{
			"legalName":            yopMerchant.LegalName,               // 法人姓名
			"legalLicenceType":     yopMerchant.LegalLicenceType,        // 法人证件类型
			"legalLicenceNo":       yopMerchant.LegalLicenceNo,          // 法人证件号码
			"legalLicenceFrontUrl": needUploads["legalLicenceFrontUrl"], // 法人证件人像面照片
			"legalLicenceBackUrl":  needUploads["legalLicenceBackUrl"],  // 法人证件非人像面照片
		},
		// 商户联系人信息
		"merchantContactInfo": g.Map{
			"contactName":   yopMerchant.ContactName,   // 联系人姓名
			"contactMobile": yopMerchant.ContactMobile, // 联系人手机号
			"contactEmail":  yopMerchant.ContactEmail,  // 联系人邮箱
		},
		// 经营地址
		"businessAddressInfo": g.Map{
			"province": yopMerchant.ProvinceId, // 省份
			"city":     yopMerchant.CityId,     // 城市
			"district": yopMerchant.CountyId,   // 区县
			"address":  yopMerchant.Address,    // 详细地址
		},
		// 结算账户信息
		"settlementAccountInfo": g.Map{
			"settlementDirection": "BANKCARD",                  // 结算方向 BANKCARD(结算到银行账户）// todo 这里可以结算到 ACCOUNT 可以进一步控制提现规则
			"bankAccountType":     yopMerchant.BankAccountType, //银行账户类型
			"bankCardNo":          yopMerchant.BankCardNo,
			"bankCode":            yopMerchant.BankCode, // 银行编码
		},
		"notifyUrl": fmt.Sprintf("https://%s%s", global.BuyerDomain, "/b/v1/pay/yop_notify/callback/register"),
	}

	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	m, err := client.RegisterMerchant(ctx, bm)
	if err != nil {
		return err
	}

	merchant.StoreId = in.StoreId
	merchant.UserId = service.BizCtx().GetUserId(ctx)
	merchant.RequestNo = m.RequestNo
	merchant.MerchantNo = m.MerchantNo
	merchant.ApplicationNo = m.ApplicationNo
	merchant.ApplicationStatus = string(m.ApplicationStatus)
	merchant.AuditOpinion = ""
	merchant.ProgressDescription = ""
	merchant.MerchantStatus = ""

	query := dao.YeepayMerchant.Ctx(ctx)
	if merchant.MerId == 0 {
		query = query.FieldsEx(dao.YeepayMerchant.Columns().MerId)
	}
	_, err = query.OnConflict(dao.YeepayMerchant.Columns().MerId).Save(&merchant)
	return err
}

func (s *sPaymentYop) FetchStatus(ctx context.Context, in *model.YopFetchStatusMerchantInput) (err error) {
	merchant, err := dao.YeepayMerchant.FindOne(ctx, nil, &do.YeepayMerchant{StoreId: in.StoreId, MerId: in.MerId})
	if err != nil || merchant == nil {
		return gerror.New("商户信息不存在,请检查是否已经同步注册到易宝")
	}
	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	bm := g.Map{
		"requestNo": merchant.RequestNo,
	}
	m, err := client.QueryRegisterMerchant(ctx, bm)
	if err != nil {
		return err
	}
	if string(m.ApplicationStatus) != merchant.ApplicationStatus {
		merchant.ApplicationStatus = string(m.ApplicationStatus)
		if m.ElecSignUrl != "" {
			merchant.AgreementSignUrl = m.ElecSignUrl
		}
		if m.AuditOpinion != "" {
			merchant.AuditOpinion = m.AuditOpinion
		}
		if m.ProgressDescription != "" {
			merchant.ProgressDescription = m.ProgressDescription
		}
		_, err = dao.YeepayMerchant.Ctx(ctx).OnConflict(dao.YeepayMerchant.Columns().MerId).Save(&merchant)
	}
	if m.ApplicationStatus == yeepay.Completed {
		var yopMerchant *model.YopMerchant
		if merchant.ApplicationInfo == "" {
			storeInfo, err := service.StoreInfo().Get(ctx, merchant.StoreId)
			if err != nil {
				return err
			}
			yopMerchant, err = s.getMerchantFromStoreInfo(storeInfo)
			if err != nil {
				return err
			}
		} else {
			err = json.Unmarshal([]byte(merchant.ApplicationInfo), &yopMerchant)
			if err != nil {
				return err
			}
		}

		err = service.StoreBank().InitOnline(ctx, &model.StoreBankInitOnlineInput{
			UserId:   consts.ADMIN_PLANTFORM_USERID,
			StoreId:  merchant.StoreId,
			CardCode: merchant.MerchantNo,
			CardName: yopMerchant.SignName,
		})
	}

	return
}

func (s *sPaymentYop) RegisterNotify(ctx context.Context, in *model.YopRegisterNotifyInput) (err error) {
	var merchant *entity.YeepayMerchant
	err = dao.YeepayMerchant.Ctx(ctx).Where(dao.YeepayMerchant.Columns().RequestNo, in.RequestNo).Scan(&merchant)
	if err != nil {
		return err
	}
	if merchant == nil {
		return gerror.New("商户不存在")
	}
	merchant.ApplicationStatus = string(in.ApplicationStatus)
	merchant.AgreementSignUrl = in.AgreementSignUrl
	merchant.AuditOpinion = in.AuditOpinion
	merchant.ProgressDescription = in.ProgressDescription
	merchant.NotifyText = string(in.Content)
	_, err = dao.YeepayMerchant.Ctx(ctx).OnConflict(dao.YeepayMerchant.Columns().MerId).Save(&merchant)
	if err != nil {
		return err
	}

	if in.ApplicationStatus == yeepay.Completed {
		var yopMerchant *model.YopMerchant
		if merchant.ApplicationInfo == "" {
			storeInfo, err := service.StoreInfo().Get(ctx, merchant.StoreId)
			if err != nil {
				return err
			}
			yopMerchant, err = s.getMerchantFromStoreInfo(storeInfo)
			if err != nil {
				return err
			}
		} else {
			err = json.Unmarshal([]byte(merchant.ApplicationInfo), &yopMerchant)
			if err != nil {
				return err
			}
		}

		err = service.StoreBank().InitOnline(ctx, &model.StoreBankInitOnlineInput{
			UserId:   consts.ADMIN_PLANTFORM_USERID,
			StoreId:  merchant.StoreId,
			CardCode: merchant.MerchantNo,
			CardName: yopMerchant.SignName,
		})
	}

	return
}
