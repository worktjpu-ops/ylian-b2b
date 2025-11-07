package stock

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sWarehouse struct{}

func init() {
	service.RegisterWarehouse(NewWarehouse())
}

func NewWarehouse() *sWarehouse { return &sWarehouse{} }

// GetWarehouseList 获取仓库列表
func (s *sWarehouse) GetWarehouseList(ctx context.Context, in *model.WarehouseBaseListInput) (out *model.WarehouseBaseListOutput, err error) {
	out = &model.WarehouseBaseListOutput{
		Items: make([]*model.WarehouseBaseListVo, 0),
		Page:  in.Page,
		Size:  in.Size,
	}
	sub := dao.WarehouseBase.Ctx(ctx).Where(dao.WarehouseBase.Columns().StoreId, in.StoreId)
	if in.Search != "" {
		search := "%" + in.Search + "%"
		sub = sub.Where(dao.WarehouseBase.Ctx(ctx).Builder().
			WhereOrLike(dao.WarehouseBase.Columns().Name, search).
			WhereOrLike(dao.WarehouseBase.Columns().Number, search))
	}
	if in.Enable >= 0 {
		sub = sub.Where(dao.WarehouseBase.Columns().Enable, in.Enable)
	}
	err = sub.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	return out, err
}

// AddWarehouse 创建仓库
func (s *sWarehouse) AddWarehouse(ctx context.Context, in *model.WarehouseCreateInput) (warehouseId int64, err error) {
	err = dao.WarehouseBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		oldNameWarehouse, errGetByName := s.GetByNameAndStoreId(ctx, in.Name, in.StoreId, in.Id)
		if errGetByName != nil {
			return errGetByName
		}
		if oldNameWarehouse != nil {
			return gerror.NewCode(code.WarehouseNameRepeat)
		}

		// 由于仓库编号非必填
		if in.Number != "" {
			oldNumWarehouse, errGetByNum := s.GetByNumAndStoreId(ctx, in.Number, in.StoreId, in.Id)
			if errGetByNum != nil {
				return errGetByNum
			}
			if oldNumWarehouse != nil {
				return gerror.NewCode(code.WarehouseNumRepeat)
			}
		}
		newId, errDoCreate := s.DoCreate(ctx, in)
		if errDoCreate != nil {
			return errDoCreate
		}
		warehouseId = newId
		return nil
	})
	return warehouseId, err
}

// pureDefault 清理默认仓库
func (s *sWarehouse) pureDefault(ctx context.Context, in *model.WarehouseCreateInput) (err error) {
	const isNotDefault = 0 //非默认仓库
	const isDefault = 1    //默认仓库
	if in.IsDefault == isDefault {
		_, err = dao.WarehouseBase.EditWhere(ctx, nil,
			&do.WarehouseBase{IsDefault: isNotDefault},
			&do.WarehouseBase{IsDefault: isDefault, StoreId: in.StoreId})
		if err != nil {
			return err
		}
	}
	return nil
}

// DoCreate 创建仓库
func (s *sWarehouse) DoCreate(ctx context.Context, in *model.WarehouseCreateInput) (warehouseId int64, err error) {
	err = dao.WarehouseBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = s.pureDefault(ctx, in)
		if err != nil {
			return err
		}
		warehouseId, err = dao.WarehouseBase.Ctx(ctx).FieldsEx(dao.WarehouseBase.Columns().Id).OmitNil().InsertAndGetId(in)
		return err
	})
	return warehouseId, err
}

// GetByNameAndStoreId 查询数据
func (s *sWarehouse) GetByNameAndStoreId(ctx context.Context, name string, storeId uint, warehouseId uint) (out *model.WarehouseBaseListVo, err error) {
	sub := dao.WarehouseBase.Ctx(ctx)
	if warehouseId > 0 {
		sub = sub.WhereNot(dao.WarehouseBase.Columns().Id, warehouseId)
	}
	err = sub.
		Where(dao.WarehouseBase.Columns().StoreId, storeId).
		Where(dao.WarehouseBase.Columns().Name, name).Scan(&out)

	return out, err
}

