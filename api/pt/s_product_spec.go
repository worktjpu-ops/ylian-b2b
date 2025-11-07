package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type SellerPtSpecAdd struct {
	SpecName   string `json:"spec_name"   v:"required#请输入规格名称"        `          // 规格名称
	SpecRemark string `json:"spec_remark"                                 `      // 规格注释
	SpecFormat string `json:"spec_format" v:"required#请选择显示类型"  d:"text"`        // 显示类型(ENUM): text-文字; image-图片
	SpecSort   uint   `json:"spec_sort"                             d:"0"      ` // 排序
	CategoryId uint   `json:"category_id" v:"required#请备注分类"     d:"0"      `    // 规格分类编号:不是商品类型编号，选择分类，可关联到任意级分类。（可以使用一级分类category_id，只在后台快捷定位中起作用）
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑规格
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecEditReq struct {
	g.Meta `path:"/pt/spec/edit" tags:"规格管理" method:"post" summary:"规格编辑接口"`

	SpecId uint `json:"spec_id"   ` // 规格编号`
	SellerPtSpecAdd
}

type SellerPtSpecEditRes struct {
	SpecId interface{} `json:"spec_id"   dc:"规格信息"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 添加规格
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecAddReq struct {
	g.Meta `path:"/pt/spec/add" tags:"规格管理" method:"post" summary:"规格编辑接口"`

	SellerPtSpecAdd
}

// ---------------------------------------------------------------------------------------------------------------------
// 规格删除
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecRemoveReq struct {
	g.Meta `path:"/pt/spec/remove" tags:"规格管理" method:"post" summary:"规格删除接口"`
	SpecId uint `json:"spec_id"   ` // 规格编号
}

type SellerPtSpecRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 规格列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecListReq struct {
	g.Meta `path:"/pt/spec/list" tags:"规格管理" method:"get" summary:"规格列表接口"`
	ml.BaseList

	SpecId      []uint `json:"spec_id"`
	CategoryId  []uint `json:"category_id"`
	SpecBuildIn uint   `json:"spec_build_in"`
}

type SellerPtSpecListRes model.SellerPtSpecOutput

// ---------------------------------------------------------------------------------------------------------------------
// 商品属性
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecTreeReq struct {
	g.Meta `path:"/pt/spec/tree" tags:"商品规格" method:"get" summary:"品牌配置tree"`
}

type SellerPtSpecTreeVoRes struct {
	SpecId   uint        `json:"spec_id"        dc:"主键编号"   `
	SpecName string      `json:"spec_name"      dc:"分组名称" `
	Children interface{} `json:"children"    dc:"配置列表页"`
}

//type SellerPtSpecTreeRes struct {
//	Items []SellerPtSpecTreeVo `json:"Items"    dc:"商品规格数据"`
//}
