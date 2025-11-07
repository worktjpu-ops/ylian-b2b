package user

import (
	"context"

	"yinglianai.com/api/account"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserTagGroup struct{}

func init() {
	service.RegisterUserTagGroup(NewUserTagGroup())
}

func NewUserTagGroup() *sUserTagGroup {
	return &sUserTagGroup{}
}

// Find 查询数据
func (s *sUserTagGroup) Find(ctx context.Context, in *do.UserTagGroupListInput) (out []*entity.UserTagGroup, err error) {
	out, err = dao.UserTagGroup.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserTagGroup) List(ctx context.Context, in *do.UserTagGroupListInput) (out *do.UserTagGroupListOutput, err error) {
	out, err = dao.UserTagGroup.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserTagGroup) Add(ctx context.Context, in *do.UserTagGroup) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserTagGroup.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserTagGroup) Edit(ctx context.Context, in *do.UserTagGroup) (affected int64, err error) {
	_, err = dao.UserTagGroup.Edit(ctx, in.TagGroupId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserTagGroup) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserTagGroup.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// Tree 读取用户标签分组树
func (s *sUserTagGroup) Tree(ctx context.Context, req *do.UserTagGroupListInput) (res []*account.UserTagGroupTreeRes, err error) {
	res = []*account.UserTagGroupTreeRes{}
	req.Where.TagGroupEnable = true

	// 获取用户标签分组列表
	userTagGroups, err := s.List(ctx, req)
	if err != nil {
		return nil, err
	}

	if len(userTagGroups.Items) > 0 {
		for _, tagGroup := range userTagGroups.Items {
			tagBaseQuery := &do.UserTagBaseListInput{
				Where: do.UserTagBase{
					TagGroupId: tagGroup.TagGroupId,
					TagEnable:  true,
				},
			}

			userTagBases, err := dao.UserTagBase.Find(ctx, tagBaseQuery)
			if err != nil {
				return nil, err
			}

			if len(userTagBases) > 0 {
				groupRes := &account.UserTagGroupTreeRes{
					TagTitle: tagGroup.TagGroupName,
					Children: userTagBases,
				}
				res = append(res, groupRes)
			}
		}
	}

	return res, nil
}
