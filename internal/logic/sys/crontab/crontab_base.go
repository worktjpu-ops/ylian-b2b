package crontab

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/sys"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sCrontabBase struct{}

func init() {
	service.RegisterCrontabBase(New())
}

func New() *sCrontabBase {
	return &sCrontabBase{}
}

// CancelOverdueOrderJob 取消超时订单
func (s *sCrontabBase) CancelOverdueOrderJob(ctx context.Context) {
	ctx, span := gtrace.NewSpan(ctx, "CancelOverdueOrderJob")
	defer span.End()
	type orderVo struct {
		OrderId string `json:"order_id"`
	}
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)

	orderIds := make([]*orderVo, 0)
	err := dao.OrderBase.Ctx(ctx).
		Where(dao.OrderBase.Columns().OrderStateId, consts.ORDER_STATE_WAIT_PAY).
		WhereLT(dao.OrderBase.Columns().CreatedAt, gtime.Now().Add(-orderAutoCancelTime)).
		Scan(&orderIds)
	if err != nil {
		g.Log().Error(ctx, "CancelOverdueOrderJob", err)
		return
	}
	for _, orderId := range orderIds {
		var _, errorCancel = service.Order().Cancel(ctx, orderId.OrderId, "订单支付超时，系统取消订单！")
		if errorCancel != nil {
			g.Log().Warningf(ctx, "Order.Cancel %s err %e", orderId.OrderId, errorCancel)
		}
	}
}

// SettlementOrderJob 清算订单
func (s *sCrontabBase) SettlementOrderJob(ctx context.Context) {
	// todo 开源版本不支持
}

// CleanExcelErrReportJob 清理Excel错误报告
func (s *sCrontabBase) CleanExcelErrReportJob(ctx context.Context) {
	ctx, span := gtrace.NewSpan(ctx, "CleanExcelErrReportJob")
	defer span.End()
	// 获取当前时间
	now := time.Now()
	currentTime := now.Format("2006010215")

	// 将当前时间转换为整数
	currentTimeInt, err := strconv.Atoi(currentTime)
	if err != nil {
		g.Log().Errorf(ctx, "Error converting current time to integer: %v", err)
		return
	}
	fmt.Println(currentTimeInt)
	// 设置要删除的目录路径
	baseDir := filepath.Join("/app/data", "tmp", "excel")

	// 读取目录中的条目
	entries, errReadDir := os.ReadDir(baseDir)
	if errReadDir != nil {
		g.Log().Errorf(ctx, "Error reading directory: %v", errReadDir)
		return
	}

	// 遍历目录中的条目
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// 获取目录名
		dirName := entry.Name()

		// 检查目录名是否符合 Ymdh 格式
		if len(dirName) != len(currentTime) {
			continue
		}
		// 将目录名转换为整数
		dirTimeInt, err := strconv.Atoi(dirName)
		if err != nil {
			g.Log().Errorf(ctx, "Error converting directory name to integer: %v", err)
			continue
		}

		// 删除比当前时间小的目录
		if dirTimeInt < currentTimeInt {
			// 删除目录
			if err := os.RemoveAll(filepath.Join(baseDir, dirName)); err != nil {
				g.Log().Errorf(ctx, "Error deleting directory: %v", err)
				continue
			}
		}
	}
}

// Find 查询数据
func (s *sCrontabBase) Find(ctx context.Context, in *do.CrontabBaseListInput) (out []*entity.CrontabBase, err error) {
	out, err = dao.CrontabBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sCrontabBase) List(ctx context.Context, in *do.CrontabBaseListInput) (out *do.CrontabBaseListOutput, err error) {
	out, err = dao.CrontabBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sCrontabBase) Add(ctx context.Context, in *do.CrontabBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.CrontabBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sCrontabBase) Edit(ctx context.Context, in *do.CrontabBase) (affected int64, err error) {
	_, err = dao.CrontabBase.Edit(ctx, in.CrontabId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sCrontabBase) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.CrontabBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// EditState 编辑任务状态
func (s *sCrontabBase) EditState(ctx context.Context, req *sys.CrontabBaseEditStateReq) (res *sys.CrontabBaseEditStateRes, err error) {

	input := do.CrontabBase{}
	gconv.Scan(req, &input)

	var result, error = service.CrontabBase().Edit(ctx, &input)

	if error != nil {
		err = error
	}

	res = &sys.CrontabBaseEditStateRes{
		CrontabId: result,
	}

	return
}
