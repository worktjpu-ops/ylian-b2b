package product

import (
	"bytes"
	"context"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/xuri/excelize/v2"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/fyexcel"
)

const (
	headerStart = 1
	headerEnd   = 4
	maxStyleNum = 500
)

var (
	productTable fyexcel.TableMeta = fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{
				Key:        "productName",
				Header:     "*商品名称",
				Desc:       "必填，长度不超过30，已存在商品名称不能重复添加；例如：金钻肥牛3.572kg",
				Eg:         []string{"测试商品", "测试商品"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|y_product_name",
					"msg":  "请输入商品名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "spec",
				Header:     "规格型号",
				Desc:       "非必填，格式为“规格类型:规格值”，支持多规格，多个规格使用“|”连接；规格类型长度不超过200，不能包含特殊字符；规格值长度不超过100；例如：“型号：L|颜色：红”",
				Eg:         []string{"规格:a|型号:L", "规格:b|型号:L"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_spec",
					"msg":  "请输入规格名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "unit",
				Header:     "*单位",
				Desc:       "必填，只能选择平台支持的单位，如有需要请联系平台新增",
				Eg:         []string{"桶", "桶"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required",
					"msg":  "请输入单位",
				},
				ColWidth: 15,
			},
			{
				Key:        "unitPrice",
				Header:     "*市场价（元）",
				Desc:       "必填，大于0且不超过99999999",
				Eg:         []string{"10", "11"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|i_unit_price",
					"msg":  "请输入价格",
				},
				ColWidth: 20,
			},
			{
				Key:        "isMultiUnit",
				Header:     "启动多单位",
				Desc:       "非必填，选择是否开启多单位，开启后就可以使用‘多单位规则’添加多单位",
				Eg:         []string{"是", "是"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_is_multi_unit",
					"msg":  "",
				},
				ColWidth: 15,
			},
			{
				Key:        "unitRule",
				Header:     "多单位规则",
				Desc:       "非必填，格式为“单位名称:和基本单位的关系”，其中条形码可以不填，支持多规则，多个规则使用“|”连接；单位只能选择平台支持的单位，规则长度不超过300；例如：“箱:2:20:x0001|件:6:40”",
				Eg:         []string{"箱:2|件:6", "箱:2|件:6"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_unit_rule",
					"msg":  "",
				},
				ColWidth: 25,
			},
			//{
			//	Key:        "categoryName",
			//	Header:     "*商品分类",
			//	Desc:       "必填，只能选择平台支持的分类，如有需要请联系平台新增",
			//	Eg:         []string{"蔬菜", "蔬菜"},
			//	IsRequired: true,
			//	Rule: map[string]string{
			//		"rule": "required|y_category_name",
			//		"msg":  "请输入商品分类",
			//	},
			//	ColWidth: 25,
			//},
			{
				Key:        "groupName",
				Header:     "自定义分组",
				Desc:       "非必填，只能选择平台支持的分组，如有需要，客户可以在平台新增，然后导出模板",
				Eg:         []string{"商用底料", "火锅材料"},
				IsRequired: false,
				Rule:       map[string]string{
					//"rule": "y_group_name",
					//"msg":  "请输入自定义分组",
				},
				ColWidth: 25,
			},
			{
				Key:        "costPrice",
				Header:     "成本价（元）",
				Desc:       "非必填，大于0且不超过99999999，默认0",
				Eg:         []string{"1", "1"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_cost_price",
					"msg":  "",
				},
				ColWidth: 15,
			},
			//{
			//	Key:        "quantity",
			//	Header:     "库存",
			//	Desc:       "非必填，大于等于1且不超过99999999，默认9999",
			//	Eg:         []string{"1000", "1000"},
			//	IsRequired: false,
			//	Rule: map[string]string{
			//		"rule": "i_quantity",
			//		"msg":  "",
			//	},
			//	ColWidth: 15,
			//},
			//{
			//	Key:        "minSaleQuantity",
			//	Header:     "*起售数量",
			//	Desc:       "必填，大于等于1且不超过99999999",
			//	Eg:         []string{"1", "1"},
			//	IsRequired: true,
			//	Rule: map[string]string{
			//		"rule": "required|i_min_sale_quantity",
			//		"msg":  "请输入起售数量",
			//	},
			//	ColWidth: 25,
			//},
			{
				Key:        "skuNumber",
				Header:     "商品编码",
				Desc:       "非必填，商品在客户那里的编码，用于客户业务，如果不填平台会生成一个唯一值",
				Eg:         []string{"1000000001", "1000000002"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_sku_number",
					"msg":  "",
				},
				ColWidth: 25,
			},
			{
				Key:        "barcode",
				Header:     "条形码",
				Desc:       "非必填，商品在客户那里的条形码，用于客户业务，如果不填平台会生成一个唯一值",
				Eg:         []string{"B0000001", "B0000002"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_barcode",
					"msg":  "",
				},
				ColWidth: 25,
			},
		},
		HeaderNum: 4,
	}
)

