package user

import (
	"context"
	"yinglianai.com/internal/service"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type sUserRoleCompany struct{}

func init() {
	service.RegisterUserRoleCompany(NewUserRoleCompany())
}

func NewUserRoleCompany() *sUserRoleCompany {
	return &sUserRoleCompany{}
}

// Gets 读取多条兑换码
func (s *sUserRoleCompany) deal(ctx context.Context, list []*entity.UserRoleCompany) error {
	if len(list) == 0 {
		return nil
	}
	return nil
}

// Get 查询一条记录
func (s *sUserRoleCompany) Get(ctx context.Context, id any) (out *entity.UserRoleCompany, err error) {
	var entities []*entity.UserRoleCompany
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
func (s *sUserRoleCompany) Gets(ctx context.Context, id any) (list []*entity.UserRoleCompany, err error) {
	list, err = dao.UserRoleCompany.Gets(ctx, id)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, list); errDeal != nil {
		return nil, errDeal
	}
	return list, nil
}

// Find 查询数据
func (s *sUserRoleCompany) Find(ctx context.Context, in *do.UserRoleCompanyListInput) (out []*entity.UserRoleCompany, err error) {
	out, err = dao.UserRoleCompany.Find(ctx, in)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, out); errDeal != nil {
		return nil, errDeal
	}
	return out, err
}

// List 分页读取
func (s *sUserRoleCompany) List(ctx context.Context, in *do.UserRoleCompanyListInput) (out *do.UserRoleCompanyListOutput, err error) {
	out, err = dao.UserRoleCompany.List(ctx, in)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, out.Items); errDeal != nil {
		return nil, errDeal
	}
	return out, err
}

// BatchAdd 新增
func (s *sUserRoleCompany) BatchAdd(ctx context.Context, in []*do.UserRoleCompany) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserRoleCompany.Saves(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Remove 删除多条记录模式
func (s *sUserRoleCompany) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.UserRoleCompany.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
