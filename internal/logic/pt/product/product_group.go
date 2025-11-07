package product

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

const (
	MaxProductGroupLevel = 3
)

type sProductGroup struct{}

func init() {
	service.RegisterProductGroup(NewProductGroup())
}

func NewProductGroup() *sProductGroup {
	return &sProductGroup{}
}

// Get 读取商品分类
func (s *sProductGroup) Get(ctx context.Context, id any) (out *entity.ProductGroup, err error) {
	var list []*entity.ProductGroup
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条记录模式
func (s *sProductGroup) Gets(ctx context.Context, id any) (list []*entity.ProductGroup, err error) {
	list, err = dao.ProductGroup.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 分页读取
func (s *sProductGroup) Find(ctx context.Context, in *do.ProductGroupListInput) (list []*entity.ProductGroup, err error) {

	return dao.ProductGroup.Find(ctx, in)
}

// List 分页读取
func (s *sProductGroup) List(ctx context.Context, in *do.ProductGroupListInput) (out *do.ProductGroupListOutput, err error) {
	out, err = dao.ProductGroup.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductGroup) Add(ctx context.Context, in *entity.ProductGroup) (out int64, err error) {
	errTx := dao.ProductGroup.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.GroupParentId != 0 {
			parents, errParent := s.GetParentGroup(ctx, in.GroupParentId)
			if errParent != nil {
				return errParent
			}
			if len(parents) == 0 || parents[0].GroupId != in.GroupParentId {
				return gerror.NewCode(code.ProductGroupCreateFail, "父分组不存在")
			}
			if parents[0].Level >= MaxProductGroupLevel {
				return gerror.NewCodef(code.ProductGroupCreateFail, "分组层级不能超过%d级", MaxProductGroupLevel)
			}
		}
		// 检查同级别名称重复
		q := &do.ProductGroupListInput{
			Where: do.ProductGroup{
				StoreId:       service.BizCtx().GetStoreId(ctx),
				GroupParentId: in.GroupParentId,
			},
		}
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.ProductGroup.Columns().GroupName,
			Val:    in.GroupName,
			Symbol: ml.EQ,
		})
		n, errCount := dao.ProductGroup.Count(ctx, q)
		if errCount != nil {
			return errCount
		}
		if n > 0 {
			return gerror.NewCode(code.ProductGroupCreateFail, "同级别名称不能重复")
		}

		data := do.ProductGroup{}
		if err := gconv.Scan(in, &data); err != nil {
			return err
		}
		data.GroupIsEnable = true
		out, err = dao.ProductGroup.Add(ctx, &data)
		if err != nil {
			return err
		}
		return nil
	})
	return out, errTx
}

// Edit 编辑
func (s *sProductGroup) Edit(ctx context.Context, in *entity.ProductGroup) (affected int64, err error) {
	errTx := dao.ProductGroup.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.GroupParentId != 0 {
			parents, errParent := s.GetParentGroup(ctx, in.GroupParentId)
			if errParent != nil {
				return errParent
			}
			if len(parents) == 0 || parents[0].GroupId != in.GroupParentId {
				return gerror.NewCode(code.ProductGroupCreateFail, "父分组不存在")
			}
			if parents[0].Level >= MaxProductGroupLevel {
				return gerror.NewCodef(code.ProductGroupCreateFail, "分组层级不能超过%d级", MaxProductGroupLevel)
			}
		}
		// 检查同级别名称重复
		q := &do.ProductGroupListInput{
			Where: do.ProductGroup{
				StoreId:       service.BizCtx().GetStoreId(ctx),
				GroupParentId: in.GroupParentId,
			},
		}
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.ProductGroup.Columns().GroupName,
			Val:    in.GroupName,
			Symbol: ml.EQ,
		})
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.ProductGroup.Columns().GroupId,
			Val:    in.GroupId,
			Symbol: ml.NE,
		})
		n, errCount := dao.ProductGroup.Count(ctx, q)
		if errCount != nil {
			return errCount
		}
		if n > 0 {
			return gerror.NewCode(code.ProductGroupCreateFail, "同级别名称不能重复")
		}

		data := do.ProductGroup{
			GroupName:  in.GroupName,
			GroupImage: in.GroupImage,
		}
		affected, err = dao.ProductGroup.EditWhere(ctx, &do.ProductGroupListInput{
			Where: do.ProductGroup{
				GroupId: in.GroupId,
				StoreId: service.BizCtx().GetStoreId(ctx),
			},
		}, &data)
		return err
	})
	return affected, errTx
}

