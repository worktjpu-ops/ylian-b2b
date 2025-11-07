package internal

import (
	"context"
	"database/sql"
	"math"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// UserMessageDao is the data access object for table account_user_message.
type UserMessageDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns UserMessageColumns // columns contains all the column names of Table for convenient usage.
}

// UserMessageColumns defines and stores column names for table account_user_message.
type UserMessageColumns struct {
	MessageId         string // 消息编号
	MessageParentId   string // 上级编号
	UserId            string // 所属用户:发送者或者接收者，如果message_kind=1则为当前用户发送的消息。
	UserNickname      string // 用户昵称
	MessageKind       string // 消息种类(ENUM):1-发送消息;2-接收消息
	UserOtherId       string // 相关用户:发送者或者接收者
	UserOtherNickname string // 相关昵称:发送者或者接收者
	MessageTitle      string // 消息标题
	MessageContent    string // 消息内容
	MessageTime       string // 发送时间
	MessageIsRead     string // 是否读取(BOOL):0-未读;1-已读
	MessageIsDelete   string // 是否删除(BOOL):0-正常状态;1-删除状态
	MessageType       string // 消息类型(ENUM):1-系统消息;2-用户消息
	MessageCat        string // 消息类型(ENUM):text-文本消息;img-图片消息;video-视频消息;file:文件;location:位置;redpack:红包
	MessageDataType   string // 消息分类(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息
	MessageDataId     string // 消息数据:商品编号|订单编号
	MessageLength     string // 消息长度
	MessageW          string // 图片宽度
	MessageH          string // 图片高度
	PrimaryKey        string // 主键
}

// userMessageColumns holds the columns for table account_user_message.
var userMessageColumns = UserMessageColumns{
	MessageId:         "message_id",
	MessageParentId:   "message_parent_id",
	UserId:            "user_id",
	UserNickname:      "user_nickname",
	MessageKind:       "message_kind",
	UserOtherId:       "user_other_id",
	UserOtherNickname: "user_other_nickname",
	MessageTitle:      "message_title",
	MessageContent:    "message_content",
	MessageTime:       "message_time",
	MessageIsRead:     "message_is_read",
	MessageIsDelete:   "message_is_delete",
	MessageType:       "message_type",
	MessageCat:        "message_cat",
	MessageDataType:   "message_data_type",
	MessageDataId:     "message_data_id",
	MessageLength:     "message_length",
	MessageW:          "message_w",
	MessageH:          "message_h",
	PrimaryKey:        "message_id",
}

// NewUserMessageDao creates and returns a new DAO object for table data access.
func NewUserMessageDao() *UserMessageDao {
	return &UserMessageDao{
		group:   "account",
		table:   "account_user_message",
		columns: userMessageColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserMessageDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserMessageDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserMessageDao) Columns() UserMessageColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserMessageDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserMessageDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserMessageDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *UserMessageDao) Get(ctx context.Context, id any) (one *entity.UserMessage, err error) {
	var entitys []*entity.UserMessage
	entitys, err = dao.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entitys) > 0 {
		one = entitys[0]
	}

	return one, err
}

// Gets 读取多条记录
func (dao *UserMessageDao) Gets(ctx context.Context, id any) (entitys []*entity.UserMessage, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *UserMessageDao) Find(ctx context.Context, in *do.UserMessageListInput) (out []*entity.UserMessage, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// FindOne 查询一条数据
func (dao *UserMessageDao) FindOne(ctx context.Context, in *do.UserMessageListInput) (one *entity.UserMessage, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.UserMessage
	entitys, err = dao.Find(ctx, in)

	if err != nil {
		return nil, err
	}

	if len(entitys) > 0 {
		one = entitys[0]
	}

	return one, err
}

// Find 查询字段数据
func (dao *UserMessageDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.UserMessageListInput) (out gdb.Result, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Fields(fieldNamesOrMapStruct).Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	out, err = query.All()

	if err != nil {
		return out, err
	}

	return out, nil
}

// FindKey 查询主键数据
func (dao *UserMessageDao) FindKey(ctx context.Context, in *do.UserMessageListInput) (out []interface{}, err error) {
	idRes, err := dao.FindFields(ctx, dao.Columns().PrimaryKey, in)

	if err != nil {
		return nil, err
	}

	for _, record := range idRes {
		if !record[dao.Columns().PrimaryKey].IsEmpty() {
			out = append(out, record[dao.Columns().PrimaryKey])
		}
	}

	return out, err
}

// List 分页读取
func (dao *UserMessageDao) List(ctx context.Context, in *do.UserMessageListInput) (out *do.UserMessageListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.UserMessageListOutput{}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return nil, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 分页
	query = query.Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// Add 新增
func (dao *UserMessageDao) Add(ctx context.Context, in *do.UserMessage) (lastInsertId int64, err error) {
	data := do.UserMessage{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *UserMessageDao) Edit(ctx context.Context, id any, in *do.UserMessage) (int64, error) {
	data := do.UserMessage{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *UserMessageDao) EditWhere(ctx context.Context, where *do.UserMessageListInput, in *do.UserMessage) (int64, error) {
	data := do.UserMessage{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *UserMessageDao) Save(ctx context.Context, in *do.UserMessage) (affected int64, err error) {
	data := do.UserMessage{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *UserMessageDao) Saves(ctx context.Context, in []*do.UserMessage) (affected int64, err error) {
	data := []do.UserMessage{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *UserMessageDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *UserMessageDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *UserMessageDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *UserMessageDao) RemoveWhere(ctx context.Context, where *do.UserMessageListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *UserMessageDao) Count(ctx context.Context, in *do.UserMessageListInput) (count int, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	//记录数
	count, err = query.Count()

	if err != nil {
		return 0, err
	}

	return count, nil
}
