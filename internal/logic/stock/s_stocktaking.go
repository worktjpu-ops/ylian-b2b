package stock

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
	"yinglianai.com/utility/fyexcel"
)

type sStocktaking struct{}

func init() {
	service.RegisterStocktaking(NewStocktaking())
}

func NewStocktaking() *sStocktaking {
	return &sStocktaking{}
}

var (
	stocktakingTable = fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{
				Key:        "itemId",
				Header:     "商品ID",
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|i_store_id",
					"msg":  "请输入商品ID",
				},
				ColWidth: 25,
			},
			{
				Key:        "warehouseId",
				Header:     "仓库",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "required|y_product_name",
					"msg":  "请输入仓库名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "itemId",
				Header:     "商品编码",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "required|y_product_name",
					"msg":  "请输入商品名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "itemId",
				Header:     "商品条形码",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "required|y_product_name",
					"msg":  "请输入商品名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "itemId",
				Header:     "商品名称",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "required|y_product_name",
					"msg":  "请输入商品名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "spec",
				Header:     "规格型号",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_spec",
					"msg":  "请输入规格名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "warehouseId",
				Header:     "账面库存数",
				IsRequired: false,
				Rule:       map[string]string{},
				ColWidth:   25,
			},
			{
				Key:        "quantity",
				Header:     "数量1",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_quantity",
					"msg":  "",
				},
				ColWidth: 15,
			},
			{
				Key:        "unit",
				Header:     "单位1",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "",
					"msg":  "请输入单位",
				},
				ColWidth: 15,
			},
			{
				Key:        "quantity",
				Header:     "数量2",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_quantity",
					"msg":  "",
				},
				ColWidth: 15,
			},
			{
				Key:        "unit",
				Header:     "单位2",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "",
					"msg":  "请输入单位",
				},
				ColWidth: 15,
			},
			{
				Key:        "quantity",
				Header:     "数量3",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_quantity",
					"msg":  "",
				},
				ColWidth: 15,
			},
			{
				Key:        "unit",
				Header:     "单位3",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "",
					"msg":  "请输入单位",
				},
				ColWidth: 15,
			},
			{
				Key:        "unitPrice",
				Header:     "成本价（参考）",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_unit_price",
					"msg":  "请输入单价",
				},
				ColWidth: 20,
			},
			{
				Key:        "auditRemark",
				Header:     "备注",
				IsRequired: false,
				Rule: map[string]string{
					"rule": "",
					"msg":  "",
				},
				ColWidth: 20,
			},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
	}
)

var (
	stocktakingExportTable = fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{
				Header:   "序号",
				ColWidth: 25,
			},
			{
				Header:   "条码",
				ColWidth: 25,
			},
			{
				Header:   "商品编码",
				ColWidth: 25,
			},
			{
				Header:   "商品",
				ColWidth: 25,
			},
			{
				Header:   "规格",
				ColWidth: 25,
			},
			{
				Header:   "账面数量",
				ColWidth: 25,
			},
			{
				Header:   "实物库存数量",
				ColWidth: 25,
			},
			{
				Header:   "盈亏数",
				ColWidth: 25,
			},
			{
				Header:   "成本单价",
				ColWidth: 25,
			},
			{
				Header:   "盈亏金额",
				ColWidth: 25,
			},
			{
				Header:   "备注",
				ColWidth: 25,
			},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
	}
)

