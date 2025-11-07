package trade

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
	"yinglianai.com/utility/yeepay"
)

type sSellerOrderReturn struct{}

func init() {
	service.RegisterSellerOrderReturn(NewSellerOrderReturn())
}

func NewSellerOrderReturn() *sSellerOrderReturn {
	return &sSellerOrderReturn{}
}
func (s *sSellerOrderReturn) buildQuery(ctx context.Context, in *model.SellerReturnListInput) *do.OrderReturnItemListInput {
	query := &do.OrderReturnItemListInput{
		BaseList: in.BaseList,
	}
	query.Order = append(query.Order, &ml.BaseOrder{
		Sidx: "ti." + dao.OrderReturnItem.Columns().CreatedAt,
		Sort: in.Sort,
	})
	query.Order = append(query.Order, &ml.BaseOrder{
		Sidx: "ti." + dao.OrderReturnItem.Columns().OrderReturnItemId,
		Sort: ml.ORDER_BY_ASC,
	})
	query.BaseList.Sidx = ""

	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}

	if in.StoreId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.IN,
		})
	}
	if len(in.BuyerStoreId) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().BuyerStoreId,
			Val:    in.BuyerStoreId,
			Symbol: ml.IN,
		})
	}
	if len(in.ReturnId) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().ReturnId,
			Val:    in.ReturnId,
			Symbol: ml.IN,
		})
	}
	if len(in.OrderId) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().OrderId,
			Val:    in.OrderId,
			Symbol: ml.IN,
		})
	}
	if len(in.ReturnStateId) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().ReturnStateId,
			Val:    in.ReturnStateId,
			Symbol: ml.IN,
		})
	}
	if len(in.ReturnReasonId) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().ReturnReasonId,
			Val:    in.ReturnReasonId,
			Symbol: ml.IN,
		})
	}
	if len(in.Search) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemName, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemName, "%"+in.Search+"%"),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}

	if len(in.SearchOrder) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().OrderId,
			Val:    "%" + in.SearchOrder + "%",
			Symbol: ml.LIKE,
		})
	}

	if len(in.SearchReturn) > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ti." + dao.OrderReturnItem.Columns().ReturnId,
			Val:    "%" + in.SearchReturn + "%",
			Symbol: ml.LIKE,
		})
	}
	return query
}

