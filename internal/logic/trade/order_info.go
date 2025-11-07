package trade

import (
	"context"
	"sort"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/utility/array"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderInfo struct{}

func init() {
	service.RegisterOrderInfo(NewOrderInfo())
}

func NewOrderInfo() *sOrderInfo {
	return &sOrderInfo{}
}

// Get 读取订单
func (s *sOrderInfo) Get(ctx context.Context, id any) (out *entity.OrderInfo, err error) {
	var list []*entity.OrderInfo
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sOrderInfo) Gets(ctx context.Context, id any) (list []*entity.OrderInfo, err error) {
	err = dao.OrderInfo.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderInfo) Find(ctx context.Context, in *do.OrderInfoListInput) (out []*entity.OrderInfo, err error) {
	out, err = dao.OrderInfo.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderInfo) List(ctx context.Context, in *do.OrderInfoListInput) (out *do.OrderInfoListOutput, err error) {
	out, err = dao.OrderInfo.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderInfo) Add(ctx context.Context, in *do.OrderInfo) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderInfo.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderInfo) Edit(ctx context.Context, in *do.OrderInfo) (affected int64, err error) {
	_, err = dao.OrderInfo.Edit(ctx, in.OrderId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderInfo) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderInfo.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// IfCancel 是否可以取消
func (s *sOrderInfo) IfCancel(ctx context.Context, orderStateId uint) bool {
	orderStates := map[uint]struct{}{
		consts.ORDER_STATE_WAIT_PAY:            {},
		consts.ORDER_STATE_WAIT_REVIEW:         {},
		consts.ORDER_STATE_WAIT_FINANCE_REVIEW: {},
		consts.ORDER_STATE_PICKING:             {},
		consts.ORDER_STATE_WAIT_SHIPPING:       {},
	}
	//return array.InArray(orderStates, in.OrderStateId) && in.OrderStateId  == consts.ORDER_PAID_STATE_NO
	if _, ok := orderStates[orderStateId]; ok {
		return true
	}
	return false
}

// IfReturn 是否可以退货
func (s *sOrderInfo) IfReturn(ctx context.Context, orderStateId, orderIsPaid uint) bool {
	orderStates := []uint{
		consts.ORDER_STATE_SHIPPED,
		consts.ORDER_STATE_RECEIVED,
		consts.ORDER_STATE_FINISH,
	}
	return array.InArray(orderStates, orderStateId) && orderIsPaid == consts.ORDER_PAID_STATE_YES
}

// IfShipping 是否可以发货
func (s *sOrderInfo) IfShipping(ctx context.Context, orderStateId uint) bool {
	return orderStateId == consts.ORDER_STATE_WAIT_SHIPPING || orderStateId == consts.ORDER_STATE_PICKING
}

// GetNextOrderStateId 读取订单状态流程配置
func (s *sOrderInfo) GetNextOrderStateId(ctx context.Context, info *entity.OrderInfo) (uint, error) {
	//return service.ConfigBase().GetNextOrderStateId(ctx, info.OrderStateId)
	process := make([]uint, 0)
	if err := gconv.Scan(info.StateProcess, &process); err != nil {
		return 0, err
	}
	index := array.ArraySearch(process, info.OrderStateId)

	if index == -1 {
		return 0, gerror.New("订单当前状态配置数据有误！")
	}
	//最后一个
	if len(process) == index+1 {
		return consts.ORDER_STATE_FINISH, nil
	} else {
		return process[index+1], nil
	}
}

// GetPreOrderStateId 读取订单状态流程配置
func (s *sOrderInfo) GetPreOrderStateId(ctx context.Context, info *entity.OrderInfo) (uint, error) {
	//return service.ConfigBase().GetNextOrderStateId(ctx, info.OrderStateId)
	process := make([]uint, 0)
	if err := gconv.Scan(info.StateProcess, &process); err != nil {
		return 0, err
	}
	index := array.ArraySearch(process, info.OrderStateId)

	if index == -1 {
		return 0, gerror.New("订单当前状态配置数据有误！")
	}
	//最后一个
	if index == 0 {
		return consts.ORDER_STATE_WAIT_PAY, nil
	} else {
		return process[index-1], nil
	}
}

// GetOrderStateProcess 读取订单状态流程配置
func (s *sOrderInfo) GetOrderStateProcess(ctx context.Context, storeId uint) ([]uint, error) {
	// 是否开启WTS
	setup, err := service.StoreSetup().Get(ctx, storeId)
	if err != nil {
		return nil, err
	}
	isWts := true

	must := service.StoreSetup().GetOrderMustProcess(ctx)
	if setup != nil {
		must = setup.OrderProcessVo
		isWts = setup.IsWts
	}
	process := make([]uint, 0)
	for _, v := range must {
		isExists := false
		for _, vv := range global.StateIdRow {
			if vv == v {
				isExists = true
			}
		}
		if !isExists {
			continue
		}
		if !isWts && v == consts.ORDER_STATE_PICKING {
			//continue
		}
		process = append(process, v)
	}
	sort.Slice(process, func(i, j int) bool {
		return process[i] < process[j]
	})
	return process, nil
}
