package fyexcel

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/xuri/excelize/v2"
)

// GetRuleByIndex 根据索引获取规则
func (t *TableMeta) GetRuleByIndex(i int) (map[string]string, error) {
	if i < 0 || i >= len(t.Meta) {
		return nil, gerror.Newf("[%d]index out of range", i)
	}
	return t.Meta[i].Rule, nil
}

// GetIndexByKey 获取(列名A,B,C...)索引
func (t *TableMeta) GetIndexByKey(key string) (int, error) {
	for i, v := range t.Meta {
		if v.Key == key {
			return i, nil
		}
	}
	return 0, gerror.Newf("[%s]key not found", key)
}

// GetColNameByKey 获取列名A,B,C...
func (t *TableMeta) GetColNameByKey(key string) (string, error) {
	for i, v := range t.Meta {
		if v.Key == key {
			colName, _ := excelize.ColumnNumberToName(i + 1)
			return colName, nil
		}
	}
	return "", gerror.Newf("[%s]key not found", key)
}

// GetErrColName 错误信息列
func (t *TableMeta) GetErrColName() (string, error) {
	colName, err := excelize.ColumnNumberToName(len(t.Meta) + 1)
	return colName, err
}

func (t *TableMeta) GetErrColWidth() int {
	return 50
}

// InitExcel 设置样式
func (t *TableMeta) InitExcel(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	_, _ = f.NewSheet(sheetName)
	// 表头样式
	id1, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 14, Color: "#0847C4"},
		Alignment: &excelize.Alignment{WrapText: true},
	})
	for i, m := range t.Meta {
		colName, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheetName, colName, colName, m.ColWidth)
		if m.IsRequired || t.IsExport {
			_ = f.SetCellStyle(sheetName, colName+"1", colName+"1", id1)
		}
	}

	if err := t.SetDescRowStyle(ctx, ff, sheetName); err != nil {
		return err
	}
	if err := t.SetDataRowStyle(ctx, ff, sheetName); err != nil {
		return err
	}
	if err := t.SetErrInfoColStyle(ctx, ff, sheetName); err != nil {
		return err
	}
	return nil
}

// RenderMeta 渲染元数据
func (t *TableMeta) RenderMeta(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff
	for x, m := range t.Meta {
		rowIndex := 1
		col, _ := excelize.CoordinatesToCellName(x+1, rowIndex)
		if err := f.SetCellValue(sheetName, col, m.Header); err != nil {
			g.Log().Errorf(ctx, "SetRow err:%+v", err)
		}
		if !t.IsNoShowDesc {
			rowIndex++
			col, _ = excelize.CoordinatesToCellName(x+1, rowIndex)
			if err := f.SetCellValue(sheetName, col, m.Desc); err != nil {
				g.Log().Errorf(ctx, "SetRow err:%+v", err)
			}
		}
		if !t.IsNoShowEg {
			rowIndex++
			for y, eg := range m.Eg {
				col, _ = excelize.CoordinatesToCellName(x+1, rowIndex+y)
				if err := f.SetCellValue(sheetName, col, eg); err != nil {
					g.Log().Errorf(ctx, "SetRow err:%+v", err)
				}
			}
		}
	}
	return nil
}

// ValidExcelHeader 检查参数
func (t *TableMeta) ValidExcelHeader(ctx context.Context, rows [][]string) error {
	header := rows
	if len(header) < t.HeaderNum || len(header[0]) != len(t.Meta) {
		return gerror.New("excel模板格式错误")
	}
	for i, m := range t.Meta {
		rowIndex := 0
		if strings.TrimSpace(header[rowIndex][i]) != m.Header {
			g.Log().Errorf(ctx, "excel模板格式错误[%s]!=[%s]", strings.TrimSpace(header[rowIndex][i]), m.Header)
			return gerror.New("excel模板格式错误")
		}
		if !t.IsNoShowDesc {
			rowIndex++
			if strings.TrimSpace(header[rowIndex][i]) != m.Desc {
				g.Log().Errorf(ctx, "excel模板格式错误[%s]!=[%s]", strings.TrimSpace(header[rowIndex][i]), m.Desc)
				return gerror.New("excel模板格式错误")
			}
		}
		if !t.IsNoShowEg {
			rowIndex++
			for k, v := range m.Eg {
				if strings.TrimSpace(header[rowIndex+k][i]) != v {
					g.Log().Errorf(ctx, "excel模板格式错误[%s]!=[%s]", strings.TrimSpace(header[rowIndex+k][i]), v)
					return gerror.New("excel模板格式错误")
				}
			}
		}
	}
	return nil
}

