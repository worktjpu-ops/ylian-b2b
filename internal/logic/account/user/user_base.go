package user

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserBase struct{}

func init() {
	service.RegisterUserBase(NewUserBase())
}

func NewUserBase() *sUserBase {
	return &sUserBase{}
}

// Get 根据编号读取活动信息
func (s *sUserBase) Get(ctx context.Context, id any) (out *entity.UserBase, err error) {
	return dao.UserBase.Get(ctx, id)
}

// Gets 根据编号读取读取多条活动信息
func (s *sUserBase) Gets(ctx context.Context, id any) (list []*entity.UserBase, err error) {
	return dao.UserBase.Gets(ctx, id)
}

// Find 查询数据
func (s *sUserBase) Find(ctx context.Context, in *do.UserBaseListInput) (out []*entity.UserBase, err error) {
	out, err = dao.UserBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserBase) List(ctx context.Context, in *do.UserBaseListInput) (out *do.UserBaseListOutput, err error) {
	out, err = dao.UserBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserBase) Add(ctx context.Context, in *do.UserBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserBase) Edit(ctx context.Context, in *do.UserBase) (affected int64, err error) {
	_, err = dao.UserBase.Edit(ctx, in.UserId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserBase) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetByAccount 根据用户名
func (s *sUserBase) GetByAccount(ctx context.Context, userAccount string, userType model.UserTypeEnum) (*entity.UserBase, error) {
	out, err := dao.UserBase.FindOne(ctx, &do.UserBaseListInput{Where: do.UserBase{UserAccount: userAccount, UserType: userType}})

	if err != nil {
		return nil, err
	}

	return out, nil
}
