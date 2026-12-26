package ai

import "nonlegacy-garment-3d/server/internal/tour"

// Source is a citation exposed to the frontend. IDs are assigned by the
// server (S1, S2, ...) and are the only citation handles the model may use.
type Source struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Title        string `json:"title"`
	Publisher    string `json:"publisher,omitempty"`
	URL          string `json:"url,omitempty"`
	Snippet      string `json:"snippet"`
	Verbatim     bool   `json:"verbatim,omitempty"`
	GarmentID    int64  `json:"garment_id,omitempty"`
	AnnotationID int64  `json:"annotation_id,omitempty"`
}

// Action is a server-validated UI instruction. The frontend must never trust
// IDs coming directly from the model.
type Action struct {
	Type         string `json:"type"`
	GarmentID    int64  `json:"garment_id,omitempty"`
	AnnotationID int64  `json:"annotation_id,omitempty"`
	Label        string `json:"label"`
}

// CameraState is the browser 3D camera pose supplied with a spatial question.
// It is untrusted context and is only used to find the nearest hotspot; all
// annotation IDs are still validated against the database.
type CameraState struct {
	Position [3]float64 `json:"position"`
	Target   [3]float64 `json:"target"`
	FOV      float64    `json:"fov"`
}

// ChatContext is the page context supplied by the client. IDs are optional and
// always re-checked against the database before they are used.
type ChatContext struct {
	Page         string             `json:"page,omitempty"`
	GarmentID    int64              `json:"garment_id,omitempty"`
	AnnotationID int64              `json:"annotation_id,omitempty"`
	Camera       *CameraState       `json:"camera,omitempty"`
	Tour         *tour.ActiveRoute  `json:"tour,omitempty"`
	Comparison   *ComparisonContext `json:"comparison,omitempty"`
}

type ChatTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Message   string      `json:"message"`
	History   []ChatTurn  `json:"history"`
	Context   ChatContext `json:"context"`
	SessionID string      `json:"session_id,omitempty"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Status is safe to expose publicly: it never contains the API key or base URL.
type Status struct {
	Enabled        bool   `json:"enabled"`
	AgentEnabled   bool   `json:"agent_enabled"`
	ASREnabled     bool   `json:"asr_enabled"`
	Configured     bool   `json:"configured"`
	MockMode       bool   `json:"mock_mode"`
	Model          string `json:"model"`
	KnowledgeModel string `json:"knowledge_model,omitempty"`
	EmbeddingModel string `json:"embedding_model,omitempty"`
	Chunks         int    `json:"chunks"`
	RetrievalMode  string `json:"retrieval_mode"`
	EvidenceTrace  bool   `json:"evidence_trace"`
	Message        string `json:"message"`
}

type evidenceTraceSource struct {
	Title        string `json:"title"`
	VectorHit    bool   `json:"vector_hit,omitempty"`
	GarmentID    int64  `json:"garment_id,omitempty"`
	AnnotationID int64  `json:"annotation_id,omitempty"`
}

type evidenceTrace struct {
	Recalled      []evidenceTraceSource `json:"recalled"`
	BeforeCutoff  []evidenceTraceSource `json:"before_cutoff"`
	RetainedCount int                   `json:"retained_count"`
}

type KnowledgeDocument struct {
	ID         int64
	DocKey     string
	Title      string
	SourceType string
	SourceURL  string
	Publisher  string
	License    string
	Content    string
	Checksum   string
	Status     string

	GarmentID    int64
	AnnotationID int64
	Ethnic       string
	Province     string
	Craft        string
}

type KnowledgeChunk struct {
	ID             int64
	DocumentID     int64
	ChunkIndex     int
	Content        string
	TokenCount     int
	Embedding      []float32
	EmbeddingModel string
	MetadataJSON   string
}

type RetrievedChunk struct {
	Chunk
	Title      string
	SourceType string
	SourceURL  string
	Publisher  string
	License    string
	Score      float64
	BM25       float64
	Vector     float64
}

type Chunk struct {
	ID             int64
	DocumentID     int64
	ChunkIndex     int
	Content        string
	TokenCount     int
	Embedding      []float32
	EmbeddingModel string
	MetadataJSON   string
}

type ToolEvent struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Summary string `json:"summary"`
	Elapsed int64  `json:"elapsed_ms"`
}

type UsageRecord struct {
	SessionHash      string
	MessageID        string
	Endpoint         string
	Model            string
	PromptTokens     int
	CompletionTokens int
	LatencyMS        int64
	ToolCalls        int
	Status           string
}

const retrievalVersion = "hybrid-rrf-v1"
