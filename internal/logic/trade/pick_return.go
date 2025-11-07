package trade

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sPickReturn struct{}

func init() {
	service.RegisterPickReturn(NewPickReturn())
}

func NewPickReturn() *sPickReturn {
	return &sPickReturn{}
}

// Get 读取订单
func (s *sPickReturn) Get(ctx context.Context, id any) (out *entity.PickReturn, err error) {
	var list []*entity.PickReturn
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sPickReturn) Gets(ctx context.Context, id any) (list []*entity.PickReturn, err error) {
	err = dao.PickReturn.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sPickReturn) Find(ctx context.Context, in *do.PickReturnListInput) (out []*entity.PickReturn, err error) {
	out, err = dao.PickReturn.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sPickReturn) List(ctx context.Context, in *do.PickReturnListInput) (out *do.PickReturnListOutput, err error) {
	out, err = dao.PickReturn.List(ctx, in)

	return out, err
}
func (s *sPickReturn) Remove(ctx context.Context, id any) (affected int64, err error) {
	//TODO implement me
	panic("implement me")
}

func (s *sPickReturn) Add(ctx context.Context, in *model.PickReturnAddInput) (string, error) {
	pickReturnId := ""
	errTx := dao.PickReturn.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		address, errAddress := service.StoreShippingAddress().Get(ctx, in.UdId)
		if errAddress != nil {
			return errAddress
		}
		pickReturnId = service.NumberSeq().GenSeqNo(ctx, consts.SeqPickReturn)
		pickReturnData := &do.PickReturn{}
		if err := gconv.Scan(in, &pickReturnData); err != nil {
			return err
		}
		pickReturnData.PickReturnId = pickReturnId
		pickReturnData.Address = gconv.String(address)
		subtotal := decimal.NewFromFloat(0)

		data := make([]*do.PickReturnItem, 0, len(in.Items))
		itemIds := make([]int64, 0)
		for _, item := range in.Items {
			itemIds = append(itemIds, item.ItemId)
		}
		skus, errSku := service.ProductItem().Find(ctx, &do.ProductItemListInput{
			Where: do.ProductItem{ItemId: itemIds},
		})
		if errSku != nil {
			return errSku
		}

		for _, item := range in.Items {
			subtotal = subtotal.Add(decimal.NewFromFloat(item.Price).Mul(decimal.NewFromFloat(item.Quantity)))
			vo := &do.PickReturnItem{
				PickReturnId: pickReturnId,
				StockBillId:  in.StockBillId,
				OrderId:      in.OrderId,
				StoreId:      in.StoreId,
			}
			if err := gconv.Scan(item, &vo); err != nil {
				return err
			}
			for _, sku := range skus {
				if sku.ItemId == uint64(item.ItemId) {
					vo.ProductId = sku.ProductId
					vo.ItemName = sku.ItemName
				}
			}
			data = append(data, vo)
		}
		pickReturnData.ReturnSubtotal = subtotal.Round(2).InexactFloat64()

		if _, err := dao.PickReturn.Save(ctx, pickReturnData); err != nil {
			return err
		}
		if _, err := dao.PickReturnItem.Saves(ctx, data); err != nil {
			return err
		}
		if !g.IsEmpty(in.Remark) {
			if err := s.addRemark(ctx, pickReturnId, in.Remark); err != nil {
				return err
			}
		}
		return nil
	})
	return pickReturnId, errTx
}

