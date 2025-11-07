package model

// OSSPostSignatureInput oss post 签名
type OSSPostSignatureInput struct {
	Filename    string   // 文件（夹）文件夹要到斜杠
	ExpireInSec int64    // 过期时间，单位秒
	FileSize    int      // 单位字节（最大4G）
	FileType    []string // 文件类型列表
}

// OSSPostSignatureOutput 签名内容
type OSSPostSignatureOutput struct {
	AccessKeyId string `json:"access_key"`
	Signature   string `json:"signature"`
	Policy      string `json:"policy"`
	Host        string `json:"host"`
	Filename    string `json:"filename"`
}
