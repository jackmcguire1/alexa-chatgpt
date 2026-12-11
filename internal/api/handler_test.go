package api

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackmcguire1/alexa-chatgpt/internal/pkg/queue"
	"github.com/jackmcguire1/alexa-chatgpt/internal/pkg/utils"

	"github.com/jackmcguire1/alexa-chatgpt/internal/dom/chatmodels"
	"github.com/jackmcguire1/alexa-chatgpt/internal/pkg/alexa"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	jsonLogH = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})
	logger   = slog.New(jsonLogH)
)

func init() {
	chatmodels.RegisterAvailableClients(false)
}

func TestLaunchIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, "", "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Type: alexa.LaunchRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, "Hi, lets begin our conversation!", resp.Body.OutputSpeech.Text)
}

func TestFallbackIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.FallbackIntent,
				Slots: map[string]alexa.Slot{
					"prompt": {
						Name:        "prompt",
						Value:       "the boy fell down the",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.Contains(t, resp.Body.OutputSpeech.Text, "Try again")
}

func TestAutoCompleteIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}
	mockChatGptService.On("TextGeneration", mock.Anything, mock.Anything, mock.Anything).Return("chimney", nil)

	mockRequestsQueue := &queue.MockQueue{}
	mockRequestsQueue.On("PushMessage", mock.Anything, mock.Anything).Return(nil)

	mockResponsesQueue := &queue.MockQueue{}
	queueResponse := chatmodels.LastResponse{Response: "chimney", Model: chatmodels.CHAT_MODEL_SONNET.String(), TimeDiff: "1s"}
	jsonResp := utils.ToJSON(queueResponse)
	mockResponsesQueue.On("PullMessage", mock.Anything, mock.Anything).Return([]byte(jsonResp), nil)

	h := NewHandler(logger, mockChatGptService, mockResponsesQueue, mockRequestsQueue, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: "AutoCompleteIntent",
				Slots: map[string]alexa.Slot{
					"prompt": {
						Name:        "prompt",
						Value:       "the boy fell down the",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, "chimney, from the sonnet model, this took 1s seconds to fetch the answer", resp.Body.OutputSpeech.Text)
}

func TestImageIntent(t *testing.T) {
	smallImageUrl := "https://s3.amazon.com/image-small.jpg"
	largeImageUrl := "https://s3.amazon.com/image-large.jpg"

	mockChatGptService := &chatmodels.MockClient{}

	mockRequestsQueue := &queue.MockQueue{}
	mockRequestsQueue.On("PushMessage", mock.Anything, mock.Anything).Return(nil)

	mockResponsesQueue := &queue.MockQueue{}
	queueResponse := chatmodels.LastResponse{Response: "", Model: chatmodels.IMAGE_MODEL_FLUX.String(), TimeDiff: "1", ImagesResponse: []string{
		smallImageUrl,
		largeImageUrl,
	}}
	jsonResp := utils.ToJSON(queueResponse)
	mockResponsesQueue.On("PullMessage", mock.Anything, mock.Anything).Return([]byte(jsonResp), nil)

	h := NewHandler(logger, mockChatGptService, mockResponsesQueue, mockRequestsQueue, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: "ImageIntent",
				Slots: map[string]alexa.Slot{
					"prompt": {
						Name:        "prompt",
						Value:       "monkey riding a rocket",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, "your generated image took 1 seconds to fetch", resp.Body.OutputSpeech.Text)
	assert.EqualValues(t, smallImageUrl, resp.Body.Card.Image.SmallImageURL)
	assert.EqualValues(t, largeImageUrl, resp.Body.Card.Image.LargeImageURL)
}

func TestImageIntentFailedToGenerateImagesResponse(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}

	mockRequestsQueue := &queue.MockQueue{}
	mockRequestsQueue.On("PushMessage", mock.Anything, mock.Anything).Return(nil)

	mockResponsesQueue := &queue.MockQueue{}
	queueResponse := chatmodels.LastResponse{Error: "image API failed", Model: chatmodels.IMAGE_MODEL_FLUX.String(), TimeDiff: "1", ImagesResponse: []string{}}
	jsonResp := utils.ToJSON(queueResponse)
	mockResponsesQueue.On("PullMessage", mock.Anything, mock.Anything).Return([]byte(jsonResp), nil)

	h := NewHandler(logger, mockChatGptService, mockResponsesQueue, mockRequestsQueue, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: "ImageIntent",
				Slots: map[string]alexa.Slot{
					"prompt": {
						Name:        "prompt",
						Value:       "monkey riding a rocket",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, "I encountered an error processing your prompt, image API failed", resp.Body.OutputSpeech.Text)
}

func TestRandomIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}

	mockChatGptService.On("TextGeneration", mock.Anything, mock.Anything, mock.Anything).Return("santa fell down the chimney", nil)

	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.RandomFactIntent,
				Slots: map[string]alexa.Slot{
					"prompt": {
						Name:        "prompt",
						Value:       "tell me a random fact",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
			Type: alexa.RandomFactIntent,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, "santa fell down the chimney", resp.Body.OutputSpeech.Text)
}

func TestLastResponseIntent(t *testing.T) {

	mockResponsesQueue := &queue.MockQueue{}
	queueResponse := chatmodels.LastResponse{
		Model:    chatmodels.CHAT_MODEL_SONNET.String(),
		Response: "chimney",
		TimeDiff: time.Since(time.Now().Add(-time.Second)).String(),
	}

	jsonResp := utils.ToJSON(queueResponse)
	mockResponsesQueue.On("PullMessage", mock.Anything, mock.Anything).Return([]byte(jsonResp), nil)

	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, mockResponsesQueue, nil, 0, "", "", nil, nil, nil)
	h.lastResponse = &queueResponse

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.LastResponseIntent,
				Slots: map[string]alexa.Slot{
					"prompt": {
						Name:        "prompt",
						Value:       "hello",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
			Type: alexa.LastResponseIntent,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.Contains(t, resp.Body.OutputSpeech.Text, "chimney")
}

func TestStopIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.StopIntent,
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, resp.Body.OutputSpeech.Text, "Good bye")
	assert.True(t, resp.Body.ShouldEndSession)
}

func TestCancelIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.CancelIntent,
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, resp.Body.OutputSpeech.Text, "okay, i'm listening")
	assert.False(t, resp.Body.ShouldEndSession)
}

func TestHelpIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.HelpIntent,
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(
		t,
		resp.Body.OutputSpeech.Text,
		"simply repeat, question followed by a desired sentence, to change model simply say 'use' followed by 'gpt' or 'gemini'",
	)
	assert.False(t, resp.Body.ShouldEndSession)
}

func TestModelIntentSonnet(t *testing.T) {
	chatmodels.RegisterAvailableClients(false)

	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.ModelIntent,
				Slots: map[string]alexa.Slot{
					"chatModel": {
						Name:        "chatModel",
						Value:       "sonnet",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(
		t,
		resp.Body.OutputSpeech.Text,
		"ok",
	)
	assert.False(t, resp.Body.ShouldEndSession)
}

func TestModelIntentFable(t *testing.T) {
	chatmodels.RegisterAvailableClients(false)

	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_FABLE, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.ModelIntent,
				Slots: map[string]alexa.Slot{
					"chatModel": {
						Name:        "chatModel",
						Value:       "fable",
						Resolutions: alexa.Resolutions{},
					},
				},
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(
		t,
		resp.Body.OutputSpeech.Text,
		"ok",
	)
	assert.False(t, resp.Body.ShouldEndSession)
}

func TestUnsupportedIntent(t *testing.T) {
	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: "AMAZON.random",
			},
			Type: "AMAZON.random",
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, resp.Body.OutputSpeech.Text, "unsupported intent!")
	assert.False(t, resp.Body.ShouldEndSession)
}

func TestPurgeIntent(t *testing.T) {

	mockQueue := &queue.MockQueue{}
	mockQueue.On("Purge", mock.Anything).Return(nil)

	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, mockQueue, nil, 0, chatmodels.CHAT_MODEL_FABLE, "", nil, nil, nil)

	req := alexa.Request{
		Version: "",
		Session: alexa.Session{},
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.PurgeIntent,
			},
			Type: alexa.IntentRequestType,
		},
		Context: alexa.Context{},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(
		t,
		resp.Body.OutputSpeech.Text,
		"successfully purged queue",
	)
	assert.False(t, resp.Body.ShouldEndSession)
}

func TestModelIntentErgo(t *testing.T) {
	chatmodels.RegisterAvailableClients(false)

	mockChatGptService := &chatmodels.MockClient{}
	h := NewHandler(logger, mockChatGptService, nil, nil, 0, chatmodels.CHAT_MODEL_SONNET, "", nil, nil, nil)

	req := alexa.Request{
		Body: alexa.ReqBody{
			Intent: alexa.Intent{
				Name: alexa.ModelIntent,
				Slots: map[string]alexa.Slot{
					"chatModel": {Name: "chatModel", Value: "ergo"},
				},
			},
			Type: alexa.IntentRequestType,
		},
	}

	resp, err := h.Invoke(context.Background(), req)
	assert.NoError(t, err)
	assert.EqualValues(t, "ok", resp.Body.OutputSpeech.Text)
	assert.EqualValues(t, chatmodels.CHAT_MODEL_ERGO, h.Model)
}