func (s *sPickReturn) Edit(ctx context.Context, in *model.PickReturnAddInput) error {
	errTx := dao.PickReturn.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		r, err := s.Get(ctx, in.PickReturnId)
		if err != nil {
			return err
		}
		if r == nil {
			return errors.New("退单不存在")
		}
		if model.PkRnStateEnum(r.State) != consts.PickReturnPending {
			return errors.New("退单状态不允许修改")
		}
		pickReturnData := &do.PickReturn{}
		if in.UdId > 0 {
			address, errAddress := service.StoreShippingAddress().Get(ctx, in.UdId)
			if errAddress != nil {
				return errAddress
			}
			pickReturnData.Address = gconv.String(address)
		}
		if err := gconv.Scan(in, &pickReturnData); err != nil {
			return err
		}
		subtotal := decimal.NewFromFloat(0)

		data := make([]*do.PickReturnItem, 0, len(in.Items))
		itemIds := make([]int64, 0)
		for _, item := range in.Items {
			itemIds = append(itemIds, item.ItemId)
		}
		skus, errSku := service.ProductItem().Find(ctx, &do.ProductItemListInput{
			Where: do.ProductItem{ItemId: itemIds},
		})
		if errSku != nil {
			return errSku
		}

		for _, item := range in.Items {
			subtotal = subtotal.Add(decimal.NewFromFloat(item.Price).Mul(decimal.NewFromFloat(item.Quantity)))
			vo := &do.PickReturnItem{
				PickReturnId: in.PickReturnId,
				StockBillId:  in.StockBillId,
				OrderId:      in.OrderId,
				StoreId:      in.StoreId,
			}
			if err := gconv.Scan(item, &vo); err != nil {
				return err
			}
			for _, sku := range skus {
				if sku.ItemId == uint64(item.ItemId) {
					vo.ProductId = sku.ProductId
					vo.ItemName = sku.ItemName
				}
			}
			data = append(data, vo)
		}
		pickReturnData.ReturnSubtotal = subtotal.Round(2).InexactFloat64()

		if _, err := dao.PickReturn.Save(ctx, pickReturnData); err != nil {
			return err
		}
		_, errRemove := dao.PickReturnItem.RemoveWhere(ctx, &do.PickReturnItemListInput{
			Where: do.PickReturnItem{PickReturnId: in.PickReturnId},
		})
		if errRemove != nil {
			return errRemove
		}
		if _, err := dao.PickReturnItem.Saves(ctx, data); err != nil {
			return err
		}
		if !g.IsEmpty(in.Remark) {
			if err := s.addRemark(ctx, in.PickReturnId, in.Remark); err != nil {
				return err
			}
		}
		return nil
	})
	return errTx
}
func (s *sPickReturn) addRemark(ctx context.Context, pickReturnId, remark string) error {
	input := do.OrderNote{}
	input.ObjId = pickReturnId
	input.Note = remark
	user := service.BizCtx().GetUser(ctx)
	input.StoreId = user.StoreId
	input.UserId = user.UserId
	input.UserAccount = user.UserNickname
	input.NoteType = consts.NoteTypePickReturn

	var _, errSrv = service.OrderNote().Add(ctx, &input)
	return errSrv
}
func (s *sPickReturn) Audit(ctx context.Context, id any, state model.PkRnStateEnum, reason string) error {
	errTx := dao.PickReturn.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		list, err := s.Gets(ctx, id)
		if err != nil {
			return err
		}
		for _, item := range list {
			if model.PkRnStateEnum(item.State) != consts.PickReturnPending {
				return errors.New("退单状态不允许修改")
			}
		}
		_, err = dao.PickReturn.EditWhere(ctx, &do.PickReturnListInput{
			Where: do.PickReturn{
				PickReturnId: id,
			},
		}, &do.PickReturn{State: state})

		return err
	})
	return errTx
}

// Reback 回退
func (s *sPickReturn) Reback(ctx context.Context, id string, reason string) error {

	return nil
}

