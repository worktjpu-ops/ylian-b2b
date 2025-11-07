package log

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/grpool"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/mileusna/useragent"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sLogError struct {
	Pool *grpool.Pool
}

func init() {
	service.RegisterLogError(NewLogError())
}

func NewLogError() *sLogError {
	return &sLogError{}
}

// List 分页读取
func (s *sLogError) List(ctx context.Context, in *do.LogErrorListInput) (out *do.LogErrorListOutput, err error) {
	out, err = dao.LogError.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sLogError) Add(ctx context.Context, in *do.LogError) (lastInsertId int64, err error) {
	lastInsertId, err = dao.LogError.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// OperateAccess  异步记录日志
func (s *sLogError) Error(ctx context.Context, msg string, errType uint) {
	r := g.RequestFromCtx(ctx)
	now := gtime.Now()
	//u, _ := url.Parse(r.RequestURI)
	//user := service.BizCtx().GetUser(r.GetCtx())

	//var userId uint = 0
	var AccessClientId string = ""
	//
	//if !g.IsEmpty(user) {
	//	userId = user.UserId
	//} else {
	//}

	ua := useragent.Parse(r.UserAgent())

	// 获取浏览器名称和版本号
	browserName := ua.Name
	browserVersion := ua.Version
	fmt.Println("Browser:", browserName, browserVersion)

	// 获取操作系统名称
	osName := ua.OS
	fmt.Println("Operating System:", osName)

	AccessClientId = r.GetSessionId()

	action := do.LogError{
		LogErrorType: errType,              // 日志类型
		LogErrorName: r.URL,                // 日志名称
		LogErrorLine: AccessClientId,       // 日志文件
		LogErrorTime: now.Time,             // 日志时间
		LogErrorInfo: msg,                  // 日志内容
		LogErrorDate: now,                  // 日志日期
		LogTime:      now.TimestampMilli(), // 日志时间
	}

	s.Pool.Add(r.GetCtx(), func(ctx context.Context) {
		//写入日志数据
		s.Add(r.GetCtx(), &action)
	})
}
