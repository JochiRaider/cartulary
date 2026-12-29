package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

func TestLoginCapacityAdmissionDoesNotDiscloseAccountExistence_Unit(t *testing.T) {
	first, err := authn.BeginPasswordWorkflow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := authn.BeginPasswordWorkflow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var lookups atomic.Int32
	store := &authStoreStub{getUserByNormalizedEmailFunc: func(context.Context, string) (authn.UserRecord, error) {
		lookups.Add(1)
		return authn.UserRecord{}, authn.ErrNotFound
	}}
	service := &service{loginStore: store}
	type result struct {
		response *httptest.ResponseRecorder
		elapsed  time.Duration
	}
	results := make(chan result, 64)
	start := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	received := 0
	defer func() {
		cancel()
		first.Close()
		second.Close()
		deadline := time.After(5 * time.Second)
		for received < 64 {
			select {
			case <-results:
				received++
			case <-deadline:
				t.Error("capacity request workers did not settle after cancellation")
				return
			}
		}
	}()
	handler := authHandler(t, service)
	for i := range 64 {
		go func() {
			<-start
			username := "existing@example.test"
			if i%2 == 0 {
				username = "unknown@example.test"
			}
			request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"`+username+`","password":"Incorrect password 1!"}`))
			request.Header.Set("Content-Type", "application/json")
			request = request.WithContext(ctx)
			response := httptest.NewRecorder()
			at := time.Now()
			handler.ServeHTTP(response, request)
			results <- result{response: response, elapsed: time.Since(at)}
		}()
	}
	close(start)
	for range 64 - 8 {
		select {
		case outcome := <-results:
			received++
			if outcome.response.Code != http.StatusServiceUnavailable || outcome.response.Header().Get("Retry-After") != "1" {
				t.Fatalf("overload response %d %s", outcome.response.Code, outcome.response.Body.String())
			}
			if outcome.elapsed > 250*time.Millisecond {
				t.Fatalf("excess request queued for %s", outcome.elapsed)
			}
			var envelope struct {
				Error struct {
					Code      string         `json:"code"`
					Status    int            `json:"status"`
					Retryable bool           `json:"retryable"`
					Details   map[string]any `json:"details"`
				} `json:"error"`
			}
			if err := json.Unmarshal(outcome.response.Body.Bytes(), &envelope); err != nil || envelope.Error.Code != "authentication_capacity_exhausted" || envelope.Error.Details == nil || len(envelope.Error.Details) != 0 || envelope.Error.Status != 503 || !envelope.Error.Retryable {
				t.Fatalf("unsafe overload envelope %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("overflow did not reject promptly")
		}
	}
	if lookups.Load() != 0 {
		t.Fatal("account lookup preceded admission")
	}
	first.Close()
	second.Close()
	for range 8 {
		select {
		case outcome := <-results:
			received++
			if outcome.response.Code != http.StatusUnauthorized {
				t.Fatalf("admitted request %d", outcome.response.Code)
			}
		case <-time.After(time.Second):
			t.Fatal("admitted request did not recover")
		}
	}
	if lookups.Load() != 8 {
		t.Fatal("unexpected admitted lookup count")
	}
}
