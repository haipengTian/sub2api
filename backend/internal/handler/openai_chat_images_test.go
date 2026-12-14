//go:build unit

package handler

import (
	"context"
	"encoding/base64"
	"errors"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const chatImagePNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
const chatImageSuccess = `{"error":null,"data":[{"b64_json":"` + chatImagePNG + `"}],"usage":{"input_tokens":17,"output_tokens":42}}`

type chatImageFixture struct {
	service.HTTPUpstream
	calls          int
	status         int
	response, path string
	body           []byte
	delay          time.Duration
}

func (f *chatImageFixture) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	f.calls++
	f.path = req.URL.Path
	var err error
	f.body, err = io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	time.Sleep(f.delay)
	return &http.Response{StatusCode: f.status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(f.response))}, nil
}

func serveChatImage(t *testing.T, h *OpenAIGatewayHandler, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req
	id := int64(1)
	c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 1, GroupID: &id, Group: &service.Group{ID: id, Platform: service.PlatformOpenAI, AllowImageGeneration: true}, User: &service.User{ID: 1}})
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})
	h.ChatCompletions(c)
	require.Same(t, req, c.Request)
	require.Equal(t, EndpointChatCompletions, GetInboundEndpoint(c))
	return rec
}

func TestChatImagesGeneration(t *testing.T) {
	f := &chatImageFixture{status: 200, response: chatImageSuccess}
	h := newImagesFixtureHandler(t, f)
	rec := serveChatImage(t, h, `{"model":"gpt-image-2","messages":[{"role":"system","content":"ignored"},{"role":"user","content":[{"type":"image_url","image_url":{"url":"https://example.com/old.png"}}]},{"role":"assistant","content":"old"},{"role":"user","content":"  draw a cat "}],"quality":"high","temperature":1,"size":"1024x1024","stream":false}`)
	require.Equal(t, 200, rec.Code, rec.Body.String())
	require.Equal(t, 1, f.calls)
	require.Equal(t, EndpointImagesGenerations, f.path)
	require.JSONEq(t, `{"model":"gpt-image-2","prompt":"draw a cat","size":"1024x1024","quality":"high"}`, string(f.body))
	result := gjson.ParseBytes(rec.Body.Bytes())
	require.Equal(t, "chat.completion", result.Get("object").String())
	require.Equal(t, "gpt-image-2", result.Get("model").String())
	require.Equal(t, "assistant", result.Get("choices.0.message.role").String())
	require.Equal(t, "![image](data:image/png;base64,"+chatImagePNG+")", result.Get("choices.0.message.content").String())
	src := strings.TrimSuffix(strings.TrimPrefix(result.Get("choices.0.message.content").String(), "![image](data:image/png;base64,"), ")")
	img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(src)))
	require.NoError(t, err)
	require.Equal(t, 1, img.Bounds().Dx())
	require.Equal(t, "stop", result.Get("choices.0.finish_reason").String())
	require.EqualValues(t, 59, result.Get("usage.total_tokens").Int())
}

func TestChatImagesOAuthEdit(t *testing.T) {
	f := &chatImageFixture{status: 200, response: chatImageSuccess}
	h := newImagesAccountFixture(t, f, service.AccountTypeOAuth, map[string]any{"access_token": "fixture"})
	rec := serveChatImage(t, h, `{"model":"gpt-image-2","messages":[{"role":"user","content":[{"type":"text","text":"Make blue"},{"type":"image_url","image_url":{"url":"data:image/png;base64,`+chatImagePNG+`"}}]}]}`)
	require.Equal(t, 200, rec.Code, rec.Body.String())
	require.Equal(t, 1, f.calls)
	require.True(t, strings.HasSuffix(f.path, "/images/edits"), f.path)
	require.Equal(t, "data:image/png;base64,"+chatImagePNG, gjson.GetBytes(f.body, "images.0.image_url").String())
	require.Equal(t, "![image](data:image/png;base64,"+chatImagePNG+")", gjson.GetBytes(rec.Body.Bytes(), "choices.0.message.content").String())
}

