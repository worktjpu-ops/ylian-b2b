package store

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/gogf/gf/v2/util/gvalid"
	"github.com/xuri/excelize/v2"
	"yinglianai.com/internal/consts"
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
	customerTable fyexcel.TableMeta = fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{
				Key:        "storeName",
				Header:     "客户名称*",
				Desc:       "必填，不允许输入特殊字符",
				Eg:         []string{"店铺A", "店铺B"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|y_store_name",
					"msg":  "请输入客户名称",
				},
				ColWidth: 25,
			},
			{
				Key:        "phone",
				Header:     "联系电话*",
				Desc:       "必填，必须是手机格式，如：15834727786",
				Eg:         []string{"15834727786", "15834727782"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|phone",
					"msg":  "请输入联系电话|联系电话格式错误",
				},
				ColWidth: 25,
			},
			{
				Key:        "storeType",
				Header:     "客户属性*",
				Desc:       "必填，必须输入'门店'或者'集团'*",
				Eg:         []string{"门店", "集团"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|in:门店,集团",
					"msg":  "请输入客户属性|客户属性必须输入'门店'或者'集团'",
				},
				ColWidth: 20,
			},
			{
				Key:        "contacter",
				Header:     "联系人",
				Desc:       "非必填，不能包含特殊字符",
				Eg:         []string{"张三", ""},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_contacter",
					"msg":  "",
				},
				ColWidth: 25,
			},
			{
				Key:        "storeNumber",
				Header:     "客户编码",
				Desc:       "非必填，不能包含特殊字符",
				Eg:         []string{"KH000000001", "KH000000002"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_store_number",
					"msg":  "",
				},
				ColWidth: 25,
			},
			{
				Key:        "isEnableCert",
				Header:     "是否开启认证",
				Desc:       "非必填，选择是否开启认证，默认否，开启后就可以帮助客户认证",
				Eg:         []string{"是", "否"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|in:是,否",
					"msg":  "请输入是否开启认证|是否开启认证必须输入'是'或者'否'",
				},
				ColWidth: 25,
			},
			{
				Key:        "legalPerson",
				Header:     "公司法人",
				Desc:       "非必填，用于认证，不能包含特殊字符",
				Eg:         []string{"张大彪", "李德胜"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_legal_person",
					"msg":  "",
				},
				ColWidth: 25,
			},
			{
				Key:        "idcard",
				Header:     "法人身份证",
				Desc:       "非必填，用于认证，请输入正确的身份证号",
				Eg:         []string{"412728202402041214", "412728202402041215"},
				IsRequired: false,
				Rule: map[string]string{
					"rule": "i_idcard",
					"msg":  "",
				},
				ColWidth: 25,
			},
		},
		HeaderNum:     4,
		IsNoShowDesc:  false,
		IsNoShowEg:    false,
		DescRowHeight: 80,
		DataRowNum:    500,
	}
)

type (
	SellerCustomerImportLogic struct {
	}
)

func NewSellerCustomerImportLogic() *SellerCustomerImportLogic {
	return &SellerCustomerImportLogic{}
}

func (t *SellerCustomerImportLogic) injectStoreType(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	colName, errGetColNameByKey := customerTable.GetColNameByKey("storeType")
	if errGetColNameByKey != nil {
		return errGetColNameByKey
	}
	sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)

	dv4 := excelize.NewDataValidation(true)
	dv4.SetSqref(sqRef)
	_ = dv4.SetDropList([]string{"门店", "集团"})
	dv4.SetError(excelize.DataValidationErrorStyleStop, "错误", "客户属性只能选择“门店”/“集团”")
	if err := f.AddDataValidation(sheetName, dv4); err != nil {
		g.Log().Errorf(ctx, "SetRow err:%+v", err)
	}
	return nil
}
func (t *SellerCustomerImportLogic) injectIsEnableCert(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	colName, errGetColNameByKey := customerTable.GetColNameByKey("isEnableCert")
	if errGetColNameByKey != nil {
		return errGetColNameByKey
	}
	sqRef := fmt.Sprintf("%s3:%s%d", colName, colName, maxStyleNum)

	dv4 := excelize.NewDataValidation(true)
	dv4.SetSqref(sqRef)
	_ = dv4.SetDropList([]string{"是", "否"})
	dv4.SetError(excelize.DataValidationErrorStyleStop, "错误", "是否开启认证只能选择“是”/“否”")
	if err := f.AddDataValidation(sheetName, dv4); err != nil {
		g.Log().Errorf(ctx, "SetRow err:%+v", err)
	}
	return nil
}

