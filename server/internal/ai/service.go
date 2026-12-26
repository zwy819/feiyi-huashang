package ai

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"nonlegacy-garment-3d/server/internal/config"
	"nonlegacy-garment-3d/server/internal/model"
	"nonlegacy-garment-3d/server/internal/tour"
)

type ChatError struct {
	Code      int
	Message   string
	Retryable bool
	usage     Usage
}

func (e *ChatError) Error() string { return e.Message }

var (
	errNotConfigured = &ChatError{Code: 50301, Message: "AI 导览暂未配置，请先设置 AI_API_KEY", Retryable: false}
	errRateLimited   = &ChatError{Code: 42901, Message: "提问太频繁了，请稍后再试", Retryable: true}
	errQuota         = &ChatError{Code: 42902, Message: "今日 AI 导览额度已用完，请明天再来", Retryable: false}
)

type EmitFunc func(event string, data any) error

type Service struct {
	cfg          *config.Config
	db           *sql.DB
	store        *KnowledgeStore
	retriever    *Retriever
	ingestor     *Ingestor
	toolbox      *Toolbox
	provider     *OpenAIProvider
	embedder     Embedder
	usage        *UsageStore
	limiter      *Limiter
	knowledgeDir string
}

func NewService(cfg *config.Config, db *sql.DB, garmentStore *model.GarmentStore, annotationStore *model.AnnotationStore, knowledgeDir string) *Service {
	knowledgeDir = resolveKnowledgeDir(knowledgeDir)
	store := NewKnowledgeStore(db)

	var provider *OpenAIProvider
	if cfg.AIAPIKey != "" && !cfg.AIMockMode {
		provider = NewOpenAIProvider(cfg.AIBaseURL, cfg.AIAPIKey, cfg.AIChatModel, cfg.AIEmbeddingModel, cfg.AIRequestTimeout)
	}
	var embedder Embedder
	if provider != nil && cfg.AIRetrievalMode != "off" && cfg.AIRetrievalMode != "bm25" {
		embedder = provider
	}

	return &Service{
		cfg:          cfg,
		db:           db,
		store:        store,
		retriever:    NewRetriever(store, embedder),
		ingestor:     NewIngestor(store, garmentStore, annotationStore, knowledgeDir),
		toolbox:      NewToolbox(db, garmentStore, annotationStore),
		provider:     provider,
		embedder:     embedder,
		usage:        NewUsageStore(db),
		limiter:      NewLimiter(cfg.AIRateLimitPerMin),
		knowledgeDir: knowledgeDir,
	}
}

func resolveKnowledgeDir(dir string) string {
	if dir == "" {
		dir = filepath.Join("knowledge", "articles")
	}
	candidates := []string{dir, filepath.Join("server", dir)}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return dir
}

// Init builds the corpus and the in-memory index. Failure is logged by the
// caller but never prevents the ordinary museum pages from starting.
func (s *Service) Init(ctx context.Context, force bool) error {
	stats, err := s.ingestor.Ingest(ctx, force, s.embedder)
	if err != nil {
		return err
	}
	if err := s.retriever.Refresh(ctx); err != nil {
		return err
	}
	log.Printf("[AI] 知识库就绪: documents=%d chunks=%d embedded=%d skipped=%d",
		stats.Documents, stats.Chunks, stats.Embedded, stats.Skipped)
	return nil
}

func (s *Service) Available() bool {
	return s.cfg.AIEnabled && (s.cfg.AIMockMode || s.provider != nil)
}

func (s *Service) Configured() bool {
	return s.provider != nil
}

func (s *Service) Status(ctx context.Context) Status {
	chunks, _ := s.store.CountChunks(ctx)
	status := Status{
		Enabled:        s.cfg.AIEnabled,
		AgentEnabled:   s.cfg.AIAgentEnabled,
		Configured:     s.Configured() || s.cfg.AIMockMode,
		MockMode:       s.cfg.AIMockMode,
		Model:          s.cfg.AIChatModel,
		KnowledgeModel: s.cfg.AIKnowledgeModel,
		EmbeddingModel: s.cfg.AIEmbeddingModel,
		Chunks:         chunks,
		RetrievalMode:  s.retrievalMode(),
		EvidenceTrace:  s.cfg.AIEvidenceTrace,
	}
	switch {
	case !s.cfg.AIEnabled:
		status.Message = "AI 导览已关闭"
	case s.cfg.AIMockMode:
		status.Message = "演示模式：使用内置回答，不调用外部模型"
	case s.provider == nil:
		status.Message = "未配置 AI_API_KEY，普通浏览不受影响"
	default:
		status.Message = "已配置 " + s.cfg.AIChatModel
	}
	return status
}

func (s *Service) retrievalMode() string {
	switch s.cfg.AIRetrievalMode {
	case "off":
		return "off"
	case "bm25":
		return "bm25"
	default:
		return "hybrid"
	}
}

type chatRoute struct {
	model         string
	knowledgeOnly bool
}

