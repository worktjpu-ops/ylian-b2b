package stock

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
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

var (
	stockTable = fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{
				Key:        "itemId",
				Header:     "*商品ID",
				Desc:       "系统模板数据，只用于查看，不允许修改",
				Eg:         []string{"1", "2"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|i_store_id",
					"msg":  "请输入商品ID",
				},
				ColWidth: 25,
			},
			{
				Key:        "itemId",
				Header:     "商品编码",
				Desc:       "系统模板数据，只用于查看，不允许修改",
				Eg:         []string{"1000000001", "1000000002"},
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
				Desc:       "系统模板数据，只用于查看，不允许修改",
				Eg:         []string{"测试商品", "测试商品"},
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
				Desc:       "系统模板数据，只用于查看，不允许修改",
				Eg:         []string{"规格:a|型号:L", "规格:b|型号:L"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_spec",
					"msg":  "请输入规格名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "warehouseId",
				Header:     "入库仓库",
				Desc:       "必填，请选择存在的仓库名字，如果系统不存在会自动生成，不填会入库默认仓库",
				Eg:         []string{"默认仓库", "测试仓库"},
				IsRequired: false,
				Rule:       map[string]string{},
				ColWidth:   25,
			},
			{
				Key:        "unit",
				Header:     "*单位",
				Desc:       "必填，只能选择基本单位",
				Eg:         []string{"桶", "桶"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "required",
					"msg":  "请输入单位",
				},
				ColWidth: 15,
			},
			{
				Key:        "unitPrice",
				Header:     "*单价（元）",
				Desc:       "必填，大于等于0且不超过99999999",
				Eg:         []string{"10", "11"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|i_unit_price",
					"msg":  "请输入单价",
				},
				ColWidth: 20,
			},
			{
				Key:        "quantity",
				Header:     "*数量",
				Desc:       "必填，大于等于1且不超过99999999，默认1",
				Eg:         []string{"1000", "1000"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "i_quantity",
					"msg":  "",
				},
				ColWidth: 15,
			},
		},
		HeaderNum: 4,
	}
)

// DownloadTpl 下载Excel模板
func (s *sStock) initExcel(f *excelize.File, sheetName string, productTable fyexcel.TableMeta) error {
	_, _ = f.NewSheet(sheetName)
	//
	id1, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 14, Color: "#0847C4"},
		Alignment: &excelize.Alignment{WrapText: true},
	})
	for i, m := range productTable.Meta {
		colName, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheetName, colName, colName, m.ColWidth)
		if m.IsRequired {
			_ = f.SetCellStyle(sheetName, colName+"1", colName+"1", id1)
		}
	}
	// 错误信息列
	colName, _ := excelize.ColumnNumberToName(len(productTable.Meta) + 1)
	_ = f.SetColWidth(sheetName, colName, colName, 50)

	_ = f.SetRowHeight(sheetName, 2, 130) // 描述信息高度
	// 描述信息，和案例样式
	id2, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "#909399", Family: "微软雅黑"},
		Alignment: &excelize.Alignment{
			Horizontal: "left", Vertical: "top", WrapText: true,
		},
	})
	_ = f.SetRowStyle(sheetName, 2, 4, id2)
	// 正文样式
	id3, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "#100f0f", Family: "微软雅黑"},
		Alignment: &excelize.Alignment{
			Horizontal: "left", Vertical: "top", WrapText: true,
		},
	})
	_ = f.SetRowStyle(sheetName, 5, 500, id3)
	return nil
}

