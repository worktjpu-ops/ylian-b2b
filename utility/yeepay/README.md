# 易宝 SDK

这里实现了易宝相关 API 操作，无业务代码，业务代码需要在 `IPaymentYop` 再包装一层后在使用



## 签名实现

签名方法主要在`signatureRequest` ，一般无需关心这个签名，通过 `NewClient` 得到的方法都已经自动实现签名了

## 使用方法

在 `internal/logic/pay/payment_yeepay.go` 和`internal/logic/pay/payment_yeepay_biz.go` 中有使用实例，业务相关代码都写在这里就好了



## 新增一个新的接口

1. utility/yeepay/consts/constant.go 添加 url 路径

2. utility/yeepay/*.go 添加方法，如

   ```go
   // GetCardBinInfo 银行卡bin识别 -- 文档说明
   // 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__frontcashier__getcardbin
   func (c *Client) GetCardBinInfo(ctx context.Context, bm map[string]any) (out *CardBinInfoRes, err error) {
   	_, bs, err := c.doPost(ctx, consts.GetCardBinInfo, bm) // 主要是这个请求方式和 url
   	if err != nil {
   		return nil, err
   	}
   	yopRsp := &CommonRsp[*CardBinInfoRes]{}
   	if err = json.Unmarshal(bs, yopRsp); err != nil {
   		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
   	}
   	if yopRsp.ApiError != nil {
   		return nil, yopRsp.ApiError
   	}
   	if yopRsp.Result.Code != "NOP00000" { // 不同的 API 会返回不同的业务码，需要修改
   		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
   	}
   	return yopRsp.Result, nil
   }
   ```

3. utility/yeepay/model_*.go 文件添加 以 Res 结尾的结构体，`model_*.go` 相关的问题是存放数据结构的

   ```go
   type CardBinInfoRes struct {
   	CommonCode // 内嵌结构体，有可能是 code 或 returncode，注意区分
   
   	BankCardType string `json:"bankCardType"` // 银行卡类型 DEBIT:借记卡 CREDIT:贷记卡
   	BankName     string `json:"bankName"`     // 银行名称
   	BankCode     string `json:"bankCode"`     // 银行编码
   }
   ```

4. utility/yeepay/front_*_test.go 添加测试函数来测试

   ```go
   func TestClient_GetCardBinInfo(t *testing.T) {
   	client, err := NewClientFromString(testAppId, testKey)
   	assert.NoError(t, err)
   	bm := g.Map{
   		"bankCardNo": "",
   	}
   
   	prePay, err := client.GetCardBinInfo(context.TODO(), bm)
   	assert.NoError(t, err)
   	fmt.Println(prePay)
   }
   ```

如果不定义结构体也可以，这样直接使用未实现的接口

```go
func TestRequest(t *testing.T) {
	client, err := NewClientFromString(testAppId, testKey)
	assert.NoError(t, err)

	bm := map[string]any{
		"bankCardNo": "",
	}
	_, bs, err := client.doPost(context.TODO(), "/rest/v1.0/frontcashier/getcardbin", bm)
	assert.NoError(t, err)

	var res map[string]any
	err = json.Unmarshal(bs, &res)
	assert.NoError(t, err)
}
```



对于不同的接口可能需要 GET 或 POST 等方法，`doGet`、`doPost`、`doPostJson`、`doPostFile` 等方法实现