func (s *sStocktaking) List(ctx context.Context, in *model.StocktakingListInput) (out *model.StocktakingListOutput, err error) {
	m := dao.StocktakingBase.Filter(ctx, &in.BaseList, in.Where)
	out = &model.StocktakingListOutput{Page: in.Page, Size: in.Size, Items: make([]*model.StocktakingListVo, 0)}

	if in.Search != "" {
		m = m.WhereLike(dao.StocktakingBase.Columns().AuditId, "%"+in.Search+"%")
	}

	if in.WarehouseId != 0 {
		m = m.Where(dao.StocktakingBase.Columns().WarehouseId, in.WarehouseId)
	}

	if in.AuditStatus != -1 {
		m = m.Where(dao.StocktakingBase.Columns().AuditStatus, in.AuditStatus)
	}

	if !g.IsEmpty(in.StartTime) {
		m = m.WhereGTE(dao.StocktakingBase.Columns().CreatedAt, in.StartTime)
	}

	if !g.IsEmpty(in.EndTime) {
		m = m.WhereLT(dao.StocktakingBase.Columns().CreatedAt, in.EndTime)
	}

	err = m.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	warehouseId := gdb.ListItemValuesUnique(out.Items, "WarehouseId")
	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		WhereIn(dao.WarehouseBase.Columns().Id, warehouseId).
		Limit(len(warehouseId)).
		ScanList(&out.Items, "Warehouse", "id:WarehouseId")
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (s *sStocktaking) Detail(ctx context.Context, in *model.StocktakingDetailInput) (out *model.StocktakingDetailOutput, err error) {
	m := dao.StocktakingItem.Filter(ctx, &in.BaseList, in.Where)
	out = &model.StocktakingDetailOutput{Page: in.Page, Size: in.Size, Items: make([]*model.StocktakingDetailVo, 0)}

	err = m.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	itemId := gdb.ListItemValuesUnique(out.Items, "ItemId")
	err = dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ItemId, itemId).
		Limit(len(itemId)).
		ScanList(&out.Items, "ProductItem", "ItemId")
	if err != nil {
		return nil, err
	}

	itemIdsNew := make([]uint64, 0)
	for _, item := range out.Items {
		itemIdsNew = append(itemIdsNew, uint64(item.ItemId))
	}

	// 扫描单位
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIdsNew)
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	// 扫描规格
	specVoMap, errSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIdsNew)
	if errSpecVoMap != nil {
		return nil, errSpecVoMap
	}
	for _, item := range out.Items {
		if unit, ok := productUnits[uint64(item.ItemId)]; ok {
			item.Unit = unit
		}
		if spec, ok := specVoMap[uint64(item.ItemId)]; ok {
			item.Spec = spec
		}
	}

	return out, nil
}

func (s *sStocktaking) Add(ctx context.Context, in *model.StocktakingAddInput) (out *model.StocktakingAddOutput, err error) {
	out = &model.StocktakingAddOutput{
		AuditId: "",
	}

	//判断仓库是否属于该供应商
	warehouseBelong, errBelong := dao.WarehouseBase.Get(ctx, in.WarehouseId)
	if errBelong != nil {
		return out, errBelong
	}
	if warehouseBelong == nil {
		return out, gerror.New("库存盘点新增失败，找不到所属的有效仓库")
	} else if warehouseBelong.StoreId != in.StoreId {
		return out, gerror.New("库存盘点新增失败，所填入的仓库，不属于该供应商")
	}

	itemIds := make([]uint64, 0)
	for _, item := range in.StocktakingItems {
		itemIds = append(itemIds, uint64(item.ItemId))
	}
	itemMap, errItemMap := service.WarehouseItem().GetSkuWarehouseItemMp(ctx, itemIds)
	if errItemMap != nil {
		return out, errItemMap
	}

	auditId := service.NumberSeq().GenSeqNo(ctx, consts.SeqStockTaking)
	auditItems := make([]*do.StocktakingItem, 0)
	totalWarehouseAmount := decimal.Zero
	totalAuditAmount := decimal.Zero
	totalDifferenceProfitAmount := decimal.Zero

	for _, sku := range in.StocktakingItems {
		warehouseQuantity := float64(0)
		costUnitPrice := float64(0)
		if _, ok := itemMap[uint64(sku.ItemId)]; ok {
			for _, item := range itemMap[uint64(sku.ItemId)] {
				if item.WarehouseId == in.WarehouseId {
					warehouseQuantity = item.Quantity
					costUnitPrice = item.Cost
				}
			}
		}
		itemDifferenceAmount := decimal.NewFromFloat(sku.AuditQuantity - warehouseQuantity).Mul(decimal.NewFromFloat(costUnitPrice)).Round(2)
		itemWarehouseAmount := decimal.NewFromFloat(warehouseQuantity).Mul(decimal.NewFromFloat(costUnitPrice)).Round(2)
		ItemAuditAmount := decimal.NewFromFloat(sku.AuditQuantity).Mul(decimal.NewFromFloat(costUnitPrice)).Round(2)

		totalDifferenceProfitAmount = totalDifferenceProfitAmount.Add(itemDifferenceAmount)
		totalWarehouseAmount = totalWarehouseAmount.Add(itemWarehouseAmount)
		totalAuditAmount = totalAuditAmount.Add(ItemAuditAmount)

		itemDiffAmount, _ := itemDifferenceAmount.Float64()
		auditItems = append(auditItems, &do.StocktakingItem{
			AuditId:                auditId,
			ProductId:              sku.ProductId,
			ItemId:                 sku.ItemId,
			UnitId:                 sku.UnitId,
			WarehouseId:            in.WarehouseId,
			WarehouseQuantity:      warehouseQuantity,
			AuditQuantity:          sku.AuditQuantity,
			DifferenceQuantity:     sku.AuditQuantity - warehouseQuantity,
			CostUnitPrice:          costUnitPrice,
			DifferenceProfitAmount: itemDiffAmount,
			AuditRemark:            sku.AuditRemark,
			StoreId:                in.StoreId,
		})
	}
	totalWarehouseAmountFloat, _ := totalWarehouseAmount.Float64()
	totalAuditAmountFloat, _ := totalAuditAmount.Float64()
	totalDiffProfitAmount, _ := totalDifferenceProfitAmount.Float64()
	auditBase := &do.StocktakingBase{
		AuditId:                auditId,
		WarehouseId:            in.WarehouseId,
		WarehouseAmount:        totalWarehouseAmountFloat,
		AuditAmount:            totalAuditAmountFloat,
		DifferenceProfitAmount: totalDiffProfitAmount,
		AuditStatus:            consts.StocktakingStatusNotReview,
		AuditRemark:            in.AuditRemark,
		StoreId:                in.StoreId,
		CreatorUserId:          in.UserId,
	}

	err = dao.StocktakingBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, baseErr := dao.StocktakingBase.Save(ctx, &auditBase)
		if baseErr != nil {
			return baseErr
		}
		_, itemErr := dao.StocktakingItem.Save(ctx, auditItems)
		if itemErr != nil {
			return itemErr
		}
		return nil
	})
	if err != nil {
		return out, err
	}

	out.AuditId = auditId
	return out, nil
}

