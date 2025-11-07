package jobs

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

const (
	QueueOrderCreated       = "order:created"
	QueueOrderTimeoutCancel = "order:cancel"
)

type OrderJob struct {
	queue   string
	delay   time.Duration
	orderId string
}

func (j *OrderJob) Queue() string {
	return j.queue
}

func (j *OrderJob) Delay() time.Duration {
	return j.delay
}

type OrderCreated struct {
	OrderJob
}

// Fire 执行任务
func (j *OrderCreated) Fire(ctx context.Context, orderId string) error {
	var order *entity.OrderBase
	// 查询是否支付
	err := dao.OrderBase.Ctx(ctx).
		Fields(dao.OrderBase.Columns().OrderId, dao.OrderBase.Columns().OrderStateId, dao.OrderBase.Columns().CreatedAt).
		Where(dao.OrderBase.Columns().OrderStateId, consts.ORDER_STATE_WAIT_PAY).
		Where(dao.OrderBase.Columns().OrderId, orderId).
		Scan(&order)
	if err != nil {
		return err
	}
	if order == nil {
		return nil
	}
	// 没支付就丢到取消队列去
	if order.OrderStateId == consts.ORDER_STATE_WAIT_PAY {
		orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
		createdAt := order.CreatedAt
		o := time.Date(
			createdAt.Year(),
			time.Month(createdAt.Month()),
			createdAt.Day(),
			createdAt.Hour(),
			createdAt.Minute(),
			createdAt.Second(),
			createdAt.Nanosecond(),
			time.Local,
		)
		delay := orderAutoCancelTime - time.Since(o)
		return service.MQ().Dispatch(ctx, orderId, NewOrderTimeoutCancelJob(orderId, delay))
	}
	return nil
}

func (j *OrderCreated) Clone() service.IJob {
	return &OrderCreated{}
}

func (j *OrderCreated) String() string {
	return j.orderId
}

// Failed 最终失败回调
func (j *OrderCreated) Failed(ctx context.Context, orderId string, err error) {
	g.Log().Errorf(ctx, "OrderTimeoutCancelJob Failed, orderId: %s, err %s", orderId, err)
}

func NewOrderCreatedJob(orderId string) *OrderCreated {
	job := &OrderCreated{}
	job.queue = QueueOrderCreated
	job.orderId = orderId
	return job
}

// OrderTimeoutCancelJob 取消订单任务
type OrderTimeoutCancelJob struct {
	OrderJob
}

// Fire 执行任务
func (j *OrderTimeoutCancelJob) Fire(ctx context.Context, orderId string) error {
	var order *entity.OrderBase
	// 查询是否支付
	err := dao.OrderBase.Ctx(ctx).
		Where(dao.OrderBase.Columns().OrderStateId, consts.ORDER_STATE_WAIT_PAY).
		Where(dao.OrderBase.Columns().OrderId, orderId).
		Scan(&order)
	if err != nil {
		return err
	}
	// 如果订单不是待付款状态，则直接返回
	if order == nil {
		return nil
	}
	_, errorCancel := service.Order().Cancel(ctx, orderId, "订单支付超时，系统取消订单！")
	return errorCancel
}

func (j *OrderTimeoutCancelJob) Clone() service.IJob {
	return &OrderTimeoutCancelJob{}
}

func (j *OrderTimeoutCancelJob) String() string {
	return j.orderId
}

// Failed 最终失败回调
func (j *OrderTimeoutCancelJob) Failed(ctx context.Context, orderId string, err error) {
	g.Log().Errorf(ctx, "OrderTimeoutCancelJob Failed, orderId: %s, err %s", orderId, err)
}

func NewOrderTimeoutCancelJob(orderId string, delay time.Duration) *OrderTimeoutCancelJob {
	job := &OrderTimeoutCancelJob{}
	job.queue = QueueOrderTimeoutCancel
	job.delay = delay
	job.orderId = orderId
	return job
}
