package yeepay

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"yinglianai.com/utility/yeepay/auth"
	"yinglianai.com/utility/yeepay/consts"
)

func TestClient_authorization(t *testing.T) {
	ctrl := gomock.NewController(t)

	nowFunc = func() time.Time {
		return time.Date(2024, 9, 10, 19, 00, 00, 0, time.UTC)
	}

	t.Run("test get", func(t *testing.T) {
		c, err := NewClientFromString(testKey, testKey)
		assert.NoError(t, err)
		signer := auth.NewMockSigner(ctrl)
		signer.EXPECT().Sign(gomock.Any(), gomock.Any()).Return("", nil)
		want := "YOP-RSA2048-SHA256 yop-auth-v3/MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQDUf0pExl7+XtnGEIC+HkadNoHlsf7nz4ZMozzXsFjoqaR3U07ssZCbdDOtHzFpeXR+Hk5Zrz0uP5qgIbWLcQrQkBmEoXlNwyFX2sL9zUMbs4UjWBcGuJHyzCiEcqVX3FXFRufXe7CBWX0J+h3FymLe6T1GI4FiWphMIQPVTLdWZmLWFWRBbfggRTHfi21pxT/J84jZnKGrCuCv/4Gt3UDJSvrxUcxOCJIuTueaBNbHfA1x4pDfWjzRBcwgokIinI/epTNqI0M75FmbDfxtxRCFpsnbQ7FE1PMEKUJ5TjmGgKPrDrgYF5rJtSoH/vasQHT008W5sQQueFr1dLPPcCtFAgMBAAECggEAHvhESzy8GIebZqX+FXdVJFGO4fqso31X3fCGjArsElCzIx71qEKCyF1JsMgUjAJDC6SAF8sV+BkWAJOZIW8Cu/3ccjuUcdRoFiVQeOwDBVUHKO0MQhMBVmkR2Kfa2DDJIVzhqkKhKWDw+9TDpRGHkmRc5U2EbGC2xJWlON+a8tDqQ1fmqlVE4HoBU86rnWdR3J+McbO+n6GdtX2c//k6GBQ4u7eRETlX0UKD+/GsdiR+zSaASjBulrxrw2LloTLWKHbGPUJo9hYbnWPKf3QOhOZcXOT6Lcsl2vmdtpXP5uNmj1LLATfexLNMBQM++IAb4kkb8E9vE2JIUbsL/TVngQKBgQDuTBZl3h68lCGVF1SMn8eQnR+tO7ikL6zJVuRjp5VPIXpdrk2gdQB1LGuleZFXqQFuwZ/MS7lRowTwgFSRbcHMjYG2k1Cq+h0pvL9dbk/kI6C+oAmUgmWkVSXxWFNdx6hJJY8MdDDZs1MNsmY+V8xFAj5ccGIflofjDN6RyO2UQQKBgQDkSIp/jeLoCfpeig93vH9z6tED2nVNYdh12Wz1KZYw2LvOugXaKSHQvUP3kIGjHoHHDGzO+/MgZ3QNoXAyj1iP9MRgAzrLmK6TyV0jLd0xZWP29k9MI2jKW8emg8xpJdnNo5/1SsLTkMlcGgIo6zagQ7a082XFhXn8AJCDEaLGBQKBgQC4LnsJVTrwipXCRHwHDOAUeD0pigVWcbrdC5oPJFIVDU0k5zn8kTI/Xov9JA8gb/I5htJZ9xVPce65bJbwqKKn1Z+yW/53iEXOIqLONhrtvFPbwppk/LxO3bkr5xbYXx9FGhCMkanIOgAxj/fSq82ocOl+TSaqP5Db/vBwQZrPgQKBgF/kHNFRv3Oq5VGa+r5YHs2JYH0W4dk8dZmjWEJvUph4IgPHXjfyuTKenhM6z0m+wdLj5DzZ1pnQ+w3St3d1gUUPEwIluSfWndaUahwh4t0h8ujFNDAOW7FM9kN6731nmeLojYOTAN2v3vViM3AOxaZyayf9ac2bsM7rScjUuqQlAoGAGYcDfxKz8+rzCAVdaXbBwD7GNyOz59kBMqf629E4P4mGyan+tnZcW2YfWhQNnHD8+sylsaj8OxJ3jLn9tGKDLsXBPG7002h+ny/hgZFg1RPEjwNOf+VI3cLKuvbfM9HGeAc5mInnyz4fDQWDz1pkpWvBByhkhzvpYQakgBignDs=/2024-09-10T19:00:00Z/1800/x-yop-appkey;x-yop-content-sha256;x-yop-request-id/"
		header := http.Header{}
		header.Set(consts.HeaderRequestID, "a2b00146-0fad-48d3-b0f9-5cf48474adc4")
		header.Set(consts.HeaderAppKey, "app_100123456789")
		header.Set(consts.HeaderContentSha256, "54a5edfc94b5f3042cc00349e1beb64b7aebb43407dc33da48e48c53b56cdeed")

		c.signer = signer
		got, err := c.authorization(
			context.Background(),
			http.MethodGet,
			"/rest/v1.0/aggpay/pre-pay",
			"key=value",
			header)
		if (err != nil) != false {
			t.Errorf("authorization() error = %v, wantErr %v", err, false)
			return
		}
		if got != want {
			t.Errorf("authorization() got = %v, want %v", got, want)
		}
	})

	t.Run("test post", func(t *testing.T) {
		c, err := NewClientFromString(testKey, testKey)
		assert.NoError(t, err)
		signer := auth.NewMockSigner(ctrl)
		signer.EXPECT().Sign(gomock.Any(), gomock.Any()).Return("", nil)
		want := "YOP-RSA2048-SHA256 yop-auth-v3/MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQDUf0pExl7+XtnGEIC+HkadNoHlsf7nz4ZMozzXsFjoqaR3U07ssZCbdDOtHzFpeXR+Hk5Zrz0uP5qgIbWLcQrQkBmEoXlNwyFX2sL9zUMbs4UjWBcGuJHyzCiEcqVX3FXFRufXe7CBWX0J+h3FymLe6T1GI4FiWphMIQPVTLdWZmLWFWRBbfggRTHfi21pxT/J84jZnKGrCuCv/4Gt3UDJSvrxUcxOCJIuTueaBNbHfA1x4pDfWjzRBcwgokIinI/epTNqI0M75FmbDfxtxRCFpsnbQ7FE1PMEKUJ5TjmGgKPrDrgYF5rJtSoH/vasQHT008W5sQQueFr1dLPPcCtFAgMBAAECggEAHvhESzy8GIebZqX+FXdVJFGO4fqso31X3fCGjArsElCzIx71qEKCyF1JsMgUjAJDC6SAF8sV+BkWAJOZIW8Cu/3ccjuUcdRoFiVQeOwDBVUHKO0MQhMBVmkR2Kfa2DDJIVzhqkKhKWDw+9TDpRGHkmRc5U2EbGC2xJWlON+a8tDqQ1fmqlVE4HoBU86rnWdR3J+McbO+n6GdtX2c//k6GBQ4u7eRETlX0UKD+/GsdiR+zSaASjBulrxrw2LloTLWKHbGPUJo9hYbnWPKf3QOhOZcXOT6Lcsl2vmdtpXP5uNmj1LLATfexLNMBQM++IAb4kkb8E9vE2JIUbsL/TVngQKBgQDuTBZl3h68lCGVF1SMn8eQnR+tO7ikL6zJVuRjp5VPIXpdrk2gdQB1LGuleZFXqQFuwZ/MS7lRowTwgFSRbcHMjYG2k1Cq+h0pvL9dbk/kI6C+oAmUgmWkVSXxWFNdx6hJJY8MdDDZs1MNsmY+V8xFAj5ccGIflofjDN6RyO2UQQKBgQDkSIp/jeLoCfpeig93vH9z6tED2nVNYdh12Wz1KZYw2LvOugXaKSHQvUP3kIGjHoHHDGzO+/MgZ3QNoXAyj1iP9MRgAzrLmK6TyV0jLd0xZWP29k9MI2jKW8emg8xpJdnNo5/1SsLTkMlcGgIo6zagQ7a082XFhXn8AJCDEaLGBQKBgQC4LnsJVTrwipXCRHwHDOAUeD0pigVWcbrdC5oPJFIVDU0k5zn8kTI/Xov9JA8gb/I5htJZ9xVPce65bJbwqKKn1Z+yW/53iEXOIqLONhrtvFPbwppk/LxO3bkr5xbYXx9FGhCMkanIOgAxj/fSq82ocOl+TSaqP5Db/vBwQZrPgQKBgF/kHNFRv3Oq5VGa+r5YHs2JYH0W4dk8dZmjWEJvUph4IgPHXjfyuTKenhM6z0m+wdLj5DzZ1pnQ+w3St3d1gUUPEwIluSfWndaUahwh4t0h8ujFNDAOW7FM9kN6731nmeLojYOTAN2v3vViM3AOxaZyayf9ac2bsM7rScjUuqQlAoGAGYcDfxKz8+rzCAVdaXbBwD7GNyOz59kBMqf629E4P4mGyan+tnZcW2YfWhQNnHD8+sylsaj8OxJ3jLn9tGKDLsXBPG7002h+ny/hgZFg1RPEjwNOf+VI3cLKuvbfM9HGeAc5mInnyz4fDQWDz1pkpWvBByhkhzvpYQakgBignDs=/2024-09-10T19:00:00Z/1800/x-yop-appkey;x-yop-content-sha256;x-yop-request-id/"
		header := http.Header{}
		header.Set(consts.HeaderRequestID, "a2b00146-0fad-48d3-b0f9-5cf48474adc4")
		header.Set(consts.HeaderAppKey, "app_100123456789")
		header.Set(consts.HeaderContentSha256, "54a5edfc94b5f3042cc00349e1beb64b7aebb43407dc33da48e48c53b56cdeed")

		c.signer = signer
		got, err := c.authorization(
			context.Background(),
			http.MethodPost,
			"/rest/v1.0/aggpay/pre-pay",
			"key=value",
			header)
		if (err != nil) != false {
			t.Errorf("authorization() error = %v, wantErr %v", err, false)
			return
		}
		if got != want {
			t.Errorf("authorization() got = %v, want %v", got, want)
		}
	})

}

