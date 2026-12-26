package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	recordingSampleRate = 16000
	MaxRecordingBytes   = 44 + 30*recordingSampleRate*2
)

func (s *Service) TranscriptionAvailable() bool {
	return s.cfg.AIEnabled && s.provider != nil && s.cfg.AIASRModel != ""
}

func (s *Service) Transcribe(ctx context.Context, clientKey, mediaType string, audio []byte) (string, error) {
	if !s.TranscriptionAvailable() {
		return "", errNotConfigured
	}
	if mediaType != "audio/wav" || !validRecording(audio) {
		return "", &ChatError{Code: 40002, Message: "请录制 0.3 至 30 秒的单声道 WAV 音频"}
	}
	if !s.limiter.Allow(clientKey) {
		return "", errRateLimited
	}
	if s.cfg.AIDailyTokenBudget > 0 {
		if tokens, err := s.usage.DailyTokens(ctx); err == nil && tokens >= s.cfg.AIDailyTokenBudget {
			return "", errQuota
		}
	}
	start := time.Now()
	runCtx, cancel := context.WithTimeout(ctx, s.cfg.AIRequestTimeout)
	defer cancel()
	text, usage, err := s.provider.transcribe(runCtx, s.cfg.AIASRModel, audio)
	status := "ok"
	if err != nil {
		status = statusForError(err)
	}
	_ = s.usage.Record(ctx, UsageRecord{
		SessionHash: hashKey(clientKey), Endpoint: "transcribe", Model: s.cfg.AIASRModel,
		PromptTokens: usage.PromptTokens, CompletionTokens: usage.CompletionTokens,
		LatencyMS: time.Since(start).Milliseconds(), Status: status,
	})
	if err != nil {
		return "", err
	}
	if text == "" {
		return "", &ChatError{Code: 40002, Message: "没有识别到清晰的语音，请重录或输入文字"}
	}
	return truncateRunes(text, 500), nil
}

func validRecording(audio []byte) bool {
	const headerBytes = 44
	const minimumSamples = recordingSampleRate * 3 / 10
	if len(audio) < headerBytes+minimumSamples*2 || len(audio) > MaxRecordingBytes || len(audio)%2 != 0 {
		return false
	}
	return string(audio[:4]) == "RIFF" &&
		binary.LittleEndian.Uint32(audio[4:]) == uint32(len(audio)-8) &&
		string(audio[8:16]) == "WAVEfmt " &&
		binary.LittleEndian.Uint32(audio[16:]) == 16 &&
		binary.LittleEndian.Uint16(audio[20:]) == 1 &&
		binary.LittleEndian.Uint16(audio[22:]) == 1 &&
		binary.LittleEndian.Uint32(audio[24:]) == recordingSampleRate &&
		binary.LittleEndian.Uint32(audio[28:]) == recordingSampleRate*2 &&
		binary.LittleEndian.Uint16(audio[32:]) == 2 &&
		binary.LittleEndian.Uint16(audio[34:]) == 16 &&
		string(audio[36:40]) == "data" &&
		binary.LittleEndian.Uint32(audio[40:]) == uint32(len(audio)-headerBytes)
}

func (p *OpenAIProvider) transcribe(ctx context.Context, model string, audio []byte) (string, Usage, error) {
	data := "data:audio/wav;base64," + base64.StdEncoding.EncodeToString(audio)
	var messages []map[string]any
	if strings.HasPrefix(model, "qwen3-asr-flash") {
		// ASR 上下文只提供馆名和领域词，不传入访客问题或对话记录。
		const glossary = "非遗华裳数字博物馆，智能导览织语。馆藏工艺有蜡染、扎染、苏绣、潮绣、缂丝、黎锦、马尾绣、银饰锻造。相关术语有绘蜡、浸染、脱蜡、冰裂纹、晕纹、绞扎、蓝靛、防染、盘扣、通经断纬。"
		messages = append(messages, map[string]any{
			"role": "system", "content": []map[string]string{{"type": "text", "text": glossary}},
		})
	}
	messages = append(messages, map[string]any{
		"role": "user", "content": []map[string]any{
			{"type": "input_audio", "input_audio": map[string]string{"data": data}},
		},
	})
	body, err := json.Marshal(map[string]any{
		"model": model, "stream": false,
		"asr_options": map[string]any{"language": "zh"},
		"messages":    messages,
	})
	if err != nil {
		return "", Usage{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", Usage{}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", Usage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", Usage{}, providerHTTPError(resp)
	}
	var result struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
		Usage Usage `json:"usage"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return "", Usage{}, err
	}
	if len(result.Choices) == 0 {
		return "", result.Usage, nil
	}
	return strings.TrimSpace(result.Choices[0].Message.Content), result.Usage, nil
}