// DownloadTpl 下载Excel模板
func (t *SellerCustomerImportLogic) DownloadTpl(ctx context.Context) error {
	r := g.RequestFromCtx(ctx)
	sheetName := "Sheet1"

	f := excelize.NewFile()
	if err := customerTable.InitExcel(ctx, &f, sheetName); err != nil {
		return err
	}

	if err3 := t.injectStoreType(ctx, &f, sheetName); err3 != nil {
		return err3
	}
	if err3 := t.injectIsEnableCert(ctx, &f, sheetName); err3 != nil {
		return err3
	}

	if err := customerTable.RenderMeta(ctx, &f, sheetName); err != nil {
		return err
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

func (t *SellerCustomerImportLogic) DownloadErrReport(ctx context.Context, fileName string) error {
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
func (t *SellerCustomerImportLogic) saveErrExcel(ctx context.Context, rows [][]string) (*model.SellerImportOutput, error) {
	sheetName := "Sheet1"
	f := excelize.NewFile()
	if err := customerTable.InitExcel(ctx, &f, sheetName); err != nil {
		return nil, err
	}

	if err3 := t.injectStoreType(ctx, &f, sheetName); err3 != nil {
		return nil, err3
	}
	if err3 := t.injectIsEnableCert(ctx, &f, sheetName); err3 != nil {
		return nil, err3
	}

	//id3, _ := f.NewStyle(&excelize.Style{
	//	Font: &excelize.Font{Size: 10, Color: "#f50a0a", Family: "微软雅黑"},
	//	Alignment: &excelize.Alignment{
	//		Horizontal: "left", Vertical: "top", WrapText: true,
	//	},
	//})
	//
	//hLen := len(rows[0])
	for i, row := range rows {
		for j, cell := range row {
			col, err := excelize.CoordinatesToCellName(j+1, i+1)

			if err != nil {
				return nil, err
			}

			if err := f.SetCellValue(sheetName, col, cell); err != nil {
				g.Log().Errorf(ctx, "SetRow err:%+v", err)
			}
			//if len(row) > hLen {
			//	//c := fmt.Sprintf("F%d", i+1)
			//	//_ = f.SetCellStyle(sheetName, c, c, id3)
			//}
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

// Import 分享码生成
func (t *SellerCustomerImportLogic) Import(ctx context.Context) (*model.SellerImportOutput, error) {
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
	g.Log().Warning(ctx, *fileHeader)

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
	l := NewImportCustomerLogic(rows)

	if err := l.Import(ctx); err != nil {
		return nil, err
	}
	if l.IsSuccess(ctx) {
		return nil, nil
	}

	ret := l.GetErrAndReturn(ctx)
	//return &model.SellerImportOutput{
	//	Msg: ret,
	//}, nil
	res, errSaveErrExcel := t.saveErrExcel(ctx, ret)
	if errSaveErrExcel != nil {
		g.Log().Errorf(ctx, "saveErrExcel err:%+v", errSaveErrExcel)
		return nil, errSaveErrExcel
	}
	return res, nil
}

func (t *SellerCustomerImportLogic) checkFile(fh *multipart.FileHeader) error {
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

type (
	ImportCustomerLogic struct {
		rows    [][]string
		errRows [][]string
		data    []*Row
	}
	Row struct {
		raw          RawRow
		err          []string
		isBind       bool
		isHeader     bool
		registerData *model.CustomerAddInput
	}

	RawRow []string
)

func (t *RawRow) GetCol(key string) string {
	if t == nil {
		return ""
	}
	index, err := customerTable.GetIndexByKey(key)
	if err != nil {
		panic(err)
	}
	return (*t)[index]
}
func (t *RawRow) GetStoreName() string {
	return t.GetCol("storeName")
}
func (t *RawRow) GetPhone() string {
	return t.GetCol("phone")
}
func (t *RawRow) GetStoreType() string {
	return t.GetCol("storeType")
}
func (t *RawRow) GetContacter() string {
	return t.GetCol("contacter")
}
func (t *RawRow) GetStoreNumber() string {
	return t.GetCol("storeNumber")
}
func (t *RawRow) GetIsEnableCert() string {
	return t.GetCol("isEnableCert")
}
func (t *RawRow) GetLegalPerson() string {
	return t.GetCol("legalPerson")
}
func (t *RawRow) GetIdcard() string {
	return t.GetCol("idcard")
}

func NewImportCustomerLogic(rows [][]string) *ImportCustomerLogic {
	registerRules()
	return &ImportCustomerLogic{rows: rows, errRows: make([][]string, len(rows))}
}

func (t *ImportCustomerLogic) Import(ctx context.Context) error {

	t.data = make([]*Row, len(t.rows))
	for i := range t.rows {
		t.data[i] = &Row{
			raw:          customerTable.FormatRaw(ctx, t.rows[i]),
			err:          make([]string, 0),
			isBind:       false,
			isHeader:     false,
			registerData: nil,
		}
		if i < headerEnd {
			t.data[i].isHeader = true
		}
	}
	if errImport := t.ValidExcelHeader(ctx); errImport != nil {
		return errImport
	}
	if err := t.validExcelData(ctx); err != nil {
		return err
	}
	if err := t.renderRawToRegisterData(ctx); err != nil {
		return err
	}
	if err := t.checkBind(ctx); err != nil {
		return err
	}
	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 || t.data[i].isBind {
			continue
		}
		g.Log().Warningf(ctx, "%#v", *t.data[i].registerData)
		errSave := service.StoreCustomer().AddCustomer(ctx, t.data[i].registerData)
		if errSave != nil {
			t.data[i].err = append(t.data[i].err, errSave.Error())
		}
	}
	return nil
}

func (t *ImportCustomerLogic) checkBind(ctx context.Context) error {
	phoneList := make([]string, 0, 10)
	phoneMp := make(map[string]uint, 10)
	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 {
			continue
		}
		phoneList = append(phoneList, t.data[i].raw.GetPhone())
	}
	if len(phoneList) > 0 {
		bindConnect, errUserBindConnect := service.UserBindConnect().Find(ctx, &do.UserBindConnectListInput{
			Where: do.UserBindConnect{
				BindId:   phoneList,
				UserType: consts.UserTypeBuyer,
			},
		})
		if errUserBindConnect != nil {
			return errUserBindConnect
		}
		for _, v := range bindConnect {
			phoneMp[v.BindId] = v.UserId
		}
	}
	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 {
			continue
		}
		if _, ok := phoneMp[t.data[i].raw.GetPhone()]; ok {
			t.data[i].isBind = true
			t.data[i].err = append(t.data[i].err, "客户已绑定")
		}
	}
	return nil
}
func (t *ImportCustomerLogic) renderRawToRegisterData(ctx context.Context) error {
	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 || t.data[i].isBind {
			continue
		}
		var vo = &model.CustomerAddInput{
			SellerCustomerAddBase: model.SellerCustomerAddBase{
				Phone:            t.data[i].raw.GetPhone(),
				CountryCode:      "+86",
				StoreType:        consts.StoreTypeBuyer,
				StoreName:        t.data[i].raw.GetStoreName(),
				CompanyContacter: t.data[i].raw.GetContacter(),
				StoreNumber:      t.data[i].raw.GetStoreNumber(),
			},
			IsCert:   false,
			Cert:     model.SellerCustomerCert{},
			StoreId:  service.BizCtx().GetStoreId(ctx),
			SellerId: service.BizCtx().GetUserId(ctx),
		}

		if t.data[i].raw.GetStoreType() == "集团" {
			vo.StoreType = consts.StoreTypeBuyerGroup
		}
		if t.data[i].raw.GetIsEnableCert() == "是" {
			vo.IsCert = true
			vo.Cert.CompanyLegalPerson = t.data[i].raw.GetLegalPerson()
			vo.Cert.CompanyIdcard = t.data[i].raw.GetIdcard()
		}
		t.data[i].registerData = vo
	}
	return nil
}

// ValidExcelHeader 检查参数
func (t *ImportCustomerLogic) ValidExcelHeader(ctx context.Context) error {
	return customerTable.ValidExcelHeader(ctx, t.rows)
}

// IsSuccess 检查是否导入完全成功
func (t *ImportCustomerLogic) IsSuccess(ctx context.Context) bool {
	ret := true
	for i := range t.data {
		if t.data[i].isHeader {
			continue
		}
		if len(t.data[i].err) > 0 {
			ret = false
			break
		}
	}
	return ret
}

// GetErrAndReturn 检查注册和绑定情况
func (t *ImportCustomerLogic) GetErrAndReturn(ctx context.Context) [][]string {
	ret := make([][]string, len(t.rows))
	for i := range t.data {
		ret[i] = t.data[i].raw
		if t.data[i].isHeader {
			continue
		}
		ret[i] = append(ret[i], strings.Join(t.data[i].err, " ; "))
	}
	return ret
}

// validExcelData 检查参数
func (t *ImportCustomerLogic) validExcelData(ctx context.Context) error {
	for i := range t.data {
		if t.data[i].isHeader {
			continue
		}
		for n := range t.data[i].raw {
			rule, errGetRuleByIndex := customerTable.GetRuleByIndex(n)
			if errGetRuleByIndex != nil {
				return errGetRuleByIndex
			}
			err := g.Validator().Rules(rule["rule"]).Messages(rule["msg"]).Data(t.data[i].raw[n]).Run(ctx)

			if err != nil {
				g.Log().Errorf(ctx, "excel数据格式错误: %s %s %v %v", rule["rule"], rule["msg"], t.data[i].raw[n], err)
				t.data[i].err = append(t.data[i].err, err.Error())
			}
		}
	}
	return nil
}

func registerRules() {
	gvalid.RegisterRule("i_contacter", RuleContacterRule)
	gvalid.RegisterRule("i_store_number", RuleStoreNumberRule)
	gvalid.RegisterRule("i_legal_person", RuleLegalPersonRule)
	gvalid.RegisterRule("i_idcard", RuleIdcardRule)
}

func RuleContacterRule(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 50 {
		return gerror.New("联系人的长度不能超过50")
	}
	reg := regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_]{1,50}$`)
	if !reg.Match(in.Value.Bytes()) {
		return gerror.New("联系人不能包含特殊字符")
	}
	return nil
}

func RuleStoreNumberRule(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 50 {
		return gerror.New("客户编码的长度不能超过50")
	}
	reg := regexp.MustCompile(`^[a-zA-Z0-9-_]{1,50}$`)
	if !reg.Match(in.Value.Bytes()) {
		return gerror.New("客户编码不能包含特殊字符")
	}
	return nil
}
func RuleLegalPersonRule(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 50 {
		return gerror.New("公司法人的长度不能超过50")
	}
	reg := regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_]{1,50}$`)
	if !reg.Match(in.Value.Bytes()) {
		return gerror.New("公司法人不能包含特殊字符")
	}
	return nil
}

func RuleIdcardRule(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}

	reg := regexp.MustCompile(`^\d{17}(\d|X)$`)
	if !reg.Match(in.Value.Bytes()) {
		return gerror.New("身份证号格式错误")
	}
	return nil
}
