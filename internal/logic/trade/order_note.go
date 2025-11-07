package trade

import (
	"context"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sOrderNote struct{}

func init() {
	service.RegisterOrderNote(NewOrderNote())
}

func NewOrderNote() *sOrderNote {
	return &sOrderNote{}
}

// Get 读取订单
func (s *sOrderNote) Get(ctx context.Context, id any) (out *entity.OrderNote, err error) {
	var list []*entity.OrderNote
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sOrderNote) Gets(ctx context.Context, id any) (list []*entity.OrderNote, err error) {
	err = dao.OrderNote.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderNote) Find(ctx context.Context, in *do.OrderNoteListInput) (out []*entity.OrderNote, err error) {
	in.Sidx = dao.OrderNote.Columns().Id
	in.Sort = ml.ORDER_BY_DESC
	out, err = dao.OrderNote.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderNote) List(ctx context.Context, in *do.OrderNoteListInput) (out *do.OrderNoteListOutput, err error) {
	out, err = dao.OrderNote.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderNote) Add(ctx context.Context, in *do.OrderNote) (lastInsertId int64, err error) {
	errTx := dao.OrderNote.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		lastInsertId, err = dao.OrderNote.Add(ctx, in)
		if err != nil {
			return err
		}
		if model.NoteTypeEnum(gvar.New(in.NoteType).String()) == consts.NoteTypeOrderRemark {
			res, errInc := dao.OrderInfo.Ctx(ctx).
				Where(dao.OrderInfo.Columns().OrderId, in.ObjId).
				Increment(dao.OrderInfo.Columns().SNoteNum, 1)
			if errInc != nil {
				return errInc
			}
			affect, errInc2 := res.RowsAffected()
			if errInc2 != nil {
				return errInc2
			}
			if affect == 0 {
				return gerror.New("订单不存在")
			}
		}
		if model.NoteTypeEnum(gvar.New(in.NoteType).String()) == consts.NoteTypeOrderMsg {
			res, errInc := dao.OrderInfo.Ctx(ctx).
				Where(dao.OrderInfo.Columns().OrderId, in.ObjId).
				Increment(dao.OrderInfo.Columns().BNoteNum, 1)
			if errInc != nil {
				return errInc
			}
			affect, errInc2 := res.RowsAffected()
			if errInc2 != nil {
				return errInc2
			}
			if affect == 0 {
				return gerror.New("订单不存在")
			}
		}
		return nil
	})
	return lastInsertId, errTx
}

// Edit 编辑
func (s *sOrderNote) Edit(ctx context.Context, in *do.OrderNote) (affected int64, err error) {
	_, err = dao.OrderNote.Edit(ctx, in.Id, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderNote) Remove(ctx context.Context, in *do.OrderNoteListInput) (affected int64, err error) {

	affected, err = dao.OrderNote.RemoveWhere(ctx, in)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetRemarkList 获取订单备注列表
func (s *sOrderNote) GetRemarkList(ctx context.Context, in *model.OrderRemarkListInput) (*model.OrderRemarkListOutput, error) {
	out := &model.OrderRemarkListOutput{}

	q := &do.OrderNoteListInput{
		BaseList: in.BaseList,
		Where: do.OrderNote{
			ObjId:    in.ObjId,
			StoreId:  in.StoreId,
			NoteType: in.NoteType,
		},
	}
	list, err := s.List(ctx, q)
	if err != nil {
		return nil, err
	}
	if err := gconv.Scan(list, out); err != nil {
		return nil, err
	}

	return out, nil
}
