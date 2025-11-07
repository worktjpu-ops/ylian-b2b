package fyexcel

import (
	"reflect"

	"github.com/xuri/excelize/v2"
)

type (
	TableMeta struct {
		Meta          []MetaCol
		HeaderNum     int     // 表头行数
		IsNoShowDesc  bool    // 是否不显示描述
		IsNoShowEg    bool    // 是否不显示示例
		IsExport      bool    // 是否导出
		DescRowHeight float64 // 描述行高度
		DataRowNum    int     // 数据行数
	}
	MetaCol struct {
		Key        string            // 数据名称
		Header     string            // excel 表头
		Desc       string            // col 描述
		Eg         []string          // col 示例
		IsRequired bool              // 是否必填
		Rule       map[string]string // 校验规则
		ColWidth   float64           // 列宽
		Style      *excelize.Style   // 自定义格式
		Kind       reflect.Kind
	}
	TableExport struct {
		TableMeta
		data [][]interface{}
	}
)
