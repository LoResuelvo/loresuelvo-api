package chatbot

import (
	"context"
	"errors"
	"net/http"
	"time"

	"google.golang.org/genai"
)

type geminiRetryPolicy struct {
	attempts       int
	attemptTimeout time.Duration
	backoff        time.Duration
}

var defaultGeminiRetryPolicy = geminiRetryPolicy{
	attempts:       3,
	attemptTimeout: 25 * time.Second,
	backoff:        time.Second,
}

type geminiGeneration func(ctx context.Context) (*genai.GenerateContentResponse, error)

func (policy geminiRetryPolicy) run(ctx context.Context, generate geminiGeneration) (*genai.GenerateContentResponse, error) {
	var lastErr error
	for attempt := 1; attempt <= max(policy.attempts, 1); attempt++ {
		if attempt > 1 {
			if err := waitBeforeRetry(ctx, policy.backoff*time.Duration(attempt-1)); err != nil {
				return nil, lastErr
			}
		}
		result, err := policy.attempt(ctx, generate)
		if err == nil || !isTransientGeminiError(ctx, err) {
			return result, err
		}
		lastErr = err
	}
	return nil, lastErr
}

func (policy geminiRetryPolicy) attempt(ctx context.Context, generate geminiGeneration) (*genai.GenerateContentResponse, error) {
	if policy.attemptTimeout <= 0 {
		return generate(ctx)
	}
	attemptCtx, cancel := context.WithTimeout(ctx, policy.attemptTimeout)
	defer cancel()
	return generate(attemptCtx)
}

func isTransientGeminiError(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var apiErr genai.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.Code {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func waitBeforeRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