func TestClient_handleSignatureBeforeRequest(t *testing.T) {
	t.Run("test get", func(t *testing.T) {
		mockErr := errors.New("mock err")
		c, err := NewClientFromString(testKey, testKey)
		assert.NoError(t, err)
		gc := gclient.New()

		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(
			gc, "Next", func(_ *gclient.Client, r *http.Request) (*gclient.Response, error) {
				testMethod(t, r, http.MethodGet)
				testParams(t, r, "key=value")
				assert.Equal(t, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", r.Header.Get(consts.HeaderContentSha256))
				testBody(t, r, "")
				return nil, mockErr
			},
		)
		req := httptest.NewRequest(http.MethodGet, c.getBaseUrl("/rest/?key=value"), nil)
		_, err = c.handleSignatureBeforeRequest(gc, req)
		assert.EqualError(t, err, mockErr.Error())
	})
	t.Run("test post json", func(t *testing.T) {
		mockErr := errors.New("mock err")
		c, err := NewClientFromString(testKey, testKey)
		assert.NoError(t, err)
		gc := gclient.New()

		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(
			gc, "Next", func(_ *gclient.Client, r *http.Request) (*gclient.Response, error) {
				testMethod(t, r, http.MethodPost)
				testParams(t, r, "key=value")
				assert.Equal(t, "e43abcf3375244839c012f9633f95862d232a95b00d5bc7348b3098b9fed7f32", r.Header.Get(consts.HeaderContentSha256))
				testBody(t, r, `{"key":"value"}`)
				return nil, mockErr
			},
		)
		req := httptest.NewRequest(http.MethodPost, c.getBaseUrl("/rest/?key=value"), bytes.NewBufferString(`{"key":"value"}`))
		req.Header.Set("Content-Type", "application/json")
		_, err = c.handleSignatureBeforeRequest(gc, req)
		assert.EqualError(t, err, mockErr.Error())
	})
	t.Run("test post form-data", func(t *testing.T) {
		mockErr := errors.New("mock err")
		c, err := NewClientFromString(testKey, testKey)
		assert.NoError(t, err)
		gc := gclient.New()

		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(
			gc, "Next", func(_ *gclient.Client, r *http.Request) (*gclient.Response, error) {
				testMethod(t, r, http.MethodPost)
				testParams(t, r, "key=value")
				assert.Equal(t, "9685d96b60854cf1719c2123f061e68ec9870d5a65fe1222631937a8d71c7c42", r.Header.Get(consts.HeaderContentSha256))
				testBody(t, r, `key=value%2520item`)
				return nil, mockErr
			},
		)
		formData := url.Values{
			"key": []string{"value item"},
		}
		req := httptest.NewRequest(http.MethodPost, c.getBaseUrl("/rest/?key=value"), strings.NewReader(formData.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		_, err = c.handleSignatureBeforeRequest(gc, req)
		assert.EqualError(t, err, mockErr.Error())
	})
}
