package trade

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sWalletOrder struct{}

func init() {
	service.RegisterWalletOrder(NewWalletOrder())
}

func NewWalletOrder() *sWalletOrder {
	return &sWalletOrder{}
}

// List 分页读取
func (s *sWalletOrder) List(ctx context.Context, in *model.WalletOrderListInput) (out *model.WalletOrderListOutput, err error) {
	input := &model.WalletOrderListInput{}
	errScan := gconv.Scan(in, input)
	if errScan != nil {
		return out, errScan
	}

	input.Where = do.WalletOrder{
		StoreId: in.StoreId,
	}

	if len(in.TradeTypeId) > 0 {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.WalletOrder.Columns().TradeTypeId,
			Val:    in.TradeTypeId,
			Symbol: ml.IN,
		})
	}
	if len(in.WithdrawState) > 0 {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.WalletOrder.Columns().WithdrawState,
			Val:    in.WithdrawState,
			Symbol: ml.IN,
		})
	}
	if len(in.RechargeIsPaid) > 0 {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.WalletOrder.Columns().RechargeIsPaid,
			Val:    in.RechargeIsPaid,
			Symbol: ml.IN,
		})
	}
	if len(in.OrderId) > 0 {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.WalletOrder.Columns().OrderId,
			Val:    in.OrderId,
			Symbol: ml.IN,
		})
	}
	if in.Search != "" {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.WalletOrder.Columns().Title,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if in.StartTime != nil {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.WalletOrder.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if in.EndTime != nil {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.WalletOrder.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}

	out, err = dao.WalletOrder.List(ctx, input)

	return out, err
}

// Detail 详情
func (s *sWalletOrder) Detail(ctx context.Context, in *model.WalletOrderDetailInput) (out *model.WalletOrderDetailOutput, err error) {
	list, errList := s.List(ctx, &model.WalletOrderListInput{
		Where: do.WalletOrder{},
		BaseList: ml.BaseList{
			Page: 1,
			Size: 1,
		},
		StoreId: in.StoreId,
		OrderId: []string{in.OrderId},
	})
	if errList != nil {
		return out, errList
	}

	if len(list.Items) > 0 {
		out = list.Items[0]
	}

	return out, err
}