func (s *Service) routeChat(req ChatRequest) chatRoute {
	route := chatRoute{model: s.cfg.AIChatModel}
	c := req.Context
	if s.retrievalMode() == "off" || len(req.History) != 0 || c.GarmentID != 0 || c.AnnotationID != 0 ||
		c.Comparison != nil || c.Tour != nil || c.Camera != nil || (c.Page != "" && c.Page != "home" && c.Page != "explore") {
		return route
	}
	question := strings.TrimSpace(req.Message)
	// 只有自足的工艺问题跳过规划。查展品、排序、定位和参观意图仍走工具路径。
	if minutes, err := tour.QueryMinutes(question); minutes > 0 || err != nil {
		return route
	}
	if singleGarment.MatchString(question) || isDirectStatistics(question, statsDimension(question), statsMode(question)) || containsAny(question, []string{
		"参观", "路线", "路程", "行程", "分钟", "小时", "刻钟", "几站", "带我", "想看", "先看", "游览",
		"馆藏", "展品", "藏品", "本馆", "馆里", "推荐", "类似的", "相似的", "搜索", "找一件", "帮我挑",
		"服饰有哪些", "有哪些服饰", "哪个民族", "什么工艺", "工艺是什么", "复原依据",
		"热点", "模型", "镜头", "定位", "打开", "统计", "多少件", "几件", "排名", "数量", "最多",
	}) {
		return route
	}
	if containsAny(question, []string{"找出", "帮我找"}) &&
		!containsAny(question, []string{"资料", "出处", "依据", "原文", "分别找出", "工序", "区别", "共同点"}) {
		return route
	}
	if containsAny(question, []string{
		"绣", "染", "织", "锦", "衣", "服饰", "袍", "绸", "丝", "裙", "纹样", "头饰", "腰带", "鱼皮",
		"工艺", "技艺", "针法", "经线", "纬线", "面料", "布料", "印花", "斗笠", "西兰卡普",
	}) {
		route.knowledgeOnly = true
		if s.cfg.AIKnowledgeModel != "" {
			route.model = s.cfg.AIKnowledgeModel
		}
	}
	return route
}

func (s *Service) Chat(ctx context.Context, req ChatRequest, clientKey string, emit EmitFunc) error {
	start := time.Now()
	if !s.Available() {
		return errNotConfigured
	}
	message := strings.TrimSpace(req.Message)
	if message == "" || len([]rune(message)) > 500 {
		return &ChatError{Code: 40001, Message: "问题长度需在 1–500 字之间", Retryable: false}
	}
	if len(req.History) > s.cfg.AIMaxHistoryTurns*2 {
		req.History = req.History[len(req.History)-s.cfg.AIMaxHistoryTurns*2:]
	}
	if !s.limiter.Allow(clientKey) {
		return errRateLimited
	}
	if s.cfg.AIDailyTokenBudget > 0 {
		tokens, err := s.usage.DailyTokens(ctx)
		if err == nil && tokens >= s.cfg.AIDailyTokenBudget {
			return errQuota
		}
	}

	conversationID := randomID("conv_")
	messageID := randomID("msg_")
	sessionHash := hashKey(clientKey)
	route := s.routeChat(req)
	if err := emit("meta", map[string]any{
		"conversation_id": conversationID,
		"message_id":      messageID,
		"model":           route.model,
		"knowledge_only":  route.knowledgeOnly,
		"mock_mode":       s.cfg.AIMockMode,
		"started_at":      start.UTC().Format(time.RFC3339),
	}); err != nil {
		return err
	}

	runCtx, cancel := context.WithTimeout(ctx, s.cfg.AIRequestTimeout)
	defer cancel()

	if err := s.chat(runCtx, req, route, message, conversationID, sessionHash, messageID, emit); err != nil {
		var chatErr *ChatError
		var usage Usage
		if errors.As(err, &chatErr) {
			usage = chatErr.usage
		}
		latency := time.Since(start).Milliseconds()
		_ = s.usage.Record(ctx, UsageRecord{
			SessionHash: sessionHash, MessageID: messageID, Endpoint: "chat", Model: route.model,
			PromptTokens: usage.PromptTokens, CompletionTokens: usage.CompletionTokens,
			LatencyMS: latency, Status: statusForError(err),
		})
		if chatErr != nil {
			_ = emit("error", map[string]any{
				"code": chatErr.Code, "message": chatErr.Message, "retryable": chatErr.Retryable,
			})
			return nil
		}
		_ = emit("error", map[string]any{
			"code": 50201, "message": "AI 导览暂时不可用，请稍后重试", "retryable": true,
		})
		return err
	}
	return nil
}

