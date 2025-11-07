package model

import "yinglianai.com/internal/model/entity"

// ---------------------------------------------------------------------------------------------------------------------
// 订单物流信息
// ---------------------------------------------------------------------------------------------------------------------

type LogisticsTrackOutput struct {
	Nu          string                  `json:"nu"`
	Com         string                  `json:"com"`
	IsCheck     int                     `json:"ischeck"`
	State       int                     `json:"state"`
	TrailUrl    string                  `json:"trail_url"`
	ArrivalTime string                  `json:"arrival_time"`
	TotalTime   string                  `json:"total_time"`
	RemainTime  string                  `json:"remain_time"`
	Data        []*LogisticsTrackDataVo `json:"data"`
	RouteInfo   Kd100MapTrackRouteInfo  `json:"route_info"`

	Express              *entity.ExpressBase          `json:"express"`
	OrderDeliveryAddress *entity.OrderDeliveryAddress `json:"order_delivery_address"`
}

type LogisticsTrackDataVo struct {
	FTime      string `json:"ftime"`
	Context    string `json:"context"`
	Status     string `json:"status"`
	StatusCode string `json:"status_code"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 地图轨迹查询
// ---------------------------------------------------------------------------------------------------------------------

type Kd100MapTrackParam struct {
	Com      string `json:"com"`
	Num      string `json:"num"`
	Phone    string `json:"phone"`
	From     string `json:"from"`
	To       string `json:"to"`
	ResultV2 string `json:"resultv2"`
	Show     string `json:"show"`
	Order    string `json:"order"`
}

// {
//		"message": "ok",
//		"state": "0",
//		"status": "200",
//		"condition": "F00",
//		"ischeck": "0",
//		"com": "ems",
//		"nu": "V030344422",
//		"data": [],
//		"routeInfo": {},
//		"isLoop": false,
//		"trailUrl": "https://api.kuaidi100.com/tools/map/bc80574d538262aecc897a469151f0e3",
//		"arrivalTime": "2020-12-19 16",
//		"totalTime": "2天1小时",
//		"remainTime": "1天2小时"
//	}

type Kd100MapTrackResp struct {
	Status      string                  `json:"status"` // 通讯状态
	Message     string                  `json:"message"`
	Nu          string                  `json:"nu"`
	Com         string                  `json:"com"`
	IsCheck     string                  `json:"ischeck"`     // 是否签收标记，0未签收，1已签收，请忽略，明细状态请参考state字段
	State       string                  `json:"state"`       // 快递单当前状态，默认为0在途，1揽收，2疑难，3签收，4退签，5派件，8清关，14拒签等10个主状态，如需要返回高级状态，请参考 resultv2 传值
	TrailUrl    string                  `json:"trailUrl"`    // 轨迹地图链接
	ArrivalTime string                  `json:"arrivalTime"` // 预计到达时间
	TotalTime   string                  `json:"totalTime"`   // 平均耗时
	RemainTime  string                  `json:"remainTime"`  // 到达还需多少时间
	Condition   string                  `json:"condition"`
	IsLoop      bool                    `json:"isLoop"`
	Data        []*Kd100MapTrackData    `json:"data"`
	RouteInfo   *Kd100MapTrackRouteInfo `json:"routeInfo"`
}

//  {
//			"context": "[深圳市】 【新南山科技北]正在第1次派件",
//			"time": "2020-12-19 15:30:10",
//			"ftime": "2020-12-19 15:30:10",
//			"status": "派件",
//			"areaCode": "CN440305000000",
//			"areaName": "广东,深圳市,南山区",
//			"location": "新南山科技北",
//			"areaCenter": "113.923552,22.528499",
//			"areaPinYin": "nan shan qu",
//			"statusCode": "5"
//		}

type Kd100MapTrackData struct {
	Time       string `json:"time"`
	FTime      string `json:"ftime"`
	Context    string `json:"context"`    // 内容
	AreaCode   string `json:"areaCode"`   // 本数据元对应的行政区域的编码，接口提交resultv2=3或者resultv2=5标记后才会出现
	AreaName   string `json:"areaName"`   // 本数据元对应的行政区域的名称，接口提交resultv2=3或者resultv2=5标记后才会出现
	Location   string `json:"location"`   // 本数据元对应的快件当前地点，接口中提交resultv2=5标记后才会出现
	AreaCenter string `json:"areaCenter"` // 本数据元对应的行政区域经纬度，接口中提交resultv2=5标记后才会出现
	AreaPinYin string `json:"areaPinYin"` // 本数据元对应的行政区域拼音，接口中提交resultv2=5标记后才会出现
	Status     string `json:"status"`     // 本数据元对应的物流状态名称或者高级状态名称，接口提交resultv2=3或者resultv2=5标记后才会出现
	StatusCode string `json:"statusCode"` // 本数据元对应的高级物流状态值，接口中提交resultv2=5标记后才会出现
}

// "routeInfo": {
//			"from": {
//				"number": "CN410202000000",
//				"name": "吉林,辽源市,东丰县"
//			},
//			"cur": {
//				"number": "CN440305000000",
//				"name": "广东,深圳市,南山区"
//			},
//			"to": {
//				"number": "CN440305000000",
//				"name": "广东,深圳市,南山区"
//			}
//		}

type Kd100MapTrackRouteInfo struct {
	From Kd100MapTrackRouteItem `json:"from"` // 出发地行政区信息
	Cur  Kd100MapTrackRouteItem `json:"cur"`  // 当前地行政区信息
	To   Kd100MapTrackRouteItem `json:"to"`   // 目的地行政区信息
}

type Kd100MapTrackRouteItem struct {
	Number string `json:"number"` // 政区信息编码
	Name   string `json:"name"`   // 政区信息名
}

// ---------------------------------------------------------------------------------------------------------------------
// 快递100响应结构体
// ---------------------------------------------------------------------------------------------------------------------

/**
{
  "result": false,
  "returnCode": "401",
  "message": "不支持此快递公司"
}
*/

type Kd100RespMsg struct {
	Result     bool   `json:"result"`
	ReturnCode string `json:"returnCode"`
	Message    string `json:"message"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 快递100地图订阅请求参数
// ---------------------------------------------------------------------------------------------------------------------

/**
{
  "result": false,
  "returnCode": "401",
  "message": "不支持此快递公司"
}
*/

type Kd100MapSubscribeParam struct {
	Key        string                         `json:"key"`
	Company    string                         `json:"company"`
	Number     string                         `json:"number"`
	From       string                         `json:"from"`
	To         string                         `json:"to"`
	Parameters Kd100MapSubscribeCallBackParam `json:"parameters"`
}
type Kd100MapSubscribeCallBackParam struct {
	CallbackUrl  string `json:"callbackurl"`
	Salt         string `json:"salt"`
	Phone        string `json:"phone"`
	MapConfigKey string `json:"mapConfigKey"`
	ResultV2     string `json:"resultv2"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 快递100地图轨迹推送请求
// ---------------------------------------------------------------------------------------------------------------------
// status	    String	polling	监控状态:polling:监控中，shutdown:结束，abort:中止，updateall：重新推送。其中当快递单为已签收时status=shutdown，当message为“3天查询无记录”或“60天无变化时”status= abort ，对于status=abort的状态，需要增加额外的处理逻辑
// billstatus	String	got	    包括got、sending、check三个状态，由于意义不大，已弃用，请忽略
// message	    String		    监控状态相关消息，如:3天查询无记录，60天无变化

type Kd100MapPollReq struct {
	Sign  string            `json:"sign"`
	Param Kd100MapPollParam `json:"param"`
}

type Kd100MapPollParam struct {
	Status     string            `json:"status"`
	BillStatus string            `json:"billstatus"`
	Message    string            `json:"message"`
	LastResult Kd100MapTrackResp `json:"lastResult"`
}
