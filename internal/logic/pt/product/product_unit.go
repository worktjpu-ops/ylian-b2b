package product

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

type sProductUnit struct{}

func init() {
	service.RegisterProductUnit(NewProductUnit())
}

func NewProductUnit() *sProductUnit {
	return &sProductUnit{}
}

// Get 读取类型
func (s *sProductUnit) Get(ctx context.Context, id any) (out *entity.ProductUnit, err error) {
	var list []*entity.ProductUnit
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条类型
func (s *sProductUnit) Gets(ctx context.Context, id any) (list []*entity.ProductUnit, err error) {
	err = dao.ProductUnit.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sProductUnit) Find(ctx context.Context, in *do.ProductUnitListInput) (out []*entity.ProductUnit, err error) {
	out, err = dao.ProductUnit.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductUnit) List(ctx context.Context, in *do.ProductUnitListInput) (out *do.ProductUnitListOutput, err error) {
	out, err = dao.ProductUnit.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductUnit) Add(ctx context.Context, in *do.ProductUnit) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductUnit.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductUnit) Edit(ctx context.Context, in *do.ProductUnit) (affected int64, err error) {
	affected, err = dao.ProductUnit.Edit(ctx, in.UnitId, in)
	if err != nil {
		return 0, err
	}
	return affected, err
}

// Remove 删除多条记录模式
func (s *sProductUnit) Remove(ctx context.Context, id any, storeId uint) (affected int64, err error) {
	affected, err = dao.ProductUnit.RemoveWhere(ctx, &do.ProductUnitListInput{
		Where: do.ProductUnit{
			UnitId:  id,
			StoreId: storeId,
		},
	})

	if err != nil {
		return 0, err
	}

	return affected, err
}
func (s *sProductUnit) Enable(ctx context.Context, id any, enable bool) error {
	_, err := dao.ProductUnit.EditWhere(ctx, &do.ProductUnitListInput{
		Where: do.ProductUnit{
			UnitId: id,
		},
	}, &do.ProductUnit{UnitEnable: enable})

	if err != nil {
		return err
	}

	return err
}

// GetH5ListForSeller 规格列表
func (s *sProductUnit) buildQueryForSelectList(ctx context.Context, in *model.SellerPtUnitInput) *do.ProductUnitListInput {
	query := &do.ProductUnitListInput{
		BaseList: in.BaseList,
	}
	query.Sidx = ""
	query.BaseList.Order = append(query.BaseList.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductUnit.Columns().UnitBuildIn,
	})
	query.BaseList.Order = append(query.BaseList.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductUnit.Columns().UnitSort,
	})
	query.BaseList.Order = append(query.BaseList.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductUnit.Columns().UnitId,
	})
	if in.StoreId != 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().Where(dao.ProductUnit.Columns().StoreId, in.StoreId),
					).
					WhereOr(
						q.Builder().Where(dao.ProductUnit.Columns().StoreId, 0),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if in.UnitId > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductUnit.Columns().UnitId,
			Val:    in.UnitId,
			Symbol: ml.EQ,
		})
	}
	if len(in.Search) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductUnit.Columns().UnitName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	return query
}

// GetSelectList 规格列表
func (s *sProductUnit) GetSelectList(ctx context.Context, in *model.SellerPtUnitInput) ([]*entity.ProductUnit, error) {
	query := s.buildQueryForSelectList(ctx, in)
	list, err := s.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	out := make([]*entity.ProductUnit, 0, 10)
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *sProductUnit) GetSkuUnitMap(ctx context.Context, unitIds []int64) (map[int64]*model.UnitVo, error) {
	list, err := dao.ProductUnit.Find(ctx, &do.ProductUnitListInput{
		Where: do.ProductUnit{
			UnitId: array.ArrayUnique(unitIds),
		},
	})
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*model.UnitVo)
	for _, item := range list {
		id := item.UnitId
		if _, ok := out[id]; !ok {
			out[id] = &model.UnitVo{
				UnitId:   item.UnitId,
				UnitName: item.UnitName,
			}
		}
	}
	return out, nil
}

// GetListForSeller 规格列表
func (s *sProductUnit) GetListForSeller(ctx context.Context, in *model.SellerPtUnitInput) (*model.SellerPtUnitOutput, error) {
	query := s.buildQueryForSelectList(ctx, in)
	list, err := s.List(ctx, query)
	if err != nil {
		return nil, err
	}
	out := &model.SellerPtUnitOutput{
		Items: make([]*model.SellerPtUnitVo, 0),
	}
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	return out, nil
}
