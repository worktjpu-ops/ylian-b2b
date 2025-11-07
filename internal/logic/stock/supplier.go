package stock

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sSupplier struct{}

func init() {
	service.RegisterSupplier(NewSupplier())
}

func NewSupplier() *sSupplier {
	return &sSupplier{}
}

// GetSupplierList 获取供应商列表
func (s *sSupplier) GetSupplierList(ctx context.Context, in *model.SupplierListInput) (out *model.SupplierListOutput, err error) {
	out = &model.SupplierListOutput{
		Items: make([]*model.SupplierListVo, 0),
		Page:  in.Page,
		Size:  in.Size,
	}
	sub := dao.Supplier.Ctx(ctx).
		Where(dao.Supplier.Columns().StoreId, in.StoreId)
	if in.Status != nil {
		sub = sub.Where(dao.Supplier.Columns().Status, in.Status)
	}
	if in.Search != "" {
		search := "%" + in.Search + "%"
		sub = sub.
			Where(dao.Supplier.Ctx(ctx).Builder().
				WhereOrLike(dao.Supplier.Columns().Name, search).
				WhereOrLike(dao.Supplier.Columns().Code, search).
				WhereOrLike(dao.Supplier.Columns().Contact, search).
				WhereOrLike(dao.Supplier.Columns().ContactNumber, search))
	}
	err = sub.
		Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	return out, err
}

// AddSupplier 创建供应商
func (s *sSupplier) AddSupplier(ctx context.Context, in *model.SupplierCreateInput) (supplierId uint, err error) {
	err = dao.Supplier.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		oldNameSupplier, errGetByNameAndStoreId := s.GetByNameAndStoreId(ctx, in.Name, in.StoreId, in.SupplierId)
		if errGetByNameAndStoreId != nil {
			return errGetByNameAndStoreId
		}
		if oldNameSupplier.Name != "" {
			return gerror.NewCode(code.SupplierNameRepeat)
		}

		// 由于供应商编码非必填
		if in.Code != "" {
			oldCodeSupplier, errGetByCodeAndStoreId := s.GetByCodeAndStoreId(ctx, in.Code, in.StoreId, in.SupplierId)
			if errGetByCodeAndStoreId != nil {
				return errGetByCodeAndStoreId
			}
			if oldCodeSupplier.Code != "" {
				return gerror.NewCode(code.SupplierCodeRepeat)
			}
		}

		newSupplierId, errDoCreate := s.DoCreate(ctx, in)
		if errDoCreate != nil {
			return errDoCreate
		}
		supplierId = newSupplierId
		return nil
	})
	return supplierId, err
}

// DoCreate 创建供应商
func (s *sSupplier) DoCreate(ctx context.Context, in *model.SupplierCreateInput) (supplierId uint, err error) {
	//supplier := &do.Supplier{
	//	Name:          in.Name,
	//	Status:        false,
	//	Contact:       in.Contact,
	//	ContactNumber: in.ContactNumber,
	//}

	id, errAdd := dao.Supplier.Ctx(ctx).Data(in).FieldsEx(dao.Supplier.Columns().SupplierId).OmitNil().InsertAndGetId()
	if errAdd != nil {
		return 0, errAdd
	}
	supplierId = gconv.Uint(id)

	return supplierId, nil
}

// GetByNameAndStoreId 查询名称相同
func (s *sSupplier) GetByNameAndStoreId(ctx context.Context, name string, storeId uint, supplierId int64) (out *model.SupplierListVo, err error) {
	sub := dao.Supplier.Ctx(ctx).
		Where(dao.Supplier.Columns().StoreId, storeId).
		Where(dao.Supplier.Columns().Name, name)
	if supplierId > 0 {
		sub = sub.WhereNot(dao.Supplier.Columns().SupplierId, supplierId)
	}
	result, errGetByNameAndStoreId := sub.One()
	if errGetByNameAndStoreId != nil {
		return nil, errGetByNameAndStoreId
	}
	if errScan := gconv.Scan(result, &out); errScan != nil {
		return nil, errScan
	}

	return out, nil
}

// GetByCodeAndStoreId 查询编码相同
func (s *sSupplier) GetByCodeAndStoreId(ctx context.Context, code string, storeId uint, supplierId int64) (out *entity.Supplier, err error) {
	sub := dao.Supplier.Ctx(ctx).
		Where(dao.Supplier.Columns().StoreId, storeId).
		Where(dao.Supplier.Columns().Code, code)
	if supplierId > 0 {
		sub = sub.WhereNot(dao.Supplier.Columns().SupplierId, supplierId)
	}
	result, errGetByCodeAndStoreId := sub.One()
	if errGetByCodeAndStoreId != nil {
		return nil, errGetByCodeAndStoreId
	}
	if errScan := gconv.Scan(result, &out); errScan != nil {
		return nil, errScan
	}

	return out, nil
}

// EditSupplier 修改供应商
func (s *sSupplier) EditSupplier(ctx context.Context, in *model.SupplierEditInput) (err error) {
	err = dao.Supplier.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		oldNameSupplier, errGetByNameAndStoreId := s.GetByNameAndStoreId(ctx, in.Name, in.StoreId, in.SupplierId)
		if errGetByNameAndStoreId != nil {
			return errGetByNameAndStoreId
		}
		if oldNameSupplier.Name != "" {
			return gerror.NewCode(code.SupplierNameRepeat)
		}

		// 由于供应商编码非必填
		if in.Code != "" {
			oldCodeSupplier, errGetByCodeAndStoreId := s.GetByCodeAndStoreId(ctx, in.Code, in.StoreId, in.SupplierId)
			if errGetByCodeAndStoreId != nil {
				return errGetByCodeAndStoreId
			}
			if oldCodeSupplier.Code != "" {
				return gerror.NewCode(code.SupplierCodeRepeat)
			}
		}

		_, errEdit := dao.Supplier.Ctx(ctx).Data(in).OmitNil().WherePri(in.SupplierId).UpdateAndGetAffected()
		if errEdit != nil {
			return errEdit
		}
		return nil
	})
	return err
}

// GetSupplierBySupplierId 根据供应商编码查询数据
func (s *sSupplier) GetSupplierBySupplierId(ctx context.Context, supplierId uint) (out *model.SupplierListVo, err error) {
	result, errGetSupplierBySupplierId := dao.Supplier.Ctx(ctx).Where(dao.Supplier.Columns().SupplierId, supplierId).One()
	if errGetSupplierBySupplierId != nil {
		return nil, errGetSupplierBySupplierId
	}
	if errScan := gconv.Scan(result, &out); errScan != nil {
		return nil, errScan
	}
	return out, nil
}

//// checkLegality 检查供应商信息合法性
//func (s *sSupplier) checkLegality(ctx context.Context, in *model.SupplierCreateInput) error {
//	if !g.IsEmpty(in.SupplierId) {
//		supplier := dao.Supplier.Ctx(ctx).WherePri(in.SupplierId)
//		if supplier == nil {
//			g.Log().Errorf(ctx, "供应商[%v]不存在", in.SupplierId)
//			return gerror.NewCode(code.SupplierNoExists)
//		}
//	}
//	return nil
//}