// GetByNumAndStoreId 查询数据
func (s *sWarehouse) GetByNumAndStoreId(ctx context.Context, number string, storeId uint, warehouseId uint) (out *entity.WarehouseBase, err error) {
	sub := dao.WarehouseBase.Ctx(ctx)
	if warehouseId > 0 {
		sub = sub.WhereNot(dao.WarehouseBase.Columns().Id, warehouseId)
	}
	err = sub.
		Where(dao.WarehouseBase.Columns().StoreId, storeId).
		Where(dao.WarehouseBase.Columns().Number, number).Scan(&out)

	return out, err
}

// EditWarehouse 编辑仓库
func (s *sWarehouse) EditWarehouse(ctx context.Context, in *model.WarehouseEditInput) (err error) {
	err = dao.WarehouseBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		oldNameWarehouse, errGetByName := s.GetByNameAndStoreId(ctx, in.Name, in.StoreId, in.Id)
		if errGetByName != nil {
			return errGetByName
		}
		if oldNameWarehouse != nil {
			return gerror.NewCode(code.WarehouseNameRepeat)
		}

		// 由于仓库编号非必填
		if in.Number != "" {
			oldNumWarehouse, errGetByNum := s.GetByNumAndStoreId(ctx, in.Number, in.StoreId, in.Id)
			if errGetByNum != nil {
				return errGetByNum
			}
			if oldNumWarehouse != nil {
				return gerror.NewCode(code.WarehouseNumRepeat)
			}
		}

		err = s.pureDefault(ctx, in)
		if err != nil {
			return err
		}
		_, err = dao.WarehouseBase.Ctx(ctx).Data(in).OmitNil().WherePri(in.Id).UpdateAndGetAffected()
		return err
	})
	return err
}

// EditWarehouseEnable 编辑仓库状态，是否启用
func (s *sWarehouse) EditWarehouseEnable(ctx context.Context, in *model.WarehouseEditEnableInput) (err error) {
	_, errEditEnable := dao.WarehouseBase.Ctx(ctx).Data(in).OmitNil().WherePri(in.Id).UpdateAndGetAffected()
	if errEditEnable != nil {
		return errEditEnable
	}
	return nil
}

// GetWarehouseById 根据仓库编号查询数据
func (s *sWarehouse) GetWarehouseById(ctx context.Context, Id uint) (out *model.WarehouseBaseListVo, err error) {
	result, errGetWarehouseById := dao.WarehouseBase.Ctx(ctx).Where(dao.WarehouseBase.Columns().Id, Id).One()
	if errGetWarehouseById != nil {
		return nil, errGetWarehouseById
	}
	if errScan := gconv.Scan(result, &out); errScan != nil {
		return nil, errScan
	}
	return out, nil
}

func (s *sWarehouse) EditStorageLocation(ctx context.Context, in *model.WarehouseEditStorageLocationInput) (err error) {
	wareItem, err := dao.WarehouseItem.Find(ctx, nil, &do.WarehouseItem{
		WarehouseId: in.WarehouseId, StoreId: in.StoreId, ItemId: in.ItemId})
	if err != nil {
		return err
	}
	if wareItem == nil || len(wareItem) != len(in.ItemId) {
		return gerror.New("请检查选择商品是否正确")
	}
	_, err = dao.WarehouseItem.EditWhere(ctx, nil, &do.WarehouseItem{
		ZoneCode:  in.ZoneCode,
		RowNum:    in.RowNum,
		ShelfNum:  in.ShelfNum,
		ColumnNum: in.ColumnNum,
	}, &do.WarehouseItem{Id: gdb.ListItemValuesUnique(wareItem, "Id")})
	return err
}
