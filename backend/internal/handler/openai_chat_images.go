package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tidwall/gjson"
)

type chatImageRequest struct {
	model, endpoint      string
	stream, includeUsage bool
	body                 []byte
}

// Only the latest user turn is an image instruction. Replaying history would
// unintentionally edit old attachments and forward earlier generated images.
func parseChatImageRequest(body []byte, model string, stream bool) (*chatImageRequest, error) {
	root := gjson.ParseBytes(body)
	messages := root.Get("messages")
	if !messages.IsArray() {
		return nil, errors.New("messages must be an array")
	}
	var content gjson.Result
	messages.ForEach(func(_, message gjson.Result) bool {
		if message.Get("role").String() == "user" {
			content = message.Get("content")
		}
		return true
	})
	var text []string
	var images []map[string]string
	switch {
	case content.Type == gjson.String:
		text = append(text, content.String())
	case content.IsArray():
		for _, part := range content.Array() {
			switch part.Get("type").String() {
			case "text", "input_text":
				if part.Get("text").Type != gjson.String {
					return nil, errors.New("text must be a string")
				}
				text = append(text, part.Get("text").String())
			case "image_url", "input_image":
				ref := part.Get("image_url")
				if ref.IsObject() {
					ref = ref.Get("url")
				}
				raw := strings.TrimSpace(ref.String())
				if ref.Type != gjson.String || !chatImageURLValid(raw) {
					return nil, errors.New("image_url must be an HTTP(S) URL or a base64 image data URL")
				}
				images = append(images, map[string]string{"image_url": raw})
			default:
				return nil, errors.New("only text and image_url content parts are supported for GPT images")
			}
		}
	}
	prompt := strings.TrimSpace(strings.Join(text, "\n"))
	if prompt == "" {
		return nil, errors.New("a user message with a non-empty image prompt is required")
	}
	chat := &chatImageRequest{
		model: model, endpoint: EndpointImagesGenerations, stream: stream,
		includeUsage: root.Get("stream_options.include_usage").Bool(),
	}
	// Request just the final Images JSON; the downstream stream uses Chat chunks.
	payload := map[string]any{"model": model, "prompt": prompt}
	if len(images) > 0 {
		chat.endpoint = EndpointImagesEdits
		payload["images"] = images
	}
	for _, key := range []string{"n", "size", "quality", "complexity", "background", "output_format", "output_compression", "input_fidelity", "style", "moderation"} {
		if v := root.Get(key); v.Exists() && v.Type != gjson.Null {
			if key == "n" && (v.Type != gjson.Number || v.Int() < 1 || v.Float() != float64(v.Int())) {
				return nil, errors.New("n must be a positive integer")
			}
			payload[key] = json.RawMessage(v.Raw)
		}
	}
	var err error
	chat.body, err = json.Marshal(payload)
	return chat, err
}

