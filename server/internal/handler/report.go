package handler

import (
	"fmt"
	"net/http"

	"nonlegacy-garment-3d/server/internal/model"
	"nonlegacy-garment-3d/server/internal/service"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	reportService *service.ReportService
}

func NewReportHandler(reportService *service.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

// reportRequest POST /api/report/generate 的请求体。
// images 按服饰 ID 提供可选的 JPEG 或 PNG data URL，image_kinds 标记图片来源。
type reportRequest struct {
	IDs        []int64           `json:"ids"`
	Images     map[string]string `json:"images"`
	ImageKinds map[string]string `json:"image_kinds"`
}

func (h *ReportHandler) Generate(c *gin.Context) {
	var (
		ids    []int64
		images = map[int64]*service.ImagePayload(nil)
	)

	var req reportRequest
	if c.Request.Method == http.MethodPost {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<20)
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(40002, "报告请求无效或图片总大小超过 32 MB"))
			return
		}
		// POST：JSON 携带 ids 与预览图
		ids = req.IDs
		if len(req.Images) > 0 {
			images = make(map[int64]*service.ImagePayload, len(req.Images))
			for gidStr, dataURL := range req.Images {
				var gid int64
				if _, err := fmt.Sscanf(gidStr, "%d", &gid); err != nil || gid <= 0 {
					continue
				}
				if payload := service.ParseImageDataURL(dataURL, req.ImageKinds[gidStr]); payload != nil {
					images[gid] = payload
				}
			}
		}
	} else {
		// GET 兼容：?ids=1,2,3（无预览图，报告使用占位面板）
		ids = service.ParseIDs(c.Query("ids"))
	}

	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40002, "请提供有效的服饰 ID 列表"))
		return
	}

	pdfBytes, err := h.reportService.GeneratePDF(ids, images)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(50001, fmt.Sprintf("生成报告失败: %v", err)))
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"nonlegacy-report-%d.pdf\"", len(ids)))
	c.Header("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