// EditState 编辑状态
func (s *sProductGroup) EditState(ctx context.Context, id int64, enable bool) error {
	_, err := dao.ProductGroup.EditWhere(ctx,
		&do.ProductGroupListInput{
			Where: do.ProductGroup{
				GroupId: id,
				StoreId: service.BizCtx().GetStoreId(ctx),
			},
		},
		&do.ProductGroup{GroupIsEnable: enable},
	)

	return err
}

// EditSort 编辑排序
func (s *sProductGroup) EditSort(ctx context.Context, id int64, sort int) error {
	errTx := dao.ProductGroup.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.ProductGroup.EditWhere(ctx,
			&do.ProductGroupListInput{
				Where: do.ProductGroup{
					GroupId: id,
					StoreId: service.BizCtx().GetStoreId(ctx),
				},
			},
			&do.ProductGroup{GroupSort: sort},
		)
		// 梳理排序字段
		if sort > 100000 {
			q := &do.ProductGroupListInput{
				Where: do.ProductGroup{
					StoreId: service.BizCtx().GetStoreId(ctx),
				},
			}
			q.Order = append(q.Order, &ml.BaseOrder{
				Sort: ml.ORDER_BY_DESC,
				Sidx: dao.ProductGroup.Columns().GroupSort,
			})
			q.Order = append(q.Order, &ml.BaseOrder{
				Sort: ml.ORDER_BY_DESC,
				Sidx: dao.ProductGroup.Columns().CreatedAt,
			})
			list, errFind := dao.ProductGroup.Find(ctx, q)
			if errFind != nil {
				return errFind
			}
			for i := range list {
				_, err = dao.ProductGroup.EditWhere(ctx,
					&do.ProductGroupListInput{
						Where: do.ProductGroup{
							GroupId: list[i].GroupId,
						},
					},
					&do.ProductGroup{GroupSort: len(list) - i},
				)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
	return errTx
}

// EditUpSort 上移
func (s *sProductGroup) EditUpSort(ctx context.Context, id int64) error {
	errTx := dao.ProductGroup.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		group, errGet := s.Get(ctx, id)
		if errGet != nil {
			return errGet
		}
		q := &do.ProductGroupListInput{
			Where: do.ProductGroup{
				StoreId:       service.BizCtx().GetStoreId(ctx),
				GroupParentId: group.GroupParentId,
			},
		}
		q.Order = append(q.Order, &ml.BaseOrder{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.ProductGroup.Columns().GroupSort,
		})
		q.Order = append(q.Order, &ml.BaseOrder{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.ProductGroup.Columns().CreatedAt,
		})
		list, errFind := dao.ProductGroup.Find(ctx, q)
		if errFind != nil {
			return errFind
		}
		maxLen := len(list)
		if maxLen == 0 {
			return nil
		}
		// 第一个不用上移
		if id == list[0].GroupId {
			return nil
		}
		for i := range list {
			sort := (maxLen - i) * 10
			if id == list[i].GroupId {
				sort = (maxLen-i+1)*10 + 1
			}
			_, err := dao.ProductGroup.EditWhere(ctx,
				&do.ProductGroupListInput{
					Where: do.ProductGroup{
						GroupId: list[i].GroupId,
					},
				},
				&do.ProductGroup{GroupSort: sort},
			)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return errTx
}

// EditDownSort 下移
func (s *sProductGroup) EditDownSort(ctx context.Context, id int64) error {
	errTx := dao.ProductGroup.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		group, errGet := s.Get(ctx, id)
		if errGet != nil {
			return errGet
		}
		q := &do.ProductGroupListInput{
			Where: do.ProductGroup{
				StoreId:       service.BizCtx().GetStoreId(ctx),
				GroupParentId: group.GroupParentId,
			},
		}
		q.Order = append(q.Order, &ml.BaseOrder{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.ProductGroup.Columns().GroupSort,
		})
		q.Order = append(q.Order, &ml.BaseOrder{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.ProductGroup.Columns().CreatedAt,
		})
		list, errFind := dao.ProductGroup.Find(ctx, q)
		if errFind != nil {
			return errFind
		}
		maxLen := len(list)
		if maxLen == 0 {
			return nil
		}
		// 最后一个不用下移
		if id == list[maxLen-1].GroupId {
			return nil
		}
		for i := range list {
			sort := (maxLen - i) * 10
			if id == list[i].GroupId {
				sort = (maxLen-i-1)*10 - 1
			}
			_, err := dao.ProductGroup.EditWhere(ctx,
				&do.ProductGroupListInput{
					Where: do.ProductGroup{
						GroupId: list[i].GroupId,
					},
				},
				&do.ProductGroup{GroupSort: sort},
			)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return errTx
}

// Remove 删除多条记录模式
func (s *sProductGroup) Remove(ctx context.Context, ids []int64) error {
	errTx := dao.ProductGroup.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		allIds := make([]int64, 0)
		for _, id := range ids {
			leafs, err := s.GetGroupLeafs(ctx, id)
			if err != nil {
				return err
			}
			allIds = append(allIds, id)
			allIds = append(allIds, *leafs...)
		}

		_, errProductSpuGroup := dao.ProductSpuGroup.RemoveWhere(ctx, &do.ProductSpuGroupListInput{
			Where: do.ProductSpuGroup{
				GroupId: allIds,
			},
		})
		if errProductSpuGroup != nil {
			return errProductSpuGroup
		}
		_, err := dao.ProductGroup.Remove(ctx, allIds)
		if err != nil {
			return err
		}

		storeId := service.BizCtx().GetStoreId(ctx)
		// 无分组的挂载到默认分组
		pt := make([]*entity.ProductBase, 0, 10)
		errPt := dao.ProductBase.Ctx(ctx).
			Where(dao.ProductBase.Columns().StoreId, storeId).
			WhereNotIn(dao.ProductBase.Columns().ProductId, dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId)).
			Scan(&pt)
		if errPt != nil {
			return errPt
		}
		if len(pt) > 0 {
			defaultGroup, errGetDefaultGroup := s.GetDefaultGroup(ctx, storeId)
			if errGetDefaultGroup != nil {
				return errGetDefaultGroup
			}
			data := make([]*do.ProductSpuGroup, 0, len(pt))
			for _, p := range pt {
				data = append(data, &do.ProductSpuGroup{
					ProductId: p.ProductId,
					GroupId:   defaultGroup.GroupId,
				})
			}
			if _, err := dao.ProductSpuGroup.Saves(ctx, data); err != nil {
				return err
			}
		}
		return nil
	})
	if errTx != nil {
		return errTx
	}
	return nil
}

// GetTree 查询数据
func (s *sProductGroup) GetTree(ctx context.Context, in *model.GroupTreeInput, pid int64) (out []*model.GroupTreeNode, err error) {
	q := &do.ProductGroupListInput{}
	if !g.IsEmpty(in.Search) {
		q.WhereLike = append(q.WhereLike, &ml.WhereExt{
			Column: dao.ProductGroup.Columns().GroupName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}

	if in.Scope != "ALL" {
		if !g.IsEmpty(in.StoreId) && in.StoreId != 0 {
			q.WhereExt = append(q.WhereExt, &ml.WhereExt{
				Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
					m := q.Builder().
						WhereOr(
							q.Builder().Where(dao.ProductGroup.Columns().StoreId, in.StoreId),
						).
						WhereOr(
							q.Builder().Where(dao.ProductGroup.Columns().StoreId, 0),
						)

					return q.Where(m)
				}),
				Symbol: ml.FIND_Func,
			})
		} else {
			//为空或者0，只返回颖链商城的内置分组
			q.WhereExt = append(q.WhereExt, &ml.WhereExt{
				Column: dao.ProductGroup.Columns().StoreId,
				Val:    0,
				Symbol: ml.EQ,
			})
		}
	}

	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductGroup.Columns().IsBuiltIn,
	})
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductGroup.Columns().GroupSort,
	})
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductGroup.Columns().CreatedAt,
	})
	q.Size = consts.MAX_LIST_NUM

	list, errFind := dao.ProductGroup.Find(ctx, q)
	if errFind != nil {
		return nil, errFind
	}

	// 数据处理
	var node model.GroupTreeNode
	node.GroupId = pid
	node.Level = 0
	node.Children = make([]*model.GroupTreeNode, 0)

	s.makeTree(list, &node)

	return node.Children, nil
}

