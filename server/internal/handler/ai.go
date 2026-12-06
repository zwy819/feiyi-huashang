package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"nonlegacy-garment-3d/server/internal/ai"
	"nonlegacy-garment-3d/server/internal/model"

	"github.com/gin-gonic/gin"
)

type AIHandler struct {
	service *ai.Service
}

func NewAIHandler(service *ai.Service) *AIHandler {
	return &AIHandler{service: service}
}

func (h *AIHandler) Status(c *gin.Context) {
	status := h.service.Status(c.Request.Context())
	status.ASREnabled = h.service.TranscriptionAvailable()
	c.JSON(http.StatusOK, model.Response{Code: 0, Data: status})
}

func (h *AIHandler) Transcribe(c *gin.Context) {
	if !h.service.TranscriptionAvailable() {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(50301, "语音转写暂未配置"))
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, ai.MaxRecordingBytes)
	audio, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40002, "录音最长 30 秒，请重新录制"))
		return
	}
	text, err := h.service.Transcribe(c.Request.Context(), c.ClientIP(), c.ContentType(), audio)
	if chatErr, ok := err.(*ai.ChatError); ok {
		status := http.StatusBadRequest
		if chatErr.Code == 42901 || chatErr.Code == 42902 {
			status = http.StatusTooManyRequests
		}
		c.JSON(status, model.ErrorResponse(chatErr.Code, chatErr.Message))
		return
	}
	if err != nil {
		c.JSON(http.StatusBadGateway, model.ErrorResponse(50203, "语音转写暂时失败，请重试或直接输入文字"))
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Data: gin.H{"text": text}})
}

type aiFeedbackRequest struct {
	MessageID string `json:"message_id"`
	Rating    int    `json:"rating"`
	Reason    string `json:"reason"`
}

func (h *AIHandler) Feedback(c *gin.Context) {
	var req aiFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40001, "请求格式不正确"))
		return
	}
	if err := h.service.SaveFeedback(c.Request.Context(), req.MessageID, req.Rating, req.Reason); err != nil {
		if chatErr, ok := err.(*ai.ChatError); ok {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(chatErr.Code, chatErr.Message))
			return
		}
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(50001, "反馈保存失败"))
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Data: gin.H{"saved": true}})
}

func (h *AIHandler) Reindex(c *gin.Context) {
	stats, err := h.service.Reindex(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(50001, "知识库重建失败"))
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Data: stats})
}

type visionSearchRequest struct {
	Image    string               `json:"image"`
	Original *ai.VisualAttributes `json:"original"`
}

func (h *AIHandler) CompareGarments(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var req ai.ComparisonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40001, "请求格式不正确"))
		return
	}
	rows, err := h.service.CompareGarments(c.Request.Context(), c.ClientIP(), req)
	if err != nil {
		var chatErr *ai.ChatError
		if errors.As(err, &chatErr) {
			status := http.StatusBadRequest
			switch chatErr.Code {
			case 42901, 42902:
				status = http.StatusTooManyRequests
			case 50301:
				status = http.StatusServiceUnavailable
			}
			c.JSON(status, model.ErrorResponse(chatErr.Code, chatErr.Message))
			return
		}
		c.JSON(http.StatusBadGateway, model.ErrorResponse(50201, "AI 对比暂时不可用，请重试"))
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Data: rows})
}

func (h *AIHandler) DiagnoseStudyAnswer(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var req struct {
		Answer string `json:"answer"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40001, "请求格式不正确"))
		return
	}
	diagnosis, err := h.service.DiagnoseStudyAnswer(c.Request.Context(), c.ClientIP(), req.Answer)
	if err != nil {
		var chatErr *ai.ChatError
		if errors.As(err, &chatErr) {
			status := http.StatusBadRequest
			switch chatErr.Code {
			case 42901, 42902:
				status = http.StatusTooManyRequests
			case 50301:
				status = http.StatusServiceUnavailable
			}
			c.JSON(status, model.ErrorResponse(chatErr.Code, chatErr.Message))
			return
		}
		c.JSON(http.StatusBadGateway, model.ErrorResponse(50201, "暂时无法分析观察，可以重试或选择下方的判断"))
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Data: gin.H{"diagnosis": diagnosis}})
}

// VisionSearch 接收拍照识衣的 data URL，返回视觉属性与 Top5 馆藏候选。
func (h *AIHandler) VisionSearch(c *gin.Context) {
	if !h.service.Available() {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(50301, "AI 导览暂未配置"))
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 12*1024*1024)
	var req visionSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Image == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40001, "请求格式不正确"))
		return
	}
	result, err := h.service.VisualSearch(c.Request.Context(), c.ClientIP(), req.Image, req.Original)
	if err != nil {
		if chatErr, ok := err.(*ai.ChatError); ok {
			status := http.StatusBadRequest
			if chatErr.Code == 42901 || chatErr.Code == 42902 {
				status = http.StatusTooManyRequests
			}
			c.JSON(status, model.ErrorResponse(chatErr.Code, chatErr.Message))
			return
		}
		log.Printf("[AI][Vision] 识别失败: %v", err)
		c.JSON(http.StatusBadGateway, model.ErrorResponse(50202, "图片识别失败，请换一张清晰照片"))
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Data: result})
}

// Chat streams server-sent events. Header is written only after the request has
// passed the availability check; all later failures are delivered as an SSE
// `error` event so the browser can keep the partial answer and offer a retry.
func (h *AIHandler) Chat(c *gin.Context) {
	if !h.service.Available() {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(50301, "AI 导览暂未配置，请先设置 AI_API_KEY"))
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024)
	var req ai.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(40001, "请求格式不正确"))
		return
	}

	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	c.Writer.Flush()

	clientKey := c.ClientIP() + "|" + c.Request.UserAgent()
	emit := func(event string, data any) error {
		raw, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, raw); err != nil {
			return err
		}
		c.Writer.Flush()
		return nil
	}

	if err := h.service.Chat(c.Request.Context(), req, clientKey, emit); err != nil {
		var chatErr *ai.ChatError
		if errors.As(err, &chatErr) {
			err = emit("error", gin.H{
				"code": chatErr.Code, "message": chatErr.Message, "retryable": chatErr.Retryable,
			})
			if err == nil {
				return
			}
		}
		log.Printf("[AI][HTTP] chat ended: %v", err)
	}
}
