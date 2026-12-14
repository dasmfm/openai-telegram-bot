package openaiwrap

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4/option"
)

func TestClientHTTPEndpoints(t *testing.T) {
	type state struct {
		responsesCount   int
		genCount         int
		editCount        int
		uploadCount      int
		deleteCount      int
		transcribeCount  int
		sawEditPrompt    bool
		sawEditImagePNG  bool
		sawUploadPurpose bool
	}
	s := &state{}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON := func(v any) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(v)
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/responses":
			s.responsesCount++
			body, _ := io.ReadAll(r.Body)
			text := "hello from model"
			if strings.Contains(string(body), "Classify the user request") {
				text = "IMAGE"
			}
			if strings.Contains(string(body), "allow_image_action") {
				text = `{"allow_image_action":true,"reply":"ok"}`
			}
			wantModel := "gpt-6.2-sol"
			if text != "hello from model" {
				wantModel = "gpt-6-luna"
			}
			var payload struct {
				Model string `json:"model"`
			}
			if err := json.Unmarshal(body, &payload); err != nil {
				t.Errorf("decode response request: %v", err)
			} else if payload.Model != wantModel {
				t.Errorf("response model = %q, want %q", payload.Model, wantModel)
			}
			writeJSON(map[string]any{
				"output": []any{map[string]any{
					"type": "message",
					"content": []any{map[string]any{
						"type": "output_text",
						"text": text,
					}},
				}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/images/generations":
			s.genCount++
			var payload struct {
				Model string `json:"model"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode image request: %v", err)
			} else if payload.Model != "gpt-image-2.6-flare" {
				t.Errorf("unexpected image model: %q", payload.Model)
			}
			writeJSON(map[string]any{
				"data": []any{map[string]any{
					"b64_json": base64.StdEncoding.EncodeToString([]byte("generated-image")),
				}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/images/edits":
			s.editCount++
			if err := r.ParseMultipartForm(2 << 20); err == nil && r.MultipartForm != nil {
				if model := r.FormValue("model"); model != "gpt-image-2.6-flare" {
					t.Errorf("unexpected image edit model: %q", model)
				}
				if vals := r.MultipartForm.Value["prompt"]; len(vals) > 0 && vals[0] == "edit prompt" {
					s.sawEditPrompt = true
				}
				if files := r.MultipartForm.File["image"]; len(files) > 0 {
					if strings.Contains(strings.ToLower(files[0].Header.Get("Content-Type")), "image/png") {
						s.sawEditImagePNG = true
					}
				}
			}
			writeJSON(map[string]any{
				"data": []any{map[string]any{
					"b64_json": base64.StdEncoding.EncodeToString([]byte("edited-image")),
				}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/audio/transcriptions":
			s.transcribeCount++
			if err := r.ParseMultipartForm(2 << 20); err != nil {
				t.Errorf("parse transcription request: %v", err)
			} else {
				if model := r.FormValue("model"); model != "gpt-transcribe" {
					t.Errorf("unexpected transcription model: %q", model)
				}
				file, header, err := r.FormFile("file")
				if err != nil {
					t.Errorf("read transcription file: %v", err)
				} else {
					defer file.Close()
					data, err := io.ReadAll(file)
					if err != nil || string(data) != "ogg" || header.Filename != "voice.ogg" {
						t.Errorf("unexpected transcription file: name=%q data=%q err=%v", header.Filename, data, err)
					}
				}
			}
			writeJSON(map[string]any{"text": "voice text"})
		case r.Method == http.MethodPost && r.URL.Path == "/files":
			s.uploadCount++
			if err := r.ParseMultipartForm(2 << 20); err == nil && r.MultipartForm != nil {
				if vals := r.MultipartForm.Value["purpose"]; len(vals) > 0 && vals[0] != "" {
					s.sawUploadPurpose = true
				}
			}
			writeJSON(map[string]any{"id": "file-123"})
		case r.Method == http.MethodDelete && r.URL.Path == "/files/file-123":
			s.deleteCount++
			writeJSON(map[string]any{"id": "file-123", "deleted": true})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	c := NewWithOptions(
		"test-key",
		"gpt-6.2-sol",
		"gpt-image-2.6-flare",
		"gpt-6-luna",
		"gpt-transcribe",
		"system",
		option.WithBaseURL(server.URL+"/"),
		option.WithHTTPClient(server.Client()),
	)
	ctx := context.Background()

	text, err := c.TextResponse(ctx, c.BuildInput([]MessageInput{{Role: "user", Text: "hello"}}))
	if err != nil || text != "hello from model" {
		t.Fatalf("TextResponse failed: text=%q err=%v", text, err)
	}

	wantImage, err := c.ClassifyImageRequest(ctx, "нарисуй кота")
	if err != nil || !wantImage {
		t.Fatalf("ClassifyImageRequest failed: wantImage=%v err=%v", wantImage, err)
	}

	allowed, reply, err := c.GuardImageAction(ctx, "нарисуй кота", false)
	if err != nil || !allowed || reply != "ok" {
		t.Fatalf("GuardImageAction failed: allowed=%v reply=%q err=%v", allowed, reply, err)
	}

	gen, err := c.GenerateImage(ctx, "generate prompt")
	if err != nil || string(gen) != "generated-image" {
		t.Fatalf("GenerateImage failed: bytes=%q err=%v", string(gen), err)
	}

	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("orig-image"))
	edited, err := c.EditImage(ctx, "edit prompt", dataURL)
	if err != nil || string(edited) != "edited-image" {
		t.Fatalf("EditImage failed: bytes=%q err=%v", string(edited), err)
	}

	tr, err := c.Transcribe(ctx, []byte("ogg"), "voice.ogg", "audio/ogg")
	if err != nil || tr != "voice text" {
		t.Fatalf("Transcribe failed: text=%q err=%v", tr, err)
	}

	id, err := c.UploadFile(ctx, []byte("file"), "note.txt", "text/plain")
	if err != nil || id != "file-123" {
		t.Fatalf("UploadFile failed: id=%q err=%v", id, err)
	}
	if err := c.DeleteFile(ctx, id); err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}

	if s.responsesCount != 3 {
		t.Fatalf("expected 3 /responses calls, got %d", s.responsesCount)
	}
	if s.genCount != 1 || s.editCount != 1 || s.transcribeCount != 1 || s.uploadCount != 1 || s.deleteCount != 1 {
		t.Fatalf("unexpected endpoint counters: %+v", s)
	}
	if !s.sawEditPrompt || !s.sawEditImagePNG {
		t.Fatalf("expected edit multipart fields to be present, got %+v", s)
	}
	if !s.sawUploadPurpose {
		t.Fatalf("expected upload purpose field, got %+v", s)
	}
}

func TestGuardImageAction_ParseError(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"output": []any{map[string]any{
				"type":    "message",
				"content": []any{map[string]any{"type": "output_text", "text": "not-json"}},
			}},
		})
	}))
	defer server.Close()

	c := NewWithOptions(
		"test-key",
		"gpt-6.2-sol",
		"gpt-image-2.6-flare",
		"gpt-6-luna",
		"gpt-transcribe",
		"system",
		option.WithBaseURL(server.URL+"/"),
		option.WithHTTPClient(server.Client()),
	)

	_, _, err := c.GuardImageAction(context.Background(), "remove watermark", true)
	if err == nil {
		t.Fatal("expected parse error from GuardImageAction")
	}
}

func TestTextResponse_MigrationContract(t *testing.T) {
	for _, model := range []string{"gpt-5.2", "gpt-6.1-sol", "gpt-6.2-sol"} {
		t.Run(model, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/responses" {
					t.Errorf("unexpected endpoint: %s %s", r.Method, r.URL.Path)
				}
				var payload map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Errorf("decode request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				var gotModel string
				_ = json.Unmarshal(payload["model"], &gotModel)
				if gotModel != model {
					t.Errorf("model = %q, want %q", gotModel, model)
				}
				// Omit model-dependent sampling, reasoning and legacy cache settings.
				// In particular, Sol 6.1/6.2 cannot use reasoning.effort=none.
				for _, key := range []string{"temperature", "top_p", "top_logprobs", "reasoning", "prompt_cache_retention", "instructions", "previous_response_id"} {
					if _, ok := payload[key]; ok {
						t.Errorf("unexpected request parameter %q", key)
					}
				}
				var input []struct {
					Role    string          `json:"role"`
					Content json.RawMessage `json:"content"`
				}
				if err := json.Unmarshal(payload["input"], &input); err != nil {
					t.Errorf("decode input: %v", err)
				} else if len(input) != 4 {
					t.Errorf("input length = %d, want 4", len(input))
				} else {
					for i, role := range []string{"system", "user", "assistant", "user"} {
						if input[i].Role != role {
							t.Errorf("input[%d].role = %q, want %q", i, input[i].Role, role)
						}
					}
					if string(input[0].Content) != `"Reply in Telegram HTML only."` {
						t.Errorf("system prompt not preserved at input prefix: %s", input[0].Content)
					}
					for _, part := range []string{"input_text", "input_image", "input_file", "file-123"} {
						if !strings.Contains(string(input[3].Content), part) {
							t.Errorf("missing multimodal content %q", part)
						}
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"status":"completed","output":[
					{"type":"reasoning","summary":[]},
					{"type":"message","phase":"commentary","content":[{"type":"output_text","text":"Checking..."}]},
					{"type":"message","phase":"final_answer","content":[{"type":"output_text","text":"<b>Answer</b>"},{"type":"output_text","text":" received."}]}
				]}`))
			}))
			defer server.Close()
			c := NewWithOptions("test-key", model, "gpt-image-2.6-flare", "gpt-6-luna", "gpt-transcribe",
				"Reply in Telegram HTML only.", option.WithBaseURL(server.URL+"/"), option.WithHTTPClient(server.Client()))
			input := c.BuildInput([]MessageInput{
				{Role: "user", Text: "Previous question"},
				{Role: "assistant", Text: "Previous answer"},
				{Role: "user", Text: "Describe this", ImageDataURL: "data:image/png;base64,AAAA", FileID: "file-123"},
			})
			text, err := c.TextResponse(context.Background(), input)
			if err != nil || text != "<b>Answer</b> received." {
				t.Fatalf("TextResponse = %q, %v", text, err)
			}
		})
	}
}

func TestTextResponse_RejectsUnfinishedResponse(t *testing.T) {
	for _, status := range []string{"incomplete", "failed"} {
		t.Run(status, func(t *testing.T) {
			calls := 0
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"status":             status,
					"incomplete_details": map[string]any{"reason": "max_output_tokens"},
					"output": []any{map[string]any{
						"type": "message",
						"content": []any{map[string]any{
							"type": "output_text", "text": "<b>Truncated",
						}},
					}},
				})
			}))
			defer server.Close()
			c := NewWithOptions("test-key", "gpt-6.2-sol", "", "", "", "",
				option.WithBaseURL(server.URL+"/"), option.WithHTTPClient(server.Client()))
			text, err := c.TextResponse(context.Background(), c.BuildInput([]MessageInput{{Role: "user", Text: "Hello"}}))
			if err == nil || !strings.Contains(err.Error(), status) || text != "" {
				t.Fatalf("unfinished response accepted: text=%q err=%v", text, err)
			}
			if calls != 1 {
				t.Fatalf("unfinished response retried: %d calls", calls)
			}
		})
	}
}
