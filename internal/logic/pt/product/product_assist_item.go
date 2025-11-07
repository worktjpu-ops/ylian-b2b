package product

import (
	"context"
	"fmt"
	"strings"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sProductAssistItem struct{}

func init() {
	service.RegisterProductAssistItem(NewItem())
}

func NewItem() *sProductAssistItem {
	return &sProductAssistItem{}
}

// Find 查询数据
func (s *sProductAssistItem) Find(ctx context.Context, in *do.ProductAssistItemListInput) (out []*entity.ProductAssistItem, err error) {
	out, err = dao.ProductAssistItem.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductAssistItem) List(ctx context.Context, in *do.ProductAssistItemListInput) (out *do.ProductAssistItemListOutput, err error) {
	out, err = dao.ProductAssistItem.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductAssistItem) Add(ctx context.Context, in *do.ProductAssistItem) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductAssistItem.Add(ctx, in)
	s.UpdateAssist(ctx, in.AssistId)
	if err != nil {
		return 0, err
	}

	return lastInsertId, err
}

func (s *sProductAssistItem) UpdateAssist(ctx context.Context, assistId interface{}) (flag bool, err error) {
	input := &do.ProductAssistItemListInput{}
	input.Where.AssistId = assistId
	out, err := dao.ProductAssistItem.Find(ctx, input)
	if err != nil {
		return false, err
	}

	itemname := make([]string, 0)
	for _, v := range out {
		itemname = append(itemname, v.AssistItemName)
	}

	assist := &do.ProductAssist{}
	assist.AssistItem = strings.Replace(strings.Trim(fmt.Sprint(itemname), "[]"), " ", ",", -1)
	_, err1 := dao.ProductAssist.Edit(ctx, assistId, assist)

	if err1 != nil {
		return false, err
	}

	return flag, err
}

// Edit 编辑
func (s *sProductAssistItem) Edit(ctx context.Context, in *do.ProductAssistItem) (affected int64, err error) {
	_, err = dao.ProductAssistItem.Edit(ctx, in.AssistItemId, in)
	s.UpdateAssist(ctx, in.AssistId)
	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sProductAssistItem) Remove(ctx context.Context, id any) (affected int64, err error) {

	one, err := dao.ProductAssistItem.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	affected, err = dao.ProductAssistItem.Remove(ctx, id)
	if err != nil {
		return 0, err
	}

	s.UpdateAssist(ctx, one.AssistId)
	return affected, err
}
