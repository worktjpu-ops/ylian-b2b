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

// MessageTemplateDao is the data access object for table sys_message_template.
type MessageTemplateDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns MessageTemplateColumns // columns contains all the column names of Table for convenient usage.
}

// MessageTemplateColumns defines and stores column names for table sys_message_template.
type MessageTemplateColumns struct {
	MessageId           string // 模板编号
	MessageCode         string // 模板编码
	MessageName         string // 模板名称
	MessageEmailTitle   string // 邮件标题
	MessageEmailContent string // 邮件内容
	MessageContent      string // 站内消息
	MessageSms          string // 短信内容
	MessageApp          string // APP内容
	MessageType         string // 消息类型(ENUM):1-用户;2-商家;3-平台;
	MessageEnable       string // 站内通知(BOOL):0-禁用;1-启用
	MessageSmsEnable    string // 短息通知(BOOL):0-禁用;1-启用
	MessageEmailEnable  string // 邮件通知(BOOL):0-禁用;1-启用
	MessageWechatEnable string // 微信通知(BOOL):0-禁用;1-启用
	MessageXcxEnable    string // 小程序通知(BOOL):0-禁用;1-启用
	MessageAppEnable    string // APP推送(BOOL):0-禁用;1-启用
	MessageSmsForce     string // 手机短信(BOOL):0-不强制;1-强制
	MessageEmailForce   string // 邮件(BOOL):0-不强制;1-强制
	MessageAppForce     string // APP(BOOL):0-不强制;1-强制
	MessageForce        string // 站内信(BOOL):0-不强制;1-强制
	MessageCategory     string // 消息分组(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息
	MessageOrder        string // 消息排序
	MessageTplId        string // 模板编号
	PrimaryKey          string // 主键
}

// messageTemplateColumns holds the columns for table sys_message_template.
var messageTemplateColumns = MessageTemplateColumns{
	MessageId:           "message_id",
	MessageCode:         "message_code",
	MessageName:         "message_name",
	MessageEmailTitle:   "message_email_title",
	MessageEmailContent: "message_email_content",
	MessageContent:      "message_content",
	MessageSms:          "message_sms",
	MessageApp:          "message_app",
	MessageType:         "message_type",
	MessageEnable:       "message_enable",
	MessageSmsEnable:    "message_sms_enable",
	MessageEmailEnable:  "message_email_enable",
	MessageWechatEnable: "message_wechat_enable",
	MessageXcxEnable:    "message_xcx_enable",
	MessageAppEnable:    "message_app_enable",
	MessageSmsForce:     "message_sms_force",
	MessageEmailForce:   "message_email_force",
	MessageAppForce:     "message_app_force",
	MessageForce:        "message_force",
	MessageCategory:     "message_category",
	MessageOrder:        "message_order",
	MessageTplId:        "message_tpl_id",
	PrimaryKey:          "message_id",
}

// NewMessageTemplateDao creates and returns a new DAO object for table data access.
func NewMessageTemplateDao() *MessageTemplateDao {
	return &MessageTemplateDao{
		group:   "sys",
		table:   "sys_message_template",
		columns: messageTemplateColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *MessageTemplateDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *MessageTemplateDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *MessageTemplateDao) Columns() MessageTemplateColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *MessageTemplateDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *MessageTemplateDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *MessageTemplateDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *MessageTemplateDao) Get(ctx context.Context, id any) (one *entity.MessageTemplate, err error) {
	var entitys []*entity.MessageTemplate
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
func (dao *MessageTemplateDao) Gets(ctx context.Context, id any) (entitys []*entity.MessageTemplate, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *MessageTemplateDao) Find(ctx context.Context, in *do.MessageTemplateListInput) (out []*entity.MessageTemplate, err error) {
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
func (dao *MessageTemplateDao) FindOne(ctx context.Context, in *do.MessageTemplateListInput) (one *entity.MessageTemplate, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.MessageTemplate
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
func (dao *MessageTemplateDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.MessageTemplateListInput) (out gdb.Result, err error) {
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
func (dao *MessageTemplateDao) FindKey(ctx context.Context, in *do.MessageTemplateListInput) (out []interface{}, err error) {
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
func (dao *MessageTemplateDao) List(ctx context.Context, in *do.MessageTemplateListInput) (out *do.MessageTemplateListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.MessageTemplateListOutput{}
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
func (dao *MessageTemplateDao) Add(ctx context.Context, in *do.MessageTemplate) (lastInsertId int64, err error) {
	data := do.MessageTemplate{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *MessageTemplateDao) Edit(ctx context.Context, id any, in *do.MessageTemplate) (int64, error) {
	data := do.MessageTemplate{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *MessageTemplateDao) EditWhere(ctx context.Context, where *do.MessageTemplateListInput, in *do.MessageTemplate) (int64, error) {
	data := do.MessageTemplate{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *MessageTemplateDao) Save(ctx context.Context, in *do.MessageTemplate) (affected int64, err error) {
	data := do.MessageTemplate{}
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
func (dao *MessageTemplateDao) Saves(ctx context.Context, in []*do.MessageTemplate) (affected int64, err error) {
	data := []do.MessageTemplate{}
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
func (dao *MessageTemplateDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *MessageTemplateDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *MessageTemplateDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *MessageTemplateDao) RemoveWhere(ctx context.Context, where *do.MessageTemplateListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *MessageTemplateDao) Count(ctx context.Context, in *do.MessageTemplateListInput) (count int, err error) {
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