type (
	SellerSkuImportLogic struct {
	}
)

func NewSellerSkuImportLogic() *SellerSkuImportLogic {
	return &SellerSkuImportLogic{}
}

// DownloadTpl 下载Excel模板
func (t *SellerSkuImportLogic) initExcel(ctx context.Context, ff **excelize.File, sheetName string, productTable fyexcel.TableMeta) error {
	f := *ff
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
func (t *SellerSkuImportLogic) injectCategory(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	colName, errGetColNameByKey := productTable.GetColNameByKey("categoryName")
	if errGetColNameByKey != nil {
		return errGetColNameByKey
	}
	sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)
	input := do.ProductCategoryListInput{}

	input.Where.CategoryIsEnable = true

	var result, errGet = service.ProductCategory().GetTree(ctx, &input, 0)
	if errGet != nil {
		return errGet
	}
	rows := make([]string, 0)
	for _, item := range result {
		rows = append(rows, fmt.Sprintf("%d-%s", item.CategoryId, item.CategoryName))
	}
	dv2 := excelize.NewDataValidation(true)
	dv2.SetSqref(sqRef)
	_ = dv2.SetDropList(rows)
	dv2.SetError(excelize.DataValidationErrorStyleStop, "错误", "商品分类格式不对,如有需要请联系平台新增")
	if err := f.AddDataValidation(sheetName, dv2); err != nil {
		g.Log().Errorf(ctx, "SetRow err:%+v", err)
	}
	return nil
}

