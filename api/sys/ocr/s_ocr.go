package ocr

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 身份证文字提取
// ---------------------------------------------------------------------------------------------------------------------

type SellerIdCardReq struct {
	g.Meta `path:"/ocr/idCard" tags:"图片文字提取" method:"post" summary:"身份证文字提取接口"  auth:"res:SellerMy:c"`

	Url string `json:"url"       v:"required#请输入图片地址"           ` // 图片地址
}

type SellerIdCardRes model.OcrIdCardOutput

// ---------------------------------------------------------------------------------------------------------------------
// 营业执照文字提取
// ---------------------------------------------------------------------------------------------------------------------

type SellerBusinessLicenseReq struct {
	g.Meta `path:"/ocr/businessLicense" tags:"图片文字提取" method:"post" summary:"营业执照文字提取接口"  auth:"res:SellerMy:c"`

	Url string `json:"url"       v:"required#请输入图片地址"           ` // 图片地址
}

type SellerBusinessLicenseRes model.OcrBusinessLicenseOutput

// ---------------------------------------------------------------------------------------------------------------------
// 银行卡文字提取
// ---------------------------------------------------------------------------------------------------------------------

type SellerBankCardReq struct {
	g.Meta `path:"/ocr/bankCard" tags:"图片文字提取" method:"post" summary:"银行卡文字提取接口"  auth:"res:SellerMy:c"`

	Url string `json:"url"       v:"required#请输入图片地址"           ` // 图片地址
}

type SellerBankCardRes model.OcrBankCardOutput

// ---------------------------------------------------------------------------------------------------------------------
// 银行账户信息文字提取
// ---------------------------------------------------------------------------------------------------------------------

type SellerBankAccountPermitReq struct {
	g.Meta `path:"/ocr/bankAccountPermit" tags:"图片文字提取" method:"post" summary:"银行账户信息文字提取接口"  auth:"res:SellerMy:c"`

	Url string `json:"url"       v:"required#请输入图片地址"           ` // 图片地址
}

type SellerBankAccountPermitRes model.OcrBankAccountPermitOutput