func TestChatImagesStreamEdit(t *testing.T) {
	f := &chatImageFixture{status: 200, response: `{"data":[{"url":"https://images.example/a(b).png?sig=x&y=z"},{"url":"https://images.example/2.png"}],"usage":{"input_tokens":9,"output_tokens":33}}`, delay: 1100 * time.Millisecond}
	h := newImagesFixtureHandler(t, f)
	h.cfg.Gateway.ImageStreamKeepaliveInterval = 1
	rec := serveChatImage(t, h, `{"model":"gpt-image-2.6-flare","stream":true,"stream_options":{"include_usage":true},"n":2,"messages":[{"role":"user","content":[{"type":"text","text":"Make"},{"type":"image_url","image_url":{"url":"data:image/png;base64,`+chatImagePNG+`"}},{"type":"text","text":"blue"},{"type":"image_url","image_url":{"url":"https://example.com/cat.png"}}]}]}`)
	require.Equal(t, 200, rec.Code, rec.Body.String())
	require.Equal(t, 1, f.calls)
	require.Equal(t, EndpointImagesEdits, f.path)
	require.JSONEq(t, `{"model":"gpt-image-2.6-flare","prompt":"Make\nblue","images":[{"image_url":"data:image/png;base64,`+chatImagePNG+`"},{"image_url":"https://example.com/cat.png"}],"n":2}`, string(f.body))
	require.Contains(t, rec.Header().Get("Content-Type"), "text/event-stream")
	frames := strings.Split(strings.TrimSpace(rec.Body.String()), "\n\n")
	require.Len(t, frames, 6, rec.Body.String())
	require.Equal(t, ": keep-alive", frames[0])
	require.Equal(t, "data: [DONE]", frames[5])
	var id string
	for i, frame := range frames[1:5] {
		require.True(t, strings.HasPrefix(frame, "data: "))
		chunk := gjson.Parse(strings.TrimPrefix(frame, "data: "))
		require.Equal(t, "chat.completion.chunk", chunk.Get("object").String())
		if i == 0 {
			id = chunk.Get("id").String()
		}
		require.Equal(t, id, chunk.Get("id").String())
		switch i {
		case 0:
			require.Equal(t, "assistant", chunk.Get("choices.0.delta.role").String())
		case 1:
			require.Equal(t, "![image](https://images.example/a%28b%29.png?sig=x&y=z)\n\n![image](https://images.example/2.png)", chunk.Get("choices.0.delta.content").String())
		case 2:
			require.Equal(t, "stop", chunk.Get("choices.0.finish_reason").String())
		case 3:
			require.EqualValues(t, 42, chunk.Get("usage.total_tokens").Int())
			require.Equal(t, "[]", chunk.Get("choices").Raw)
		}
	}
}

func TestChatImagesErrors(t *testing.T) {
	f := &chatImageFixture{status: 400, response: `{"error":{"type":"invalid_request_error","message":"bad size"}}`}
	h := newImagesFixtureHandler(t, f)
	for _, content := range []string{`"  "`, `[{"type":"image_url","image_url":{}},{"type":"text","text":"draw"}]`, `[{"type":"audio"}]`} {
		r := serveChatImage(t, h, `{"model":"gpt-image-1","messages":[{"role":"user","content":`+content+`}]}`)
		require.Equal(t, 400, r.Code)
	}
	require.Zero(t, f.calls)
	req := `{"model":"gpt-image-2","stream":true,"messages":[{"role":"user","content":"dog"}]}`
	rec := serveChatImage(t, h, req)
	require.Equal(t, 400, rec.Code, rec.Body.String())
	require.True(t, gjson.GetBytes(rec.Body.Bytes(), "error.message").Exists())
	h.cfg.Gateway.ImageStreamKeepaliveInterval = 1
	f.delay = 1100 * time.Millisecond
	rec = serveChatImage(t, h, req)
	require.Equal(t, 200, rec.Code)
	require.Contains(t, rec.Body.String(), ": keep-alive\n\ndata: {\"error\":")
	require.Contains(t, rec.Body.String(), "data: [DONE]")
	require.NotContains(t, rec.Body.String(), "chat.completion.chunk")
	f.delay = 0
	f.status = 200
	f.response = `{"data":[]}`
	rec = serveChatImage(t, h, req)
	require.Equal(t, 502, rec.Code)
	require.Equal(t, 3, f.calls)
}

type chatImageStore struct {
	fail bool
	key  string
}

func (s *chatImageStore) Save(_ context.Context, key, _ string, _ []byte) (string, error) {
	s.key = key
	if s.fail {
		return "", errors.New("offline")
	}
	return "https://storage.example/test.png?expires=900&sig=test", nil
}

func TestChatImagesStorage(t *testing.T) {
	f := &chatImageFixture{status: 200, response: chatImageSuccess}
	h := newImagesFixtureHandler(t, f)
	store := &chatImageStore{}
	h.chatImageStorage = func() (*service.ImageResultUploader, bool) {
		return service.NewImageResultUploader(store, "private/", 0, nil), true
	}
	req := `{"model":"gpt-image-2","messages":[{"role":"user","content":"dog"}]}`
	rec := serveChatImage(t, h, req)
	require.Equal(t, "![image](https://storage.example/test.png?expires=900&sig=test)", gjson.GetBytes(rec.Body.Bytes(), "choices.0.message.content").String())
	require.NotContains(t, rec.Body.String(), chatImagePNG)
	require.Contains(t, store.key, "private/chatcmpl-")
	store.fail = true
	rec = serveChatImage(t, h, req)
	require.Contains(t, rec.Body.String(), chatImagePNG)
	require.Equal(t, 2, f.calls)
}

func TestChatImagesLongInlineSSE(t *testing.T) {
	raw, err := base64.StdEncoding.DecodeString(chatImagePNG)
	require.NoError(t, err)
	image := base64.StdEncoding.EncodeToString(append(raw, make([]byte, 100000)...))
	f := &chatImageFixture{status: 200, response: `{"data":[{"b64_json":"` + image + `"}]}`}
	h := newImagesFixtureHandler(t, f)
	rec := serveChatImage(t, h, `{"model":"gpt-image-2","stream":true,"messages":[{"role":"user","content":"dog"}]}`)
	var content strings.Builder
	for _, frame := range strings.Split(rec.Body.String(), "\n\n") {
		require.Less(t, len(frame), 32<<10)
		content.WriteString(gjson.Get(strings.TrimPrefix(frame, "data: "), "choices.0.delta.content").String())
	}
	require.Equal(t, "![image](data:image/png;base64,"+image+")", content.String())
}
