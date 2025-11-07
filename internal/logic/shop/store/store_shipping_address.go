package store

import (
	"context"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sStoreShippingAddress struct{}

func init() {
	service.RegisterStoreShippingAddress(NewStoreShippingAddress())
}

func NewStoreShippingAddress() *sStoreShippingAddress {
	return &sStoreShippingAddress{}
}

// Find 查询数据
func (s *sStoreShippingAddress) Find(ctx context.Context, in *do.StoreShippingAddressListInput) (out []*entity.StoreShippingAddress, err error) {
	out, err = dao.StoreShippingAddress.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreShippingAddress) List(ctx context.Context, in *do.StoreShippingAddressListInput) (out *do.StoreShippingAddressListOutput, err error) {
	out, err = dao.StoreShippingAddress.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreShippingAddress) Add(ctx context.Context, in *do.StoreShippingAddress) (lastInsertId int64, err error) {
	errTX := dao.StoreShippingAddress.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if g.NewVar(in.SsIsDefault).Bool() {
			q := &do.StoreShippingAddressListInput{
				Where: do.StoreShippingAddress{
					SsIsDefault: true,
					StoreId:     in.StoreId,
					SsType:      in.SsType,
				},
			}
			if gvar.New(in.SsType).Uint() == consts.SS_TYPE_CUSTOMER_DELIVERY {
				q.Where.CustomerId = in.CustomerId
			}
			_, err = dao.StoreShippingAddress.EditWhere(ctx, q,
				&do.StoreShippingAddress{
					SsIsDefault: false,
				})
			if err != nil {
				return err
			}
		}
		lastInsertId, err = dao.StoreShippingAddress.Add(ctx, in)
		if err != nil {
			return err
		}
		return nil
	})
	return lastInsertId, errTX
}

// Edit 编辑
func (s *sStoreShippingAddress) Edit(ctx context.Context, in *do.StoreShippingAddress) (affected int64, err error) {
	errTX := dao.StoreShippingAddress.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		e, errGet := dao.StoreShippingAddress.Get(ctx, in.SsId)
		if errGet != nil {
			return errGet
		}
		if e == nil {
			return gerror.New("数据不存在，编辑失败")
		}
		if g.NewVar(in.SsIsDefault).Bool() && e.SsIsDefault == false {
			q := &do.StoreShippingAddressListInput{
				Where: do.StoreShippingAddress{
					SsIsDefault: true,
					StoreId:     e.StoreId,
					SsType:      e.SsType,
				},
			}
			if gvar.New(in.SsType).Uint() == consts.SS_TYPE_CUSTOMER_DELIVERY {
				q.Where.CustomerId = in.CustomerId
			}
			_, err = dao.StoreShippingAddress.EditWhere(ctx, q,
				&do.StoreShippingAddress{
					SsIsDefault: false,
				})
			if err != nil {
				return err
			}
		}
		affected, err = dao.StoreShippingAddress.Edit(ctx, in.SsId, in)
		if err != nil {
			return err
		}
		return nil
	})
	return affected, errTX
}

// Save 编辑
func (s *sStoreShippingAddress) Save(ctx context.Context, in []*entity.StoreShippingAddress) error {
	storeIds := make([]uint, 0)
	data := make([]*do.StoreShippingAddress, 0, len(in))
	for _, v := range in {
		storeIds = append(storeIds, v.StoreId)
		vo := &do.StoreShippingAddress{}
		if err := gconv.Scan(v, &vo); err != nil {
			return err
		}
		data = append(data, vo)
	}
	_, err := dao.StoreShippingAddress.RemoveWhere(ctx, &do.StoreShippingAddressListInput{
		Where: do.StoreShippingAddress{
			StoreId: storeIds,
		},
	})
	if err != nil {
		return err
	}
	_, err = dao.StoreShippingAddress.Saves(ctx, data)
	return err
}

// Remove 删除多条记录模式
func (s *sStoreShippingAddress) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.StoreShippingAddress.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// Get 查询一条记录
func (s *sStoreShippingAddress) Get(ctx context.Context, id any) (out *entity.StoreShippingAddress, err error) {
	return dao.StoreShippingAddress.Get(ctx, id)
}

// GetList 分页读取
func (s *sStoreShippingAddress) GetList(ctx context.Context, in *model.StoreAddressListInput) (out *model.StoreAddressListOutput, err error) {
	q := &do.StoreShippingAddressListInput{
		BaseList: in.BaseList,
	}

	if in.StoreId > 0 {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.StoreShippingAddress.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if in.CustomerId > 0 {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.StoreShippingAddress.Columns().CustomerId,
			Val:    in.CustomerId,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.SsType) {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.StoreShippingAddress.Columns().SsType,
			Val:    in.SsType,
			Symbol: ml.EQ,
		})
	}
	if in.Search != "" {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike(dao.StoreShippingAddress.Columns().SsName, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike(dao.StoreShippingAddress.Columns().SsMobile, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike(dao.StoreShippingAddress.Columns().SsTagName, "%"+in.Search+"%"),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.StoreShippingAddress.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.StoreShippingAddress.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	res, errList := s.List(ctx, q)
	if errList != nil {
		return nil, errList
	}
	out = &model.StoreAddressListOutput{
		Items: make([]*entity.StoreShippingAddress, 0),
	}
	if err := gconv.Scan(res, out); err != nil {
		return nil, err
	}
	return
}
