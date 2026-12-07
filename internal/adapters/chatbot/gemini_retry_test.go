package chatbot

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
)

var instantRetryPolicy = geminiRetryPolicy{attempts: 3, attemptTimeout: time.Second}

func countingGeneration(errs ...error) (geminiGeneration, *int) {
	calls := 0
	return func(context.Context) (*genai.GenerateContentResponse, error) {
		calls++
		if calls <= len(errs) {
			return nil, errs[calls-1]
		}
		return &genai.GenerateContentResponse{}, nil
	}, &calls
}

func TestGeminiRetryRecoversFromTransientProviderErrors(t *testing.T) {
	for _, code := range []int{http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusServiceUnavailable, http.StatusGatewayTimeout} {
		generate, calls := countingGeneration(genai.APIError{Code: code})
		result, err := instantRetryPolicy.run(context.Background(), generate)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, *calls)
	}
}

func TestGeminiRetryDoesNotRepeatPermanentErrors(t *testing.T) {
	for _, failure := range []error{genai.APIError{Code: http.StatusBadRequest}, errors.New("invalid request")} {
		generate, calls := countingGeneration(failure)
		_, err := instantRetryPolicy.run(context.Background(), generate)
		require.Equal(t, failure, err)
		require.Equal(t, 1, *calls)
	}
}

func TestGeminiRetryStopsAfterLastAttempt(t *testing.T) {
	overloaded := genai.APIError{Code: http.StatusServiceUnavailable}
	generate, calls := countingGeneration(overloaded, overloaded, overloaded)
	_, err := instantRetryPolicy.run(context.Background(), generate)
	require.Equal(t, overloaded, err)
	require.Equal(t, 3, *calls)
}

func TestGeminiRetryRepeatsAttemptsThatExceedTheirTimeout(t *testing.T) {
	calls := 0
	policy := geminiRetryPolicy{attempts: 2, attemptTimeout: 10 * time.Millisecond}
	result, err := policy.run(context.Background(), func(ctx context.Context) (*genai.GenerateContentResponse, error) {
		calls++
		if calls == 1 {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return &genai.GenerateContentResponse{}, nil
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 2, calls)
}

func TestGeminiRetryGivesUpWhenCallerIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	_, err := instantRetryPolicy.run(ctx, func(context.Context) (*genai.GenerateContentResponse, error) {
		calls++
		cancel()
		return nil, genai.APIError{Code: http.StatusServiceUnavailable}
	})
	require.Error(t, err)
	require.Equal(t, 1, calls)
}

func TestGeminiChatbotRetriesOverloadedModel(t *testing.T) {
	transport := &generationTransportMock{}
	transport.On("RoundTrip", mock.Anything).Return(&http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":503,"message":"overloaded","status":"UNAVAILABLE"}}`))}, nil).Once()
	transport.On("RoundTrip", mock.Anything).Return(&http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"candidates":[{"content":{"parts":[{"text":"{\"summary\":\"resumen\"}"}],"role":"model"}}]}`))}, nil).Once()
	bot, err := NewGeminiChatbotWithOptions("model", "key", GeminiOptions{HTTPClient: &http.Client{Transport: transport}})
	require.NoError(t, err)
	bot.retry = instantRetryPolicy

	summary, err := bot.SummarizeHomeProblemConversation(context.Background(), "prior summary", nil)

	require.NoError(t, err)
	require.Equal(t, "resumen", summary)
	transport.AssertExpectations(t)
}