// List 分页读取
func (s *sSellerOrderReturn) getList(ctx context.Context, in *do.OrderReturnItemListInput, p *model.SellerReturnListInput) (out *do.OrderReturnItemListOutput, err error) {
	var (
		m = dao.OrderReturnItem.Ctx(ctx).As("ti").Fields("ti.*")
	)
	if !service.BizCtx().HasAllResource(ctx) {
		m = m.InnerJoin(dao.StoreEmployeeScope.Table(), "es", "es.scope_val = ti.buyer_store_id").
			Where("es."+dao.StoreEmployeeScope.Columns().UserId, service.BizCtx().GetUserId(ctx)).
			Where("es."+dao.StoreEmployeeScope.Columns().StoreId, service.BizCtx().GetStoreId(ctx))
	}
	if !g.IsEmpty(p.Search) {
		m = m.LeftJoin(dao.ProductItem.Table(), "pi", "pi.item_id=ti.item_id")
	}

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.OrderReturnItemListOutput{
		Items: make([]*entity.OrderReturnItem, 0),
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
	query = query.Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

func (s *sSellerOrderReturn) GetList(ctx context.Context, in *model.SellerReturnListInput) (*model.SellerReturnListOutput, error) {
	query := s.buildQuery(ctx, in)
	res, err := s.getList(ctx, query, in)
	if err != nil {
		return nil, err
	}
	out := &model.SellerReturnListOutput{
		Items: make([]*model.SellerReturnVo, 0),
	}
	if errScan := gconv.Scan(res, &out); errScan != nil {
		return nil, errScan
	}
	if len(res.Items) == 0 {
		return out, nil
	}
	itemIds := make([]uint64, 0, len(res.Items))
	for _, item := range out.Items {
		itemIds = append(itemIds, item.ItemId)
	}
	productItem, errProductItem := service.ProductItem().Gets(ctx, itemIds)
	if errProductItem != nil {
		return nil, errProductItem
	}
	for _, item := range out.Items {
		for _, product := range productItem {
			if item.ItemId != product.ItemId {
				continue
			}
			if errScan := gconv.Scan(product, &item.ProductVo); errScan != nil {
				return nil, errScan
			}
			break
		}
	}
	return out, nil
}

func (s *sSellerOrderReturn) GetDetail(ctx context.Context, storeId uint, returnId string) (*model.SellerReturnDetail, error) {
	out := &model.SellerReturnDetail{}
	orderReturn, errOrderReturn := service.OrderReturn().Find(ctx, &do.OrderReturnListInput{
		Where: do.OrderReturn{
			StoreId:  storeId,
			ReturnId: returnId,
		},
	})
	if errOrderReturn != nil {
		return nil, errOrderReturn
	}
	if len(orderReturn) == 0 {
		return out, nil
	}
	orderReturnItem, errOrderReturnItem := service.OrderReturnItem().Find(ctx, &do.OrderReturnItemListInput{
		Where: do.OrderReturnItem{
			StoreId:  storeId,
			ReturnId: returnId,
		},
	})
	if errOrderReturnItem != nil {
		return nil, errOrderReturnItem
	}
	if len(orderReturnItem) == 0 {
		return out, nil
	}
	out.OrderReturn = *orderReturn[0]
	out.Item = orderReturnItem[0]

	orderItem, errOrderItem := service.OrderItem().Find(ctx, &do.OrderItemListInput{
		Where: do.OrderItem{
			OrderId: out.Item.OrderId,
			ItemId:  out.Item.ItemId,
		},
	})
	if errOrderItem != nil {
		return nil, errOrderItem
	}
	if len(orderItem) == 0 {
		return out, nil
	}
	if errScan := gconv.Scan(orderItem[0], &out.OrderItemVo); errScan != nil {
		return nil, errScan
	}

	productItem, errProductItem := service.ProductItem().Get(ctx, out.Item.ItemId)
	if errProductItem != nil {
		return nil, errProductItem
	}
	if productItem == nil {
		return out, nil
	}
	if errScan := gconv.Scan(productItem, &out.ProductVo); errScan != nil {
		return nil, errScan
	}

	specVoMap, errSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, []uint64{productItem.ItemId})
	if errSpecVoMap != nil {
		return nil, errSpecVoMap
	}
	if _, ok := specVoMap[productItem.ItemId]; ok {
		out.SkuSpec = specVoMap[productItem.ItemId]
	}

	storeBase, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, []uint{out.Item.StoreId, out.Item.BuyerStoreId})
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	if len(storeBase) != 0 {
		if _, ok := storeBase[out.Item.StoreId]; ok {
			out.SellerStore = storeBase[out.Item.StoreId]
		}
		if _, ok := storeBase[out.Item.BuyerStoreId]; ok {
			out.BuyerStore = storeBase[out.Item.BuyerStoreId]
		}
	}
	return out, nil
}

// CheckOrderIsAllReturn 检查订单是否全部退货
func (s *sSellerOrderReturn) CheckOrderIsAllReturn(ctx context.Context, orderId string) error {
	n1, err1 := dao.OrderItem.Count(ctx, &do.OrderItemListInput{
		Where: do.OrderItem{
			ReturnStateId: consts.ReturnStateSuccess,
			OrderId:       orderId,
		},
	})
	if err1 != nil {
		return err1
	}
	n2, err2 := dao.OrderReturnItem.Count(ctx, &do.OrderReturnItemListInput{
		Where: do.OrderReturnItem{
			ReturnStateId: consts.ReturnStateAuditPass,
			OrderId:       orderId,
		},
	})
	if err2 != nil {
		return err2
	}

	n3, err3 := dao.OrderReturnItem.Count(ctx, &do.OrderReturnItemListInput{
		Where: do.OrderReturnItem{
			ReturnStateId: consts.ReturnStateCustomerSubmit,
			OrderId:       orderId,
		},
	})
	if err3 != nil {
		return err3
	}
	if n3 > 0 {
		return gerror.NewCode(code.OrderReturnStateFail, "还有售后单未完成")
	}
	if n1 == n2 {
		return nil
	}
	return gerror.NewCode(code.OrderReturnStateFail, "订单还有商品未退货")
}

