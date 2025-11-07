package express

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sYeepayBank struct{}

func init() {
	service.RegisterYeepayBank(NewYeepayBank())
}

func NewYeepayBank() *sYeepayBank {
	return &sYeepayBank{}
}

// Get 查询数据
func (s *sYeepayBank) Get(ctx context.Context, id any) (out *entity.YeepayBank, err error) {
	out, err = dao.YeepayBank.Get(ctx, id)

	return out, err
}

// Gets 查询数据
func (s *sYeepayBank) Gets(ctx context.Context, id any) (out []*entity.YeepayBank, err error) {
	out, err = dao.YeepayBank.Gets(ctx, id)

	return out, err
}

// Find 查询数据
func (s *sYeepayBank) Find(ctx context.Context, in *do.YeepayBankListInput) (out []*entity.YeepayBank, err error) {
	out, err = dao.YeepayBank.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sYeepayBank) List(ctx context.Context, in *do.YeepayBankListInput) (out *do.YeepayBankListOutput, err error) {
	out, err = dao.YeepayBank.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sYeepayBank) Add(ctx context.Context, in *do.YeepayBank) (lastInsertId int64, err error) {
	lastInsertId, err = dao.YeepayBank.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sYeepayBank) Edit(ctx context.Context, in *do.YeepayBank) (affected int64, err error) {
	_, err = dao.YeepayBank.Edit(ctx, in.BankId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sYeepayBank) Remove(ctx context.Context, id any) (affected int64, err error) {

	count, err := dao.StoreExpressLogistics.Ctx(ctx).Count(do.StoreExpressLogistics{ExpressId: id})

	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条物流，不可删除", count))
	}

	affected, err = dao.YeepayBank.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// FindBankFromText 查找地址
func (s *sYeepayBank) FindBankFromText(ctx context.Context, bankName string) (*entity.YeepayBank, error) {
	if g.IsEmpty(bankName) {
		return nil, nil
	}
	var out *entity.YeepayBank
	end := 3
	runeSlice := []rune(bankName)
	if len(runeSlice) < end {
		end = len(bankName)
	}
	for {
		if end > len(runeSlice) {
			break
		}
		q := &do.YeepayBankListInput{}
		q.WhereLike = append(q.WhereLike, &ml.WhereExt{
			Column: dao.YeepayBank.Columns().BankName,
			Val:    string(runeSlice[0:end]) + "%",
			Symbol: ml.LIKE,
		})
		bank, err := dao.YeepayBank.Find(ctx, q)
		if err != nil {
			return nil, err
		}
		if len(bank) == 0 {
			return nil, nil
		}
		if len(bank) == 1 {
			return bank[0], nil
		}
		if len(bank) > 1 {
			out = bank[0]
		}
		end++
	}
	return out, nil
}
