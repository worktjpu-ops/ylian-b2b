package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sUserDeliveryAddress struct{}

func init() {
	service.RegisterUserDeliveryAddress(NewUserDeliveryAddress())
}

func NewUserDeliveryAddress() *sUserDeliveryAddress {
	return &sUserDeliveryAddress{}
}

// Get 读取用户地址
func (s *sUserDeliveryAddress) Get(ctx context.Context, id any) (out *entity.UserDeliveryAddress, err error) {
	var list []*entity.UserDeliveryAddress
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条用户地址
func (s *sUserDeliveryAddress) Gets(ctx context.Context, id any) (list []*entity.UserDeliveryAddress, err error) {
	err = dao.UserDeliveryAddress.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sUserDeliveryAddress) Find(ctx context.Context, in *do.UserDeliveryAddressListInput) (out []*entity.UserDeliveryAddress, err error) {
	out, err = dao.UserDeliveryAddress.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserDeliveryAddress) List(ctx context.Context, in *do.UserDeliveryAddressListInput) (out *do.UserDeliveryAddressListOutput, err error) {
	out, err = dao.UserDeliveryAddress.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserDeliveryAddress) Add(ctx context.Context, in *do.UserDeliveryAddress) (lastInsertId int64, err error) {
	errTX := dao.UserDeliveryAddress.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if g.NewVar(in.SsIsDefault).Bool() {
			_, err = dao.UserDeliveryAddress.EditWhere(ctx,
				&do.UserDeliveryAddressListInput{
					Where: do.UserDeliveryAddress{
						SsIsDefault: true,
						UserId:      in.UserId,
						SsType:      in.SsType,
					},
				},
				&do.UserDeliveryAddress{
					SsIsDefault: false,
				})
			if err != nil {
				return err
			}
		}
		lastInsertId, err = dao.UserDeliveryAddress.Add(ctx, in)
		if err != nil {
			return err
		}
		return nil
	})
	return lastInsertId, errTX
}

// Edit 编辑
func (s *sUserDeliveryAddress) Edit(ctx context.Context, in *do.UserDeliveryAddress) (affected int64, err error) {
	errTX := dao.UserDeliveryAddress.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		e, errGet := dao.UserDeliveryAddress.Get(ctx, in.SsId)
		if errGet != nil {
			return errGet
		}
		if e == nil {
			return gerror.New("数据不存在，编辑失败")
		}
		if g.NewVar(in.SsIsDefault).Bool() && e.SsIsDefault == false {
			_, err = dao.UserDeliveryAddress.EditWhere(ctx,
				&do.UserDeliveryAddressListInput{
					Where: do.UserDeliveryAddress{
						SsIsDefault: true,
						UserId:      e.UserId,
						SsType:      e.SsType,
					},
				},
				&do.UserDeliveryAddress{
					SsIsDefault: false,
				})
			if err != nil {
				return err
			}
		}
		affected, err = dao.UserDeliveryAddress.Edit(ctx, in.SsId, in)
		if err != nil {
			return err
		}
		return nil
	})
	return affected, errTX
}

// Remove 删除多条记录模式
func (s *sUserDeliveryAddress) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.UserDeliveryAddress.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// MoveAddressToStore 移动地址到店铺
func (s *sUserDeliveryAddress) MoveAddressToStore(ctx context.Context, ids []int64, userId, storeId uint) error {
	if len(ids) == 0 {
		return nil
	}
	q := &do.UserDeliveryAddressListInput{
		Where: do.UserDeliveryAddress{
			SsId: ids,
		},
	}
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: dao.UserDeliveryAddress.Columns().SsId,
	})

	res, err := s.Find(ctx, q)
	if err != nil {
		return err
	}
	if len(res) == 0 {
		return nil
	}
	isDefault := false
	for _, v := range res {
		if v.SsIsDefault {
			isDefault = true
		}
	}
	if !isDefault {
		res[0].SsIsDefault = true
	}
	data := make([]*entity.StoreShippingAddress, 0, len(ids))
	for _, v := range res {
		if v.UserId != userId {
			return gerror.NewCode(code.StoreEntryFail, "只能移动自己的地址")
		}
		vo := &entity.StoreShippingAddress{
			StoreId: storeId,
		}
		if err := gconv.Scan(v, &vo); err != nil {
			return err
		}
		vo.SsId = 0
		data = append(data, vo)
	}
	return service.StoreShippingAddress().Save(ctx, data)
}