func (s *Service) chat(ctx context.Context, req ChatRequest, route chatRoute, message, conversationID, sessionHash, messageID string, emit EmitFunc) error {
	start := time.Now()
	notice := func(answer, status string) error {
		if err := emit("sources", []Source{}); err != nil {
			return err
		}
		if err := streamText(emit, answer); err != nil {
			return err
		}
		latency := time.Since(start).Milliseconds()
		_ = s.usage.Record(ctx, UsageRecord{SessionHash: sessionHash, MessageID: messageID, Endpoint: "chat", Model: route.model, LatencyMS: latency, Status: status})
		return emit("done", map[string]any{
			"conversation_id": conversationID, "message_id": messageID, "content": answer,
			"usage": Usage{}, "latency_ms": latency, "sources_used": []string{},
		})
	}
	if refusal, err := s.reviewScope(ctx, message, sessionHash, messageID); err != nil {
		return err
	} else if refusal != "" {
		return notice(refusal, "refused")
	}
	toolCalls := 0
	evidence := make([]evidenceItem, 0, 10)
	pair := req.Context.Comparison
	if pair != nil {
		if req.Context.Page != "compare" || req.Context.GarmentID != 0 || req.Context.AnnotationID != 0 {
			return &ChatError{Code: 40001, Message: "请在对比页重新选择两件服饰"}
		}
		toolStart := time.Now()
		items, direct, err := s.comparisonEvidence(ctx, pair, message)
		if err != nil {
			return err
		}
		if direct {
			sources := make([]Source, len(items))
			for index := range items {
				items[index].Source.ID = fmt.Sprintf("S%d", index+1)
				sources[index] = items[index].Source
			}
			if err := s.emitEvidenceTrace(emit, nil, items); err != nil {
				return err
			}
			return s.answerFromSources(ctx, sources, "compare_garments", conversationID, sessionHash, messageID, start, toolStart, emit)
		}
		evidence = append(evidence, items...)
		toolCalls++
		if err := s.emitTool(emit, "compare_garments", "已核对左右两件展品及选中热点", toolStart); err != nil {
			return err
		}
	}
	var contextGarment *model.Garment
	var contextAnnotation *model.Annotation

	if req.Context.GarmentID > 0 {
		if g, err := s.toolbox.GetGarment(ctx, req.Context.GarmentID); err == nil {
			contextGarment = g
		}
	}
	if req.Context.AnnotationID > 0 {
		if a, err := s.toolbox.annotationStore.GetByID(req.Context.AnnotationID); err == nil {
			if req.Context.GarmentID == 0 || a.GarmentID == req.Context.GarmentID {
				contextAnnotation = a
			}
		}
	}
	// Spatial grounding: if the client only sends the camera pose, resolve the
	// nearest hotspot and treat it as the current "here" context.
	if contextAnnotation == nil && contextGarment != nil && req.Context.Camera != nil {
		toolStart := time.Now()
		if annotations, err := s.toolbox.GetAnnotations(ctx, contextGarment.ID); err == nil {
			contextAnnotation = nearestAnnotation(annotations, req.Context.Camera.Target)
			if contextAnnotation != nil {
				toolCalls++
				if err := s.emitTool(emit, "resolve_spatial_context", "按相机目标点匹配到当前 3D 热点", toolStart); err != nil {
					return err
				}
			}
		}
	}
	req.Context.AnnotationID = 0
	if contextAnnotation != nil {
		req.Context.AnnotationID = contextAnnotation.ID
	}
	history := sanitizeHistory(req.History, s.cfg.AIMaxHistoryTurns*2)

	filters, filterErr := s.toolbox.ExtractFilters(ctx, message)
	statsIntent := statsDimension(message)
	if filterErr == nil && isCatalogListRequest(message, filters) {
		toolStart := time.Now()
		items, err := s.toolbox.SearchGarments(ctx, filters, "", 8)
		if err != nil {
			return err
		}
		summary := "本馆未找到符合条件的服饰。筛选条件：" + filters.Summary() + "。"
		if len(items) > 0 {
			summary = "本馆筛选结果（最多列出 8 件）：" + garmentListSummary(items) + "。"
		}
		source := Source{
			ID: "S1", Type: "馆藏检索", Title: "馆藏检索 · " + filters.Summary(),
			Publisher: "非遗华裳馆藏", URL: "/explore", Snippet: summary,
		}
		if err := s.emitEvidenceTrace(emit, nil, []evidenceItem{{Source: source, Content: summary}}); err != nil {
			return err
		}
		return s.answerFromSource(ctx, source, "search_garments", conversationID, sessionHash, messageID, start, toolStart, emit)
	}
	var earlierQuestions []string
	if contextGarment == nil && filters.Empty() && refersToGarment(message) {
		for i := len(history) - 1; i > 0 && history[i].Role == "assistant" && history[i-1].Role == "user"; i -= 2 {
			question := history[i-1].Content
			earlierQuestions = append(earlierQuestions, question)
			if !refersToGarment(question) {
				break
			}
		}
	}
	factLookupStart := time.Now()
	namedGarment, _ := s.toolbox.FindGarmentByName(ctx, message, earlierQuestions...)
	queryGarment := contextGarment
	if namedGarment != nil {
		if g, err := s.toolbox.GetGarment(ctx, namedGarment.ID); err == nil {
			queryGarment = g
		}
	}
	if pair == nil && queryGarment == nil && contextAnnotation == nil && len(history) == 0 &&
		(refersToGarment(message) || containsAny(message, []string{"这件展品", "这件藏品", "这件服饰", "这件衣服", "这套服饰", "该展品", "该藏品", "该服饰"})) {
		return notice("请告诉我展品名称，或打开对应的服饰详情页后再提问。这样可以核对这件展品的档案和讲解点。", "clarify")
	}
	if isReconstructionQuestion(message) {
		toolStart := time.Now()
		annotation, err := s.reconstructionAnnotation(ctx, message, queryGarment, contextAnnotation)
		if err != nil {
			return err
		}
		if annotation != nil && annotation.Reconstruction != nil {
			sources := reconstructionSources(annotation)
			if err := s.emitEvidenceTrace(emit, nil, []evidenceItem{
				{Source: sources[0], Content: sources[0].Snippet},
				{Source: sources[1], Content: sources[1].Snippet},
			}); err != nil {
				return err
			}
			return s.answerFromSources(ctx, sources, "get_reconstruction", conversationID, sessionHash, messageID, start, toolStart, emit)
		}
	}
	if pair == nil && (contextAnnotation == nil || namedGarment != nil) {
		if facts := garmentFacts(message, queryGarment); facts != "" {
			source := Source{
				ID: "S1", Type: "馆藏", Title: "馆藏档案 · " + queryGarment.Name,
				Publisher: "非遗华裳馆藏", URL: fmt.Sprintf("/detail/%d", queryGarment.ID),
				Snippet: facts, GarmentID: queryGarment.ID,
			}
			if err := s.emitEvidenceTrace(emit, nil, []evidenceItem{{Source: source, Content: facts}}); err != nil {
				return err
			}
			return s.answerFromSource(ctx, source, "get_garment_info", conversationID, sessionHash, messageID, start, factLookupStart, emit)
		}
	}
	if statsIntent != "" {
		mode := statsMode(message)
		if isDirectStatistics(message, statsIntent, mode) {
			if filterErr != nil {
				return statisticsError(ctx, filterErr)
			}
			return s.answerStatistics(ctx, statsIntent, mode, filters, conversationID, sessionHash, messageID, start, emit)
		}
	}

	evidenceGarments := []*model.Garment{contextGarment}
	if namedGarment != nil && queryGarment != nil && (contextGarment == nil || queryGarment.ID != contextGarment.ID) {
		evidenceGarments = append([]*model.Garment{queryGarment}, evidenceGarments...)
	}
	for _, garment := range evidenceGarments {
		if garment == nil {
			continue
		}
		document := garmentDocument(*garment)
		evidence = append(evidence, evidenceItem{
			Source: Source{
				Type: "馆藏", Title: "馆藏档案 · " + garment.Name,
				Publisher: "非遗华裳馆藏", URL: fmt.Sprintf("/detail/%d", garment.ID),
				Snippet:   firstSentence(document, 160),
				GarmentID: garment.ID,
			},
			Content: document,
		})
	}
	if contextAnnotation != nil {
		evidence = append(evidence, evidenceItem{
			Source: Source{
				Type: "3D 讲解", Title: "3D 讲解 · " + contextAnnotation.Title,
				Publisher: "非遗华裳 3D 讲解",
				URL:       fmt.Sprintf("/detail/%d?annotation=%d", contextAnnotation.GarmentID, contextAnnotation.ID),
				Snippet:   firstSentence(contextAnnotation.Content, 160),
				GarmentID: contextAnnotation.GarmentID, AnnotationID: contextAnnotation.ID,
			},
			Content: contextAnnotation.Content,
		})
		if note := contextAnnotation.Reconstruction; note != nil {
			content := "资料适用范围：" + note.ReferenceScope + "\n项目复原说明：" + note.Interpretation
			evidence = append(evidence, evidenceItem{
				Source: Source{
					Type: "复原说明", Title: "复原说明 · " + contextAnnotation.Title,
					Publisher: "非遗华裳项目组", URL: fmt.Sprintf("/detail/%d?annotation=%d", contextAnnotation.GarmentID, contextAnnotation.ID),
					Snippet: content, GarmentID: contextAnnotation.GarmentID,
				},
				Content: content,
			})
		}
	}
	directEvidenceCount := len(evidence)

	var planningUsage Usage
	var routeReply string
	mockTour := s.cfg.AIMockMode && containsAny(message, []string{"参观路线", "规划路线", "安排路线", "调整路线", "调整余下", "调整剩余", "安排参观"})
	if mockTour || (s.provider != nil && s.cfg.AIAgentEnabled && !route.knowledgeOnly) {
		items, used, calls, err := s.collectAgentEvidence(ctx, req, history, emit)
		if err != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return &ChatError{Code: 50401, Message: "AI 工具规划超时，请重试", Retryable: true}
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("[AI][Agent] provider error: %v", err)
			return &ChatError{Code: 50201, Message: "AI 工具规划暂时不可用，请确认模型支持 Function Calling 后重试", Retryable: true}
		}
		for _, item := range items {
			if item.Source.Type == "参观路线" {
				routeReply = item.Source.Snippet
			}
		}
		evidence = append(evidence, items...)
		planningUsage = used
		toolCalls += calls
	}

	if routeReply != "" {
		sources := make([]Source, 0, 1)
		for _, item := range evidence {
			if item.Source.Type == "参观路线" {
				item.Source.ID = "S1"
				sources = append(sources, item.Source)
				break
			}
		}
		if err := emit("sources", sources); err != nil {
			return err
		}
		routeReply += "[S1]"
		if err := streamText(emit, routeReply); err != nil {
			return err
		}
		latency := time.Since(start).Milliseconds()
		_ = s.usage.Record(context.Background(), UsageRecord{
			SessionHash: sessionHash, MessageID: messageID, Endpoint: "chat", Model: route.model,
			PromptTokens: planningUsage.PromptTokens, CompletionTokens: planningUsage.CompletionTokens,
			LatencyMS: latency, ToolCalls: toolCalls, Status: "ok",
		})
		return emit("done", map[string]any{
			"conversation_id": conversationID, "message_id": messageID, "content": routeReply,
			"usage": planningUsage, "latency_ms": latency, "sources_used": []string{"S1"},
		})
	}

	// Include the aggregate as evidence when the question asks for more than a count or ranking.
	if statsIntent != "" {
		toolStart := time.Now()
		summary, err := s.toolbox.StatisticsSummary(ctx, statsIntent, statsMode(message), filters)
		if err == nil {
			evidence = append(evidence, evidenceItem{
				Source: Source{
					Type: "统计", Title: "馆藏统计 · " + dimensionLabel(statsIntent),
					Publisher: "非遗华裳馆藏", URL: "/statistics", Snippet: summary,
				},
				Content: summary,
			})
			toolCalls++
			if err := s.emitTool(emit, "get_statistics", summary, toolStart); err != nil {
				return err
			}
		}
	}

	if namedGarment != nil || (!filters.Empty() && !route.knowledgeOnly) {
		toolStart := time.Now()
		items, err := s.toolbox.SearchGarments(ctx, filters, nameForSearch(namedGarment), 8)
		if err == nil && len(items) > 0 {
			summary := garmentListSummary(items)
			evidence = append(evidence, evidenceItem{
				Source: Source{
					Type: "馆藏检索", Title: "馆藏检索 · " + filterTitle(filters, namedGarment),
					Publisher: "非遗华裳馆藏", URL: "/explore", Snippet: summary,
				},
				Content: summary,
			})
			toolCalls++
			if err := s.emitTool(emit, "search_garments", fmt.Sprintf("检索到 %d 件馆藏", len(items)), toolStart); err != nil {
				return err
			}
		}
	}

	if contextGarment != nil {
		toolStart := time.Now()
		annotations, err := s.toolbox.GetAnnotations(ctx, contextGarment.ID)
		if err == nil && len(annotations) > 0 {
			limit := len(annotations)
			if limit > 3 {
				limit = 3
			}
			for _, a := range annotations[:limit] {
				evidence = append(evidence, evidenceItem{
					Source: Source{
						Type: "3D 讲解", Title: "3D 讲解 · " + a.Title,
						Publisher: "非遗华裳 3D 讲解",
						URL:       fmt.Sprintf("/detail/%d?annotation=%d", a.GarmentID, a.ID),
						Snippet:   firstSentence(a.Content, 160),
						GarmentID: a.GarmentID, AnnotationID: a.ID,
					},
					Content: a.Content,
				})
			}
			toolCalls++
			if err := s.emitTool(emit, "get_annotations", fmt.Sprintf("找到 %d 个 3D 热点", len(annotations)), toolStart); err != nil {
				return err
			}
		}
	}

	if contextGarment != nil && containsAny(message, []string{"相似", "类似", "推荐", "还有什么"}) {
		toolStart := time.Now()
		similar, err := s.toolbox.Similar(ctx, contextGarment.ID)
		if err == nil && len(similar) > 0 {
			summary := "相似馆藏：" + garmentListSummary(similar)
			evidence = append(evidence, evidenceItem{
				Source: Source{
					Type: "馆藏推荐", Title: "相似馆藏推荐",
					Publisher: "非遗华裳馆藏", URL: fmt.Sprintf("/detail/%d", contextGarment.ID), Snippet: summary,
				},
				Content: summary,
			})
			toolCalls++
			if err := s.emitTool(emit, "find_similar", fmt.Sprintf("找到 %d 件相似馆藏", len(similar)), toolStart); err != nil {
				return err
			}
		}
	}

	if queryGarment != nil && namedGarment != nil {
		// When the question names another garment, include its annotations too.
		annotations, err := s.toolbox.GetAnnotations(ctx, queryGarment.ID)
		if err == nil {
			limit := len(annotations)
			if limit > 2 {
				limit = 2
			}
			for _, a := range annotations[:limit] {
				evidence = append(evidence, evidenceItem{
					Source: Source{
						Type: "3D 讲解", Title: "3D 讲解 · " + a.Title,
						Publisher: "非遗华裳 3D 讲解",
						URL:       fmt.Sprintf("/detail/%d?annotation=%d", a.GarmentID, a.ID),
						Snippet:   firstSentence(a.Content, 160),
						GarmentID: a.GarmentID, AnnotationID: a.ID,
					},
					Content: a.Content,
				})
			}
			toolCalls++
		}
	}

	query := message
	if queryGarment != nil {
		query += " " + queryGarment.Name + " " + queryGarment.Ethnic + " " + queryGarment.Craft
	}
	if !filters.Empty() {
		query += " " + filters.Summary()
	}
	var recalled []evidenceTraceSource
	var retrieved []evidenceItem
	// 纯统计请求已在上方返回，混合问题仍需检索工艺与地域依据。
	if s.retrievalMode() != "off" {
		for _, chunk := range s.retriever.Search(ctx, query, 10) {
			meta := chunkMeta(chunk)
			if pair != nil && meta.GarmentID > 0 && meta.GarmentID != pair.GarmentIDs[0] && meta.GarmentID != pair.GarmentIDs[1] {
				continue
			}
			if s.cfg.AIEvidenceTrace {
				recalled = append(recalled, evidenceTraceSource{Title: chunk.Title, GarmentID: meta.GarmentID, AnnotationID: meta.AnnotationID, VectorHit: chunk.Vector > 0})
			}
			// A named/context garment should not get another garment's 3D
			// annotations injected into the answer.
			if meta.SourceType == "annotation" && queryGarment != nil && meta.GarmentID != 0 && meta.GarmentID != queryGarment.ID {
				continue
			}
			if meta.SourceType == "garment" && filters.Ethnic != "" && meta.Ethnic != "" && meta.Ethnic != filters.Ethnic {
				continue
			}
			typ := "资料"
			switch meta.SourceType {
			case "garment":
				typ = "馆藏"
			case "annotation":
				typ = "3D 讲解"
			case "article":
				typ = "项目整理"
			case "official_excerpt":
				typ = "官方原文"
			}
			retrieved = append(retrieved, evidenceItem{
				Source: Source{
					Type: typ, Title: chunk.Title, Publisher: chunk.Publisher,
					URL: chunk.SourceURL, Snippet: firstSentence(chunk.Content, 180),
					GarmentID: meta.GarmentID, AnnotationID: meta.AnnotationID,
				},
				Content: chunk.Content,
			})
		}
	}

	// 明确要求引述技艺资料时，先让模型从条目正文选句，避免把单件展品的讲解当作工艺通例。
	if route.knowledgeOnly && queryGarment == nil && containsAny(message, []string{"资料", "条目", "引述", "出处", "依据", "原文"}) {
		var articles []evidenceItem
		for _, item := range retrieved {
			if item.Source.Type == "项目整理" || item.Source.Type == "官方原文" {
				articles = append(articles, item)
			}
		}
		if len(articles) > 0 {
			retrieved = articles
		}
	}
	evidence = prioritizeEvidence(evidence[:directEvidenceCount], evidence[directEvidenceCount:], retrieved)
	if err := s.emitEvidenceTrace(emit, recalled, evidence); err != nil {
		return err
	}
	evidence = evidence[:min(len(evidence), evidenceLimit)]
	sources := make([]Source, 0, len(evidence))
	for i := range evidence {
		evidence[i].Source.ID = fmt.Sprintf("S%d", i+1)
		evidence[i].Content = truncateRunes(evidence[i].Content, 950)
		sources = append(sources, evidence[i].Source)
	}
	noEvidence := len(evidence) == 0 && s.retrievalMode() != "off"
	if s.cfg.AIMockMode || noEvidence {
		if err := emit("sources", sources); err != nil {
			return err
		}
	}
	if noEvidence {
		answer := "馆藏资料中未找到直接依据。你可以换一个更具体的问法，例如指定服饰名称、民族、省份或工艺，我再从馆藏档案里帮你查。"
		if err := streamText(emit, answer); err != nil {
			return err
		}
		latency := time.Since(start).Milliseconds()
		_ = s.usage.Record(ctx, UsageRecord{
			SessionHash: sessionHash, MessageID: messageID, Endpoint: "chat", Model: route.model,
			PromptTokens: planningUsage.PromptTokens, CompletionTokens: planningUsage.CompletionTokens,
			LatencyMS: latency, ToolCalls: toolCalls, Status: "no_evidence",
		})
		return emit("done", map[string]any{
			"conversation_id": conversationID, "message_id": messageID, "content": answer,
			"usage": planningUsage, "latency_ms": latency, "sources_used": []string{},
		})
	}

	annotationForPrompt := ""
	if contextAnnotation != nil {
		annotationForPrompt = contextAnnotation.Title
	}
	userPrompt, passages := buildUserPrompt(message, req.Context, evidence, garmentName(contextGarment), annotationForPrompt)
	system := systemPrompt()
	if route.knowledgeOnly && queryGarment == nil {
		system += "\n请优先引用项目整理或官方原文。逐项核对提问中的特征、工具、用途和原因，比较时为每一方选出直接说明该特征的句子。单件展品的讲解只适用于该件。"
		if containsAny(message, []string{"分别", "各自", "各引", "共同", "比较", "异同", "区别", "对比"}) {
			userPrompt += comparisonHints(message, passages)
		}
	}
	messages := buildMessages(system, userPrompt, history)

	var (
		answer string
		usage  Usage
		err    error
	)
	actionEvidence := evidence
	outputLimited := false
	if s.cfg.AIMockMode {
		answer = mockAnswer(evidence, message)
		if err := streamText(emit, answer); err != nil {
			return err
		}
	} else {
		quotes := quoteStream{passages: passages, emit: emit}
		var modelText string
		modelText, usage, err = s.provider.streamModel(ctx, route.model, messages, chatTokenLimit, quotes.write)
		outputLimited = errors.Is(err, errChatOutputLimit)
		if err != nil && !outputLimited {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return &ChatError{Code: 50401, Message: "AI 模型响应超时，请重试", Retryable: true}
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("[AI][Chat] provider error: %v", err)
			return &ChatError{Code: 50201, Message: "AI 模型暂时不可用，请稍后重试", Retryable: true}
		}
		if usage.CompletionTokens == 0 {
			usage.CompletionTokens = estimateTokens(modelText)
		}
		if err := quotes.addLine(quotes.pending); err != nil {
			return err
		}
		actionEvidence = quotes.cited
		sources = quotes.sources()
		answer = strings.Join(quotes.text, "\n\n")
		if len(sources) == 0 && !outputLimited {
			if err := emit("sources", sources); err != nil {
				return err
			}
			answer = "馆藏资料中未找到能直接支持这个问题的原文。你可以指定服饰、工艺或模型部位再问。"
			if err := streamText(emit, answer); err != nil {
				return err
			}
		} else if partial := quotes.coverageNotice(message, pair); partial != "" && !outputLimited {
			answer += "\n\n" + partial
			if err := streamText(emit, partial); err != nil {
				return err
			}
		}
		if _, highlightID := stripHighlight(modelText); len(sources) > 0 && highlightID > 0 {
			answer += fmt.Sprintf("\n[[HIGHLIGHT:%d]]", highlightID)
		}
	}

	finalText, usedSources := sanitizeCitations(answer, sources)
	finalText, highlightID := stripHighlight(finalText)
	if usage.PromptTokens == 0 {
		usage.PromptTokens = estimateTokens(userPrompt)
	}
	if usage.CompletionTokens == 0 {
		usage.CompletionTokens = estimateTokens(finalText)
	}
	usage.PromptTokens += planningUsage.PromptTokens
	usage.CompletionTokens += planningUsage.CompletionTokens
	usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
	if outputLimited {
		return &ChatError{Code: 50202, Message: "回答达到长度上限，请缩小问题范围后再提问", usage: usage}
	}
	action := s.resolveAction(ctx, highlightID, actionEvidence, finalText)
	if action != nil {
		if err := emit("action", action); err != nil {
			return err
		}
	}
	latency := time.Since(start).Milliseconds()
	_ = s.usage.Record(context.Background(), UsageRecord{
		SessionHash: sessionHash, MessageID: messageID, Endpoint: "chat", Model: route.model,
		PromptTokens: usage.PromptTokens, CompletionTokens: usage.CompletionTokens,
		LatencyMS: latency, ToolCalls: toolCalls, Status: "ok",
	})
	return emit("done", map[string]any{
		"conversation_id": conversationID, "message_id": messageID, "content": finalText,
		"usage": usage, "latency_ms": latency,
		"sources_used": usedSources,
	})
}

