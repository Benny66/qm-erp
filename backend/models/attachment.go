package models

// Attachment 通用附件。
//
// 定点挂在业务对象上（owner_type + owner_id），不建一对一外键：供应商资质、收购凭证、
// 付款凭证、异常照片都复用它。文件本体落 data/uploads/YYYYMM/，库里只存相对路径。
type Attachment struct {
	BaseModel
	OwnerType  string `gorm:"size:50;index:idx_attachment_owner" json:"owner_type"`
	OwnerID    uint   `gorm:"index:idx_attachment_owner" json:"owner_id"`
	FileName   string `gorm:"size:255;not null" json:"file_name"`
	FilePath   string `gorm:"size:500;not null" json:"-"`
	FileSize   int64  `json:"file_size"`
	Mime       string `gorm:"size:100" json:"mime"`
	UploadedBy uint   `gorm:"index" json:"uploaded_by"`
}
