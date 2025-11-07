package store

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
)

type sStoreFavorites struct{}

func init() {
	service.RegisterStoreFavorites(NewStoreFavorites())
}

func NewStoreFavorites() *sStoreFavorites {
	return &sStoreFavorites{}
}

func (s *sStoreFavorites) DealFavorites(ctx context.Context, in []*entity.StoreFavorites) (err error) {
	storeIds := make([]int64, 0)
	for i := range in {
		storeIds = append(storeIds, in[i].FStoreId)
	}
	storeBases, errStoreBase := dao.StoreBase.Gets(ctx, array.ArrayUnique(storeIds))
	if errStoreBase != nil {
		return errStoreBase
	}

	for i := range in {
		for j := range storeBases {
			if uint(in[i].FStoreId) == storeBases[j].StoreId {
				in[i].FStoreLogo = storeBases[j].StoreLogo
				in[i].FStoreName = storeBases[j].StoreName
				in[i].FStoreGradeId = storeBases[j].StoreGradeId
			}
		}
	}
	return nil
}

// Add 新增模板
func (s *sStoreFavorites) Add(ctx context.Context, in *do.StoreFavorites) (err error) {
	err = dao.StoreFavorites.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errSave := dao.StoreFavorites.Save(ctx, in)

		if errSave != nil {
			return errSave
		}
		return nil
	})

	return
}

// Edit 新增模板
func (s *sStoreFavorites) Edit(ctx context.Context, in *do.StoreFavorites) (err error) {
	err = dao.StoreFavorites.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errSave := dao.StoreFavorites.Save(ctx, in)

		if errSave != nil {
			return errSave
		}
		return nil
	})
	return
}

// Remove 删除模板
func (s *sStoreFavorites) Remove(ctx context.Context, in *model.StoreFavoritesListInput) (err error) {
	err = dao.StoreFavorites.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errRemove := dao.StoreFavorites.RemoveWhere(ctx, in)

		if errRemove != nil {
			return errRemove
		}
		return nil
	})

	return err
}

// List 模板列表
func (s *sStoreFavorites) List(ctx context.Context, in *model.StoreFavoritesListInput) (out *model.StoreFavoritesListOutput, err error) {
	// 模板列表
	out, err = dao.StoreFavorites.List(ctx, in)
	if err != nil || len(out.Items) == 0 {
		return out, err
	}
	if err = s.DealFavorites(ctx, out.Items); err != nil {
		return out, err
	}

	return out, err
}

// Find 查询数据
func (s *sStoreFavorites) Find(ctx context.Context, in *model.StoreFavoritesListInput) (out []*entity.StoreFavorites, err error) {
	out, err = dao.StoreFavorites.Find(ctx, in)
	if err != nil || len(out) == 0 {
		return out, err
	}
	if err = s.DealFavorites(ctx, out); err != nil {
		return out, err
	}
	return
}

// Get 查询数据
func (s *sStoreFavorites) Get(ctx context.Context, storeId, fStoreId any) (out *entity.StoreFavorites, err error) {
	var entitys []*entity.StoreFavorites
	entitys, err = s.Gets(ctx, storeId, fStoreId)

	if err != nil {
		return nil, err
	}

	if len(entitys) > 0 {
		out = entitys[0]
	}

	return out, err
}

// Gets 查询数据
func (s *sStoreFavorites) Gets(ctx context.Context, storeId, fStoreId any) (out []*entity.StoreFavorites, err error) {
	out, err = dao.StoreFavorites.Gets(ctx, storeId, fStoreId)
	if err != nil || len(out) == 0 {
		return out, err
	}
	if err = s.DealFavorites(ctx, out); err != nil {
		return out, err
	}
	return
}

// FindRecommendedBuyerStoreId 获取推荐的采购商
func (s *sStoreFavorites) FindRecommendedBuyerStoreId(ctx context.Context, storeId any) (out []uint, err error) {
	storeFavorites := make([]*entity.StoreFavorites, 0)
	if storeId != 0 {
		in := &model.StoreFavoritesListInput{
			Where: do.StoreFavorites{
				StoreId:    storeId,
				FStoreType: consts.StoreTypePurchaser,
			},
		}

		res, errFind := dao.StoreFavorites.Find(ctx, in)
		if errFind != nil {
			return nil, errFind
		}
		storeFavorites = res
	}
	if len(storeFavorites) == 0 {
		out = service.ConfigBase().GetRecommendedBuyerStore(ctx)
	} else {
		out = make([]uint, 0, len(storeFavorites))
		for _, v := range storeFavorites {
			out = append(out, uint(v.FStoreId))
		}
	}
	if len(out) == 0 {
		return nil, gerror.New("未找到推荐采购商")
	}
	return out, nil
}

// CheckIsFollowed 检查是否被我关注
func (s *sStoreFavorites) CheckIsFollowed(ctx context.Context, fStoreIds []uint, storeId uint) (map[uint]bool, error) {
	in := &model.StoreFavoritesListInput{
		Where: do.StoreFavorites{
			FStoreId: fStoreIds,
			StoreId:  storeId,
		},
	}
	out := make(map[uint]bool, len(fStoreIds))
	for i := range fStoreIds {
		out[fStoreIds[i]] = false
	}
	storeFavorites, errFind := dao.StoreFavorites.Find(ctx, in)
	if errFind != nil {
		return nil, errFind
	}
	if len(storeFavorites) == 0 {
		return out, nil
	}

	for _, v := range storeFavorites {
		out[uint(v.FStoreId)] = true
	}

	return out, nil
}