func (s *Service) emitTool(emit EmitFunc, name, summary string, start time.Time) error {
	return emit("tool", ToolEvent{
		Name: name, Status: "done", Summary: summary,
		Elapsed: time.Since(start).Milliseconds(),
	})
}

func (s *Service) resolveAction(ctx context.Context, highlightID int64, evidence []evidenceItem, answer string) *Action {
	if highlightID > 0 {
		if a, err := s.toolbox.annotationStore.GetByID(highlightID); err == nil {
			for _, item := range evidence {
				if item.Source.AnnotationID == a.ID {
					return &Action{Type: "highlight_annotation", GarmentID: a.GarmentID, AnnotationID: a.ID, Label: "在 3D 中查看「" + a.Title + "」"}
				}
			}
		}
	}
	for _, item := range evidence {
		if item.Source.AnnotationID > 0 && item.Source.Title != "" && strings.Contains(answer, strings.TrimPrefix(item.Source.Title, "3D 讲解 · ")) {
			if a, err := s.toolbox.annotationStore.GetByID(item.Source.AnnotationID); err == nil {
				return &Action{Type: "highlight_annotation", GarmentID: a.GarmentID, AnnotationID: a.ID, Label: "在 3D 中查看「" + a.Title + "」"}
			}
		}
	}
	return nil
}