// makeTree 递归生成分类列表
func (s *sProductGroup) makeTree(list []*entity.ProductGroup, tn *model.GroupTreeNode) {
	for _, c := range list {
		if c.GroupParentId == tn.GroupId {
			child := &model.GroupTreeNode{}
			child.Children = make([]*model.GroupTreeNode, 0)

			child.ProductGroup = *c
			child.Level = tn.Level + 1
			child.Index = len(tn.Children) + 1

			tn.Children = append(tn.Children, child)
			s.makeTree(list, child)
		}
	}
	for _, c := range tn.Children {
		c.LevelNum = len(tn.Children)
	}
}

// GetGroupLeafs 读取下级分类叶节点分类编号
func (s *sProductGroup) GetGroupLeafs(ctx context.Context, pid int64) (out *[]int64, err error) {
	input := &model.GroupTreeInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}
	// 调用获取分类树的函数，获取指定父节点下的分类树
	tree, errGetTree := s.GetTree(ctx, input, pid)
	if errGetTree != nil {
		return nil, errGetTree
	}

	// 定义存储叶子节点ID的切片
	ids := &[]int64{}
	// 遍历分类树数据
	s.TraverseTreeAndGetIds(ctx, tree, ids)

	// 返回叶子节点ID列表
	return ids, nil
}