// EditState 编辑退货状态
func (s *sSellerOrderReturn) EditState(ctx context.Context, in *model.SellerReturnAuditInput) error {
	errTx := dao.OrderReturnItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.ReturnStateId != consts.ReturnStateAuditPass && in.ReturnStateId != consts.ReturnStateAuditReject {
			return gerror.NewCode(code.OrderReturnStateFail)
		}
		r1, err1 := service.OrderReturn().Find(ctx, &do.OrderReturnListInput{
			Where: do.OrderReturn{ReturnId: in.ReturnId, StoreId: in.StoreId},
		})
		if err1 != nil {
			return err1
		}
		if len(r1) == 0 {
			return gerror.NewCode(code.OrderReturnStateFail, "退款单不存在")
		}
		if model.ReturnStateEnum(r1[0].ReturnStateId) == consts.ReturnStateCustomerCancel {
			return gerror.NewCode(code.OrderReturnStateFail, "退款单已取消")
		}
		if model.ReturnStateEnum(r1[0].ReturnStateId) != consts.ReturnStateCustomerSubmit {
			return gerror.NewCode(code.OrderReturnStateFail, "退款单已被审核过，不能重复审核")
		}
		_, errOrderReturnItem := dao.OrderReturnItem.EditWhere(ctx,
			&do.OrderReturnItemListInput{
				Where: do.OrderReturnItem{ReturnId: in.ReturnId, StoreId: in.StoreId},
			},
			&do.OrderReturnItem{
				ReturnStateId:         in.ReturnStateId,
				ReturnItemStoreRemark: in.Remark,
			})
		if errOrderReturnItem != nil {
			return errOrderReturnItem
		}
		_, errOrderReturn := dao.OrderReturn.EditWhere(ctx,
			&do.OrderReturnListInput{
				Where: do.OrderReturn{ReturnId: in.ReturnId, StoreId: in.StoreId},
			},
			&do.OrderReturn{
				ReturnStateId:      in.ReturnStateId,
				ReturnStoreMessage: in.Remark,
			})
		if errOrderReturn != nil {
			return errOrderReturn
		}

		if in.ReturnStateId == consts.ReturnStateAuditPass {

			orderInfo, errInfo := service.OrderInfo().Find(ctx, &do.OrderInfoListInput{
				Where: do.OrderInfo{OrderId: r1[0].OrderId},
			})
			if errInfo != nil {
				return errInfo
			}
			//赊账退款，并且没有还款的，不需要走易宝退款流程
			if orderInfo[0].PaymentTypeId == consts.PAYMENT_TYPE_CREDIT && orderInfo[0].CreditRepayStatus == consts.ORDER_CREDIT_REPAY_STATUS_NEED {
				if err := s.OrderReturnCredit(ctx, r1[0]); err != nil {
					return err
				}
			} else {
				if err := s.OrderReturnRefund(ctx, r1[0]); err != nil {
					return err
				}
			}
		}
		if in.ReturnStateId == consts.ReturnStateAuditReject {
			orderReturnItem, errOrderReturnItem := dao.OrderReturnItem.FindOne(ctx,
				&do.OrderReturnItemListInput{
					Where: do.OrderReturnItem{ReturnId: in.ReturnId, StoreId: in.StoreId},
				})

			if errOrderReturnItem != nil {
				return errOrderReturnItem
			}

			_, errOrderItem := dao.OrderItem.EditWhere(ctx, &do.OrderItemListInput{
				Where: do.OrderItem{
					OrderItemId: orderReturnItem.OrderItemId,
				},
			}, &do.OrderItem{
				ReturnStateId: consts.ReturnStateClose,
			})
			if errOrderItem != nil {
				return errOrderItem
			}
			//检查所有OrderReturnItem是否都处理了，如果是，则售后关闭
			allOrderReturnItem, errAllOrderReturnItem := dao.OrderReturnItem.Find(ctx,
				&do.OrderReturnItemListInput{
					Where: do.OrderReturnItem{
						OrderId:       r1[0].OrderId,
						ReturnStateId: consts.ReturnStateCustomerSubmit,
					},
				})
			if errAllOrderReturnItem != nil {
				return errAllOrderReturnItem
			}
			if len(allOrderReturnItem) == 0 {
				_, errOrderBase := dao.OrderBase.EditWhere(ctx, &do.OrderBaseListInput{
					Where: do.OrderBase{
						OrderId: r1[0].OrderId,
					},
				}, &do.OrderBase{
					ReturnStateId: consts.ReturnStateClose,
				})
				if errOrderBase != nil {
					return errOrderBase
				}
			}
		}
		return nil
	})
	return errTx
}

