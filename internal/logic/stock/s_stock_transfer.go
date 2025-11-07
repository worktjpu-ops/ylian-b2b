package stock

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sStockTransfer struct{}

func init() {
	service.RegisterStockTransfer(NewStockTransfer())
}

func NewStockTransfer() *sStockTransfer {
	return &sStockTransfer{}
}

// List 分页读取
func (s *sStockTransfer) List(ctx context.Context, in *model.StockTransferListInput) (out *model.StockTransferListOutput, err error) {
	query := dao.TransferBill.Filter(ctx, &in.BaseList, in.Where)
	query = query.WhereNot(dao.TransferBill.Columns().State, consts.StockTransferStateRemove)
	out = &model.StockTransferListOutput{Items: make([]*model.StockTransferListVo, 0), Page: in.Page, Size: in.Size}
	if in.Search != "" {
		query = query.WhereLike(dao.TransferBill.Columns().BillId, "%"+in.Search+"%")
	}
	err = query.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	if err != nil || out.Records == 0 {
		return out, err
	}
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	fromWarehouseId := gdb.ListItemValuesUnique(out.Items, "FromWarehouseId")
	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		WhereIn(dao.WarehouseBase.Columns().Id, fromWarehouseId).
		Limit(len(fromWarehouseId)).
		ScanList(&out.Items, "FromWarehouse", "id:FromWarehouseId")
	if err != nil {
		return nil, err
	}
	toWarehouseId := gdb.ListItemValuesUnique(out.Items, "ToWarehouseId")
	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		WhereIn(dao.WarehouseBase.Columns().Id, toWarehouseId).
		Limit(len(toWarehouseId)).
		ScanList(&out.Items, "ToWarehouse", "id:ToWarehouseId")
	if err != nil {
		return nil, err
	}
	return out, err
}

func (s *sStockTransfer) Detail(ctx context.Context, in *model.StockTransferDetailInput) (out *model.StockTransferDetailOutput, err error) {
	transferBill, err := dao.TransferBill.FindOne(ctx, nil, in.Where)
	if err != nil {
		return nil, err
	}
	if transferBill == nil {
		return nil, gerror.New("单号不存在")
	}

	out = &model.StockTransferDetailOutput{TransferBill: transferBill}
	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		Where(dao.WarehouseBase.Columns().Id, transferBill.FromWarehouseId).
		Scan(&out.FromWarehouse)
	if err != nil {
		return nil, err
	}
	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		Where(dao.WarehouseBase.Columns().Id, transferBill.ToWarehouseId).
		Scan(&out.ToWarehouse)
	if err != nil {
		return nil, err
	}

	err = dao.TransferBillItem.Ctx(ctx).Where(dao.TransferBillItem.Columns().BillId, out.BillId).Scan(&out.Skus)
	if err != nil {
		return nil, err
	}
	itemId := gdb.ListItemValuesUnique(out.Skus, "ItemId")

	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	for i, item := range out.Skus {
		spec, exists := specMap[uint64(item.ItemId)]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[uint64(item.ItemId)]
		if exists {
			for _, unit := range units {
				if unit.UnitId == item.UnitId {
					out.Skus[i].UnitName = unit.UnitName
				}
			}
		}
		out.Skus[i].SkuSpec = spec
		out.Skus[i].ItemUnit = units
	}
	return out, err
}