// GetGroupLeafsForBuyer 读取下级分类叶节点分类编号
func (s *sProductGroup) GetGroupLeafsForBuyer(ctx context.Context, in *model.GroupTreeInputForBuyer) (out *[]int64, err error) {
	input := &model.GroupTreeInput{
		StoreId: in.StoreId,
		Search:  in.Search,
		Scope:   in.Scope,
	}
	// 调用获取分类树的函数，获取指定父节点下的分类树
	tree, errGetTree := s.GetTree(ctx, input, in.GroupId)
	if errGetTree != nil {
		return nil, errGetTree
	}

	// 定义存储叶子节点ID的切片
	ids := &[]int64{}
	// 遍历分类树数据
	s.TraverseTreeAndGetIds(ctx, tree, ids)

	// 返回叶子节点ID列表
	return ids, nil
}

// TraverseTreeAndGetIds 遍历树形结构，将所有节点的 ID 放入数组中
func (s *sProductGroup) TraverseTreeAndGetIds(ctx context.Context, root []*model.GroupTreeNode, ids *[]int64) {
	if root == nil {
		return
	}

	// 遍历子节点
	for _, child := range root {
		// 将当前节点的 ID 放入数组中
		*ids = append(*ids, child.GroupId)

		s.TraverseTreeAndGetIds(ctx, child.Children, ids)
	}
}

// GetParentGroup 根据 ID 查询所有父级（包含自身）
func (s *sProductGroup) GetParentGroup(ctx context.Context, groupId int64) (out []*entity.ProductGroup, err error) {
	input := &model.GroupTreeInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}
	// 调用获取分类树的函数，获取指定父节点下的分类树
	tree, errGetTree := s.GetTree(ctx, input, 0)
	if errGetTree != nil {
		return nil, errGetTree
	}

	res := &[]*entity.ProductGroup{}

	gid := groupId
	// 遍历分类树数据
	s.traverseTreeAndGetParent(ctx, tree, res, &gid)

	return *res, nil
}

// traverseTreeAndGetParent 遍历树形结构，将所有父节点放入数组中
func (s *sProductGroup) traverseTreeAndGetParent(ctx context.Context, root []*model.GroupTreeNode, out *[]*entity.ProductGroup, gid *int64) {
	if root == nil {
		return
	}

	// 遍历子节点
	for _, child := range root {
		s.traverseTreeAndGetParent(ctx, child.Children, out, gid)
		if child.GroupId == *gid {
			*out = append(*out, &child.ProductGroup)
			*gid = child.GroupParentId
		}
	}
}

