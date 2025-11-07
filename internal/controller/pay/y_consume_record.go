package pay

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pay"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	AdminConsumeRecord = cAdminConsumeRecord{}
)

type cAdminConsumeRecord struct{}

func (c *cAdminConsumeRecord) Index(ctx context.Context, req *pay.AdminConsumeRecordReq) (res *pay.AdminConsumeRecordRes, err error) {
	in := &do.ConsumeRecordListInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if in.BaseList.Sidx == "" {
		in.BaseList.Sidx = dao.ConsumeRecord.Columns().RecordTime
		in.BaseList.Sort = ml.ORDER_BY_DESC
	}
	err = ml.ConvertReqToInputWhere(req, &in.Where, &in.WhereExt)
	if err != nil {
		return nil, err
	}
	if req.StartTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.ConsumeRecord.Columns().RecordTime,
			Val:    req.StartTime.UnixMilli(),
			Symbol: ml.GT,
		})
	}
	if req.EndTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.ConsumeRecord.Columns().RecordTime,
			Val:    req.EndTime.UnixMilli(),
			Symbol: ml.LE,
		})
	}
	out, err := service.ConsumeRecord().List(ctx, in)
	return (*pay.AdminConsumeRecordRes)(out), nil
}