// CascadeTraversalGroupTree 级联遍历分组树
func (t *SellerSkuImportLogic) CascadeTraversalGroupTree(root []*model.GroupTreeNode, rows *[]string, prx string) {
	if len(root) == 0 {
		return
	}
	for _, item := range root {
		*rows = append(*rows, fmt.Sprintf("%s%d:%s", prx, item.GroupId, item.GroupName))
		t.CascadeTraversalGroupTree(item.Children, rows, fmt.Sprintf("%s%v:%s->", prx, item.GroupId, item.GroupName))
	}
}
func (t *SellerSkuImportLogic) injectGroup(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	sheet2Name := "Sheet2"
	_, _ = f.NewSheet(sheet2Name)
	input := model.GroupTreeInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}

	var result, errGet = service.ProductGroup().GetTree(ctx, &input, 0)
	if errGet != nil {
		return errGet
	}

	rows := &[]string{}
	t.CascadeTraversalGroupTree(result, rows, "")

	for i, v := range *rows {
		col, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetCellValue(sheet2Name, col, v); err != nil {
			g.Log().Errorf(ctx, "SetRow err:%+v", err)
		}
	}
	if err := f.SetDefinedName(&excelize.DefinedName{
		Name:     "group",
		RefersTo: fmt.Sprintf("%s!$A$1:$A$%d", sheet2Name, len(*rows)),
		Scope:    sheetName,
	}); err != nil {
		g.Log().Error(ctx, err)
	}
	dv2 := excelize.NewDataValidation(true)
	colName, errGetColNameByKey := productTable.GetColNameByKey("groupName")
	if errGetColNameByKey != nil {
		return errGetColNameByKey
	}
	sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)
	dv2.SetSqref(sqRef)
	dv2.SetSqrefDropList("group")
	dv2.SetError(excelize.DataValidationErrorStyleStop, "错误", "商品分组格式不对,如有需要请先新增分组再导入")
	if err := f.AddDataValidation(sheetName, dv2); err != nil {
		g.Log().Errorf(ctx, "SetRow err:%+v", err)
	}

	//dv2 := excelize.NewDataValidation(true)
	//colName, errGetColNameByKey := productTable.GetColNameByKey("groupName")
	//if errGetColNameByKey != nil {
	//	return errGetColNameByKey
	//}
	//sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)
	//dv2.SetSqref(sqRef)
	//g.Log().Error(ctx, dv2.SetDropList(*rows))
	//dv2.SetError(excelize.DataValidationErrorStyleStop, "错误", "商品分组格式不对,如有需要请先新增分组再导入")
	//if err := f.AddDataValidation(sheetName, dv2); err != nil {
	//	g.Log().Errorf(ctx, "SetRow err:%+v", err)
	//}
	return nil
}
func (t *SellerSkuImportLogic) injectGroup2(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	colName, errGetColNameByKey := productTable.GetColNameByKey("groupName")
	if errGetColNameByKey != nil {
		return errGetColNameByKey
	}
	sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)
	input := model.GroupTreeInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}

	var result, errGet = service.ProductGroup().GetTree(ctx, &input, 0)
	if errGet != nil {
		return errGet
	}

	rows := &[]string{}
	t.CascadeTraversalGroupTree(result, rows, "")

	dv2 := excelize.NewDataValidation(true)
	dv2.SetSqref(sqRef)
	g.Log().Error(ctx, dv2.SetDropList(*rows))
	dv2.SetError(excelize.DataValidationErrorStyleStop, "错误", "商品分组格式不对,如有需要请先新增分组再导入")
	if err := f.AddDataValidation(sheetName, dv2); err != nil {
		g.Log().Errorf(ctx, "SetRow err:%+v", err)
	}
	return nil
}
func (t *SellerSkuImportLogic) injectUnit(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	colName, errGetColNameByKey := productTable.GetColNameByKey("unit")
	if errGetColNameByKey != nil {
		return errGetColNameByKey
	}
	sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)

	input := model.SellerPtUnitInput{}
	var result, errGet = service.ProductUnit().GetSelectList(ctx, &input)
	if errGet != nil {
		return errGet
	}

	rows := make([]string, 0)
	for _, item := range result {
		rows = append(rows, item.UnitName)
	}

	dv3 := excelize.NewDataValidation(true)
	dv3.SetSqref(sqRef)
	_ = dv3.SetDropList(rows)
	//dv3.SetError(excelize.DataValidationErrorStyleStop, "错误", "商品单位格式不对,如有需要请联系平台新增")
	if err := f.AddDataValidation(sheetName, dv3); err != nil {
		g.Log().Errorf(ctx, "SetRow err:%+v", err)
	}
	return nil
}

func (t *SellerSkuImportLogic) injectIsMultiUnit(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	colName, errGetColNameByKey := productTable.GetColNameByKey("isMultiUnit")
	if errGetColNameByKey != nil {
		return errGetColNameByKey
	}
	sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)

	dv4 := excelize.NewDataValidation(true)
	dv4.SetSqref(sqRef)
	_ = dv4.SetDropList([]string{"是", "否"})
	dv4.SetError(excelize.DataValidationErrorStyleStop, "错误", "启动多单位只能选择“是”/“否”")
	if err := f.AddDataValidation(sheetName, dv4); err != nil {
		g.Log().Errorf(ctx, "SetRow err:%+v", err)
	}
	return nil
}

