package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const commentApprovalProbability = 0.95

type CommentModeration struct {
	endpoint string
	apiKey   string
	client   http.Client
}

func NewCommentModeration(endpoint, apiKey string) *CommentModeration {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		endpoint = ""
	}
	return &CommentModeration{
		endpoint: endpoint,
		apiKey:   apiKey,
		client: http.Client{
			Timeout: 3 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (s *CommentModeration) Configured() bool {
	return s.endpoint != "" && s.apiKey != ""
}

func (s *CommentModeration) Approve(ctx context.Context, content string) (bool, error) {
	type question struct {
		Type         string            `json:"type"`
		Instructions string            `json:"instructions"`
		Criteria     map[string]string `json:"criteria"`
	}
	payload := struct {
		State     string              `json:"state"`
		Model     string              `json:"model"`
		Questions map[string]question `json:"questions"`
	}{
		State: content,
		Model: "decision-model",
		Questions: map[string]question{
			"moderation": {
				Type:         "choice",
				Instructions: "这条服饰社区评论是否可以公开？",
				Criteria: map[string]string{
					"allow":  "合规的观点、提问、讨论或批评",
					"review": "辱骂骚扰、仇恨、暴力威胁、露骨色情、泄露个人信息、垃圾广告，或内容存疑",
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	res, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("百炼审核接口返回 HTTP %d", res.StatusCode)
	}

	var result struct {
		Answers struct {
			Moderation struct {
				Choice        string             `json:"choice"`
				Probabilities map[string]float64 `json:"probabilities"`
			} `json:"moderation"`
		} `json:"answers"`
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 32<<10))
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return false, err
	}
	answer := result.Answers.Moderation
	allowProbability := answer.Probabilities["allow"]
	return answer.Choice == "allow" && allowProbability >= commentApprovalProbability && allowProbability <= 1, nil
}
