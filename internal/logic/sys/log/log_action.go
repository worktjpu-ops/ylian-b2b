package log

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sLogAction struct {
}

func init() {
	service.RegisterLogAction(NewLogAction())
}

func NewLogAction() *sLogAction {
	return &sLogAction{}
}

// List 分页读取
func (s *sLogAction) List(ctx context.Context, in *model.LogActionListInput) (out *model.LogActionListOutput, err error) {
	return dao.LogAction.List(ctx, &in.BaseList, in.Where)
}

// GetRelatedList 获取关联 id 相关的操作日志
func (s *sLogAction) GetRelatedList(ctx context.Context, in *model.LogActionRelatedListInput) (out *model.LogActionRelatedListOutput, err error) {
	out = &model.LogActionRelatedListOutput{Items: make([]*model.LogActionVo, 0)}
	err = dao.LogAction.Filter(ctx, &ml.BaseList{
		Sidx: dao.LogAction.Columns().ActionTime,
		Sort: "desc",
	}, in).Scan(&out.Items)
	if err != nil {
		return nil, err
	}
	for i := range out.Items {
		out.Items[i].ActionName = s.getMsgByActId(out.Items[i].ActionId)
		out.Items[i].ResultStr = s.getMsgByResult(out.Items[i].Result)
	}
	return out, nil
}

func (s *sLogAction) getMsgByActId(actionId string) string {
	return consts.LogAct2Msg[actionId]
}
func (s *sLogAction) getMsgByResult(b bool) string {
	if b {
		return "成功"
	} else {
		return "失败"
	}
}

func (s *sLogAction) operateLog(ctx context.Context, action *do.LogAction) error {
	r := ghttp.RequestFromCtx(ctx)
	if r != nil {
		action.Url = r.URL.Path
		action.Method = r.Method
		action.Ip = r.GetClientIp()
	}
	user := service.BizCtx().GetUser(ctx)
	if user != nil {
		action.UserId = user.UserId
		action.UserAccount = user.UserAccount
		action.Username = user.UserNickname
		action.StoreId = user.StoreId
	}
	_, err := dao.LogAction.Add(ctx, action)
	return err
}

// Record 记录操作日志
func (s *sLogAction) Record(ctx context.Context, in *model.LogActionInput) error {
	action := &do.LogAction{
		ActionId:     in.ActionId,
		ActionTypeId: in.ActionTypeId,
		Desc:         in.Desc,
		Result:       in.Result,
		TraceId:      gtrace.GetTraceID(ctx),
	}
	if in.ActionTime != nil {
		action.ActionTime = in.ActionTime
	} else {
		action.ActionTime = gtime.Now()
	}
	if in.Ext != nil {
		action.Ext = gconv.String(in.Ext)
	}
	if in.Request != nil {
		action.Request = gconv.String(in.Request)
	}
	if in.Response != nil {
		action.Response = gconv.String(in.Response)
	}
	if in.RelatedId != nil {
		action.RelatedId = gconv.String(in.RelatedId)
	}

	return s.operateLog(ctx, action)
}

// Success 记录操作日志成功 descAndRelatedId ext ...
func (s *sLogAction) Success(ctx context.Context, actionId, actionTypeId string, descAndRelatedIdExt ...any) error {
	var (
		desc          = ""
		relatedId any = nil
		ext       any = nil
	)
	if len(descAndRelatedIdExt) > 0 {
		desc = gconv.String(descAndRelatedIdExt[0])
	}
	if len(descAndRelatedIdExt) > 1 {
		relatedId = descAndRelatedIdExt[1]
	}
	if len(descAndRelatedIdExt) > 2 {
		ext = descAndRelatedIdExt[2]
	}
	return s.Record(ctx, &model.LogActionInput{
		ActionId:     actionId,
		ActionTypeId: actionTypeId,
		RelatedId:    relatedId,
		Desc:         desc,
		Result:       true,
		Ext:          ext,
	})
}

func (s *sLogAction) Fail(ctx context.Context, actionId, actionTypeId string, descAndRelatedIdExt ...any) error {
	var (
		desc          = ""
		relatedId any = nil
		ext       any = nil
	)
	if len(descAndRelatedIdExt) > 0 {
		desc = gconv.String(descAndRelatedIdExt[0])
	}
	if len(descAndRelatedIdExt) > 1 {
		relatedId = descAndRelatedIdExt[1]
	}
	if len(descAndRelatedIdExt) > 2 {
		ext = descAndRelatedIdExt[2]
	}
	return s.Record(ctx, &model.LogActionInput{
		ActionId:     actionId,
		ActionTypeId: actionTypeId,
		RelatedId:    relatedId,
		Desc:         desc,
		Result:       false,
		Ext:          ext,
	})
}