// SetErrInfoColStyle 错误信息列样式
func (t *TableMeta) SetErrInfoColStyle(ctx context.Context, ff **excelize.File, sheetName string) error {
	if t.IsExport {
		return nil
	}
	f := *ff
	colName, _ := excelize.ColumnNumberToName(len(t.Meta) + 1)
	_ = f.SetColWidth(sheetName, colName, colName, 50)

	id3, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "#f50a0a", Family: "微软雅黑"},
		Alignment: &excelize.Alignment{
			Horizontal: "left", Vertical: "top", WrapText: true,
		},
	})
	descRowEnd := t.getDescRowEnd(ctx)
	c1 := fmt.Sprintf("%s%d", colName, descRowEnd+1)
	c2 := fmt.Sprintf("%s%d", colName, t.getDataRowNum(ctx))
	_ = f.SetCellStyle(sheetName, c1, c2, id3)
	return nil
}

// SetDescRowStyle 设置描述行样式: 规则描述+案例
func (t *TableMeta) SetDescRowStyle(ctx context.Context, ff **excelize.File, sheetName string) error {
	if t.IsNoShowDesc && t.IsNoShowEg {
		return nil
	}
	f := *ff
	descRowStart := t.getDescRowStart(ctx)
	descRowEnd := t.getDescRowEnd(ctx)
	if !t.IsNoShowDesc {
		h := float64(130)
		if t.DescRowHeight > 0 {
			h = t.DescRowHeight
		}
		_ = f.SetRowHeight(sheetName, descRowStart, h) // 描述信息高度
	}
	// 描述信息，和案例样式
	id2, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "#909399", Family: "微软雅黑"},
		Alignment: &excelize.Alignment{
			Horizontal: "left", Vertical: "top", WrapText: true,
		},
	})
	_ = f.SetRowStyle(sheetName, descRowStart, descRowEnd, id2)

	return nil
}
func (t *TableMeta) getDescRowStart(ctx context.Context) int {
	descRowStart := 1
	if !t.IsNoShowDesc || !t.IsNoShowEg {
		descRowStart += 1
	}

	return descRowStart
}
func (t *TableMeta) getDescRowEnd(ctx context.Context) int {
	descRowEnd := 1
	if !t.IsNoShowDesc {
		descRowEnd += 1
	}
	if !t.IsNoShowEg {
		descRowEnd += len(t.Meta[0].Eg)
	}

	return descRowEnd
}

// SetDataRowStyle 正文样式样式
func (t *TableMeta) SetDataRowStyle(ctx context.Context, ff **excelize.File, sheetName string) error {
	f := *ff

	descRowEnd := t.getDescRowEnd(ctx)

	id3, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "#100f0f", Family: "微软雅黑"},
		Alignment: &excelize.Alignment{
			Horizontal: "left", Vertical: "top", WrapText: true,
		},
	})

	_ = f.SetRowStyle(sheetName, descRowEnd+1, t.getDataRowNum(ctx), id3)
	for i, m := range t.Meta {
		if m.Style == nil {
			continue
		}
		colName, _ := excelize.ColumnNumberToName(i + 1)
		id4, _ := f.NewStyle(m.Style)
		for n := descRowEnd + 1; n <= t.getDataRowNum(ctx); n++ {
			cell := fmt.Sprintf("%s%d", colName, n)
			_ = f.SetCellStyle(sheetName, cell, cell, id4)
		}
	}

	return nil
}
func (t *TableMeta) getDataRowNum(ctx context.Context) int {
	dataRowNum := 500
	if t.DataRowNum > 0 {
		dataRowNum = t.DataRowNum + dataRowNum
	}
	return dataRowNum
}
func (t *TableMeta) SetDataRowNum(num int) {
	t.DataRowNum = num
}
func (t *TableMeta) FormatRaw(ctx context.Context, in []string) []string {
	size := len(t.Meta)
	if len(in) == size {
		return in
	}
	if len(in) > size {
		return in[0:size]
	}
	in = append(in, make([]string, size-len(in))...)
	return in
}

// RenderMetaFromRowN 渲染元数据（从第N行开始，适用于非标准的前置总结行）
func (t *TableMeta) RenderMetaFromRowN(ctx context.Context, ff **excelize.File, sheetName string, row int) error {
	f := *ff
	for x, m := range t.Meta {
		rowIndex := row
		col, _ := excelize.CoordinatesToCellName(x+1, rowIndex)
		if err := f.SetCellValue(sheetName, col, m.Header); err != nil {
			g.Log().Errorf(ctx, "SetRow err:%+v", err)
		}
		if !t.IsNoShowDesc {
			rowIndex++
			col, _ = excelize.CoordinatesToCellName(x+1, rowIndex)
			if err := f.SetCellValue(sheetName, col, m.Desc); err != nil {
				g.Log().Errorf(ctx, "SetRow err:%+v", err)
			}
		}
		if !t.IsNoShowEg {
			rowIndex++
			for y, eg := range m.Eg {
				col, _ = excelize.CoordinatesToCellName(x+1, rowIndex+y)
				if err := f.SetCellValue(sheetName, col, eg); err != nil {
					g.Log().Errorf(ctx, "SetRow err:%+v", err)
				}
			}
		}
	}
	return nil
}
