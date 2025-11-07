package oss

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"yinglianai.com/internal/model"
)

func Test_aliyunOSS_GetPostSignature(t *testing.T) {
	o := &aliyunOSS{
		accessKeyId:     "",
		accessKeySecret: "",
		endpoint:        "https://oss-cn-hangzhou.aliyuncs.com",
		defaultBucket:   "oss-ylzn-tst",
	}
	got, err := o.GetPostSignature(&model.OSSPostSignatureInput{
		Filename:    "user-dir-prefix/",
		ExpireInSec: 3600,
		FileSize:    1024 * 10000,
		FileType:    []string{"image/png"},
	})
	assert.NoError(t, err)
	out, _ := json.MarshalIndent(got, "", "  ")
	fmt.Println(string(out))
}