// DownloadTpl 下载Excel模板
func (t *SellerSkuImportLogic) DownloadTpl(ctx context.Context) error {
	r := g.RequestFromCtx(ctx)
	sheetName := "Sheet1"

	f := excelize.NewFile()
	if err := t.initExcel(ctx, &f, sheetName, productTable); err != nil {
		return err
	}
	//if err2 := t.injectCategory(ctx, &f, sheetName); err2 != nil {
	//	return err2
	//}

	if err2 := t.injectGroup(ctx, &f, sheetName); err2 != nil {
		return err2
	}
	if err3 := t.injectUnit(ctx, &f, sheetName); err3 != nil {
		return err3
	}

	if err3 := t.injectIsMultiUnit(ctx, &f, sheetName); err3 != nil {
		return err3
	}

	for x, m := range productTable.Meta {
		col, _ := excelize.CoordinatesToCellName(x+1, 1)
		if err := f.SetCellValue(sheetName, col, m.Header); err != nil {
			g.Log().Errorf(ctx, "SetRow err:%+v", err)
		}
		col, _ = excelize.CoordinatesToCellName(x+1, 2)
		if err := f.SetCellValue(sheetName, col, m.Desc); err != nil {
			g.Log().Errorf(ctx, "SetRow err:%+v", err)
		}

		for y, eg := range m.Eg {
			col, _ = excelize.CoordinatesToCellName(x+1, 3+y)
			if err := f.SetCellValue(sheetName, col, eg); err != nil {
				g.Log().Errorf(ctx, "SetRow err:%+v", err)
			}
		}
	}

	r.Response.ClearBuffer()
	// 设置响应头，提供文件下载
	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+"product_tpl.xlsx")
	con, err := f.WriteToBuffer()
	if err != nil {
		g.Log().Errorf(ctx, "生成模板失败:%+v", err)
		return gerror.Newf("生成模板失败:%+v", err)
	}
	r.Response.Write(con)
	r.Exit()

	return nil
}

func (t *SellerSkuImportLogic) DownloadErrReport(ctx context.Context, fileName string) error {
	tmpPath := filepath.Join("/app/data", "tmp", "excel", fileName)
	data, err := os.ReadFile(tmpPath)
	if err != nil {
		return err
	}

	r := g.RequestFromCtx(ctx)
	r.Response.ClearBuffer()
	// 设置响应头，提供文件下载
	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+"report.xlsx")

	r.Response.Write(bytes.NewBuffer(data))
	r.Exit()

	return nil
}

// saveErrExcel 导出错误报告
func (t *SellerSkuImportLogic) saveErrExcel(ctx context.Context, rows [][]string) (*model.SellerImportOutput, error) {
	sheetName := "Sheet1"
	f := excelize.NewFile()
	if err := t.initExcel(ctx, &f, sheetName, productTable); err != nil {
		return nil, err
	}

	//if err2 := t.injectCategory(ctx, &f, sheetName); err2 != nil {
	//	return nil, err2
	//}
	if err2 := t.injectGroup(ctx, &f, sheetName); err2 != nil {
		return nil, err2
	}
	if err3 := t.injectUnit(ctx, &f, sheetName); err3 != nil {
		return nil, err3
	}
	if err3 := t.injectIsMultiUnit(ctx, &f, sheetName); err3 != nil {
		return nil, err3
	}

	id3, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "#f50a0a", Family: "微软雅黑"},
		Alignment: &excelize.Alignment{
			Horizontal: "left", Vertical: "top", WrapText: true,
		},
	})

	hLen := len(rows[0])
	colName, _ := excelize.ColumnNumberToName(hLen + 1)
	for i, row := range rows {
		for j, cell := range row {
			col, err := excelize.CoordinatesToCellName(j+1, i+1)

			if err != nil {
				return nil, err
			}

			if err := f.SetCellValue(sheetName, col, cell); err != nil {
				g.Log().Errorf(ctx, "SetRow err:%+v", err)
			}
			if len(row) > hLen {
				c := fmt.Sprintf("%s%d", colName, i+1)
				_ = f.SetCellStyle(sheetName, c, c, id3)
			}
		}
	}

	dateStr := gtime.Now().Format("YmdH")
	tmpPath := filepath.Join("/app/data", "tmp", "excel", dateStr)
	info, err := os.Stat(tmpPath)
	if os.IsNotExist(err) || !info.IsDir() {
		errMkdirAll := os.MkdirAll(tmpPath, 0755)
		if errMkdirAll != nil {
			return nil, errMkdirAll
		}
	}
	name := gstr.Replace(guid.S(), "-", "") + ".xlsx"
	fileName := filepath.Join(tmpPath, name)
	g.Log().Warning(ctx, fileName)
	if err := f.SaveAs(fileName); err != nil {
		return nil, err
	}
	return &model.SellerImportOutput{
		ErrFilePath: filepath.Join(dateStr, name),
	}, nil
	//
	//r := g.RequestFromCtx(ctx)
	//r.Response.ClearBuffer()
	//// 设置响应头，提供文件下载
	//r.Response.Header().Set("Content-Type", "application/octet-stream")
	//r.Response.Header().Set("Content-Disposition", "attachment; filename="+"customers.xlsx")
	//con, err := f.WriteToBuffer()
	//if err != nil {
	//	g.Log().Errorf(ctx, "生成文件失败:%+v", err)
	//	return nil, gerror.Newf("生成文件失败:%+v", err)
	//}
	//r.Response.Write(con)
	//r.Exit()
	//return nil, nil
}

