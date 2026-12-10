package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"time"
)

const tryOnPrompt = `图1是待试穿的人物照片，图2是指定的馆藏服饰参考图。输出一张图1中同一个人自然穿戴图2服饰的照片。
只修改图2对应的穿戴区域，保留图1的人物面容、发型、体型、姿势、构图、背景和光照。保留其余原有衣物和配饰。
尽量忠实呈现图2服饰的颜色、剪裁、纹样、面料质感以及图中已有的配饰。保持合理的衣物遮挡和褶皱。不要添加图2以外的服饰、配饰、文字或边框。`

type TryOnService struct {
	endpoint string
	key      string
	model    string
	client   *http.Client
}

func NewTryOnService(endpoint, key, model string) *TryOnService {
	return &TryOnService{
		endpoint: endpoint,
		key:      key,
		model:    model,
		client: &http.Client{
			Timeout: 150 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (s *TryOnService) Available() bool {
	return s.endpoint != ""
}

func (s *TryOnService) Generate(ctx context.Context, portrait, cover []byte, dimensions image.Config) ([]byte, error) {
	request := struct {
		Model          string   `json:"model"`
		Prompt         string   `json:"prompt"`
		Image          []string `json:"image"`
		Size           string   `json:"size"`
		N              int      `json:"n"`
		ResponseFormat string   `json:"response_format"`
		PromptExtend   bool     `json:"prompt_extend"`
	}{
		Model:          s.model,
		Prompt:         tryOnPrompt,
		Image:          []string{tryOnDataURL(portrait), tryOnDataURL(cover)},
		Size:           tryOnSize(dimensions.Width, dimensions.Height),
		N:              1,
		ResponseFormat: "b64_json",
		PromptExtend:   false,
	}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Data []struct {
			Image string `json:"b64_json"`
		} `json:"data"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 24<<20)).Decode(&result)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image generation HTTP %d, code %q, request ID %q", resp.StatusCode, result.Error.Code, resp.Header.Get("X-Request-Id"))
	}
	if decodeErr != nil || len(result.Data) == 0 {
		return nil, errors.New("image generation returned no result")
	}
	png, err := base64.StdEncoding.DecodeString(result.Data[0].Image)
	if err != nil || http.DetectContentType(png) != "image/png" {
		return nil, errors.New("image generation returned invalid PNG data")
	}
	return png, nil
}

func tryOnDataURL(image []byte) string {
	return "data:" + http.DetectContentType(image) + ";base64," + base64.StdEncoding.EncodeToString(image)
}

func tryOnSize(width, height int) string {
	const longEdge = 1280
	longest := width
	if height > width {
		longest = height
	}
	scale := func(edge int) int {
		size := (edge*longEdge/longest + 8) / 16 * 16
		// Keep the output pixel count above the model's 512×512 minimum.
		if size < 256 {
			return 256
		}
		return size
	}
	return fmt.Sprintf("%dx%d", scale(width), scale(height))
}