// OrderReturnRefund 售后单退款
func (s *sSellerOrderReturn) OrderReturnRefund(ctx context.Context, in *entity.OrderReturn) error {
	query := &do.ConsumeCombineListInput{}
	query.BaseList.Order = []*ml.BaseOrder{{Sidx: dao.ConsumeCombine.Columns().CreatedAt, Sort: "DESC"}}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.ConsumeCombine.Columns().OrderIds,
		Val:    in.OrderId,
		Symbol: ml.FIND_IN_SET_STR,
	})
	combine, errConsumeCombine := dao.ConsumeCombine.Find(ctx, query)
	if errConsumeCombine != nil {
		return errConsumeCombine
	}
	//refundAmount, _ := decimal.NewFromFloat(in.ReturnRefundAmount).Add(decimal.NewFromFloat(in.ReturnCommisionFee)).Float64()
	data := &do.OrderReturnRefund{
		StoreId:            in.StoreId,
		BuyerStoreId:       in.BuyerStoreId,
		OrderId:            in.OrderId,
		ReturnId:           in.ReturnId,
		ReturnRefundAmount: in.ReturnRefundAmount,
	}
	refundIn := &model.YopRefundOrderInput{
		StoreId: in.StoreId,
		OrderId: in.OrderId,
		Amount:  in.ReturnRefundAmount,
	}
	if len(combine) > 0 {
		data.CtcId = combine[0].CtcId
		refundIn.CtcId = combine[0].CtcId
	} else {
		var repayment *entity.ConsumeRepayment
		err := dao.ConsumeRepayment.Ctx(ctx).
			WhereLike(dao.ConsumeRepayment.Columns().OrderIds, fmt.Sprintf(`%%%s%%`, in.OrderId)).
			OrderDesc(dao.ConsumeRepayment.Columns().CreatedAt).
			Scan(&repayment)
		if err != nil {
			return err
		}
		if repayment != nil {
			data.CtrId = repayment.CtrId
			refundIn.CtrId = repayment.CtrId
		}
	}

	res, errRefund := service.PaymentYop().RefundOrder(ctx, refundIn)
	if errRefund != nil {
		return errRefund
	}

	data.Code = res.Result.Code
	data.Message = res.Result.Message
	data.ParentMerchantNo = res.Result.ParentMerchantNo
	data.MerchantNo = res.Result.MerchantNo
	data.RefundRequestId = res.Result.RefundRequestId
	data.UniqueRefundNo = res.Result.UniqueRefundNo
	data.Status = res.Result.Status
	data.RefundAmount = res.Result.RefundAmount
	data.RefundRequestDate = res.Result.RefundRequestDate
	data.RefundMerchantFee = in.ReturnCommisionFee
	data.RefundAccountDetail = res.Result.RefundAccountDetail
	data.RefundCsFinishDate = res.Result.RefundCsFinishDate
	_, err := dao.OrderReturnRefund.Save(ctx, data)
	if err != nil {
		return err
	}
	if data.Status == "SUCCESS" {
		if err := s.DealReturnRefundSuccess(ctx, in.ReturnId); err != nil {
			return err
		}
	}
	return nil
}

// OrderReturnCredit 售后单退款(适用于赊账退款场景，且没有还过款的)
func (s *sSellerOrderReturn) OrderReturnCredit(ctx context.Context, in *entity.OrderReturn) error {
	if err := s.DealReturnRefundSuccess(ctx, in.ReturnId); err != nil {
		return err
	}
	return nil
}

// DealReturnRefundSuccess 处理退款成功
func (s *sSellerOrderReturn) DealReturnRefundSuccess(ctx context.Context, returnId string) error {
	// todo 开源版本不支持

	return nil
}

// DealOrderReturnRefundNotify 处理易宝退款通知
func (s *sSellerOrderReturn) DealOrderReturnRefundNotify(ctx context.Context, in *yeepay.RefundResultNotify) error {
	if in == nil {
		return gerror.NewCode(code.OrderReturnRefundFail)
	}
	errTX := dao.OrderReturn.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// todo 开源版本不支持
		return nil
	})

	return errTX
}

// GetAuditLog 审核日志
func (s *sSellerOrderReturn) GetAuditLog(ctx context.Context, storeId uint, returnId string) (*model.SellerReturnAuditLog, error) {

	return nil, nil
}
