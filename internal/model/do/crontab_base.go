package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// CrontabBase is the golang structure of table sys_crontab_base for DAO operations like Where/Data.
type CrontabBase struct {
	g.Meta             `orm:"table:sys_crontab_base, do:true"`
	CrontabId          interface{} // 任务编号
	CrontabName        interface{} // 任务名称
	CrontabFile        interface{} // 任务脚本
	CrontabLastExeTime interface{} // 上次执行时间
	CrontabNextExeTime interface{} // 下次执行时间
	CrontabMinute      interface{} // 分钟(LIST):*-每分; 0-0;1-1; 2-2; 3-3; 4-4; 5-5; 6-6; 7-7; 8-8; 9-9; 10-10; 11-11; 12-12; 13-13; 14-14; 15-15; 16-16; 17-17; 18-18; 19-19; 20-20; 21-21; 22-22; 23-23; 24-24; 25-25; 26-26; 27-27; 28-28; 29-29; 30-30; 31-31; 32-32; 33-33; 34-34; 35-35; 36-36; 37-37; 38-38; 39-39; 40-40; 41-41; 42-42; 43-43; 44-44; 45-45; 46-46; 47-47; 48-48; 49-49; 50-50; 51-51; 52-52; 53-53; 54-54; 55-55; 56-56; 57-57; 58-58; 59-59
	CrontabHour        interface{} // 小时(LIST):*-任意; 0-0;1-1; 2-2; 3-3; 4-4; 5-5; 6-6; 7-7; 8-8; 9-9; 10-10; 11-11; 12-12; 13-13; 14-14; 15-15; 16-16; 17-17; 18-18; 19-19; 20-20; 21-21; 22-22; 23-23
	CrontabDay         interface{} // 每天(LIST):*-任意;1-1; 2-2; 3-3; 4-4; 5-5; 6-6; 7-7; 8-8; 9-9; 10-10; 11-11; 12-12; 13-13; 14-14; 15-15; 16-16; 17-17; 18-18; 19-19; 20-20; 21-21; 22-22; 23-23; 24-24; 25-25; 26-26; 27-27; 28-28; 29-29; 30-30; 31-31
	CrontabMonth       interface{} // 每月(LIST):*-任意;1-1月; 2-2月; 3-3月; 4-4月; 5-5月; 6-6月; 7-7月; 8-8月; 9-9月; 10-10月; 11-11月; 12-12月
	CrontabWeek        interface{} // 每周(LIST):*-每周;0-周日; 1-周一;2-周二;3-周三;4-周四;5-周五;6-周六
	CrontabEnable      interface{} // 是否启用(BOOL):0-禁用; 1-启用
	CrontabBuildin     interface{} // 是否内置(BOOL):0-否; 1-是
	CrontabRemark      interface{} // 任务备注
}

type CrontabBaseListInput struct {
	ml.BaseList
	Where CrontabBase // 查询条件
}

type CrontabBaseListOutput struct {
	Items   []*entity.CrontabBase // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type CrontabBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