func (s *sStock) DownloadTpl(ctx context.Context, w io.Writer) error {
	storeId := service.BizCtx().GetStoreId(ctx)
	ptItems, err := dao.ProductItem.Find(ctx, &do.ProductItemListInput{
		BaseList: ml.BaseList{Sidx: "item_id"},
		Where:    do.ProductItem{StoreId: storeId},
	})
	if err != nil {
		return err
	}
	itemIds := gvar.New(gdb.ListItemValuesUnique(ptItems, "ItemId")).Uint64s()
	unitMap, err := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if err != nil {
		return err
	}
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if err != nil {
		return err
	}
	sheetName := "Sheet1"
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := stockTable.InitExcel(ctx, &f, sheetName); err != nil {
		return err
	}
	if err := stockTable.RenderMeta(ctx, &f, sheetName); err != nil {
		return err
	}
	var data [][]string

	for _, pt := range ptItems {
		specString := service.ProductSpec().GetSkuSpecString(specMap[pt.ItemId])
		unitString := service.ProductItemUnit().GetSkuUnitDefault(unitMap[pt.ItemId])
		data = append(data, []string{
			gconv.String(pt.ItemId),
			pt.ItemNumber,
			pt.ItemName,
			specString,
			"",
			unitString.UnitName,
			gconv.String(pt.ItemUnitPrice),
			gconv.String(`1`),
		})
	}
	dataRowStart := 5 // 数据行开始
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

func (s *sStock) Import(ctx context.Context, in *model.SellerStockImportInput) (*model.SellerStockImportOutput, error) {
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

	if len(stockTable.Meta) != len(rows[0]) {
		return nil, gerror.Newf("导入数据格式不正确")
	}
	user := service.BizCtx().GetUser(ctx)

	type warpSkus struct {
		ItemId            uint64
		BillItemUnitPrice float64
		BillItemQuantity  float64
		WarehouseId       int64
		UnitId            int64
		row               []string
		RowSeq            int    `json:"-"`
		WarehouseName     string `json:"-"`
		UnitName          string `json:"-"`
	}
	if len(rows) <= 4 {
		return nil, gerror.Newf("导入数据格式不正确")
	}
	skus := make([]*warpSkus, 0)
	for i, row := range rows[4:] {
		if len(row) == 0 {
			continue
		}
		if len(row) != len(stockTable.Meta) {
			col, err := excelize.CoordinatesToCellName(len(stockTable.Meta)+1, 5+i)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "数据不完整，跳过"); err != nil {
				return nil, err
			}
			continue
		}
		warehouseName := row[4]
		if warehouseName == "" {
			warehouseName = "默认仓库"
		}
		skus = append(skus, &warpSkus{
			RowSeq:            i,
			row:               row,
			ItemId:            gconv.Uint64(row[0]),
			BillItemUnitPrice: gconv.Float64(row[6]),
			BillItemQuantity:  gconv.Float64(row[7]),
			UnitName:          row[5],
			WarehouseName:     warehouseName,
		})
	}

	itemIds := gdb.ListItemValuesUnique(skus, "ItemId")
	warehouseName := gdb.ListItemValuesUnique(skus, "WarehouseName")
	var warehouses []*entity.WarehouseBase
	err = dao.WarehouseBase.Ctx(ctx).
		Where(dao.WarehouseBase.Columns().StoreId, user.StoreId).
		WhereIn(dao.WarehouseBase.Columns().Name, warehouseName).
		Scan(&warehouses)
	if err != nil {
		return nil, err
	}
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
	warehouseWithNameMap := map[string]*entity.WarehouseBase{}
	for _, warehouse := range warehouses {
		warehouseWithNameMap[warehouse.Name] = warehouse
	}
	// check
	hasErr := false
	for _, sku := range skus {
		if _, exist := ptItemsMap[sku.ItemId]; !exist {
			col, err := excelize.CoordinatesToCellName(len(stockTable.Meta)+1, 5+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "商品 id 不存在"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		unitDefault := service.ProductItemUnit().GetSkuUnitDefault(unitMap[sku.ItemId])
		if unitDefault.UnitName != sku.UnitName {
			col, err := excelize.CoordinatesToCellName(len(stockTable.Meta)+1, 5+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "单位不是基本单位"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		sku.UnitId = unitDefault.UnitId
		if sku.BillItemUnitPrice < 0 {
			col, err := excelize.CoordinatesToCellName(len(stockTable.Meta)+1, 5+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "单价不能为0"); err != nil {
				return nil, err
			}
			hasErr = true
			continue
		}
		if sku.BillItemQuantity < 1 {
			col, err := excelize.CoordinatesToCellName(len(stockTable.Meta)+1, 5+sku.RowSeq)
			if err != nil {
				return nil, err
			}
			if err := excelFile.SetCellValue("Sheet1", col, "数量不能小于 1"); err != nil {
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
		return &model.SellerStockImportOutput{
			ErrFilePath: filepath.Join(dateStr, name),
		}, nil
	}

	data := &model.StockAddBillInput{
		StoreId:         user.StoreId,
		BillTypeId:      consts.BillTypeIn,
		TransportTypeId: consts.StockInOther,
		AdminId:         user.UserId,
		State:           consts.StockStateValid,
		StockBillDate:   gtime.Now(),
	}
	var stockId string
	err = dao.WarehouseBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, sku := range skus {
			if warehouse, exist := warehouseWithNameMap[sku.WarehouseName]; exist {
				sku.WarehouseId = warehouse.Id
				sku.WarehouseName = ""
			} else {
				id, err := dao.WarehouseBase.Ctx(ctx).OmitEmptyData().InsertAndGetId(do.WarehouseBase{
					Name: sku.WarehouseName,
					//Number:  fmt.Sprintf("1000%d0%d", len(warehouses), i), // todo 这个会重复
					Enable:  1,
					StoreId: user.StoreId,
				})
				if err != nil {
					return err
				}
				sku.WarehouseId = id
				warehouseWithNameMap[sku.WarehouseName] = &entity.WarehouseBase{Id: id}
			}
		}
		err = gconv.Scan(skus, &data.Skus)
		if err != nil {
			return err
		}
		data.WarehouseId = skus[0].WarehouseId
		stockId, err = service.StockBill().Add(ctx, data)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &model.SellerStockImportOutput{StockId: stockId}, nil
}
