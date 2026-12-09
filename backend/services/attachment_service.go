package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

// 附件存储：文件落盘，库里只存相对路径。
//
// 目录可用 QM_ERP_UPLOAD_DIR 覆盖（私有化部署时指向数据盘），默认 data/uploads。
// 文件名由服务端生成，保留原扩展名，避免中文名/路径穿越问题。
func uploadRoot() string {
	if v := strings.TrimSpace(os.Getenv("QM_ERP_UPLOAD_DIR")); v != "" {
		return v
	}
	return filepath.Join("data", "uploads")
}

var allowedExt = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
	".pdf": true, ".xlsx": true, ".xls": true, ".doc": true, ".docx": true,
}

// SaveAttachment 保存上传文件并登记附件记录。
func SaveAttachment(ownerType string, ownerID uint, header *multipart.FileHeader, uploaderID uint) (*models.Attachment, error) {
	if ownerType == "" {
		return nil, errors.New("附件归属类型不能为空")
	}
	if header == nil {
		return nil, errors.New("未收到文件")
	}
	if header.Size <= 0 {
		return nil, errors.New("文件为空")
	}
	if header.Size > 20<<20 {
		return nil, errors.New("单个附件不得超过 20MB")
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExt[ext] {
		return nil, fmt.Errorf("不支持的文件类型 %s", ext)
	}

	now := time.Now()
	relDir := filepath.Join(time.Now().Format("200601"), randomHex(6))
	absDir := filepath.Join(uploadRoot(), relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建附件目录失败: %w", err)
	}

	name := randomHex(16) + ext
	absPath := filepath.Join(absDir, name)
	src, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("读取上传文件失败: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(absPath)
	if err != nil {
		return nil, fmt.Errorf("写入附件失败: %w", err)
	}
	defer dst.Close()
	if _, err := dst.ReadFrom(src); err != nil {
		return nil, fmt.Errorf("写入附件失败: %w", err)
	}

	relPath := filepath.ToSlash(filepath.Join(relDir, name))
	item := &models.Attachment{
		OwnerType:  ownerType,
		OwnerID:    ownerID,
		FileName:   header.Filename,
		FilePath:   relPath,
		FileSize:   header.Size,
		Mime:       header.Header.Get("Content-Type"),
		UploadedBy: uploaderID,
	}
	if err := database.DB.Create(item).Error; err != nil {
		_ = os.Remove(absPath)
		return nil, err
	}
	item.CreatedAt = now
	return item, nil
}

// AttachmentAbsPath 返回附件的绝对路径，并校验文件仍在存储目录内。
func AttachmentAbsPath(id uint) (*models.Attachment, string, error) {
	var item models.Attachment
	if err := database.DB.First(&item, id).Error; err != nil {
		return nil, "", errors.New("附件不存在")
	}
	root, err := filepath.Abs(uploadRoot())
	if err != nil {
		return nil, "", err
	}
	abs := filepath.Join(root, filepath.FromSlash(item.FilePath))
	absClean, err := filepath.Abs(abs)
	if err != nil || !strings.HasPrefix(absClean, root+string(os.PathSeparator)) {
		return nil, "", errors.New("附件路径非法")
	}
	if _, err := os.Stat(absClean); err != nil {
		return nil, "", errors.New("附件文件不存在")
	}
	return &item, absClean, nil
}

// GetAttachment 读取附件元数据（下载前判权用）。
func GetAttachment(id uint) (*models.Attachment, error) {
	var item models.Attachment
	if err := database.DB.First(&item, id).Error; err != nil {
		return nil, errors.New("附件不存在")
	}
	return &item, nil
}

// AttachmentOwnerExists 校验附件归属对象存在。未知类型不校验，保留历史行为。
func AttachmentOwnerExists(ownerType string, ownerID uint) (bool, error) {
	if ownerID == 0 {
		return false, nil
	}
	var count int64
	switch ownerType {
	case "supplier":
		if err := database.DB.Model(&models.Supplier{}).Where("id = ?", ownerID).Count(&count).Error; err != nil {
			return false, err
		}
	case "supplier_evaluation":
		if err := database.DB.Model(&models.SupplierEvaluation{}).Where("id = ?", ownerID).Count(&count).Error; err != nil {
			return false, err
		}
	case "settlement_payment":
		if err := database.DB.Model(&models.Settlement{}).Where("id = ?", ownerID).Count(&count).Error; err != nil {
			return false, err
		}
	default:
		return true, nil
	}
	return count > 0, nil
}

// ListAttachments 查询某业务对象下的附件。
func ListAttachments(ownerType string, ownerID uint) ([]models.Attachment, error) {
	list := make([]models.Attachment, 0)
	q := database.DB.Model(&models.Attachment{})
	if ownerType != "" {
		q = q.Where("owner_type = ?", ownerType)
	}
	if ownerID > 0 {
		q = q.Where("owner_id = ?", ownerID)
	}
	err := q.Order("id DESC").Find(&list).Error
	return list, err
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
