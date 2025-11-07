package model

// 上传得文件信息
type FileInfo struct {
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
	FileUrl  string `json:"file_url"`
	FileType string `json:"file_type"`
	FilePath string `json:"file_path"`
	MimeType string `json:"mime_type" ` // 素材类型
	UserId   uint   `json:"user_id" `
}

type UploadSignInput struct {
	GalleryId    uint64 `json:"gallery_id" d:"1000"`                               // 分类编号
	MaterialType string `json:"material_type" v:"required|in:image,video#请输入注册方式"` // 素材类型
	PriType      string `json:"pri_type"`                                          // 私有类型
	Filename     string `json:"filename"`
}

type UploadSignOutput struct {
	OSSPostSignatureOutput
}