func (s *sStockTransfer) Create(ctx context.Context, in *model.StockTransferCreateBillInput) (billOrderId string, err error) {
	fromWarehouse, err := dao.WarehouseBase.FindOne(ctx, nil, &do.WarehouseBase{Id: in.FromWarehouseId, StoreId: in.StoreId})
	if err != nil {
		return "", err
	}
	if fromWarehouse == nil {
		return "", gerror.New("请选择正确的转出仓库")
	}
	toWarehouse, err := dao.WarehouseBase.FindOne(ctx, nil, &do.WarehouseBase{Id: in.ToWarehouseId, StoreId: in.StoreId})
	if err != nil {
		return "", err
	}
	if toWarehouse == nil {
		return "", gerror.New("请选择正确的转入仓库")
	}
	itemIds := gdb.ListItemValuesUnique(in.Skus, "ItemId")
	err = dao.ProductItem.Ctx(ctx).Where(dao.ProductItem.Columns().StoreId, in.StoreId).
		Fields(
			dao.ProductItem.Columns().ProductId,
			dao.ProductItem.Columns().ItemId,
			dao.ProductItem.Columns().ItemName,
			dao.ProductItem.Columns().CategoryId,
		).
		WhereIn(dao.ProductItem.Columns().ItemId, itemIds).
		ScanList(&in.Skus, "OriginItem", "item_id:ItemId")
	if err != nil {
		return "", err
	}

	orderId := service.NumberSeq().GenSeqNo(ctx, consts.SeqStockTransfer)
	transferBillItems := make([]*do.TransferBillItem, 0)
	totalAmount := decimal.Zero
	for _, sku := range in.Skus {
		if sku.OriginItem == nil {
			return "", gerror.New("请选择正确的商品")
		}
		itemAmount := decimal.NewFromFloat(sku.Quantity).Mul(decimal.NewFromFloat(sku.UnitPrice)).Round(2)
		totalAmount = totalAmount.Add(itemAmount)
		billItemAmount, _ := itemAmount.Float64()
		transferBillItems = append(transferBillItems, &do.TransferBillItem{
			BillId:          orderId,
			FromWarehouseId: fromWarehouse.Id,
			ToWarehouseId:   toWarehouse.Id,
			StoreId:         in.StoreId,
			CategoryId:      sku.OriginItem.CategoryId,
			ProductId:       sku.OriginItem.ProductId,
			ItemId:          sku.OriginItem.ItemId,
			UnitId:          sku.UnitId,
			ItemName:        sku.OriginItem.ItemName,
			State:           consts.StockTransferStateValid,
			Quantity:        sku.Quantity,
			UnitPrice:       sku.UnitPrice,
			Subtotal:        billItemAmount,
			Remark:          sku.Remark,
		})
	}
	orderAmount, _ := totalAmount.Float64()
	transferBill := &do.TransferBill{
		BillId:          orderId,
		FromWarehouseId: fromWarehouse.Id,
		ToWarehouseId:   toWarehouse.Id,
		Amount:          orderAmount,
		Remark:          in.Remark,
		StoreId:         in.StoreId,
		CreatorId:       in.UserId,
		State:           consts.StockTransferStateValid,
	}

	err = dao.TransferBill.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, billErr := dao.TransferBill.Add(ctx, &transferBill)
		if billErr != nil {
			return billErr
		}
		_, billItemErr := dao.TransferBillItem.Save(ctx, transferBillItems)
		if billItemErr != nil {
			return billItemErr
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return orderId, nil
}

func (s *sStockTransfer) OverallAudit(ctx context.Context, in *model.StockTransferOverallAuditInput) (err error) {
	transferBill, err := dao.TransferBill.FindOne(ctx, nil, &do.TransferBill{
		BillId:  in.BillId,
		StoreId: in.StoreId,
	})
	if err != nil {
		return err
	}
	if transferBill == nil {
		return gerror.New("该单据不存在")
	}
	status := model.StockTransferStateEnum(transferBill.State)
	if (in.TransferType == "out-in" && status != consts.StockTransferStateValid) ||
		(in.TransferType == "out" && status != consts.StockTransferStateValid) ||
		(in.TransferType == "in" && status != consts.StockTransferStateOutReview) {
		return gerror.New("该单据的状态错误")
	}
	transferBillItem, err := dao.TransferBillItem.Find(ctx, nil, &do.TransferBillItem{BillId: in.BillId})
	if err != nil {
		return err
	}
	stockItem := make([]*model.StockBillItemVo, 0, len(transferBillItem))
	for _, item := range transferBillItem {
		stockItem = append(stockItem, &model.StockBillItemVo{
			ItemId:            item.ItemId,
			UnitId:            item.UnitId,
			CategoryId:        item.CategoryId,
			BillItemQuantity:  item.Quantity,
			BillItemUnitPrice: item.UnitPrice,
		})
	}
	err = dao.TransferBill.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		stockId := ""
		toStatus := consts.StockTransferStateOutReview
		if in.TransferType == "out-in" || in.TransferType == "out" {
			stockId, err = service.StockBill().Add(ctx, &model.StockAddBillInput{
				WarehouseId:     transferBill.FromWarehouseId,
				StoreId:         in.StoreId,
				BillTypeId:      consts.BillTypeOut,
				AdminId:         in.UserId,
				State:           consts.StockStateValid,
				TransportTypeId: consts.StockOutAllocate,
				StockBillSrcId:  transferBill.BillId,
				OrderId:         transferBill.BillId,
				Skus:            stockItem,
				StockBillDate:   gtime.Now(),
			})
			err = service.StockBill().AuditBill(ctx, &model.StockAuditBillInput{
				StockBillId: stockId,
				StoreId:     in.StoreId,
				EmployeeId:  in.UserId,
				State:       consts.StockStateReview,
			})
			if err != nil {
				return err
			}
		}

		if in.TransferType == "out-in" || in.TransferType == "in" {
			stockId, err = service.StockBill().Add(ctx, &model.StockAddBillInput{
				WarehouseId:     transferBill.ToWarehouseId,
				StoreId:         in.StoreId,
				BillTypeId:      consts.BillTypeIn,
				AdminId:         in.UserId,
				State:           consts.StockStateValid,
				TransportTypeId: consts.StockInAllocate,
				StockBillSrcId:  transferBill.BillId,
				OrderId:         transferBill.BillId,
				Skus:            stockItem,
				StockBillDate:   gtime.Now(),
			})
			err = service.StockBill().AuditBill(ctx, &model.StockAuditBillInput{
				StockBillId: stockId,
				StoreId:     in.StoreId,
				EmployeeId:  in.UserId,
				State:       consts.StockStateReview,
			})
			if err != nil {
				return err
			}
			toStatus = consts.StockTransferStateFinish
		}

		_, err = dao.TransferBill.Edit(ctx, transferBill.PriId, &do.TransferBill{
			ApproverId:     in.UserId,
			ApproveTime:    gtime.Now(),
			OutApproverId:  in.UserId,
			OutApproveTime: gtime.Now(),
			State:          toStatus,
		})
		if err != nil {
			return err
		}
		_, err = dao.TransferBillItem.EditWhere(ctx, nil, &do.TransferBillItem{State: toStatus}, &do.TransferBillItem{BillId: transferBill.BillId})
		return err
	})

	return
}