func (s *sStocktaking) Audit(ctx context.Context, in *model.StocktakingAuditInput) (out *model.StocktakingAuditOutput, err error) {
	out = &model.StocktakingAuditOutput{}

	stocktaking, errStocktaking := dao.StocktakingBase.Get(ctx, in.AuditId)
	if errStocktaking != nil {
		return out, errStocktaking
	}

	if stocktaking != nil {
		if stocktaking.StoreId != int64(in.StoreId) {
			return out, gerror.New("找不到所属的库存盘点单")
		}
		if model.StocktakingStatusEnum(stocktaking.AuditStatus) != consts.StocktakingStatusNotReview {
			return out, gerror.New("库存盘点单已审核，或者已作废。不允许再次审核")
		}
		if model.StocktakingStatusEnum(in.AuditStatus) == consts.StocktakingStatusNotReview {
			return out, gerror.New("库存盘点审核无效，请选择审核通过或者作废")
		}
		auditStatus := &do.StocktakingBase{AuditStatus: model.StocktakingStatusEnum(in.AuditStatus)}
		_, errEdit := dao.StocktakingBase.Edit(ctx, in.AuditId, auditStatus)
		if errEdit != nil {
			return out, gerror.New("库存盘点审核失败，请稍后再试")
		}
	} else {
		return out, gerror.New("无效的库存盘点单")
	}

	return out, nil
}

func (s *sStocktaking) Base(ctx context.Context, in *model.StocktakingBaseInput) (out *model.StocktakingBaseOutput, err error) {
	out = &model.StocktakingBaseOutput{}

	stocktaking, errStocktaking := dao.StocktakingBase.Get(ctx, in.AuditId)
	if errStocktaking != nil {
		return out, errStocktaking
	}
	errScan := gconv.Scan(stocktaking, &out)
	if errScan != nil {
		return out, errScan
	}

	warehouse, errWarehouse := dao.WarehouseBase.Get(ctx, stocktaking.WarehouseId)
	if errWarehouse != nil {
		return out, errWarehouse
	}
	errScan = gconv.Scan(warehouse, &out.Warehouse)
	if errScan != nil {
		return out, errScan
	}

	return out, nil
}