func (s *Service) SaveFeedback(ctx context.Context, messageID string, rating int, reason string) error {
	if rating != 1 && rating != -1 {
		return &ChatError{Code: 40002, Message: "rating 只能是 1 或 -1", Retryable: false}
	}
	if strings.TrimSpace(messageID) == "" {
		return &ChatError{Code: 40001, Message: "缺少 message_id", Retryable: false}
	}
	return s.usage.SaveFeedback(ctx, messageID, rating, truncateRunes(reason, 300), s.cfg.AIChatModel)
}

func (s *Service) Reindex(ctx context.Context) (IngestStats, error) {
	stats, err := s.ingestor.Ingest(ctx, true, s.embedder)
	if err != nil {
		return stats, err
	}
	return stats, s.retriever.Refresh(ctx)
}

func prioritizeEvidence(direct, tools, retrieved []evidenceItem) []evidenceItem {
	seen := make(map[string]bool)
	ordered := make([]evidenceItem, 0, len(direct)+len(tools)+len(retrieved))
	add := func(items []evidenceItem, maxNew int) {
		target := len(ordered) + maxNew
		for _, item := range items {
			if len(ordered) == target {
				break
			}
			source := item.Source
			key := fmt.Sprintf("%s|%d|%d|%s", source.Type, source.GarmentID, source.AnnotationID, source.Title)
			if seen[key] {
				continue
			}
			seen[key] = true
			ordered = append(ordered, item)
		}
	}
	add(direct, len(direct))
	if len(direct) == 0 {
		for _, item := range tools {
			if item.Source.Type == "馆藏检索" {
				add([]evidenceItem{item}, 1)
				break
			}
		}
	}
	// Reserve room for independent retrieval results alongside the current exhibit.
	add(retrieved, 3)
	add(tools, len(tools))
	add(retrieved, len(retrieved))
	return ordered
}

