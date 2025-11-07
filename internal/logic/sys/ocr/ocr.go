package ocr

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"yinglianai.com/utility"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	ocrapi20210707 "github.com/alibabacloud-go/ocr-api-20210707/v3/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sOcr struct{}

func init() {
	service.RegisterOcr(New())
}

func New() *sOcr {
	return &sOcr{}
}

func (s *sOcr) client(ctx context.Context) (*ocrapi20210707.Client, error) {
	config := &openapi.Config{
		AccessKeyId:     tea.String(g.Cfg("ocr").MustGet(ctx, "aliyun.accessKeyId").String()),
		AccessKeySecret: tea.String(g.Cfg("ocr").MustGet(ctx, "aliyun.accessKeySecret").String()),
		Endpoint:        tea.String(g.Cfg("ocr").MustGet(ctx, "aliyun.endpoint").String()),
	}
	fmt.Println(*config)
	return ocrapi20210707.NewClient(config)
}

func (s *sOcr) IdCard(ctx context.Context, in *model.OcrInput) (*model.OcrIdCardOutput, error) {
	if utility.IsDemo(ctx) {
		return &model.OcrIdCardOutput{}, nil
	}
	out := &model.OcrIdCardOutput{}

	client, err := s.client(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return nil, gerror.NewCode(code.OcrErr)
	}

	req := &ocrapi20210707.RecognizeAllTextRequest{
		Url:  tea.String(in.Url),
		Type: tea.String("IdCard"),
	}
	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		resp, _err := client.RecognizeAllTextWithOptions(req, runtime)
		if _err != nil {
			return _err
		}
		g.Log().Debug(ctx, resp.Body.Data)
		data := resp.Body.Data.SubImages[0].KvInfo.Data
		if err := gconv.Scan(data, &out); err != nil {
			return err
		}
		return nil
	}()

	if err := s.decodeTryErr(ctx, tryErr); err != nil {
		g.Log().Error(ctx, err)
		return nil, err
	}
	return out, nil
}

func (s *sOcr) BusinessLicense(ctx context.Context, in *model.OcrInput) (*model.OcrBusinessLicenseOutput, error) {
	if utility.IsDemo(ctx) {
		return &model.OcrBusinessLicenseOutput{}, nil
	}
	out := &model.OcrBusinessLicenseOutput{}

	client, err := s.client(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return nil, gerror.NewCode(code.OcrErr)
	}

	req := &ocrapi20210707.RecognizeAllTextRequest{
		Url:  tea.String(in.Url),
		Type: tea.String("BusinessLicense"),
	}
	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		resp, _err := client.RecognizeAllTextWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		g.Log().Debug(ctx, resp.Body.Data)
		data := resp.Body.Data.SubImages[0].KvInfo.Data
		if err := gconv.Scan(data, &out); err != nil {
			return err
		}

		return nil
	}()
	district, err := service.DistrictBase().FindAddressFromText(ctx, out.BusinessAddress)
	if err != nil {
		return nil, err
	}
	out.Address = district

	if err := s.decodeTryErr(ctx, tryErr); err != nil {
		g.Log().Error(ctx, err)
		return nil, err
	}
	return out, nil
}

func (s *sOcr) BankCard(ctx context.Context, in *model.OcrInput) (*model.OcrBankCardOutput, error) {
	if utility.IsDemo(ctx) {
		return &model.OcrBankCardOutput{}, nil
	}
	out := &model.OcrBankCardOutput{}

	client, err := s.client(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return nil, gerror.NewCode(code.OcrErr)
	}

	req := &ocrapi20210707.RecognizeAllTextRequest{
		Url:  tea.String(in.Url),
		Type: tea.String("BankCard"),
	}
	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		resp, _err := client.RecognizeAllTextWithOptions(req, runtime)
		if _err != nil {
			return _err
		}
		g.Log().Debug(ctx, resp.Body.Data)
		data := resp.Body.Data.SubImages[0].KvInfo.Data
		if err := gconv.Scan(data, &out); err != nil {
			return err
		}

		return nil
	}()

	if err := s.decodeTryErr(ctx, tryErr); err != nil {
		g.Log().Error(ctx, err)
		return nil, err
	}
	return out, nil
}

func (s *sOcr) BankAccountPermit(ctx context.Context, in *model.OcrInput) (*model.OcrBankAccountPermitOutput, error) {
	out := &model.OcrBankAccountPermitOutput{}

	client, err := s.client(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return nil, gerror.NewCode(code.OcrErr)
	}

	req := &ocrapi20210707.RecognizeAllTextRequest{
		Url:  tea.String(in.Url),
		Type: tea.String("BankAccountPermit"),
	}
	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		resp, _err := client.RecognizeAllTextWithOptions(req, runtime)
		if _err != nil {
			return _err
		}
		g.Log().Debug(ctx, resp.Body.Data)
		data := resp.Body.Data.SubImages[0].KvInfo.Data
		if err := gconv.Scan(data, &out); err != nil {
			return err
		}

		return nil
	}()
	yeepayBank, err := service.YeepayBank().FindBankFromText(ctx, out.DepositaryBank)
	if err != nil {
		return nil, err
	}
	out.YeepayBank = yeepayBank

	if err := s.decodeTryErr(ctx, tryErr); err != nil {
		g.Log().Error(ctx, err)
		return nil, err
	}
	return out, nil
}

func (s *sOcr) decodeTryErr(ctx context.Context, tryErr error) error {
	if tryErr != nil {
		var errSdk = &tea.SDKError{}
		if _t, ok := tryErr.(*tea.SDKError); ok {
			errSdk = _t
		} else {
			errSdk.Message = tea.String(tryErr.Error())
		}
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		// 错误 message
		// 诊断地址
		var data interface{}
		d := json.NewDecoder(strings.NewReader(tea.StringValue(errSdk.Data)))
		if err := d.Decode(&data); err != nil {
			return err
		}
		if m, ok := data.(map[string]interface{}); ok {
			recommend, _ := m["Recommend"]
			g.Log().Error(ctx, recommend)
		}
		_, _err := util.AssertAsString(errSdk.Message)
		if _err != nil {
			return _err
		}
	}
	return nil
}