// ImportSpu 分享码生成
func (t *SellerSkuImportLogic) ImportSpu(ctx context.Context) (*model.SellerImportOutput, error) {
	r := g.RequestFromCtx(ctx)

	file, fileHeader, err := r.FormFile("file")
	if file != nil {
		defer func(file multipart.File) {
			err := file.Close()
			if err != nil {
				g.Log().Errorf(ctx, "关闭文件失败:%+v", err)
			}
		}(file)
	}
	if err != nil {
		return nil, gerror.Newf("上传文件失败: " + err.Error())
	}

	if err := t.checkFile(fileHeader); err != nil {
		return nil, err
	}

	excelFile, errOpenReader := excelize.OpenReader(file)
	if errOpenReader != nil {
		return nil, gerror.Newf("读取 Excel 文件失败: " + errOpenReader.Error())
	}

	// 读取第一个工作表的数据
	rows, errGetRows := excelFile.GetRows("Sheet1")
	if errGetRows != nil {
		return nil, gerror.Newf("读取 Excel 文件失败: " + errGetRows.Error())
	}
	g.Log().Warning(ctx, rows)
	// todo 开源版本不支持
	//l := NewImportSkuLogic(rows)
	//
	//if errImport := l.ValidExcelHeader(ctx); errImport != nil {
	//	return nil, errImport
	//}
	//if err := l.Import(ctx); err != nil {
	//	return nil, err
	//}
	//if l.IsSuccess(ctx) {
	//	return nil, nil
	//}
	//
	//ret := l.GetErrAndReturn(ctx)
	//
	//res, errSaveErrExcel := t.saveErrExcel(ctx, ret)
	//if errSaveErrExcel != nil {
	//	g.Log().Errorf(ctx, "saveErrExcel err:%+v", errSaveErrExcel)
	//	return nil, errSaveErrExcel
	//}
	//return res, nil

	return nil, nil
}

func (t *SellerSkuImportLogic) checkFile(fh *multipart.FileHeader) error {
	// 上传文件后缀
	suffix := gstr.SubStrRune(fh.Filename, gstr.PosRRune(fh.Filename, ".")+1, gstr.LenRune(fh.Filename)-1)
	// 允许上传文件后缀
	extList := []string{"xlsx"}
	// 是否验证通过
	isValid := false
	for _, v := range extList {
		// 对比文件后缀
		if gstr.Equal(strings.ToLower(suffix), v) {
			isValid = true
			break
		}
	}

	if !isValid {
		return gerror.New("文件格式不合法,只支持" + gstr.Join(extList, ",") + "格式")
	}
	fileSize := int64(1024 * 1024 * 10)
	if fh.Size >= fileSize {
		return gerror.New("文件大小不能超过10M")
	}
	return nil
}