const evidenceLimit = 8

func (s *Service) emitEvidenceTrace(emit EmitFunc, recalled []evidenceTraceSource, evidence []evidenceItem) error {
	if !s.cfg.AIEvidenceTrace {
		return nil
	}
	if recalled == nil {
		recalled = []evidenceTraceSource{}
	}
	trace := evidenceTrace{
		Recalled: recalled, BeforeCutoff: make([]evidenceTraceSource, 0, len(evidence)),
		RetainedCount: min(len(evidence), evidenceLimit),
	}
	for _, item := range evidence {
		trace.BeforeCutoff = append(trace.BeforeCutoff, evidenceTraceSource{
			Title: item.Source.Title, GarmentID: item.Source.GarmentID, AnnotationID: item.Source.AnnotationID,
		})
	}
	return emit("evidence_trace", trace)
}

func refersToGarment(question string) bool {
	afterThen := question
	if suffix, ok := strings.CutPrefix(question, "那"); ok {
		afterThen = strings.TrimLeft(strings.TrimPrefix(suffix, "么"), "，, ")
	}
	for _, prefix := range []string{"它的", "它是", "它用", "它有", "这件", "那件", "该服饰", "这套服饰", "刚才提到的服饰"} {
		if strings.HasPrefix(question, prefix) || strings.HasPrefix(afterThen, prefix) {
			return true
		}
	}
	return false
}

