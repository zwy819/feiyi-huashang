package handler

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"image/jpeg"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"

	"nonlegacy-garment-3d/server/internal/ai"
	"nonlegacy-garment-3d/server/internal/model"
	"nonlegacy-garment-3d/server/internal/service"

	"github.com/gin-gonic/gin"
)

type TryOnHandler struct {
	garments *model.GarmentStore
	web      fs.FS
	service  *service.TryOnService
	limiter  *ai.Limiter
	active   chan struct{}
}

func NewTryOnHandler(garments *model.GarmentStore, web fs.FS, service *service.TryOnService) *TryOnHandler {
	return &TryOnHandler{garments: garments, web: web, service: service, limiter: ai.NewLimiter(4), active: make(chan struct{}, 2)}
}

func (h *TryOnHandler) Generate(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !h.service.Available() {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(50301, "拍照试衣暂未配置"))
		return
	}
	if c.ContentType() != "image/jpeg" {
		c.JSON(http.StatusUnsupportedMediaType, model.ErrorResponse(41501, "请提交 JPEG 照片"))
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40001, "无效的馆藏编号"))
		return
	}
	garment, err := h.garments.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, model.ErrorResponse(40401, "未找到这件馆藏"))
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(50001, "暂时无法读取馆藏资料"))
		return
	}
	cover, err := readTryOnCover(h.web, garment.ImageURL)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, model.ErrorResponse(42201, "这件馆藏暂无可用的试衣参考图"))
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4<<20)
	portrait, err := io.ReadAll(c.Request.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, model.ErrorResponse(41301, "照片过大，请选择较小的照片"))
			return
		}
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40002, "无法读取照片，请重新选择"))
		return
	}
	dimensions, err := jpeg.DecodeConfig(bytes.NewReader(portrait))
	if err != nil || dimensions.Width < 128 || dimensions.Height < 128 ||
		dimensions.Width > 1600 || dimensions.Height > 1600 ||
		dimensions.Width > 10*dimensions.Height || dimensions.Height > 10*dimensions.Width {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40002, "请选择一张清晰的正面人物照片"))
		return
	}

	select {
	case h.active <- struct{}{}:
		defer func() { <-h.active }()
	default:
		c.JSON(http.StatusTooManyRequests, model.ErrorResponse(42901, "试衣服务繁忙，请稍后再试"))
		return
	}
	if !h.limiter.Allow("try-on") {
		c.JSON(http.StatusTooManyRequests, model.ErrorResponse(42901, "试衣请求较多，请稍后再试"))
		return
	}

	image, err := h.service.Generate(c.Request.Context(), portrait, cover, dimensions)
	if errors.Is(err, context.Canceled) {
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		c.JSON(http.StatusGatewayTimeout, model.ErrorResponse(50401, "试衣生成超时，请稍后再试"))
		return
	}
	if err != nil {
		log.Printf("[TryOn] %v", err)
		c.JSON(http.StatusBadGateway, model.ErrorResponse(50201, "试衣生成失败，请稍后再试"))
		return
	}
	c.Data(http.StatusOK, "image/png", image)
}

func readTryOnCover(web fs.FS, imageURL string) ([]byte, error) {
	name, found := strings.CutPrefix(strings.TrimSpace(imageURL), "/")
	if !found || !strings.HasPrefix(name, "covers/") || !fs.ValidPath(name) || strings.ContainsAny(name, `\:`) {
		return nil, fs.ErrInvalid
	}
	file, err := web.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	const maxSize = 10_000_000
	cover, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil || len(cover) > maxSize {
		return nil, fs.ErrInvalid
	}
	switch http.DetectContentType(cover) {
	case "image/jpeg", "image/png", "image/webp":
		return cover, nil
	default:
		return nil, fs.ErrInvalid
	}
}
