package trace

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"regexp"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gctx"
	"yinglianai.com/internal/model/entity"
)

const (
	CallTypeRequest = "request"
	CallTypeNotify  = "notify"
)

type RecordObserver func(context.Context, *entity.YopHistory)

var recordCh chan *entity.YopHistory
var observers []RecordObserver

func AddRecord(ctx context.Context, reqBody string, resp *http.Response) {
	if recordCh == nil {
		return
	}
	if resp == nil {
		return
	}

	respBodyContentBytes, _ := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewBuffer(respBodyContentBytes))
	respBodyContent, err := gtrace.SafeContentForHttp(respBodyContentBytes, resp.Header)
	if err != nil {
		g.Log().Errorf(ctx, "yeepay AddRecord respBodyContent err:%v", err)
		return
	}
	respBodyContent = regexp.MustCompile("[ \t\n]").ReplaceAllString(respBodyContent, "")

	record := &entity.YopHistory{
		TraceId:  gctx.CtxId(ctx),
		Method:   resp.Request.Method,
		Url:      resp.Request.URL.String(),
		ReqBody:  reqBody,
		ResBody:  respBodyContent,
		CallType: CallTypeRequest,
	}
	recordCh <- record
	return
}

func AddNotifyRecord(ctx context.Context, req *http.Request, context []byte) {
	if recordCh == nil {
		return
	}
	if context == nil {
		return
	}
	record := &entity.YopHistory{
		TraceId:  gctx.CtxId(ctx),
		Method:   req.Method,
		Url:      req.URL.String(),
		ReqBody:  string(context),
		ResBody:  "",
		CallType: CallTypeNotify,
	}
	recordCh <- record
}

func RegisterRecordObserver(o RecordObserver) {
	observers = append(observers, o)
}

func init() {
	go func() {
		ctx, span := gtrace.NewSpan(context.Background(), "recordYopHistory")
		defer span.End()
		recordCh = make(chan *entity.YopHistory, 1000)
		for record := range recordCh {
			newCtx := ctx
			if v, err := gtrace.WithTraceID(ctx, record.TraceId); err == nil {
				newCtx = v
			}
			for _, observer := range observers {
				observer(newCtx, record)
			}
		}
	}()
}