func (s *sStocktaking) Export(ctx context.Context, w io.Writer, in *model.StocktakingExportInput) error {
	stocktakingBase, errStocktaking := dao.StocktakingBase.Get(ctx, in.AuditId)
	if errStocktaking != nil || stocktakingBase == nil {
		return errStocktaking
	}

	warehouse, errWarehouse := dao.WarehouseBase.Get(ctx, stocktakingBase.WarehouseId)
	if errWarehouse != nil {
		return errWarehouse
	}
	warehouseName := ""
	if warehouse != nil {
		warehouseName = warehouse.Name
	}

	detailInput := &model.StocktakingDetailInput{
		BaseList: ml.BaseList{
			Page: 1,
			Size: 10000,
		},
		Where: &do.StocktakingItem{
			StoreId: service.BizCtx().GetStoreId(ctx),
			AuditId: in.AuditId,
		},
	}
	stocktakingDetail, errDetail := s.Detail(ctx, detailInput)
	if errDetail != nil {
		return errDetail
	}

	sheetName := "Sheet1"
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	// 写入非标准的开头总结，并合并单元格
	errSum := f.MergeCell(sheetName, "A1", "K1")
	if errSum != nil {
		return errSum
	}
	amountString := fmt.Sprintf("盈亏总额:%.2f元；账面库存总额：%.2f元；实盘总额：%.2f元。", stocktakingBase.DifferenceProfitAmount, stocktakingBase.WarehouseAmount, stocktakingBase.AuditAmount)
	errSum = f.SetCellValue(sheetName, "A1", amountString)
	if errSum != nil {
		return errSum
	}
	errSum = f.MergeCell(sheetName, "A2", "K2")
	if errSum != nil {
		return errSum
	}
	auditStatusString := service.Stocktaking().GetStatusName(uint(stocktakingBase.AuditStatus))
	statusString := fmt.Sprintf("仓库：%s；单号：%s；单据状态：%s。", warehouseName, stocktakingBase.AuditId, auditStatusString)
	errSum = f.SetCellValue(sheetName, "A2", statusString)
	if errSum != nil {
		return errSum
	}
	errSum = f.MergeCell(sheetName, "A3", "K3")
	if errSum != nil {
		return errSum
	}
	auditTimeString := fmt.Sprintf("盘点时间：%s", stocktakingBase.CreatedAt)
	errSum = f.SetCellValue(sheetName, "A3", auditTimeString)
	if errSum != nil {
		return errSum
	}
	errSum = f.MergeCell(sheetName, "A4", "K4")
	if errSum != nil {
		return errSum
	}
	auditRemarkString := fmt.Sprintf("备注：%s", stocktakingBase.AuditRemark)
	errSum = f.SetCellValue(sheetName, "A4", auditRemarkString)
	if errSum != nil {
		return errSum
	}

	if err := stocktakingExportTable.InitExcel(ctx, &f, sheetName); err != nil {
		return err
	}
	if err := stocktakingExportTable.RenderMetaFromRowN(ctx, &f, sheetName, 6); err != nil {
		return err
	}
	var data [][]string

	if len(stocktakingDetail.Items) > 0 {
		num := 1
		for _, v := range stocktakingDetail.Items {
			spec := ""
			if len(v.Spec) > 0 {
				for i := range v.Spec {
					spec = spec + v.Spec[i].Name + ":" + v.Spec[i].Item.Name + ", "
				}
			}
			defaultUnit := service.ProductItemUnit().GetSkuUnitDefault(v.Unit)
			warehouseQuantityString := service.ProductItemUnit().GetSkuUnitFormatString(v.Unit, v.WarehouseQuantity)
			auditQuantityString := service.ProductItemUnit().GetSkuUnitFormatString(v.Unit, v.AuditQuantity)
			data = append(data, []string{
				fmt.Sprintf("%d", num),
				v.ProductItem.ItemBarcode,
				v.ProductItem.ItemNumber,
				v.ProductItem.ItemName,
				spec,
				warehouseQuantityString, //v.WarehouseQuantity,
				auditQuantityString,     //v.AuditQuantity,
				fmt.Sprintf("%.2f%s", v.DifferenceQuantity, defaultUnit.UnitName),
				fmt.Sprintf("%.2f", v.CostUnitPrice),
				fmt.Sprintf("%.2f", v.DifferenceProfitAmount),
				v.AuditRemark,
			})
			num++
		}
	}

	dataRowStart := 7 // 数据行开始
	for i, row := range data {
		for j, cell := range row {
			col, err := excelize.CoordinatesToCellName(j+1, dataRowStart+i)
			if err != nil {
				return err
			}
			if err := f.SetCellValue(sheetName, col, cell); err != nil {
				return err
			}
		}
	}

	return f.Write(w)
}