func chatImageURLValid(raw string) bool {
	if strings.HasPrefix(raw, "data:image/") {
		header, data, ok := strings.Cut(raw, ",")
		if !ok || data == "" || strings.ContainsAny(data, " \r\n\t()<>\\") {
			return false
		}
		switch header {
		case "data:image/png;base64", "data:image/jpeg;base64", "data:image/jpg;base64", "data:image/webp;base64", "data:image/gif;base64":
			return true
		}
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(raw, " \t\r\n<>\\")
}

func (h *OpenAIGatewayHandler) chatImages(c *gin.Context, body []byte, model string, stream bool) {
	chat, err := parseChatImageRequest(body, model, stream)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	ctx := c.Request.Context()
	if err := pkghttputil.ReserveRequestBodyMemory(ctx, int64(len(chat.body))); err != nil {
		if !handleRequestBodyReadError(c, requestLogger(c, "handler.chat_images"), err) {
			h.errorResponse(c, http.StatusServiceUnavailable, "api_error", "Image request exceeds available capacity")
		}
		return
	}
	defer pkghttputil.ReleaseRequestBodyMemory(ctx, int64(len(chat.body)))
	chat.model = clientRequestedModel(c, model)
	c.Header("Cache-Control", "no-store")
	c.Header("X-Accel-Buffering", "no")
	interval := h.openAIImagesJSONKeepaliveInterval()
	if stream && h.cfg != nil {
		interval = time.Duration(h.cfg.Gateway.ImageStreamKeepaliveInterval) * time.Second
	}
	stop := startChatImageKeepalive(ctx, c.Writer, stream, interval)
	defer stop()
	result := h.captureChatImages(c, chat)
	if ctx.Err() != nil {
		return
	}
	status, data := result.Code, result.Body.Bytes()
	id := "chatcmpl-" + uuid.NewString()
	failed := status < 200 || status >= 300 || gjson.GetBytes(data, "error").Type != gjson.Null
	if !failed && h.chatImageStorage != nil {
		if uploader, enabled := h.chatImageStorage(); enabled {
			// Upload is optional. Never lose a paid result to a stalled object store.
			uploadCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			stored, err := uploader.Rewrite(uploadCtx, id, data)
			cancel()
			if err == nil {
				data = stored
			} else {
				// SDK errors can contain signed URLs.
				logger.L().Warn("chat_images.storage_failed_using_original_result")
			}
		}
	}
	stop()
	if ctx.Err() != nil {
		return
	}
	if !c.Writer.Written() {
		for _, key := range []string{"Retry-After", "X-Request-Id"} {
			if val := result.Header().Get(key); val != "" {
				c.Header(key, val)
			}
		}
	}
	if failed {
		writeChatImageError(c, stream, status, data)
		return
	}
	content, usage, err := chatImageContent(data)
	if err != nil {
		writeChatImageError(c, stream, http.StatusBadGateway, nil)
		return
	}
	chat.writeResponse(c, id, content, usage)
}

// Keep the live Gin keys (audit, account selection, billing) and cancellation.
// Only the internal request and its Images JSON writer are replaced temporarily.
func (h *OpenAIGatewayHandler) captureChatImages(c *gin.Context, chat *chatImageRequest) *httptest.ResponseRecorder {
	original, writer := c.Request, c.Writer
	defer func() { c.Request, c.Writer = original, writer }()
	c.Set(ctxKeyInboundEndpoint, EndpointChatCompletions)
	setActualUpstreamEndpoint(c, chat.endpoint)
	req := original.Clone(original.Context())
	req.URL.Path = chat.endpoint
	req.URL.RawPath = ""
	req.RequestURI = req.URL.RequestURI()
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Del("Content-Encoding")
	req.Header.Del("Content-Length")
	req.Body = pkghttputil.NewPrereadBody(chat.body)
	req.GetBody = nil
	req.ContentLength = int64(len(chat.body))
	rec := httptest.NewRecorder()
	capture, _ := gin.CreateTestContext(rec)
	c.Request, c.Writer = req, capture.Writer
	h.serveImages(c, chat)
	return rec
}

// The Images handler writes to a separate recorder. Join the heartbeat writer
// before sending any final Chat bytes, including errors after HTTP 200.
func startChatImageKeepalive(ctx context.Context, w gin.ResponseWriter, stream bool, interval time.Duration) func() {
	if interval <= 0 {
		return func() {}
	}
	done, joined := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(joined)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				beat, kind := " \n", "application/json; charset=utf-8"
				if stream {
					beat, kind = ": keep-alive\n\n", "text/event-stream"
				}
				if !w.Written() {
					w.Header().Set("Content-Type", kind)
				}
				if _, err := w.WriteString(beat); err != nil {
					return
				}
				w.Flush()
			}
		}
	}()
	return sync.OnceFunc(func() { close(done); <-joined })
}

func writeChatImageError(c *gin.Context, stream bool, status int, data []byte) {
	if status < 400 {
		status = http.StatusBadGateway
	}
	if !json.Valid(data) || !gjson.GetBytes(data, "error.message").Exists() {
		data = []byte(`{"error":{"type":"api_error","message":"Image generation returned no usable image"}}`)
	}
	if !c.Writer.Written() {
		c.Data(status, "application/json; charset=utf-8", data)
		return
	}
	service.MarkOpsStreamError(c, gjson.GetBytes(data, "error.type").String(), gjson.GetBytes(data, "error.message").String(), status)
	if stream {
		writeChatImageFrame(c, json.RawMessage(data))
		_, _ = c.Writer.WriteString("data: [DONE]\n\n")
		c.Writer.Flush()
	} else {
		_, _ = c.Writer.Write(data)
	}
}

