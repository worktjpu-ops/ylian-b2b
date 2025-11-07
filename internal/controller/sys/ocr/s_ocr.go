package ocr

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/sys/ocr"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerOcr = cSellerOcr{}
)

type cSellerOcr struct{}

func (c *cSellerOcr) IdCard(ctx context.Context, req *ocr.SellerIdCardReq) (res *ocr.SellerIdCardRes, err error) {
	input := model.OcrInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.Ocr().IdCard(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*ocr.SellerIdCardRes)(result)

	return
}
func (c *cSellerOcr) BusinessLicense(ctx context.Context, req *ocr.SellerBusinessLicenseReq) (res *ocr.SellerBusinessLicenseRes, err error) {
	input := model.OcrInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.Ocr().BusinessLicense(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*ocr.SellerBusinessLicenseRes)(result)

	return
}

func (c *cSellerOcr) BankCard(ctx context.Context, req *ocr.SellerBankCardReq) (res *ocr.SellerBankCardRes, err error) {
	input := model.OcrInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.Ocr().BankCard(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*ocr.SellerBankCardRes)(result)

	return
}

func (c *cSellerOcr) BankAccountPermit(ctx context.Context, req *ocr.SellerBankAccountPermitReq) (res *ocr.SellerBankAccountPermitRes, err error) {
	input := model.OcrInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.Ocr().BankAccountPermit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*ocr.SellerBankAccountPermitRes)(result)

	return
}
