package service

import (
	"context"
	"fmt"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"time"
)

// 支持的证件类型
var validDocTypes = map[string]bool{
	models.DocTypeDriverLicense:  true,
	models.DocTypeVehicleLicense: true,
	models.DocTypeVehicleInsp:    true,
	models.DocTypeInsurance:      true,
	models.DocTypeIDCardFront:    true,
	models.DocTypeIDCardBack:     true,
}

// DocumentService 司机证件管理服务
type DocumentService struct {
	pkg.UnimplementedDocumentServer
}

// yxy 5-31
// DriverSaveDocument 保存证件记录
// 在API Gateway完成七牛云上传后调用此方法保存元数据到数据库
func (s *DocumentService) DriverSaveDocument(ctx context.Context, req *pkg.DriverSaveDocumentReq) (*pkg.DriverSaveDocumentResp, error) {
	if req.DriverId <= 0 {
		return &pkg.DriverSaveDocumentResp{
			Code: 500,
			Msg:  "司机ID不能为空",
		}, nil
	}
	if req.DocType == "" {
		return &pkg.DriverSaveDocumentResp{
			Code: 500,
			Msg:  "证件类型不能为空",
		}, nil
	}
	if req.FileURL == "" {
		return &pkg.DriverSaveDocumentResp{
			Code: 500,
			Msg:  "文件URL不能为空",
		}, nil
	}

	// 校验证件类型
	if !validDocTypes[req.DocType] {
		return &pkg.DriverSaveDocumentResp{
			Code: 500,
			Msg:  fmt.Sprintf("不支持的证件类型: %s", req.DocType),
		}, nil
	}

	now := time.Now()
	doc := &models.DriverDocument{
		DriverID:  uint(req.DriverId),
		DocType:   req.DocType,
		FileURL:   req.FileURL,
		FileName:  req.FileName,
		FileSize:  req.FileSize,
		Status:    models.DocStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := config.DB.Create(doc).Error; err != nil {
		return &pkg.DriverSaveDocumentResp{
			Code: 500,
			Msg:  fmt.Sprintf("保存证件记录失败: %s", err.Error()),
		}, nil
	}

	return &pkg.DriverSaveDocumentResp{
		Code:       200,
		Msg:        "证件上传成功，待审核",
		DocumentId: int64(doc.ID),
	}, nil
}

// DriverGetDocuments 查询司机的证件列表
func (s *DocumentService) DriverGetDocuments(ctx context.Context, req *pkg.DriverGetDocumentsReq) (*pkg.DriverGetDocumentsResp, error) {
	if req.DriverId <= 0 {
		return &pkg.DriverGetDocumentsResp{
			Code: 500,
			Msg:  "司机ID不能为空",
		}, nil
	}

	var docs []models.DriverDocument
	tx := config.DB.Model(&models.DriverDocument{}).Where("driver_id = ?", req.DriverId)
	if req.DocType != "" {
		tx = tx.Where("doc_type = ?", req.DocType)
	}
	if err := tx.Order("created_at DESC").Find(&docs).Error; err != nil {
		return &pkg.DriverGetDocumentsResp{
			Code: 500,
			Msg:  fmt.Sprintf("查询证件失败: %s", err.Error()),
		}, nil
	}

	list := make([]pkg.DriverDocumentInfo, 0, len(docs))
	for _, doc := range docs {
		list = append(list, pkg.DriverDocumentInfo{
			ID:           int64(doc.ID),
			DriverId:     int64(doc.DriverID),
			DocType:      doc.DocType,
			FileURL:      doc.FileURL,
			FileName:     doc.FileName,
			FileSize:     doc.FileSize,
			Status:       int32(doc.Status),
			RejectReason: doc.RejectReason,
			CreatedAt:    doc.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    doc.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &pkg.DriverGetDocumentsResp{
		Code: 200,
		Msg:  "查询成功",
		List: list,
	}, nil
}

// DriverAuditDocument 审核司机证件
func (s *DocumentService) DriverAuditDocument(ctx context.Context, req *pkg.DriverAuditDocumentReq) (*pkg.DriverAuditDocumentResp, error) {
	if req.DocumentId <= 0 {
		return &pkg.DriverAuditDocumentResp{
			Code: 500,
			Msg:  "证件ID不能为空",
		}, nil
	}
	if req.Status != models.DocStatusApproved && req.Status != models.DocStatusRejected {
		return &pkg.DriverAuditDocumentResp{
			Code: 500,
			Msg:  "审核状态无效（2=通过, 3=不通过）",
		}, nil
	}
	if req.Status == models.DocStatusRejected && req.RejectReason == "" {
		return &pkg.DriverAuditDocumentResp{
			Code: 500,
			Msg:  "审核不通过时必须填写驳回原因",
		}, nil
	}

	var doc models.DriverDocument
	if err := config.DB.First(&doc, req.DocumentId).Error; err != nil {
		return &pkg.DriverAuditDocumentResp{
			Code: 500,
			Msg:  "证件记录不存在",
		}, nil
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":     req.Status,
		"updated_at": now,
	}
	if req.Status == models.DocStatusRejected {
		updates["reject_reason"] = req.RejectReason
	}

	if err := config.DB.Model(&doc).Updates(updates).Error; err != nil {
		return &pkg.DriverAuditDocumentResp{
			Code: 500,
			Msg:  fmt.Sprintf("更新证件审核状态失败: %s", err.Error()),
		}, nil
	}

	return &pkg.DriverAuditDocumentResp{
		Code: 200,
		Msg:  "证件审核成功",
	}, nil
}
