package store

import (
	"bytes"
	"context"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/gogf/gf/v2/util/gvalid"
	"github.com/xuri/excelize/v2"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/fyexcel"
)

var (
	customerCertTable fyexcel.TableMeta = fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{
				Key:        "storeId",
				Header:     "客户ID",
				Desc:       "系统模板数据，只用于查看，不允许修改",
				Eg:         []string{"1", "2"},
				IsRequired: true,
				Rule: map[string]string{
					"rule": "required|i_store_id",
					"msg":  "请输入客户ID",
				},
				ColWidth: 25,
			},
			{
				Key:        "storeName",
				Header:     "客户名称",
				Desc:       "系统模板数据，只用于查看，不允许修改",
				Eg:         []string{"店铺A", "店铺B"},
				IsRequired: true,
				Rule:       nil,
				ColWidth:   25,
			},
			{
				Key:        "phone",
				Header:     "认证状态",
				Desc:       "系统模板数据，只用于查看，不允许修改；只有未认证的数据才允许导入认证信息",
				Eg:         []string{"未认证", "认证中"},
				IsRequired: true,
				Rule:       nil,
				ColWidth:   25,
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
	CustomerCertImportLogic struct {
	}
)

func NewCustomerCertImportLogic() *CustomerCertImportLogic {
	return &CustomerCertImportLogic{}
}

// DownloadTpl 下载Excel模板
func (t *CustomerCertImportLogic) DownloadTpl(ctx context.Context, in *model.SearchCustomerListInput) error {
	sheetName := "Sheet1"
	table := customerCertTable
	table.IsExport = true
	export := fyexcel.NewTableExport(table)
	in.Page = 1
	in.Size = 10000

	list, errList := service.StoreCustomer().GetListForSeller(ctx, in)
	if errList != nil {
		return errList
	}
	storeCertMsg := map[model.StoreCertEnum]string{
		consts.StoreCertNoCert:     "未认证",
		consts.StoreCertWaitCert:   "认证中", //初次认证中
		consts.StoreCertWaitReCert: "认证中", //重新认证中
		consts.StoreCertCertPassed: "已认证", //已认证
	}
	if len(list.Items) > 0 {
		rows := make([][]interface{}, 0, len(list.Items))
		for _, v := range list.Items {
			certMsg := "未认证"
			if msg, ok := storeCertMsg[model.StoreCertEnum(v.BuyerStoreInfo.StoreCertId)]; ok {
				certMsg = msg
			}
			rows = append(rows, []interface{}{
				gvar.New(v.BuyerStore.StoreId).String(),
				v.BuyerStore.StoreName,
				certMsg,
			})
		}
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "customer_cert_tpl.xlsx"); err != nil {
		return err
	}
	return nil
}

func (t *CustomerCertImportLogic) DownloadErrReport(ctx context.Context, fileName string) error {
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
func (t *CustomerCertImportLogic) saveErrExcel(ctx context.Context, rows [][]string) (*model.SellerImportOutput, error) {
	sheetName := "Sheet1"
	f := excelize.NewFile()
	if err := customerCertTable.InitExcel(ctx, &f, sheetName); err != nil {
		return nil, err
	}

	for i, row := range rows {
		for j, cell := range row {
			col, err := excelize.CoordinatesToCellName(j+1, i+1)

			if err != nil {
				return nil, err
			}

			if err := f.SetCellValue(sheetName, col, cell); err != nil {
				g.Log().Errorf(ctx, "SetRow err:%+v", err)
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

// Import 分享码生成
func (t *CustomerCertImportLogic) Import(ctx context.Context) (*model.SellerImportOutput, error) {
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
	l := NewImportCustomerCertLogic(rows)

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

func (t *CustomerCertImportLogic) checkFile(fh *multipart.FileHeader) error {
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
	ImportCustomerCertLogic struct {
		rows    [][]string
		errRows [][]string
		data    []*CertRow
	}
	CertRow struct {
		raw      CertRawRow
		err      []string
		isCert   bool
		isHeader bool
		data     *model.CustomerCertEditInput
	}

	CertRawRow []string
)

func (t *CertRawRow) GetCol(key string) string {
	if t == nil {
		return ""
	}
	index, err := customerCertTable.GetIndexByKey(key)
	if err != nil {
		panic(err)
	}
	return (*t)[index]
}
func (t *CertRawRow) GetStoreName() string {
	return t.GetCol("storeName")
}
func (t *CertRawRow) GetStoreId() string {
	return t.GetCol("storeId")
}
func (t *CertRawRow) GetLegalPerson() string {
	return t.GetCol("legalPerson")
}
func (t *CertRawRow) GetIdcard() string {
	return t.GetCol("idcard")
}

func NewImportCustomerCertLogic(rows [][]string) *ImportCustomerCertLogic {
	gvalid.RegisterRule("i_store_id", RuleStoreIdRule)
	gvalid.RegisterRule("i_legal_person", RuleLegalPersonRule)
	gvalid.RegisterRule("i_idcard", RuleIdcardRule)

	return &ImportCustomerCertLogic{rows: rows, errRows: make([][]string, len(rows))}
}

func (t *ImportCustomerCertLogic) Import(ctx context.Context) error {

	t.data = make([]*CertRow, len(t.rows))
	for i := range t.rows {
		t.data[i] = &CertRow{
			raw:      customerCertTable.FormatRaw(ctx, t.rows[i]),
			err:      make([]string, 0),
			isCert:   false,
			isHeader: false,
			data:     nil,
		}
		if i < customerCertTable.HeaderNum {
			t.data[i].isHeader = true
		}
	}
	if errImport := customerCertTable.ValidExcelHeader(ctx, t.rows); errImport != nil {
		return errImport
	}
	if err := t.validExcelData(ctx); err != nil {
		return err
	}
	if err := t.renderRawToData(ctx); err != nil {
		return err
	}
	if err := t.checkIsCert(ctx); err != nil {
		return err
	}
	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 || t.data[i].isCert {
			continue
		}
		g.Log().Warningf(ctx, "%#v", *t.data[i].data)

		errSave := service.StoreCustomer().EditCertInfo(ctx, t.data[i].data)
		if errSave != nil {
			t.data[i].err = append(t.data[i].err, errSave.Error())
		}
	}
	return nil
}

func (t *ImportCustomerCertLogic) checkIsCert(ctx context.Context) error {
	storeIdList := make([]uint, 0, 10)
	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 {
			continue
		}
		storeIdList = append(storeIdList, gvar.New(t.data[i].raw.GetStoreId()).Uint())
	}
	if len(storeIdList) == 0 {
		return nil
	}
	storeInfoMp, errStoreInfo := service.StoreInfo().GetStoreInfoVoMap(ctx, storeIdList)
	if errStoreInfo != nil {
		return errStoreInfo
	}

	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 {
			continue
		}
		if v, ok := storeInfoMp[gvar.New(t.data[i].raw.GetStoreId()).Uint()]; ok {
			if model.StoreCertEnum(v.StoreCertId) == consts.StoreCertCertPassed {
				t.data[i].isCert = true
				t.data[i].err = append(t.data[i].err, "客户已认证")
			} else if model.StoreCertEnum(v.StoreCertId) > consts.StoreCertNoCert {
				t.data[i].isCert = true
				t.data[i].err = append(t.data[i].err, "客户正在认证中")
			}
		}
	}
	return nil
}
func (t *ImportCustomerCertLogic) renderRawToData(ctx context.Context) error {
	for i := range t.data {
		if t.data[i].isHeader || len(t.data[i].err) > 0 || t.data[i].isCert {
			continue
		}
		vo := &model.CustomerCertEditInput{
			StoreId:      service.BizCtx().GetStoreId(ctx),
			BuyerStoreId: gvar.New(t.data[i].raw.GetStoreId()).Uint(),
			SellerCustomerCert: model.SellerCustomerCert{
				LegalLicenceFrontUrl:   "",
				LegalLicenceBackUrl:    "",
				CompanyLegalPerson:     t.data[i].raw.GetLegalPerson(),
				CompanyIdcard:          t.data[i].raw.GetIdcard(),
				CompanyDoorheadPhoto:   "",
				CompanyBusinessLicense: "",
			},
		}

		t.data[i].data = vo
	}
	return nil
}

// IsSuccess 检查是否导入完全成功
func (t *ImportCustomerCertLogic) IsSuccess(ctx context.Context) bool {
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
func (t *ImportCustomerCertLogic) GetErrAndReturn(ctx context.Context) [][]string {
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
func (t *ImportCustomerCertLogic) validExcelData(ctx context.Context) error {
	for i := range t.data {
		if t.data[i].isHeader {
			continue
		}
		for n := range t.data[i].raw {
			rule, errGetRuleByIndex := customerCertTable.GetRuleByIndex(n)
			if errGetRuleByIndex != nil {
				return errGetRuleByIndex
			}
			if rule == nil {
				continue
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

func RuleStoreIdRule(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return gerror.New("客户ID格式错误")
	}
	reg := regexp.MustCompile(`^[0-9]{1,10}$`)
	if !reg.Match(in.Value.Bytes()) {
		return gerror.New("客户ID格式错误")
	}
	return nil
}
