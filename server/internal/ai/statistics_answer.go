package ai

import (
	"context"
	"errors"
	"log"
	"time"
)

func (s *Service) answerStatistics(ctx context.Context, dimension, mode string, filters FilterSet, conversationID, sessionHash, messageID string, start time.Time, emit EmitFunc) error {
	toolStart := time.Now()
	summary, err := s.toolbox.StatisticsSummary(ctx, dimension, mode, filters)
	if err != nil {
		return statisticsError(ctx, err)
	}
	if err := s.emitTool(emit, "get_statistics", summary, toolStart); err != nil {
		return err
	}
	sources := []Source{{
		ID: "S1", Type: "统计", Title: "馆藏统计 · " + dimensionLabel(dimension),
		Publisher: "非遗华裳馆藏", URL: "/statistics", Snippet: summary,
	}}
	if err := emit("sources", sources); err != nil {
		return err
	}
	answer := summary + "[S1]"
	if err := streamText(emit, answer); err != nil {
		return err
	}
	latency := time.Since(start).Milliseconds()
	if err := emit("done", map[string]any{
		"conversation_id": conversationID, "message_id": messageID, "content": answer,
		"usage": Usage{}, "latency_ms": latency, "sources_used": []string{"S1"},
	}); err != nil {
		return err
	}
	_ = s.usage.Record(context.Background(), UsageRecord{
		SessionHash: sessionHash, Endpoint: "chat", Model: s.cfg.AIChatModel,
		LatencyMS: latency, ToolCalls: 1, Status: "ok",
	})
	return nil
}

func statisticsError(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &ChatError{Code: 50401, Message: "馆藏统计查询超时，请重试", Retryable: true}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	log.Printf("[AI][Statistics] query failed: %v", err)
	return &ChatError{Code: 50001, Message: "暂时无法读取馆藏统计，请稍后重试", Retryable: true}
}