func chatImageContent(body []byte) (string, *apicompat.ChatUsage, error) {
	var result struct {
		Data []struct {
			URL string `json:"url"`
			B64 string `json:"b64_json"`
		} `json:"data"`
		Usage *struct {
			Input  int `json:"input_tokens"`
			Output int `json:"output_tokens"`
			Total  int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &result); err != nil || len(result.Data) == 0 {
		return "", nil, errors.New("missing image data")
	}
	var links []string
	for _, image := range result.Data {
		raw := strings.TrimSpace(image.URL)
		if image.B64 != "" {
			decoded, err := base64.StdEncoding.DecodeString(image.B64)
			if err != nil || len(decoded) == 0 {
				return "", nil, errors.New("invalid image data")
			}
			mime := http.DetectContentType(decoded)
			if !strings.HasPrefix(mime, "image/") {
				return "", nil, errors.New("unsupported image type")
			}
			raw = "data:" + mime + ";base64," + image.B64
		}
		if !chatImageURLValid(raw) {
			return "", nil, errors.New("invalid image URL")
		}
		raw = strings.ReplaceAll(strings.ReplaceAll(raw, "(", "%28"), ")", "%29")
		links = append(links, "![image]("+raw+")")
	}
	var usage *apicompat.ChatUsage
	if u := result.Usage; u != nil {
		usage = &apicompat.ChatUsage{PromptTokens: u.Input, CompletionTokens: u.Output, TotalTokens: u.Total}
		if usage.TotalTokens == 0 {
			usage.TotalTokens = u.Input + u.Output
		}
	}
	return strings.Join(links, "\n\n"), usage, nil
}

func writeChatImageFrame(c *gin.Context, value any) bool {
	frame, err := json.Marshal(value)
	if err != nil {
		return false
	}
	_, err = fmt.Fprintf(c.Writer, "data: %s\n\n", frame)
	return err == nil
}

func (chat *chatImageRequest) writeResponse(c *gin.Context, id, content string, usage *apicompat.ChatUsage) {
	created := time.Now().Unix()
	if !chat.stream {
		message, _ := json.Marshal(content)
		c.JSON(http.StatusOK, apicompat.ChatCompletionsResponse{
			ID: id, Object: "chat.completion", Created: created, Model: chat.model, Usage: usage,
			Choices: []apicompat.ChatChoice{{
				Message:      apicompat.ChatMessage{Role: "assistant", Content: message},
				FinishReason: "stop",
			}},
		})
		return
	}
	if !c.Writer.Written() {
		c.Header("Content-Type", "text/event-stream")
	}
	chunk := apicompat.ChatCompletionsChunk{ID: id, Object: "chat.completion.chunk", Created: created, Model: chat.model}
	send := func(delta apicompat.ChatDelta, finish *string) bool {
		chunk.Choices = []apicompat.ChatChunkChoice{{Delta: delta, FinishReason: finish}}
		return writeChatImageFrame(c, chunk)
	}
	if !send(apicompat.ChatDelta{Role: "assistant"}, nil) {
		return
	}
	// Bound SSE line length even for multi-megabyte inline data URLs.
	for len(content) > 0 {
		end := min(len(content), 16<<10)
		for end < len(content) && !utf8.RuneStart(content[end]) {
			end--
		}
		part := content[:end]
		if !send(apicompat.ChatDelta{Content: &part}, nil) {
			return
		}
		content = content[end:]
	}
	stop := "stop"
	if !send(apicompat.ChatDelta{}, &stop) {
		return
	}
	if chat.includeUsage && usage != nil {
		chunk.Choices = []apicompat.ChatChunkChoice{}
		chunk.Usage = usage
		if !writeChatImageFrame(c, chunk) {
			return
		}
	}
	_, _ = c.Writer.WriteString("data: [DONE]\n\n")
	c.Writer.Flush()
}
