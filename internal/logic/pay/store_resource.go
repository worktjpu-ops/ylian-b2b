package pay

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreResource struct{}

func init() {
	service.RegisterStoreResource(NewStoreResource())
}

func NewStoreResource() *sStoreResource {
	return &sStoreResource{}
}

// Get 读取信息
func (s *sStoreResource) Get(ctx context.Context, id any) (out *entity.StoreResource, err error) {
	var list []*entity.StoreResource
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条信息
func (s *sStoreResource) Gets(ctx context.Context, id any) (list []*entity.StoreResource, err error) {
	err = dao.StoreResource.Ctx(ctx).WherePri(dao.StoreResource.Columns().StoreId, id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreResource) Find(ctx context.Context, in *model.StoreResourceListInput) (out []*entity.StoreResource, err error) {
	out, err = dao.StoreResource.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreResource) List(ctx context.Context, in *model.StoreResourceListInput) (out *model.StoreResourceListOutput, err error) {
	out, err = dao.StoreResource.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreResource) Add(ctx context.Context, in *do.StoreResource) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreResource.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreResource) Edit(ctx context.Context, in *do.StoreResource) (affected int64, err error) {
	_, err = dao.StoreResource.Edit(ctx, in.StoreId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreResource) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreResource.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// InitStorePoints 初始化店铺余额
func (s *sStoreResource) InitStorePoints(ctx context.Context, storeId uint) error {
	creditTotal := g.Cfg("pay").MustGet(ctx, "credit.total", 5000000).Float64()
	// 创建用户资源
	resource := &do.StoreResource{
		StoreId:         storeId,
		UserCredit:      creditTotal,
		UserCreditTotal: creditTotal,
	}
	if _, err := dao.StoreResource.Save(ctx, resource); err != nil {
		return err
	}
	return nil
}

// GetYopAccountBookNo 获取易宝记账本地址，没有的话创建
func (s *sStoreResource) GetYopAccountBookNo(ctx context.Context, storeId uint) (string, error) {
	// 创建用户资源
	resource := &entity.StoreResource{}
	err := dao.StoreResource.Ctx(ctx).Where(dao.StoreResource.Columns().StoreId, storeId).Scan(&resource)
	//如果不存在，则创建
	if (err != nil && errors.Is(err, sql.ErrNoRows)) || resource.YopAccountBookNo == "" {
		err = nil
		storeBookNo := strings.ReplaceAll(uuid.New().String(), "-", "")
		yopBook, openErr := service.PaymentYop().OpenAccountBook(ctx, storeBookNo)
		if openErr != nil {
			return "", openErr
		}
		_, saveErr := dao.StoreResource.Ctx(ctx).
			Where(dao.StoreResource.Columns().StoreId, storeId).
			Update(do.StoreResource{
				AccountBookNo:    storeBookNo,
				YopAccountBookNo: yopBook,
			})
		if saveErr != nil {
			g.Log().Error(ctx, "save store resource err", err)
			return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "保存店铺资源失败", err))
		}
		resource.YopAccountBookNo = yopBook
	}
	return resource.YopAccountBookNo, nil
}

// GetTradeCommissionRate 获取店铺交易手续费
func (_ *sStoreResource) GetTradeCommissionRate(_ context.Context, storeId uint) float64 {
	_ = storeId
	return 0.006
}

// GetYopTradeRate 获取易宝手续费
func (_ *sStoreResource) GetYopTradeRate(_ context.Context, storeId uint) float64 {
	_ = storeId
	return 0.0023
}
