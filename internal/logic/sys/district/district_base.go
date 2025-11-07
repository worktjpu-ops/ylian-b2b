package district

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
)

type sDistrictBase struct{}

func init() {
	service.RegisterDistrictBase(NewDistrictBase())
}

func NewDistrictBase() *sDistrictBase {
	return &sDistrictBase{}
}

// Tree 查询树形数据
func (s *sDistrictBase) Tree(ctx context.Context, in *do.DistrictBaseListInput) (out []*model.DistrictTreeNode, err error) {
	in.Sidx = dao.DistrictBase.Columns().DistrictSort

	list, err1 := dao.DistrictBase.Find(ctx, in)

	if err1 != nil {
		return out, err
	}

	// 数据处理
	var districtNode model.DistrictTreeNode
	s.makeTree(list, &districtNode)

	//或者无上级数据，加入列表 -- 用户树形搜索展示
	columnIds := array.Column(list, dao.DistrictBase.Columns().DistrictId)

	for _, c := range list {
		if c.DistrictParentId != 0 && !array.InArray(columnIds, c.DistrictParentId) {
			child := &model.DistrictTreeNode{}
			child.DistrictId = c.DistrictId
			child.DistrictName = c.DistrictName
			child.DistrictParentId = c.DistrictParentId
			child.DistrictSort = c.DistrictSort

			districtNode.Children = append(districtNode.Children, child)
		}
	}

	return districtNode.Children, nil
}

// 递归生成分类列表
func (s *sDistrictBase) makeTree(list []*entity.DistrictBase, tn *model.DistrictTreeNode) {
	for _, c := range list {
		if c.DistrictParentId == tn.DistrictId {
			child := &model.DistrictTreeNode{}

			child.DistrictId = c.DistrictId
			child.DistrictName = c.DistrictName
			child.DistrictParentId = c.DistrictParentId
			child.DistrictSort = c.DistrictSort

			tn.Children = append(tn.Children, child)
			s.makeTree(list, child)
		}
	}
}

// Find 查询数据
func (s *sDistrictBase) Find(ctx context.Context, in *do.DistrictBaseListInput) (out []*entity.DistrictBase, err error) {
	out, err = dao.DistrictBase.Find(ctx, in)

	return out, nil
}

// List 分页读取
func (s *sDistrictBase) List(ctx context.Context, in *do.DistrictBaseListInput) (out *do.DistrictBaseListOutput, err error) {
	list, err := dao.DistrictBase.List(ctx, in)

	gconv.Scan(list, &out)

	return out, nil
}

// Add 新增
func (s *sDistrictBase) Add(ctx context.Context, in *do.DistrictBase) (out interface{}, err error) {
	_, err = dao.DistrictBase.Add(ctx, in)
	if err != nil {
		return out, err
	}
	return in.DistrictId, err
}

// Edit 编辑
func (s *sDistrictBase) Edit(ctx context.Context, in *do.DistrictBase) (out interface{}, err error) {
	_, err = dao.DistrictBase.Edit(ctx, in.DistrictId, in)

	return in.DistrictId, err
}

// Remove 删除多条记录模式
func (s *sDistrictBase) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.DistrictBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// FindAddressFromText 查找地址
func (s *sDistrictBase) FindAddressFromText(ctx context.Context, addressStr string) (*entity.OrderLogisticsAddress, error) {
	pcMp, err := s.findProvinceCityMp(ctx)
	if err != nil {
		return nil, err
	}
	out := &entity.OrderLogisticsAddress{}
	addressStr = strings.TrimSpace(addressStr)
	// 查找省市
	for _, v := range pcMp {
		if !strings.Contains(addressStr, v.DistrictName) {
			continue
		}
		if v.DistrictParentId == 0 {
			out.ProvinceId = int64(v.DistrictId)
			out.Province = v.DistrictName
		} else {
			out.CityId = int64(v.DistrictId)
			out.City = v.DistrictName

			if p, ok := pcMp[v.DistrictParentId]; ok {
				out.ProvinceId = int64(p.DistrictId)
				out.Province = p.DistrictName
			}
		}
	}
	g.Log().Debug(ctx, out)
	if out.ProvinceId == 0 || out.CityId == 0 {
		return nil, nil
	}
	country := make([]*entity.DistrictBase, 0)
	err = dao.DistrictBase.Ctx(ctx).
		Fields(
			dao.DistrictBase.Columns().DistrictId,
			dao.DistrictBase.Columns().DistrictName,
			dao.DistrictBase.Columns().DistrictParentId,
		).
		Where(&do.DistrictBase{DistrictParentId: out.CityId}).
		OrderAsc(dao.DistrictBase.Columns().DistrictLevel).Scan(&country)
	if err != nil {
		return nil, err
	}
	for _, v := range country {
		if !strings.Contains(addressStr, v.DistrictName) {
			continue
		}
		out.CountyId = int64(v.DistrictId)
		out.County = v.DistrictName
	}
	addressStr = strings.Replace(addressStr, out.Province, "", 1)
	addressStr = strings.Replace(addressStr, out.City, "", 1)
	addressStr = strings.Replace(addressStr, out.County, "", 1)
	out.Address = strings.TrimSpace(addressStr)
	return out, nil
}

// findProvinceCityMp 查找省市
func (s *sDistrictBase) findProvinceCityMp(ctx context.Context) (map[uint]*entity.DistrictBase, error) {
	res := make([]*entity.DistrictBase, 0)
	err := dao.DistrictBase.Ctx(ctx).
		Fields(
			dao.DistrictBase.Columns().DistrictId,
			dao.DistrictBase.Columns().DistrictName,
			dao.DistrictBase.Columns().DistrictParentId,
		).
		Where(&do.DistrictBase{DistrictLevel: []uint{1, 2}}).
		OrderAsc(dao.DistrictBase.Columns().DistrictLevel).Scan(&res)
	if err != nil {
		return nil, err
	}
	out := make(map[uint]*entity.DistrictBase)
	for _, v := range res {
		out[v.DistrictId] = v
	}
	return out, nil
}