func sanitizeHistory(history []ChatTurn, max int) []ChatTurn {
	if max <= 0 {
		max = 8
	}
	if len(history) > max {
		history = history[len(history)-max:]
	}
	out := make([]ChatTurn, 0, len(history))
	total := 0
	for i := len(history) - 1; i >= 0; i-- {
		turn := history[i]
		role := strings.ToLower(strings.TrimSpace(turn.Role))
		content := strings.TrimSpace(turn.Content)
		if (role != "user" && role != "assistant") || content == "" {
			continue
		}
		content = truncateRunes(content, 1200)
		if total+len([]rune(content)) > 5000 {
			break
		}
		total += len([]rune(content))
		out = append([]ChatTurn{{Role: role, Content: content}}, out...)
	}
	return out
}

func streamText(emit EmitFunc, text string) error {
	runes := []rune(text)
	for i := 0; i < len(runes); i += 24 {
		end := i + 24
		if end > len(runes) {
			end = len(runes)
		}
		if err := emit("delta", map[string]string{"text": string(runes[i:end])}); err != nil {
			return err
		}
	}
	return nil
}

func dimensionLabel(dim string) string {
	switch dim {
	case "province":
		return "省份"
	case "ethnic":
		return "民族"
	case "craft":
		return "工艺"
	case "dynasty":
		return "朝代"
	case "garment":
		return "服饰"
	default:
		return dim
	}
}

