package signers

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
)

import (
	"fmt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testPrivateKeyStr     = "MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQC+drUtl1/I8dzmSh9khv6GWhWYBMGb9+JAglkWRuy8IbdWtXtzw36w/ctnoU1sYmEiT3CgyTv3ccX0Ddou8YmOw2g4KdVFDYZi9m0BGcaJQLZl9KKRaV053ih3x48jde0O00GN554YqE4THdPsAhU8krowdYzfk4MbQnm+CYJlXCyVFK+oJhA75cJ2j/nvoIaWVshCKPkkQgBnatdPhsEcrHYOnFinGOGhjerwhl73nc4CzjHZjyEjAv45V8fVVdPiqIQ2yCUxRuyvhBXbTNZiLsHXdh5II2TfJU7Am+cOCzb3Xni11QoK7qNN7BBzPX4Y1EQJkEntbZ6vPtQkwkMJAgMBAAECggEAJGsX2Rwa71YZ5jnRl1v9ooxqmRr9tzg2fZ2+8ZTFsvJid1Szwo6ktKyOnmXYI0uLZa9ZapEX44hQcMpOSBAcvJzOGoEbO70qj1Utwhpe3UMvrT6R8Cp8rjI1vDN/AemMVrubywm479+MsDiRm0zJqT+oFNiBQ4XV+ZokI6t3ULBy9UccWeKwOibI6fy1UQA4xcI35IiN+H7XO2Qr/sku9mrN5zvlYpC/8XqMSQmyEYQxJMfA+d4H7d5AK5wNnhqAdNwIdcw7KfQDITBBnzIUOCLg77/OnC17iqERfLZ5iNX6OjEZljRKA7K7aGmlp2rdHJMm3x131GVW/ta/pGBj9QKBgQDSR1j1fiUvR7wrmXTFLjId/EA9JIZPhjK14mSF+BwFptr88RQcd3mre2UUXwHpGt04gvDjYXgsNTOERtWp4oaudPOgtdxya1+zokVM76rr96Wv47CTjAwyS2pdJI5HIz9x5MOyUzrOivv65des96MyDfbf0J8+L5+AUKV9i4q1bQKBgQDn4GgQIQtnBZkqaUL0XpsGX/po4cebsv42hSOVoZH92NospNzS4XvO2cK4AUeEy/BmVGOCVe6vboontVmGccCIfxD4fNDQjLA7SiqpPxIBfxcMuEXEWDjPE2DPGXEQAmv6Lza2pg+zC4dSdDk4eTef7hM3u6TfZJvmxL+0RdXujQKBgQDJQZpGFD74uprBy/T0CBvVkSnWm0+la1a7uHvnsSj4y9MKhp5uBHfCBa8fyTLl7V1QChsONaqz/RNahgVXvMSU0sCez5C3PkdxgVz8nuKjR/oflzfYcBD4Ti/2B9fZBEZj9sTKt1gweNtlLni3Rqi+bpkba+wNs7zgLc/GkjjnHQKBgFDjWan2vRGNRGclHTQ+JHpO1P3tdUJ9aG0AeO9j05foJAPa5yWxfw0jreeemqJaulwYKDZ5X7BXMV60xqw91lpHaVYlxHpb+cZVExjDZbab7SCEz+G0nOyv59+XEnfxQFWgTsfcmjFtXiGHZcarkpn55T5V+Sfs4u3XyMBMdFqpAoGBAJQJ118Zp7hRaC0N1zFbxfLTkgjJ13lOuAXAOLmn28hKdLNZBrJzTCe3kmeFZWHrk+iWIv5R5A1i+uOUUZEVB0JnB7D0l6g5EPaR6Ge4kHiIKZHj56KWWnc8nuB98amSXKaM4EdYCIRqxZXtQebjYq0B9L1J02zuEU0cbjkZ09II"
	testExpectedSignature = "T7C6yeNY/FY7V+ZnS2oQ1GT9cHRVNBo6XO7RJ1K2QMcLIfnjD5OmWFEvz0+s8sjyQALW1S9XJBOEV6kYIv/lTINMYx6P3h6mxMgSr0DxwZ0lSVl1Y7Qagjtw3ey7Sh2vjAn6n7BpumpQ7+ih+P0OpfsSNOCMW8AnRZIuAd4iCWwsEUSJ74W0j0CosDPUtRyYE1W+d0PItgYtx/CLK08g0L8q3G7uGdvdbltUyXJ8xLUt1JzuojWL+7zaYK5Qu7Y1mrNKc76kw77enJolP4MblsWp40tAdfpDJGt2vI4SFU+AdxuYRozesv3ObX0qtpvEEb+lHnSv61FaTVXdSIc4xg=="
	testMessage           = "1234567890_-"
)

// loadTestPrivateKey 通过私钥的文本内容加载私钥
func loadTestPrivateKey(privateKeyStr string) (privateKey *rsa.PrivateKey, err error) {
	decodeString, err := base64.StdEncoding.DecodeString(privateKeyStr)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParsePKCS8PrivateKey(decodeString)
	if err != nil {
		return nil, fmt.Errorf("parse private key err:%s", err.Error())
	}
	privateKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not a RSA private key")
	}
	return privateKey, nil
}

func TestSha256WithRSASigner_Sign(t *testing.T) {
	privateKey, err := loadTestPrivateKey(testPrivateKeyStr)
	require.NoError(t, err)

	type args struct {
		privateKey *rsa.PrivateKey

		message string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
		mock    func()
	}{
		{
			name: "Sha256WithRSASigner_Sign success",
			args: args{
				privateKey: privateKey,
				message:    testMessage,
			},
			want:    testExpectedSignature,
			wantErr: false,
		},
		{
			name: "Sha256WithRSASigner_Sign err when unset privateKey",
			args: args{
				privateKey: nil,

				message: testMessage,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				s := &SHA256WithRSASigner{
					PrivateKey: tt.args.privateKey,
				}
				got, err := s.Sign(context.Background(), tt.args.message)
				require.Equal(t, tt.wantErr, err != nil)

				if err == nil {
					require.NotNil(t, got)
					assert.Equal(t, tt.want, got)
				}
			},
		)
	}
}

func TestSha256WithRSASigner_SignErrorSignSHA256WithRSA(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patches.ApplyFunc(
		SignSHA256WithRSA, func(source []byte, privateKey *rsa.PrivateKey) (signature []byte, err error) {
			return nil, fmt.Errorf("sign error")
		},
	)

	privateKey, err := loadTestPrivateKey(testPrivateKeyStr)
	require.NoError(t, err)

	s := &SHA256WithRSASigner{
		PrivateKey: privateKey,
	}

	result, err := s.Sign(context.Background(), testMessage)
	require.Error(t, err)
	assert.Equal(t, "", result)
}

func TestVerifier_Algorithm(t *testing.T) {
	s := &SHA256WithRSASigner{}

	assert.Equal(t, "SHA256", s.Algorithm())
}