// StockReturn 退库
func (s *sPickReturn) StockReturn(ctx context.Context, id string, warehouseId uint) error {
	relatedId := ""
	errTx := dao.PickReturn.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		pickReturn, errPickReturn := dao.PickReturn.Get(ctx, id)
		if errPickReturn != nil {
			return errPickReturn
		}
		if model.PkRnReceiveStateEnum(pickReturn.ReceiveState) != consts.PickReturnReceiveNo {
			return gerror.New("该退单已退库")
		}
		pickReturnItem, errPickReturnItem := dao.PickReturnItem.Find(ctx, &do.PickReturnItemListInput{Where: do.PickReturnItem{PickReturnId: id}})
		if errPickReturnItem != nil {
			return errPickReturnItem
		}

		skus := make([]*model.StockBillItemVo, 0, len(pickReturnItem))

		for _, item := range pickReturnItem {
			skus = append(skus, &model.StockBillItemVo{
				ItemId:            item.ItemId,
				UnitId:            item.UnitId,
				CategoryId:        0,
				BillItemQuantity:  item.Quantity,
				BillItemUnitPrice: item.Price,
			})
		}
		stockIn := &model.StockAddBillInput{
			WarehouseId:     int64(warehouseId),
			StoreId:         pickReturn.StoreId,
			BillTypeId:      consts.BillTypeSo,
			AdminId:         uint(pickReturn.SellerId),
			State:           consts.StockStateValid,
			TransportTypeId: consts.StockInReturn,
			StockBillSrcId:  pickReturn.StockBillId,
			OrderId:         pickReturn.PickReturnId,
			Skus:            skus,
			StockBillDate:   gtime.Now(),
		}
		stockId, errStockBill := service.StockBill().Add(ctx, stockIn)
		if errStockBill != nil {
			return errStockBill
		}
		relatedId = stockId
		err := service.StockBill().AuditBill(ctx, &model.StockAuditBillInput{
			StockBillId: stockId,
			StoreId:     pickReturn.StoreId,
			EmployeeId:  uint(pickReturn.SellerId),
			State:       consts.StockStateReview,
		})
		if err != nil {
			return err
		}
		_, errReceiveState := dao.PickReturn.Edit(ctx, pickReturn.PickReturnId, &do.PickReturn{ReceiveState: consts.PickReturnReceiveYes})
		if errReceiveState != nil {
			return errReceiveState
		}
		return nil
	})
	actName := "退货入库"
	if errTx != nil {
		_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjStock, "新增销售订单"+actName+"单失败")
	} else {
		desc := fmt.Sprintf("新增销售订单%s单: %s", actName, relatedId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjStock, desc, relatedId)
	}
	return errTx
}

// skuStockReturn 商品退库
func (s *sPickReturn) skuStockReturn(ctx context.Context, item *entity.PickReturnItem, quantity float64, whId int) error {
	// 商品出库
	unitRate, errUnit := service.ProductItemUnit().GetSkuUnitRate(ctx, item.ItemId, item.UnitId)
	if errUnit != nil {
		return errUnit
	}
	num := quantity * unitRate
	res, errItemQuantity := dao.WarehouseItem.Ctx(ctx).
		Where(dao.WarehouseItem.Columns().ItemId, item.ItemId).
		Where(dao.WarehouseItem.Columns().WarehouseId, whId).
		Increment(dao.WarehouseItem.Columns().Quantity, num)
	if errItemQuantity != nil {
		return errItemQuantity
	}
	itemQuantityAffect, _ := res.RowsAffected()
	if itemQuantityAffect == 0 {
		return gerror.New("商品退库失败")
	}

	affect, errProductItem := service.ProductItem().IncreaseSkuStock(ctx, item.ItemId, num)
	if errProductItem != nil {
		return errProductItem
	}
	if affect == 0 {
		return gerror.New("商品退库失败")
	}
	return nil
}

