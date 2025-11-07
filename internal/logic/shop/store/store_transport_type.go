package store

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sStoreTransportType struct{}

func init() {
	service.RegisterStoreTransportType(NewStoreTransportType())
}

func NewStoreTransportType() *sStoreTransportType {
	return &sStoreTransportType{}
}

// Find 查询数据
func (s *sStoreTransportType) Find(ctx context.Context, in *do.StoreTransportTypeListInput) (out []*entity.StoreTransportType, err error) {
	out, err = dao.StoreTransportType.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreTransportType) List(ctx context.Context, in *do.StoreTransportTypeListInput) (out *do.StoreTransportTypeListOutput, err error) {
	out, err = dao.StoreTransportType.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreTransportType) Add(ctx context.Context, in *do.StoreTransportType) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreTransportType.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreTransportType) Edit(ctx context.Context, in *do.StoreTransportType) (affected int64, err error) {
	_, err = dao.StoreTransportType.Edit(ctx, in.TransportTypeId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreTransportType) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreTransportType.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetFreight 获取配送区域信息及运费
func (s *sStoreTransportType) GetFreight(ctx context.Context, transportTypeId, districtId uint) (*model.StoreTransportItemVo, error) {

	if transportTypeId == 0 {
		return nil, nil
	}
	storeTransportType, err := dao.StoreTransportType.Get(ctx, transportTypeId)
	if err != nil {
		return nil, err
	}

	if storeTransportType == nil {
		return nil, nil
	}
	storeTransportItemVo := &model.StoreTransportItemVo{
		StoreTransportType: *storeTransportType,
	}

	// 全部免运费，任何地区都配送
	if storeTransportType.TransportTypeFree {
		storeTransportItemVo.Item = &entity.StoreTransportItem{
			TransportItemDefaultPrice: 0,
		}
		return storeTransportItemVo, nil
	}
	itemQuery := &do.StoreTransportItemListInput{
		Where: do.StoreTransportItem{TransportTypeId: transportTypeId},
	}

	if districtId > 0 {
		itemQuery.WhereExt = append(itemQuery.WhereExt, &ml.WhereExt{
			Column: dao.StoreTransportItem.Columns().TransportItemCityIds,
			Val:    []uint64{uint64(districtId)},
			Symbol: ml.FIND_IN_SET,
		})
	}

	storeTransportItem, errStoreTransportItem := dao.StoreTransportItem.FindOne(ctx, itemQuery)
	if errStoreTransportItem != nil {
		return nil, errStoreTransportItem
	}

	storeTransportItemVo.Item = storeTransportItem

	return storeTransportItemVo, nil
}

// CalFreight 运费计算
func (s *sStoreTransportType) CalFreight(ctx context.Context, transportTypeId, districtId uint, quantity float64, storeOrderTotal, postFreeMax float64) (*model.OrderFreightVo, error) {
	data := &model.OrderFreightVo{
		CanDelivery:    true,
		FreightFreeMin: postFreeMax,
		Freight:        0,
	}

	if transportTypeId == 0 {
		return nil, gerror.New("transportTypeId is wrong")
	}

	// 获取配送区域及运费
	storeTransportItemVo, err := s.GetFreight(ctx, transportTypeId, districtId)
	if err != nil {
		return nil, err
	}
	if storeTransportItemVo == nil {
		return nil, gerror.New("物流信息不存在")
	}
	if storeTransportItemVo.TransportTypeFree {
		return data, nil
	}
	item := storeTransportItemVo.Item

	// 不可售区域
	if storeTransportItemVo.Item == nil {
		data.CanDelivery = false
		return data, nil
	}

	// 可售区域
	transportTypeFreightFree := storeTransportItemVo.TransportTypeFreightFree
	data.FreightFreeMin = math.Max(postFreeMax, transportTypeFreightFree)

	if transportTypeFreightFree > 0 && storeOrderTotal >= transportTypeFreightFree {
		// 订单免运费
		return data, nil
	}
	// 默认运费
	data.Freight = item.TransportItemDefaultPrice

	addNum := math.Max(0, quantity-float64(item.TransportItemDefaultNum))
	if addNum > 0 && item.TransportItemAddNum > 0 {
		data.Freight += item.TransportItemAddPrice * (addNum / float64(item.TransportItemAddNum))
	}

	return data, nil

}