// GetGroupMp 获取分组
func (s *sProductGroup) GetGroupMp(ctx context.Context, productIds []uint64) (map[uint64][]*entity.ProductGroup, error) {
	type tmp struct {
		ProductId uint64 `json:"product_id"`
		entity.ProductGroup
	}
	res := make([]tmp, 0)
	err := dao.ProductSpuGroup.Ctx(ctx).As("sg").InnerJoin(dao.ProductGroup.Table(), "pg", "pg.group_id = sg.group_id").
		WhereIn("sg."+dao.ProductSpuGroup.Columns().ProductId, productIds).Fields("pg.*,sg.product_id").Scan(&res)
	if err != nil {
		return nil, err
	}
	mp := make(map[uint64][]*entity.ProductGroup)
	for _, v := range res {
		mp[v.ProductId] = append(mp[v.ProductId], &v.ProductGroup)
	}
	return mp, nil
}

// GetDefaultGroup 获取默认分组
func (s *sProductGroup) GetDefaultGroup(ctx context.Context, storeId uint) (*entity.ProductGroup, error) {
	res, err := dao.ProductGroup.FindOne(ctx, &do.ProductGroupListInput{
		Where: do.ProductGroup{
			StoreId:       0,
			GroupParentId: 0,
			GroupName:     "其他",
			IsBuiltIn:     true,
		},
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// AddDefaultGroup 添加默认分组
func (s *sProductGroup) AddDefaultGroup(ctx context.Context, storeId uint) error {
	if storeId == 0 {
		return nil
	}
	res, err := dao.ProductGroup.Count(ctx, &do.ProductGroupListInput{
		Where: do.ProductGroup{
			StoreId:   storeId,
			IsBuiltIn: true,
		},
	})
	if err != nil {
		return err
	}
	if res > 0 {
		return nil
	}
	d := &do.ProductGroup{
		StoreId:       storeId,
		GroupParentId: 0,
		GroupName:     "通用",
		GroupSort:     100,
		GroupIsEnable: true,
		IsBuiltIn:     true,
	}
	_, err = dao.ProductGroup.Add(ctx, d)
	return err
}

// GetProductGroupRootMp 遍历树形结构，返回节点的一级根节点映射Map
func (s *sProductGroup) GetProductGroupRootMp(root []*model.GroupTreeNode, groupIds []int64) (outMap map[int64]int64, err error) {
	outMap = make(map[int64]int64)
	if root == nil {
		return outMap, err
	}

	// 查找根节点
	outMap = findRoots(root, groupIds)

	return outMap, nil
}

// 构建节点映射
// 递归函数，用于遍历所有节点
func buildNodeMap(nodes []*model.GroupTreeNode) map[int64]*model.GroupTreeNode {
	nodeMap := make(map[int64]*model.GroupTreeNode)

	var traverse func(*model.GroupTreeNode)
	traverse = func(node *model.GroupTreeNode) {
		if node == nil {
			return
		}
		nodeMap[node.GroupId] = node
		for _, child := range node.Children {
			traverse(child)
		}
	}

	for _, node := range nodes {
		traverse(node)
	}

	return nodeMap
}

// 递归查找根节点
func findRoot(nodeMap map[int64]*model.GroupTreeNode, groupId int64) int64 {
	node := nodeMap[groupId]
	if node == nil {
		return 0 // 未找到节点
	}
	if node.GroupParentId == 0 {
		return node.GroupId // 找到根节点
	}
	return findRoot(nodeMap, node.GroupParentId) // 递归查找
}

// 查找给定 group_id 列表的根节点
func findRoots(groupTree []*model.GroupTreeNode, groupIds []int64) map[int64]int64 {
	nodeMap := buildNodeMap(groupTree)
	roots := make(map[int64]int64)
	for _, groupId := range groupIds {
		roots[groupId] = findRoot(nodeMap, groupId)
	}
	return roots
}

// GetProductGroupLevel2Tree 提取所有二级节点及其子节点，形成新的树状结构
func (s *sProductGroup) GetProductGroupLevel2Tree(root []*model.GroupTreeNode) (out []*model.GroupTreeNode, err error) {
	out = make([]*model.GroupTreeNode, 0)

	// 遍历根节点的子节点（一级节点）
	for _, child := range root {
		// 遍历一级节点的子节点（二级节点）
		for _, grandChild := range child.Children {
			// 创建一个新的二级节点，并复制其子节点
			newGrandChild := &model.GroupTreeNode{
				ProductGroup: grandChild.ProductGroup,
				Children:     grandChild.Children,
			}
			// 制定上级为0，即变更为一级节点
			newGrandChild.GroupParentId = 0
			out = append(out, newGrandChild)
		}
	}

	return out, nil
}