func (s *sStocktaking) Import(ctx context.Context, in *model.StocktakingImportInput) (*model.StocktakingImportOutput, error) {
	file, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = file.Close()
		_ = os.RemoveAll(in.File.Filename)
	}()
	excelFile, errOpenReader := excelize.OpenReader(file)
	defer excelFile.Close()
	if errOpenReader != nil {
		return nil, gerror.Newf("读取 Excel 文件失败: " + errOpenReader.Error())
	}

	// 读取第一个工作表的数据
	rows, errGetRows := excelFile.GetRows("Sheet1")
	if errGetRows != nil {
		return nil, gerror.Newf("读取 Excel 文件失败: " + errGetRows.Error())
	}

	if len(stocktakingTable.Meta) != len(rows[0]) {
		return nil, gerror.Newf("导入数据格式不正确，表头结构对应不上")
	}
	user := service.BizCtx().GetUser(ctx)

	if len(rows) <= 1 {
		return nil, gerror.Newf("导入数据格式不正确，当前导入是空白的")
	}

	// 判断判断仓库是否存在，为空则自动填充为默认仓库，为其它仓库，则根据名字判断，且返回其WarehouseId。只读取第一行，其它行忽略。
	warehouseName := "默认仓库"
	if rows[1][1] != "" {
		warehouseName = rows[1][1]
	}
	var warehouses []*entity.WarehouseBase
	err = dao.WarehouseBase.Ctx(ctx).
		Where(dao.WarehouseBase.Columns().StoreId, user.StoreId).
		Where(dao.WarehouseBase.Columns().Name, warehouseName).
		Scan(&warehouses)
	if err != nil {
		return nil, err
	}
	if len(warehouses) >= 1 {
		if warehouses[0].Name != warehouseName {
			return nil, gerror.Newf("导入数据格式不正确，所选的仓库不属于该供应商")
		}
	} else {
		return nil, gerror.Newf("导入数据格式不正确，找不到导入的仓库")
	}

	type warpSkus struct {
		ItemId             uint64
		WarehouseName      string
		ItemNumber         string
		ItemBarcode        string
		ItemName           string
		Spec               string
		WarehouseQuantity  float64
		BaseUnitQuantity   float64
		BaseUnitName       string
		SecondUnitQuantity float64
		SecondUnitName     string
		ThirdUnitQuantity  float64
		ThirdUnitName      string
		CostUnitPrice      float64
		AuditRemark        string

		RowSeq        int     `json:"-"`
		ProductId     int64   `json:"-"`
		UnitId        int     `json:"-"`
		AuditQuantity float64 `json:"-"`
	}

	// 填充默认值，允许部分字段为空，系统自动补充
	standardRows := make([]*warpSkus, 0)
	for j, row := range rows {
		standardRows = append(standardRows, &warpSkus{})
		for i := range row {
			if row[i] != "" {
				if i == 0 {
					standardRows[j].ItemId = gconv.Uint64(row[i])
					continue
				}
				if i == 1 {
					standardRows[j].WarehouseName = row[i]
					continue
				}
				if i == 2 {
					standardRows[j].ItemNumber = row[i]
					continue
				}
				if i == 3 {
					standardRows[j].ItemBarcode = row[i]
					continue
				}
				if i == 4 {
					standardRows[j].ItemName = row[i]
					continue
				}
				if i == 5 {
					standardRows[j].Spec = row[i]
					continue
				}
				if i == 6 {
					standardRows[j].WarehouseQuantity = gconv.Float64(row[i])
					continue
				}
				if i == 7 {
					standardRows[j].BaseUnitQuantity = gconv.Float64(row[i])
					continue
				}
				if i == 8 {
					standardRows[j].BaseUnitName = row[i]
					continue
				}
				if i == 9 {
					standardRows[j].SecondUnitQuantity = gconv.Float64(row[i])
					continue
				}
				if i == 10 {
					standardRows[j].SecondUnitName = row[i]
					continue
				}
				if i == 11 {
					standardRows[j].ThirdUnitQuantity = gconv.Float64(row[i])
					continue
				}
				if i == 12 {
					standardRows[j].ThirdUnitName = row[i]
					continue
				}
				if i == 13 {
					standardRows[j].CostUnitPrice = gconv.Float64(row[i])
					continue
				}
				if i == 14 {
					standardRows[j].AuditRemark = row[i]
					continue
				}
			}
		}
	}

	skus := make([]*warpSkus, 0)
	for i, row := range standardRows[1:] {
		skus = append(skus, &warpSkus{
			RowSeq: i,

			ItemId:             row.ItemId,
			WarehouseName:      row.WarehouseName,
			ItemNumber:         row.ItemNumber,
			ItemBarcode:        row.ItemBarcode,
			ItemName:           row.ItemName,
			Spec:               row.Spec,
			WarehouseQuantity:  row.WarehouseQuantity,
			BaseUnitQuantity:   row.BaseUnitQuantity,
			BaseUnitName:       row.BaseUnitName,
			SecondUnitQuantity: row.SecondUnitQuantity,
			SecondUnitName:     row.SecondUnitName,
			ThirdUnitQuantity:  row.ThirdUnitQuantity,
			ThirdUnitName:      row.ThirdUnitName,
			CostUnitPrice:      row.CostUnitPrice,
			AuditRemark:        row.AuditRemark,
		})
	}

	itemIds := gdb.ListItemValuesUnique(skus, "ItemId")

	var productItems []*entity.ProductItem
	err = dao.ProductItem.Ctx(ctx).
		Where(dao.ProductItem.Columns().StoreId, user.StoreId).
		WhereIn(dao.ProductItem.Columns().ItemId, itemIds).
		Scan(&productItems)
	if err != nil {
		return nil, err
	}
	unitMap, err := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemIds).Uint64s())
	if err != nil {
		return nil, err
	}
	ptItemsMap := map[uint64]*entity.ProductItem{}
	for _, item := range productItems {
		ptItemsMap[item.ItemId] = item
	}

	// check
	hasErr := false
	for _, sku := range skus {
		if _, exist := ptItemsMap[sku.ItemId]; !exist {
			col, err := excelize.CoordinatesToCellName(len(stocktakingTable.Meta)+1, 2+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "商品 id 不存在"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		sku.ProductId = int64(ptItemsMap[sku.ItemId].ProductId)
		unitDefault := service.ProductItemUnit().GetSkuUnitDefault(unitMap[sku.ItemId])
		sku.UnitId = int(unitDefault.UnitId)
		if _, exist := unitMap[sku.ItemId]; !exist {
			col, err := excelize.CoordinatesToCellName(len(stocktakingTable.Meta)+1, 2+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "商品 对应单位转换关系 不存在"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		for _, unit := range unitMap[sku.ItemId] {
			if unit.IsBase {
				sku.AuditQuantity = sku.AuditQuantity + sku.BaseUnitQuantity
			} else if unit.UnitName == sku.SecondUnitName {
				sku.AuditQuantity = sku.AuditQuantity + (sku.SecondUnitQuantity * unit.UnitRate)
			} else if unit.UnitName == sku.ThirdUnitName {
				sku.AuditQuantity = sku.AuditQuantity + (sku.ThirdUnitQuantity * unit.UnitRate)
			}
		}
		if unitDefault.UnitName != sku.BaseUnitName {
			col, err := excelize.CoordinatesToCellName(len(stocktakingTable.Meta)+1, 2+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "单位不是基本单位"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		if sku.BaseUnitQuantity < 0 {
			col, err := excelize.CoordinatesToCellName(len(stocktakingTable.Meta)+1, 2+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "盘点数量不能为负数"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		if sku.SecondUnitQuantity < 0 {
			col, err := excelize.CoordinatesToCellName(len(stocktakingTable.Meta)+1, 2+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "盘点数量不能为负数"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		if sku.ThirdUnitQuantity < 0 {
			col, err := excelize.CoordinatesToCellName(len(stocktakingTable.Meta)+1, 2+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "盘点数量不能为负数"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
	}
	if hasErr {
		dateStr := gtime.Now().Format("YmdH")
		tmpPath := filepath.Join("data", "tmp", "excel", dateStr)
		info, err := os.Stat(tmpPath)
		if os.IsNotExist(err) || !info.IsDir() {
			errMkdirAll := os.MkdirAll(tmpPath, 0755)
			if errMkdirAll != nil {
				return nil, errMkdirAll
			}
		}
		name := gstr.Replace(guid.S(), "-", "") + ".xlsx"
		fileName := filepath.Join(tmpPath, name)
		if err := excelFile.SaveAs(fileName); err != nil {
			return nil, err
		}
		return &model.StocktakingImportOutput{
			ErrFilePath: filepath.Join(dateStr, name),
		}, nil
	}

	stocktakingItem := make([]*model.StocktakingItem, len(skus))
	for i, item := range skus {
		stocktakingItem[i] = &model.StocktakingItem{
			ProductId:     item.ProductId,
			ItemId:        int64(item.ItemId),
			UnitId:        item.UnitId,
			AuditQuantity: item.AuditQuantity,
			AuditRemark:   item.AuditRemark,
		}
	}

	out, errAdd := s.Add(ctx, &model.StocktakingAddInput{
		StoreId:          service.BizCtx().GetStoreId(ctx),
		UserId:           user.UserId,
		WarehouseId:      int(warehouses[0].Id),
		StocktakingItems: stocktakingItem,
		AuditRemark:      "批量导入",
	})
	if errAdd != nil {
		return nil, errAdd
	}

	return &model.StocktakingImportOutput{AuditId: out.AuditId}, nil
}

func (s *sStocktaking) DownloadTplEmpty(ctx context.Context, w io.Writer) error {
	sheetName := "Sheet1"
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := stocktakingTable.InitExcel(ctx, &f, sheetName); err != nil {
		return err
	}
	if err := stocktakingTable.RenderMeta(ctx, &f, sheetName); err != nil {
		return err
	}

	return f.Write(w)
}

func (s *sStocktaking) DownloadTplWarehouse(ctx context.Context, w io.Writer, warehouseId int) error {
	storeId := service.BizCtx().GetStoreId(ctx)
	warehouseItems, err := service.WarehouseItem().Find(ctx, &model.WarehouseItemListInput{
		BaseList: ml.BaseList{
			Sidx: "item_id",
			Page: 1,
			Size: 1000,
		},
		Where: do.WarehouseItem{
			StoreId:     storeId,
			WarehouseId: warehouseId,
		},
	})
	if err != nil {
		return err
	}

	warehouse, errWarehouse := dao.WarehouseBase.Get(ctx, warehouseId)
	if errWarehouse != nil {
		return errWarehouse
	}

	itemIds := gvar.New(gdb.ListItemValuesUnique(warehouseItems, "ItemId")).Uint64s()
	unitMap, err := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if err != nil {
		return err
	}
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if err != nil {
		return err
	}
	productItems, err := service.ProductItem().Gets(ctx, itemIds)
	if err != nil {
		return err
	}
	ptItemsMap := make(map[uint64]*entity.ProductItem)
	for _, item := range productItems {
		if _, ok := ptItemsMap[item.ItemId]; !ok {
			ptItemsMap[item.ItemId] = item
		}
	}

	sheetName := "Sheet1"
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := stocktakingTable.InitExcel(ctx, &f, sheetName); err != nil {
		return err
	}
	if err := stocktakingTable.RenderMeta(ctx, &f, sheetName); err != nil {
		return err
	}
	var data [][]string

	for _, pt := range warehouseItems {
		specString := service.ProductSpec().GetSkuSpecString(specMap[uint64(pt.ItemId)])
		baseUnit := service.ProductItemUnit().GetSkuUnitDefault(unitMap[uint64(pt.ItemId)])
		secondUnit := service.ProductItemUnit().GetSkuUnitSecond(unitMap[uint64(pt.ItemId)])
		thirdUnit := service.ProductItemUnit().GetSkuUnitThird(unitMap[uint64(pt.ItemId)])
		secondUnitString := ""
		if secondUnit != nil {
			secondUnitString = secondUnit.UnitName
		}
		thirdUnitString := ""
		if thirdUnit != nil {
			thirdUnitString = thirdUnit.UnitName
		}
		ptQuantity := service.ProductItemUnit().GetSkuUnitFormatString(unitMap[uint64(pt.ItemId)], pt.Quantity)
		data = append(data, []string{
			gconv.String(pt.ItemId),
			warehouse.Name, //仓库
			ptItemsMap[uint64(pt.ItemId)].ItemNumber,
			ptItemsMap[uint64(pt.ItemId)].ItemBarcode,
			ptItemsMap[uint64(pt.ItemId)].ItemName,
			specString,
			ptQuantity,            //gconv.String(pt.Quantity),
			"",                    //数量1
			baseUnit.UnitName,     //单位1
			"",                    //数量2
			secondUnitString,      //单位2
			"",                    //数量3
			thirdUnitString,       //单位3
			gconv.String(pt.Cost), //成本
			"",                    //备注
		})
	}
	dataRowStart := 2 // 数据行开始
	for i, row := range data {
		for j, cell := range row {
			col, err := excelize.CoordinatesToCellName(j+1, dataRowStart+i)
			if err != nil {
				return err
			}
			if err := f.SetCellValue(sheetName, col, cell); err != nil {
				return err
			}
		}
	}

	return f.Write(w)
}

func (s *sStocktaking) DownloadTplProduct(ctx context.Context, w io.Writer, in *model.StocktakingTplProductInput) error {
	storeId := service.BizCtx().GetStoreId(ctx)

	whereExt := []*ml.WhereExt{{}}
	if len(in.GroupId) > 0 {
		sub := dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).
			Where(dao.ProductSpuGroup.Columns().GroupId, in.GroupId)

		whereExt = []*ml.WhereExt{{
			Column: dao.WarehouseItem.Columns().ProductId,
			Val:    sub,
			Symbol: ml.IN,
		}}
	}

	warehouseItems, err := service.WarehouseItem().Find(ctx, &model.WarehouseItemListInput{
		BaseList: ml.BaseList{
			Sidx:     "item_id",
			Page:     1,
			Size:     1000,
			WhereExt: whereExt,
		},
		Where: do.WarehouseItem{
			StoreId:     storeId,
			WarehouseId: in.WarehouseId,
		},
	})
	if err != nil {
		return err
	}

	warehouse, errWarehouse := dao.WarehouseBase.Get(ctx, in.WarehouseId)
	if errWarehouse != nil {
		return errWarehouse
	}

	itemIds := gvar.New(gdb.ListItemValuesUnique(warehouseItems, "ItemId")).Uint64s()
	unitMap, err := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if err != nil {
		return err
	}
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if err != nil {
		return err
	}
	productItems, err := service.ProductItem().Gets(ctx, itemIds)
	if err != nil {
		return err
	}
	ptItemsMap := make(map[uint64]*entity.ProductItem)
	for _, item := range productItems {
		if _, ok := ptItemsMap[item.ItemId]; !ok {
			ptItemsMap[item.ItemId] = item
		}
	}

	sheetName := "Sheet1"
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := stocktakingTable.InitExcel(ctx, &f, sheetName); err != nil {
		return err
	}
	if err := stocktakingTable.RenderMeta(ctx, &f, sheetName); err != nil {
		return err
	}
	var data [][]string

	for _, pt := range warehouseItems {
		specString := service.ProductSpec().GetSkuSpecString(specMap[uint64(pt.ItemId)])
		baseUnit := service.ProductItemUnit().GetSkuUnitDefault(unitMap[uint64(pt.ItemId)])
		secondUnit := service.ProductItemUnit().GetSkuUnitSecond(unitMap[uint64(pt.ItemId)])
		thirdUnit := service.ProductItemUnit().GetSkuUnitThird(unitMap[uint64(pt.ItemId)])
		secondUnitString := ""
		if secondUnit != nil {
			secondUnitString = secondUnit.UnitName
		}
		thirdUnitString := ""
		if thirdUnit != nil {
			thirdUnitString = thirdUnit.UnitName
		}
		ptQuantity := service.ProductItemUnit().GetSkuUnitFormatString(unitMap[uint64(pt.ItemId)], pt.Quantity)
		data = append(data, []string{
			gconv.String(pt.ItemId),
			warehouse.Name, //仓库
			ptItemsMap[uint64(pt.ItemId)].ItemNumber,
			ptItemsMap[uint64(pt.ItemId)].ItemBarcode,
			ptItemsMap[uint64(pt.ItemId)].ItemName,
			specString,
			ptQuantity,            //gconv.String(pt.Quantity),
			"",                    //数量1
			baseUnit.UnitName,     //单位1
			"",                    //数量2
			secondUnitString,      //单位2
			"",                    //数量3
			thirdUnitString,       //单位3
			gconv.String(pt.Cost), //成本
			"",                    //备注
		})
	}
	dataRowStart := 2 // 数据行开始
	for i, row := range data {
		for j, cell := range row {
			col, err := excelize.CoordinatesToCellName(j+1, dataRowStart+i)
			if err != nil {
				return err
			}
			if err := f.SetCellValue(sheetName, col, cell); err != nil {
				return err
			}
		}
	}

	return f.Write(w)
}

func (s *sStocktaking) GetStatusName(status uint) string {
	if model.StocktakingStatusEnum(status) == consts.StocktakingStatusNotReview {
		return "待审核"
	} else if model.StocktakingStatusEnum(status) == consts.StocktakingStatusReviewed {
		return "已审核"
	} else if model.StocktakingStatusEnum(status) == consts.StocktakingStatusInvalid {
		return "已作废"
	}
	return ""
}
