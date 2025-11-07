package signers

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestYopRSASigner_Sign(t *testing.T) {
	privateKey, err := loadTestPrivateKey(testPrivateKeyStr)
	require.NoError(t, err)

	type fields struct {
		SHA256WithRSASigner *SHA256WithRSASigner
	}
	type args struct {
		ctx     context.Context
		message string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    string
		wantErr assert.ErrorAssertionFunc
	}{
		{"test",
			fields{SHA256WithRSASigner: &SHA256WithRSASigner{privateKey}},
			args{context.Background(), testMessage},
			"T7C6yeNY_FY7V-ZnS2oQ1GT9cHRVNBo6XO7RJ1K2QMcLIfnjD5OmWFEvz0-s8sjyQALW1S9XJBOEV6kYIv_lTINMYx6P3h6mxMgSr0DxwZ0lSVl1Y7Qagjtw3ey7Sh2vjAn6n7BpumpQ7-ih-P0OpfsSNOCMW8AnRZIuAd4iCWwsEUSJ74W0j0CosDPUtRyYE1W-d0PItgYtx_CLK08g0L8q3G7uGdvdbltUyXJ8xLUt1JzuojWL-7zaYK5Qu7Y1mrNKc76kw77enJolP4MblsWp40tAdfpDJGt2vI4SFU-AdxuYRozesv3ObX0qtpvEEb-lHnSv61FaTVXdSIc4xg$SHA256",
			assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &YopRSASigner{
				SHA256WithRSASigner: tt.fields.SHA256WithRSASigner,
			}
			got, err := s.Sign(tt.args.ctx, tt.args.message)
			if !tt.wantErr(t, err, fmt.Sprintf("Sign(%v, %v)", tt.args.ctx, tt.args.message)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Sign(%v, %v)", tt.args.ctx, tt.args.message)
		})
	}
}
