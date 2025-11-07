package fyexcel

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/xuri/excelize/v2"
)

func NewTableExport(tableMeta TableMeta) *TableExport {
	return &TableExport{
		TableMeta: tableMeta,
		data:      make([][]interface{}, 0),
	}
}
func (t *TableExport) SetData(data [][]interface{}) {
	t.data = data
	t.SetDataRowNum(len(data))
}

// DownloadData 下载
func (t *TableExport) DownloadData(ctx context.Context, sheetName, fileName string) error {
	r := g.RequestFromCtx(ctx)

	f := excelize.NewFile()
	if err := t.InitExcel(ctx, &f, sheetName); err != nil {
		return err
	}

	if err := t.RenderMeta(ctx, &f, sheetName); err != nil {
		return err
	}

	dataRowStart := t.getDescRowEnd(ctx) + 1
	for i, row := range t.data {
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

	r.Response.ClearBuffer()
	// 设置响应头，提供文件下载
	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+fileName)
	con, err := f.WriteToBuffer()
	if err != nil {
		return gerror.Newf("下载失败:%+v", err)
	}
	r.Response.Write(con)
	r.Exit()

	return nil
}
