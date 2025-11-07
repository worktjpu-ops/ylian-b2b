package service

import (
	"context"

	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IExpressBase interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.ExpressBase, err error)
		// Gets 查询数据
		Gets(ctx context.Context, id any) (out []*entity.ExpressBase, err error)
		Find(ctx context.Context, in *do.ExpressBaseListInput) (out []*entity.ExpressBase, err error)
		List(ctx context.Context, in *do.ExpressBaseListInput) (out *do.ExpressBaseListOutput, err error)
		Add(ctx context.Context, in *do.ExpressBase) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.ExpressBase) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IYeepayBank interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.YeepayBank, err error)
		// Gets 查询数据
		Gets(ctx context.Context, id any) (out []*entity.YeepayBank, err error)
		Find(ctx context.Context, in *do.YeepayBankListInput) (out []*entity.YeepayBank, err error)
		List(ctx context.Context, in *do.YeepayBankListInput) (out *do.YeepayBankListOutput, err error)
		Add(ctx context.Context, in *do.YeepayBank) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.YeepayBank) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
		// FindBankFromText 查找地址
		FindBankFromText(ctx context.Context, bankName string) (*entity.YeepayBank, error)
	}

	IYeepayBankBranch interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.YeepayBankBranch, err error)
		// Gets 查询数据
		Gets(ctx context.Context, id any) (out []*entity.YeepayBankBranch, err error)
		Find(ctx context.Context, in *do.YeepayBankBranchListInput) (out []*entity.YeepayBankBranch, err error)
		List(ctx context.Context, in *do.YeepayBankBranchListInput) (out *do.YeepayBankBranchListOutput, err error)
		Add(ctx context.Context, in *do.YeepayBankBranch) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.YeepayBankBranch) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}

	ICoCity interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.CoCity, err error)
		// Gets 查询数据
		Gets(ctx context.Context, id any) (out []*entity.CoCity, err error)
		Find(ctx context.Context, in *do.CoCityListInput) (out []*entity.CoCity, err error)
		List(ctx context.Context, in *do.CoCityListInput) (out *do.CoCityListOutput, err error)
		Add(ctx context.Context, in *do.CoCity) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.CoCity) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IOcr interface {
		IdCard(ctx context.Context, in *model.OcrInput) (*model.OcrIdCardOutput, error)
		BusinessLicense(ctx context.Context, in *model.OcrInput) (*model.OcrBusinessLicenseOutput, error)
		BankCard(ctx context.Context, in *model.OcrInput) (*model.OcrBankCardOutput, error)
		BankAccountPermit(ctx context.Context, in *model.OcrInput) (*model.OcrBankAccountPermitOutput, error)
	}
)

var (
	localExpressBase      IExpressBase
	localYeepayBank       IYeepayBank
	localYeepayBankBranch IYeepayBankBranch
	localCoCity           ICoCity
	localOcr              IOcr
)

func ExpressBase() IExpressBase {
	if localExpressBase == nil {
		panic("implement not found for interface IExpressBase, forgot register?")
	}
	return localExpressBase
}

func RegisterExpressBase(i IExpressBase) {
	localExpressBase = i
}

func YeepayBank() IYeepayBank {
	if localYeepayBank == nil {
		panic("implement not found for interface IYeepayBank, forgot register?")
	}
	return localYeepayBank
}

func RegisterYeepayBank(i IYeepayBank) {
	localYeepayBank = i
}

func YeepayBankBranch() IYeepayBankBranch {
	if localYeepayBankBranch == nil {
		panic("implement not found for interface IYeepayBankBranch, forgot register?")
	}
	return localYeepayBankBranch
}

func RegisterYeepayBankBranch(i IYeepayBankBranch) {
	localYeepayBankBranch = i
}
func CoCity() ICoCity {
	if localCoCity == nil {
		panic("implement not found for interface ICoCity, forgot register?")
	}
	return localCoCity
}

func RegisterCoCity(i ICoCity) {
	localCoCity = i
}
func Ocr() IOcr {
	if localOcr == nil {
		panic("implement not found for interface IOcr, forgot register?")
	}
	return localOcr
}

func RegisterOcr(i IOcr) {
	localOcr = i
}
