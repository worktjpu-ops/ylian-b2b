package store

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreSetup struct{}

func init() {
	service.RegisterStoreSetup(NewStoreSetup())
}

func NewStoreSetup() *sStoreSetup {
	return &sStoreSetup{}
}

// Get 查询一条记录
func (s *sStoreSetup) Get(ctx context.Context, id any) (out *entity.StoreSetup, err error) {
	var entities []*entity.StoreSetup
	entities, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		return entities[0], nil
	}

	return nil, nil
}

// Gets 读取多条兑换码
func (s *sStoreSetup) Gets(ctx context.Context, id any) (list []*entity.StoreSetup, err error) {
	list, err = dao.StoreSetup.Gets(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, v := range list {
		if errScan := gconv.Scan(v.OrderProcess, &v.OrderProcessVo); errScan != nil {
			return nil, errScan
		}
		if errScan := gconv.Scan(v.ReturnProcess, &v.ReturnProcessVo); errScan != nil {
			return nil, errScan
		}
	}
	return list, nil
}

// Find 查询数据
func (s *sStoreSetup) Find(ctx context.Context, in *do.StoreSetupListInput) (out []*entity.StoreSetup, err error) {
	out, err = dao.StoreSetup.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreSetup) List(ctx context.Context, in *do.StoreSetupListInput) (out *do.StoreSetupListOutput, err error) {
	out, err = dao.StoreSetup.List(ctx, in)

	return out, err
}

// Save 新增
func (s *sStoreSetup) Save(ctx context.Context, in *do.StoreSetup) error {
	_, err := dao.StoreSetup.Save(ctx, in)
	return err
}

// Remove 删除多条记录模式
func (s *sStoreSetup) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreSetup.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

func (s *sStoreSetup) GetOrderMustProcess(ctx context.Context) []uint {
	return []uint{
		consts.ORDER_STATE_WAIT_PAY,
		//consts.ORDER_STATE_WAIT_REVIEW, // 可配
		//consts.ORDER_STATE_WAIT_FINANCE_REVIEW,// 可配
		//consts.ORDER_STATE_PICKING,
		consts.ORDER_STATE_WAIT_SHIPPING,
		consts.ORDER_STATE_SHIPPED,
		consts.ORDER_STATE_FINISH,
	}
}