// PayReturn 退款
func (s *sPickReturn) PayReturn(ctx context.Context, in *model.PickReturnPayInput) error {
	errTx := dao.PickReturn.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		pickReturn, errPickReturn := dao.PickReturn.Get(ctx, in.PickReturnId)
		if errPickReturn != nil {
			return errPickReturn
		}
		if model.PkRnPayStateEnum(pickReturn.PayState) != consts.PickReturnPayNo {
			return gerror.New("该退单已退款")
		}
		// 写入流水记录
		record := do.ConsumeRecord{
			OrderId:             pickReturn.PickReturnId,
			UserId:              0,
			UserNickname:        "",
			StoreId:             pickReturn.BuyerStoreId,
			ChainId:             0,
			RecordTotal:         pickReturn.ReturnSubtotal,
			RecordMoney:         pickReturn.ReturnSubtotal,
			RecordCommissionFee: 0,
			RecordDate:          in.PayTime,
			RecordYear:          in.PayTime.Format("Y"),
			RecordMonth:         in.PayTime.Format("n"),
			RecordDay:           in.PayTime.Format("j"),
			RecordTitle:         "退单退款",
			RecordDesc:          in.PayRemark,
			RecordTime:          in.PayTime.UnixMilli(),
			TradeTypeId:         consts.TRADE_TYPE_REFUND_GATHERING,
			PaymentMetId:        consts.PAYMENT_MET_OFFLINE,
			PaymentTypeId:       in.PaymentTypeId,
			PaymentChannelId:    in.PaymentChannelId,
		}
		//1. 买家流水及订单扣除
		_, errConsumeRecord := dao.ConsumeRecord.Add(ctx, &record)
		if errConsumeRecord != nil {
			return errConsumeRecord
		}
		_, errReceiveState := dao.PickReturn.Edit(ctx, pickReturn.PickReturnId, &do.PickReturn{PayState: consts.PickReturnPayYes})
		if errReceiveState != nil {
			return errReceiveState
		}
		return nil
	})
	return errTx
}
func (s *sPickReturn) BuildQuery(ctx context.Context, in *model.PickReturnListInput) *do.PickReturnListInput {
	req := &do.PickReturnListInput{
		BaseList: in.BaseList,
	}
	if in.BuyerStoreId > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().BuyerStoreId,
			Val:    in.BuyerStoreId,
			Symbol: ml.EQ,
		})
	}
	if in.StoreId > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if len(in.OrderId) != 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().OrderId,
			Val:    in.OrderId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	if len(in.State) != 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().State,
			Val:    in.State,
			Symbol: ml.IN,
		})
	}
	if len(in.ReceiveState) != 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().ReceiveState,
			Val:    in.ReceiveState,
			Symbol: ml.IN,
		})
	}
	if len(in.PayState) != 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "pr." + dao.PickReturn.Columns().PayState,
			Val:    in.PayState,
			Symbol: ml.IN,
		})
	}
	if in.Search != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("pr."+dao.PickReturn.Columns().PickReturnId, "%"+in.Search+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if in.SearchBuyerStore != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.SearchBuyerStore+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("si."+dao.StoreInfo.Columns().StoreNumber, "%"+in.SearchBuyerStore+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.SearchBuyerStore+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.SearchBuyerStore+"%"),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if in.SearchSku != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemName, "%"+in.SearchSku+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemNumber, "%"+in.SearchSku+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if in.SearchSaleMan != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("ui1."+dao.UserInfo.Columns().UserNickname, "%"+in.SearchSaleMan+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("ui1."+dao.UserInfo.Columns().UserAccount, "%"+in.SearchSaleMan+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if in.SearchCreator != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("ui2."+dao.UserInfo.Columns().UserNickname, "%"+in.SearchCreator+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("ui2."+dao.UserInfo.Columns().UserAccount, "%"+in.SearchCreator+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}

	if in.SearchDeliveryAddress != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("pr."+dao.PickReturn.Columns().Address, "%"+in.SearchDeliveryAddress+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	return req
}

// List 分页读取
func (s *sPickReturn) list(ctx context.Context, p *model.PickReturnListInput) (out *do.PickReturnListOutput, err error) {
	in := s.BuildQuery(ctx, p)

	m := dao.PickReturn.Ctx(ctx).As("pr")
	if !service.BizCtx().HasAllResource(ctx) {
		m = m.InnerJoin(dao.StoreEmployeeScope.Table(), "es", "es.scope_val = pr.buyer_store_id").
			Where("es."+dao.StoreEmployeeScope.Columns().UserId, service.BizCtx().GetUserId(ctx)).
			Where("es."+dao.StoreEmployeeScope.Columns().StoreId, service.BizCtx().GetStoreId(ctx))
	}

	if !g.IsEmpty(p.Search) || !g.IsEmpty(p.SearchSku) {
		m = m.InnerJoin(dao.PickReturnItem.Table(), "pri", "pri.pick_return_id = pr.pick_return_id")
	}
	if !g.IsEmpty(p.SearchBuyerStore) {
		m = m.InnerJoin(dao.StoreBase.Table(), "sb", "pr.buyer_store_id = sb.store_id").
			InnerJoin(dao.StoreInfo.Table(), "si", "pr.buyer_store_id = si.store_id")
	}
	if !g.IsEmpty(p.SearchNote) {
		//TODO: 查询备注
	}

	if !g.IsEmpty(p.SearchSku) {
		m = m.InnerJoin(dao.ProductItem.Table(), "pi", "pri.item_id = pi.item_id")
	}
	if !g.IsEmpty(p.SearchSaleMan) {
		m = m.InnerJoin(dao.UserInfo.Table(), "ui1", "ui1.user_id = pr.employee_id")
	}
	if !g.IsEmpty(p.SearchCreator) {
		m = m.InnerJoin(dao.UserInfo.Table(), "ui2", "ui2.user_id = pr.seller_id")
	}
	if !g.IsEmpty(p.Search) || !g.IsEmpty(p.Search) || !g.IsEmpty(p.SearchSku) ||
		!g.IsEmpty(p.SearchSaleMan) || !g.IsEmpty(p.SearchCreator) {
		m = m.Group("pr.pick_return_id")
	}
	m = m.Where(in.Where).OmitNil()
	m = ml.BuildWhere(m, in.WhereLike, in.WhereExt)

	out = &do.PickReturnListOutput{
		Items: make([]*entity.PickReturn, 0),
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

	m = m.Fields("pr.*")
	// 排序
	m = ml.BuildOrder(m, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			m = ml.BuildOrder(m, it.Sidx, it.Sort)
		}
	}
	// 分页
	m = m.Page(in.Page, in.Size)

	// 对象转换
	if err := m.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}
func (s *sPickReturn) GetList(ctx context.Context, in *model.PickReturnListInput) (*model.PickReturnListOutput, error) {
	res, err := s.list(ctx, in)
	if err != nil {
		return nil, err
	}
	out := &model.PickReturnListOutput{
		Items: make([]*model.PickReturnListVo, 0),
	}
	if err := gconv.Scan(res, &out); err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	// 获取店铺信息
	if err := s.injectStore(ctx, out); err != nil {
		return nil, err
	}

	if err := s.injectListRemark(ctx, out); err != nil {
		return nil, err
	}

	for _, v := range out.Items {
		if !g.IsEmpty(v.Address) {
			v.Delivery = &entity.StoreShippingAddress{}
			if err := gconv.Scan(v.Address, &v.Delivery); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// injectStore 获取店铺信息
func (s *sPickReturn) injectStore(ctx context.Context, out *model.PickReturnListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].BuyerStoreId)
	}

	storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}

	for _, vo := range out.Items {
		if _, ok := storeBaseMap[vo.BuyerStoreId]; ok {
			vo.BuyerStore = storeBaseMap[vo.BuyerStoreId]
		} else {
			return gerror.New("订单商品信息不存在")
		}
	}

	return nil
}

// injectListRemark 获取备注
func (s *sPickReturn) injectListRemark(ctx context.Context, out *model.PickReturnListOutput) error {
	ids := make([]string, 0, len(out.Items))
	for i := range out.Items {
		ids = append(ids, out.Items[i].PickReturnId)
		out.Items[i].Remarks = make([]*entity.OrderNote, 0)
	}

	orderNote, errOrderNote := service.OrderNote().Find(ctx, &do.OrderNoteListInput{
		Where: do.OrderNote{
			ObjId:    ids,
			NoteType: consts.NoteTypePickReturn,
		},
	})
	if errOrderNote != nil {
		return errOrderNote
	}

	for _, vo := range out.Items {
		for _, note := range orderNote {
			if note.ObjId == vo.PickReturnId {
				vo.Remarks = append(vo.Remarks, note)
			}
		}
	}

	return nil
}
func (s *sPickReturn) GetDetail(ctx context.Context, id string) (*model.PickReturnDetail, error) {
	out := &model.PickReturnDetail{
		Items: make([]*model.PickReturnItemVo, 0),
	}
	pickReturn, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if pickReturn == nil {
		return nil, gerror.New("出库退单不存在")
	}
	out.PickReturn = *pickReturn

	if !g.IsEmpty(pickReturn.Address) {
		out.Delivery = &entity.StoreShippingAddress{}
		if err := gconv.Scan(pickReturn.Address, &out.Delivery); err != nil {
			return nil, err
		}
	}

	items, errItems := dao.PickReturnItem.Find(ctx, &do.PickReturnItemListInput{
		Where: do.PickReturnItem{
			PickReturnId: id,
		},
	})
	if errItems != nil {
		return nil, errItems
	}
	if len(items) > 0 {
		if err := gconv.Scan(items, &out.Items); err != nil {
			return nil, err
		}
	}
	// 注入商品规格信息
	if err := s.injectDetailSkuAttr(ctx, out); err != nil {
		return nil, err
	}
	// 注入店铺信息
	if err := s.injectDetailStoreAttr(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectDetailStock(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectConsumeRecord(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// injectDetailSkuAttr 注入商品规格信息
func (s *sPickReturn) injectDetailSkuAttr(ctx context.Context, in *model.PickReturnDetail) error {
	itemIds := make([]uint64, 0, len(in.Items))
	for _, item := range in.Items {
		itemIds = append(itemIds, item.ItemId)
	}

	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if errProductUnit != nil {
		return errProductUnit
	}

	specMp, errGetSkuSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errGetSkuSpecVoMap != nil {
		return errGetSkuSpecVoMap
	}
	for _, item := range in.Items {
		if unit, ok := productUnits[item.ItemId]; ok {
			item.ItemUnit = unit
		}
		if spec, ok := specMp[item.ItemId]; ok {
			item.SkuSpec = spec
		}
	}

	return nil
}

// injectDetailStoreAttr 注入店铺信息
func (s *sPickReturn) injectDetailStoreAttr(ctx context.Context, in *model.PickReturnDetail) error {
	storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, []uint{in.BuyerStoreId})
	if errStoreBase != nil {
		return errStoreBase
	}

	if _, ok := storeBaseMap[in.BuyerStoreId]; ok {
		in.BuyerStore = storeBaseMap[in.BuyerStoreId]
	}

	info, errInfo := service.UserInfo().Get(ctx, in.EmployeeId)
	if errInfo != nil {
		return errInfo
	}
	if info != nil {
		in.EmployeeNickname = info.UserNickname
	}

	return nil
}

// injectDetailStock 注入入库信息
func (s *sPickReturn) injectDetailStock(ctx context.Context, in *model.PickReturnDetail) error {
	bill, errStockBill := dao.StockBill.FindOne(ctx, nil, &do.StockBill{
		OrderId: in.PickReturnId,
	})
	if errStockBill != nil {
		return errStockBill
	}
	in.StockBill = bill

	if bill != nil {
		wh, errWh := dao.WarehouseBase.Get(ctx, bill.WarehouseId)
		if errWh != nil {
			return errWh
		}
		in.WarehouseBase = wh
	}

	return nil
}

// injectConsumeRecord 注入消费记录
func (s *sPickReturn) injectConsumeRecord(ctx context.Context, in *model.PickReturnDetail) error {
	record, errConsumeRecord := dao.ConsumeRecord.Find(ctx, nil, do.ConsumeRecord{
		OrderId: in.PickReturnId,
	})
	if errConsumeRecord != nil {
		return errConsumeRecord
	}
	in.ConsumeRecord = record

	refundAmount := decimal.NewFromFloat(0)
	for _, item := range record {
		refundAmount = refundAmount.Add(decimal.NewFromFloat(item.RecordTotal))
	}
	in.RefundAmount = refundAmount.Round(2).InexactFloat64()
	in.PendingRefundAmount = decimal.NewFromFloat(in.ReturnSubtotal).Sub(refundAmount).Round(2).InexactFloat64()
	return nil
}