func nearestAnnotation(annotations []model.Annotation, target [3]float64) *model.Annotation {
	var best *model.Annotation
	bestDistance := math.Inf(1)
	for i := range annotations {
		dx := annotations[i].PositionX - target[0]
		dy := annotations[i].PositionY - target[1]
		dz := annotations[i].PositionZ - target[2]
		distance := dx*dx + dy*dy + dz*dz
		if distance < bestDistance {
			bestDistance = distance
			best = &annotations[i]
		}
	}
	// Avoid treating an arbitrary camera direction as a hotspot match. The
	// threshold is in model world units; focusAnnotation() targets a point
	// between the hotspot and the model center, so 2.5 units is deliberately
	// generous but still bounded.
	if best == nil || bestDistance > 6.25 {
		return nil
	}
	return best
}

func garmentListSummary(items []GarmentBrief) string {
	var b strings.Builder
	for i, item := range items {
		if i > 0 {
			b.WriteString("；")
		}
		fmt.Fprintf(&b, "%s（%s，%s，%s）", item.Name, emptyAs(item.Ethnic, "民族未标注"), emptyAs(item.Craft, "工艺未标注"), emptyAs(item.Province, "地域未标注"))
	}
	return b.String()
}

func filterTitle(filters FilterSet, named *GarmentBrief) string {
	if named != nil {
		return named.Name
	}
	if s := filters.Summary(); s != "" {
		return s
	}
	return "全部馆藏"
}

func nameForSearch(named *GarmentBrief) string {
	if named == nil {
		return ""
	}
	return named.Name
}

func garmentName(g *model.Garment) string {
	if g == nil {
		return ""
	}
	return g.Name
}

func containsAny(s string, words []string) bool {
	for _, word := range words {
		if strings.Contains(s, word) {
			return true
		}
	}
	return false
}

func estimateTokens(s string) int {
	n := len([]rune(s))
	if n == 0 {
		return 0
	}
	return n/2 + 1
}

func randomID(prefix string) string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
	}
	return prefix + hex.EncodeToString(buf)
}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:8])
}

func statusForError(err error) string {
	var chatErr *ChatError
	if errors.As(err, &chatErr) {
		return fmt.Sprintf("error_%d", chatErr.Code)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "error"
}
