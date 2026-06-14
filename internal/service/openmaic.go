package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type OpenMAICClient struct {
	baseURL string
	client  *http.Client
}

func NewOpenMAICClient(baseURL string) *OpenMAICClient {
	return &OpenMAICClient{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

type GenerateCourseRequest struct {
	Topic     string `json:"topic"`
	PDFBase64 string `json:"pdf_base64,omitempty"`
}

type GenerateResult struct {
	Course  json.RawMessage `json:"course"`
	Tokens  int64           `json:"tokens"`
	Cost    float64         `json:"cost"`
	Content string          `json:"content"`
}

type GenerateClassroomRequest struct {
	Topic  string `json:"topic"`
	Level  string `json:"level"`
	Format string `json:"format"`
}

type ClassroomResult struct {
	Classroom json.RawMessage `json:"classroom"`
	Tokens    int64           `json:"tokens"`
	Cost      float64         `json:"cost"`
}

type ChatRequest struct {
	Messages []ChatMessage `json:"messages"`
	Model    string        `json:"model"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatResponse struct {
	Content string `json:"content"`
	Tokens  int64  `json:"tokens"`
	Cost    float64 `json:"cost"`
}

type ParseResult struct {
	Content string `json:"content"`
	Tokens  int64  `json:"tokens"`
	Cost    float64 `json:"cost"`
}

func (c *OpenMAICClient) GenerateCourse(ctx context.Context, topic string, pdfContent []byte) (*GenerateResult, error) {
	req := GenerateCourseRequest{Topic: topic}
	if pdfContent != nil {
		req.PDFBase64 = string(pdfContent)
	}
	var result GenerateResult
	if err := c.post(ctx, "/api/generate", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *OpenMAICClient) GenerateClassroom(ctx context.Context, request GenerateClassroomRequest) (*ClassroomResult, error) {
	var result ClassroomResult
	if err := c.post(ctx, "/api/generate-classroom", request, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *OpenMAICClient) Chat(ctx context.Context, request ChatRequest) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.post(ctx, "/api/chat", request, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *OpenMAICClient) ParsePDF(ctx context.Context, pdfData []byte) (*ParseResult, error) {
	var result ParseResult
	if err := c.post(ctx, "/api/parse-pdf", pdfData, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *OpenMAICClient) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return fmt.Errorf("create health request: %w", err)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("health check: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check status: %d", resp.StatusCode)
	}
	return nil
}

func (c *OpenMAICClient) post(ctx context.Context, path string, payload interface{}, result interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
