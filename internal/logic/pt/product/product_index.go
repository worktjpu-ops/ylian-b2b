package product

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"strings"
	"yinglianai.com/internal/consts"

	"github.com/gogf/gf/v2/container/garray"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sProductIndex struct{}

func init() {
	service.RegisterProductIndex(NewProductIndex())
}

func NewProductIndex() *sProductIndex {
	return &sProductIndex{}
}

// Find 查询数据
func (s *sProductIndex) Find(ctx context.Context, in *do.ProductIndexListInput) (out []*entity.ProductIndex, err error) {
	out, err = dao.ProductIndex.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductIndex) List(ctx context.Context, in *do.ProductIndexListInput) (out *do.ProductIndexListOutput, err error) {
	out, err = dao.ProductIndex.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductIndex) Add(ctx context.Context, in *do.ProductIndex) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductIndex.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductIndex) Edit(ctx context.Context, in *do.ProductIndex) (affected int64, err error) {
	_, err = dao.ProductIndex.Edit(ctx, in.ProductId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sProductIndex) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.ProductIndex.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// ListItem 读取SKU商品
func (s *sProductIndex) ListItem(ctx context.Context, req *pt.ItemListReq) (out *model.ItemListOutput, err error) {
	output := &model.ItemListOutput{}

	// 参加活动产品及数量 - 使用活动信息
	itemNumVoMap := make(map[uint64]*model.ItemNumVo)
	if !g.IsEmpty(req.ActivityId) {
		// todo 活动信息
	}

	lists, err := service.ProductItem().ListItemKey(ctx, req)
	itemIds := lists.Items

	output.Records = lists.Records
	output.Size = lists.Size
	output.Page = lists.Page
	output.Total = lists.Total

	output.Items = []*model.ItemOutput{}

	if len(itemIds) > 0 {
		productItems, _ := dao.ProductItem.Gets(ctx, itemIds)
		uniqueProductIds := garray.NewArray()
		for _, item := range productItems {
			if !uniqueProductIds.Contains(item.ProductId) {
				uniqueProductIds.Append(item.ProductId)
			}
		}
		productIds := uniqueProductIds.Slice()

		// SKU图片
		//productImages, _ := dao.ProductImage.Find(ctx, &do.ProductImageListInput{Where: do.ProductImage{
		//	ProductId: productIds,
		//}})

		// 基础表数据
		productBases, _ := dao.ProductBase.Gets(ctx, productIds)

		// 产品状态
		productIndices, _ := dao.ProductIndex.Gets(ctx, productIds)
		productIndexMap := make(map[uint64]*entity.ProductIndex)
		for _, idx := range productIndices {
			productIndexMap[idx.ProductId] = idx
		}

		for _, vo := range productItems {
			var productImage *entity.ProductImage
			//for _, img := range productImages {
			//	if img.ProductId == vo.ProductId && img.ColorId == vo.ColorId {
			//		productImage = img
			//		break
			//	}
			//}

			if g.IsEmpty(productImage) {
				productImage = &entity.ProductImage{}
			}

			for _, base := range productBases {
				if vo.ProductId == base.ProductId {
					itemName := vo.ItemName
					itemSpecName := strings.ReplaceAll(itemName, ",", " ")

					productItemName := base.ProductName + " " + itemSpecName

					it := &model.ItemOutput{
						ProductItem:     *vo,
						ProductId:       vo.ProductId,
						ProductNumber:   base.ProductNumber,
						ItemSpecName:    productItemName,
						ProductName:     base.ProductName,
						ProductTips:     base.ProductTips,
						StoreId:         base.StoreId,
						ProductVideo:    base.ProductVideo,
						TransportTypeId: base.TransportTypeId,
						ProductBuyLimit: base.ProductBuyLimit,
						ProductImage:    base.ProductImage,
						ProductStateId:  productIndexMap[base.ProductId].ProductStateId,
					}

					if !g.IsEmpty(productImage.ItemImageDefault) {
						it.ProductImage = productImage.ItemImageDefault
					}

					// 商品状态
					if !g.IsEmpty(productIndexMap) {
						if !g.IsEmpty(productIndexMap[base.ProductId]) {
							it.ProductStateId = productIndexMap[base.ProductId].ProductStateId
						}
					}

					// 活动产品数量
					if numVo, ok := itemNumVoMap[vo.ItemId]; ok {
						it.ActivityItemNum = numVo.Num
					}

					output.Items = append(output.Items, it)
				}
			}
		}
	}

	return output, err
}

// IsVisibleForBuyer SPU对采购商是否可见
// 此功能逻辑比较绕，请勿轻易改动
func (s *sProductIndex) IsVisibleForBuyer(ctx context.Context, in entity.ProductIndex) bool {
	buyerStoreId := service.BizCtx().GetStoreId(ctx)
	scopes, err := dao.ProductReleaseScope.Find(ctx, &do.ProductReleaseScopeListInput{
		Where: do.ProductReleaseScope{
			//ItemId:    in.ItemId,
			StoreId:   in.StoreId,
			ProductId: in.ProductId,
		},
	})
	if err != nil {
		//数据库报错，返回不可见
		return false
	}
	if len(scopes) == 0 {
		//未匹配到，说明未设置可见性，返回默认可见
		return true
	}
	if len(scopes) == 1 {
		//匹配到一条规则
		if model.ScopeObjEnum(scopes[0].ScopeObj) == consts.ScopeObjTag {
			//查询tag列表是否有采购商store_id，如果存在，则根据IN和NOT标签，返回可见或不可见
			tagList, errTag := service.StoreTag().IsBuyerInCustomerTag(ctx, in.StoreId, buyerStoreId)
			if errTag != nil {
				return false
			}
			if len(tagList) > 0 {
				//存在匹配采购商ID的有效标签
				for _, tagItem := range tagList {
					if scopes[0].ScopeVal == tagItem.TagId {
						//匹配到，则根据IN和NOT条件，返回可见性
						if model.ScopeOptEnum(scopes[0].ScopeOpt) == consts.ScopeOptIn {
							//IN说明可见，返回可见
							return true
						}
						//非IN，即为NOT，返回不可见
						return false
					}
				}
			}
			//tagList为0，匹配不到采购商ID的有效标签
			//此时，根据IN和NOT条件，返回默认可见性
			if model.ScopeOptEnum(scopes[0].ScopeOpt) == consts.ScopeOptIn {
				//IN标签，默认不可见
				return false
			}
			//非IN，即为NOT，默认可见
			return true
		}
		if model.ScopeObjEnum(scopes[0].ScopeObj) == consts.ScopeObjStore {
			//查询采购商store_id是否等于scope_val，如果等于，则根据IN和NOT标签，返回可见或不可见
			if scopes[0].ScopeVal == int64(buyerStoreId) {
				//匹配到，检查IN或NOT标签
				if model.ScopeOptEnum(scopes[0].ScopeOpt) == consts.ScopeOptIn {
					//IN说明可见，返回可见
					return true
				}
				//非IN，即为NOT，返回不可见
				return false
			}
			//不包含，不匹配（指不匹配采购商ID）
			//如果是IN标签，默认不可见；如果是NOT标签，默认可见
			if model.ScopeOptEnum(scopes[0].ScopeOpt) == consts.ScopeOptIn {
				//IN标签，默认不可见
				return false
			}
			//非IN，即为NOT，默认可见
			return true
		}
	}
	if len(scopes) > 1 {
		//匹配到多条规则
		//取第一条规则的OPT属性，多条都是IN，或者都是NOT，如果有冲突，以第一条的为准
		//IN标签，遍历匹配，匹配到即返回可见，匹配不到返回默认不可见
		if model.ScopeOptEnum(scopes[0].ScopeOpt) == consts.ScopeOptIn {
			for _, item := range scopes {
				if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjTag {
					tagList, errTag := service.StoreTag().IsBuyerInCustomerTag(ctx, in.StoreId, buyerStoreId)
					if errTag != nil {
						//出错，返回不可见
						return false
					}
					if len(tagList) > 0 {
						//存在匹配采购商ID的有效标签
						for _, tagItem := range tagList {
							if item.ScopeVal == tagItem.TagId {
								return true
							}
						}
					}
				}
				if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjStore {
					//查询采购商store_id是否等于scope_val，如果等于，则返回可见
					if item.ScopeVal == int64(buyerStoreId) {
						return true
					}
				}
			}
			//标签是IN，匹配不到则返回不可见
			return false
		}
		//NOT标签，遍历匹配，匹配到即返回不可见，匹配不到返回默认可见
		if model.ScopeOptEnum(scopes[0].ScopeOpt) == consts.ScopeOptNot {
			for _, item := range scopes {
				if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjTag {
					tagList, errTag := service.StoreTag().IsBuyerInCustomerTag(ctx, in.StoreId, buyerStoreId)
					if errTag != nil {
						//出错，返回默认可见
						return true
					}
					if len(tagList) > 0 {
						//存在匹配采购商ID的有效标签
						for _, tagItem := range tagList {
							if item.ScopeVal == tagItem.TagId {
								return false
							}
						}
					}
				}
				if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjStore {
					//查询采购商store_id是否等于scope_val，如果等于，则返回不可见
					if item.ScopeVal == int64(buyerStoreId) {
						return false
					}
				}
			}
			//标签是NOT，匹配不到则返回可见
			return true
		}
	}
	//默认返回可见，极少情况会执行到这里
	return true
}

// DealReleaseScopeForBuyer 对批量SPU进行检查，如果不可见，则剔除并返回
func (s *sProductIndex) DealReleaseScopeForBuyer(ctx context.Context, in []*entity.ProductIndex) (out []*entity.ProductIndex, err error) {
	visibleProducts := make([]*entity.ProductIndex, 0)
	for _, item := range in {
		if s.IsVisibleForBuyer(ctx, *item) {
			visibleProducts = append(visibleProducts, item)
		} else {
			//不可见，不处理
		}
	}

	errScan := gconv.Scan(visibleProducts, &out)
	if errScan != nil {
		return nil, errScan
	}

	return out, nil
}
