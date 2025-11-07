package supplier

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sSupplierManage struct{}

func init() {
	service.RegisterSupplierManage(New())
}

func New() *sSupplierManage {
	return &sSupplierManage{}
}

// List 分页读取
func (s *sSupplierManage) List(ctx context.Context, in *model.SupplierManageListInput) (out *model.SupplierManageListOutput, err error) {
	input := model.StoreManageListInput{}
	if err := gconv.Scan(in, &input); err != nil {
		return nil, err
	}
	result, errSrv := service.StoreBase().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &out); err != nil {
		return nil, err
	}

	return
}

func (s *sSupplierManage) Statistics(ctx context.Context, in *model.StoreStatisticsInput) (out *model.StoreStatisticsOutput, err error) {

	out, err = service.StoreBase().GetStatistics(ctx, in)

	return out, err
}

// Tag 读取
func (s *sSupplierManage) Tag(ctx context.Context, in *model.TagManageInput) (out model.TagManageOutput, err error) {
	err = dao.StoreAdminUserTag.Ctx(ctx).As("saut").
		InnerJoin(dao.StoreAdminTag.Table(), "sat", "saut.tag_id = sat.tag_id").
		Fields("saut.store_id", "sat.tag_name").
		Where("sat.store_type", in.StoreType).
		Scan(&out)

	return out, err
}
