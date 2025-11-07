package service

import (
	"context"

	"yinglianai.com/api/sys"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IPageBase interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.PageBaseListInput) (out []*entity.PageBase, err error)
		// 查询主键
		FindKey(ctx context.Context, in *do.PageBaseListInput) (out []interface{}, err error)
		// List 分页读取
		List(ctx context.Context, in *do.PageBaseListInput) (out *do.PageBaseListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.PageBase) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.PageBase) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetUserCenterMenu
		GetUserCenterMenu(ctx context.Context) (out map[string]interface{}, err error)
		// Detail 获取页面详情
		Detail(ctx context.Context, pageId any) (out *model.PageDetail, err error)
		// GetDataInfo
		GetDataInfo(ctx context.Context, pageDataReq *sys.PageBaseGetDataInfoReq) (*sys.PageBaseGetDataInfoRes, error)
	}
	IPageModule interface {
		Get(ctx context.Context, id any) (out *entity.PageModule, err error)
		Gets(ctx context.Context, id any) (list []*entity.PageModule, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.PageModuleListInput) (out []*entity.PageModule, err error)
		// List 分页读取
		List(ctx context.Context, in *do.PageModuleListInput) (out *do.PageModuleListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.PageModule) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.PageModule) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// FixPcPageModuleData
		FixPcPageModuleData(ctx context.Context, pageData []*entity.PageModule) ([]map[string]interface{}, error)
		// GetModuleTpl
		GetModuleTpl(ctx context.Context) (map[string]interface{}, error)
		// GetLists
		GetLists(ctx context.Context, req *do.PageModuleListInput) (pageModuleVo *model.PageModuleVoOutput, err error)
	}
	IPageCategoryNav interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.PageCategoryNavListInput) (out []*entity.PageCategoryNav, err error)
		// List 分页读取
		List(ctx context.Context, in *do.PageCategoryNavListInput) (out *do.PageCategoryNavListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.PageCategoryNav) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.PageCategoryNav) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetPcLayout
		GetPcLayout(ctx context.Context) (resultSlice []interface{}, err error)
	}
	IPagePcNav interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.PagePcNavListInput) (out []*entity.PagePcNav, err error)
		// List 分页读取
		List(ctx context.Context, in *do.PagePcNavListInput) (out *do.PagePcNavListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.PagePcNav) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.PagePcNav) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localPageBase        IPageBase
	localPageModule      IPageModule
	localPageCategoryNav IPageCategoryNav
	localPagePcNav       IPagePcNav
)

func PageBase() IPageBase {
	if localPageBase == nil {
		panic("implement not found for interface IPageBase, forgot register?")
	}
	return localPageBase
}

func RegisterPageBase(i IPageBase) {
	localPageBase = i
}

func PageModule() IPageModule {
	if localPageModule == nil {
		panic("implement not found for interface IPageModule, forgot register?")
	}
	return localPageModule
}

func RegisterPageModule(i IPageModule) {
	localPageModule = i
}
func PageCategoryNav() IPageCategoryNav {
	if localPageCategoryNav == nil {
		panic("implement not found for interface IPageCategoryNav, forgot register?")
	}
	return localPageCategoryNav
}

func RegisterPageCategoryNav(i IPageCategoryNav) {
	localPageCategoryNav = i
}
func PagePcNav() IPagePcNav {
	if localPagePcNav == nil {
		panic("implement not found for interface IPagePcNav, forgot register?")
	}
	return localPagePcNav
}

func RegisterPagePcNav(i IPagePcNav) {
	localPagePcNav = i
}
