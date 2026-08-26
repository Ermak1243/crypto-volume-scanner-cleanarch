package exchange

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"cvs/pkg/logger"

	"github.com/stretchr/testify/assert"
)

func testLogger() *logger.Logger {
	return logger.New(logger.Config{Level: "error"})
}

func TestNewRateLimiter_Defaults(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{}.mergedWithDefaults(), log)

	base, current := rl.Stats()
	assert.Equal(t, time.Second, base)
	assert.Equal(t, time.Second, current)
	assert.Equal(t, time.Second, rl.Interval())
}

func TestNewRateLimiter_BaseIntervalCappedByMax(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", 10*time.Second, RateLimitConfig{
		MaxInterval: 3 * time.Second,
	}.mergedWithDefaults(), log)

	base, _ := rl.Stats()
	assert.Equal(t, 3*time.Second, base)
	assert.Equal(t, 3*time.Second, rl.Interval())
}

func TestNewRateLimiter_BaseIntervalZeroUsesMax(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", 0, RateLimitConfig{
		MaxInterval: 5 * time.Second,
	}.mergedWithDefaults(), log)

	base, _ := rl.Stats()
	assert.Equal(t, 5*time.Second, base)
	assert.Equal(t, 5*time.Second, rl.Interval())
}

func TestHandleBan_429_IncrementsGradually(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:        500 * time.Millisecond,
		MaxInterval:         3 * time.Second,
		RetryAfterThreshold: 100 * time.Millisecond,
		MaxBanWait:          1 * time.Second,
	}, log)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"1"}},
	}

	ctx := context.Background()
	ok := rl.handleBan(ctx, resp)
	assert.True(t, ok)
	assert.Equal(t, 1500*time.Millisecond, rl.Interval())

	ok = rl.handleBan(ctx, resp)
	assert.True(t, ok)
	assert.Equal(t, 2000*time.Millisecond, rl.Interval())

	ok = rl.handleBan(ctx, resp)
	assert.True(t, ok)
	assert.Equal(t, 2500*time.Millisecond, rl.Interval())

	ok = rl.handleBan(ctx, resp)
	assert.True(t, ok)
	assert.Equal(t, 3*time.Second, rl.Interval())

	ok = rl.handleBan(ctx, resp)
	assert.True(t, ok)
	assert.Equal(t, 3*time.Second, rl.Interval())
}

func TestHandleBan_418_PinsToMaxIntervalImmediately(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:        500 * time.Millisecond,
		MaxInterval:         3 * time.Second,
		RetryAfterThreshold: 100 * time.Millisecond,
		MaxBanWait:          1 * time.Second,
	}, log)

	resp := &http.Response{
		StatusCode: http.StatusTeapot,
		Header:     http.Header{"Retry-After": []string{"1"}},
	}

	ctx := context.Background()
	ok := rl.handleBan(ctx, resp)
	assert.True(t, ok)
	assert.Equal(t, 3*time.Second, rl.Interval())
}

func TestHandleBan_CtxCancelled_ReturnsFalse(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:        500 * time.Millisecond,
		MaxInterval:         3 * time.Second,
		RetryAfterThreshold: 100 * time.Millisecond,
		MaxBanWait:          10 * time.Second,
	}, log)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"5"}},
	}

	ok := rl.handleBan(ctx, resp)
	assert.False(t, ok)

	// Interval is still increased even though wait was cancelled
	assert.Equal(t, 1500*time.Millisecond, rl.Interval())
}

func TestHandleBan_RetryAfter_CappedByMaxBanWait(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:        500 * time.Millisecond,
		MaxInterval:         3 * time.Second,
		RetryAfterThreshold: 100 * time.Millisecond,
		MaxBanWait:          200 * time.Millisecond,
	}, log)

	ctx := context.Background()
	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"3600"}},
	}

	start := time.Now()
	ok := rl.handleBan(ctx, resp)
	elapsed := time.Since(start)

	assert.True(t, ok)
	assert.Less(t, elapsed, 1*time.Second)
	assert.Equal(t, 1500*time.Millisecond, rl.Interval())
}

func TestParseRetryAfter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		header   string
		expected time.Duration
	}{
		{"empty header", "", 0},
		{"seconds", "30", 30 * time.Second},
		{"zero seconds", "0", 0},
		{"negative seconds", "-5", 0},
		{"garbage", "not-a-number", 0},
		{"http-date", time.Now().Add(10 * time.Second).UTC().Format(http.TimeFormat), 0}, // will be ~10s but we can't assert exact
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			resp := &http.Response{
				Header: http.Header{"Retry-After": []string{tt.header}},
			}
			result := parseRetryAfter(resp)
			if tt.name == "http-date" {
				assert.True(t, result > 0, "expected positive duration for http-date")
			} else {
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestHandleSuccess_RecoversTowardsBase(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:     500 * time.Millisecond,
		MaxInterval:      3 * time.Second,
		RecoveryStep:     250 * time.Millisecond,
		UsedWeightHeader: "",
		WeightLimit:      0,
	}, log)

	// Manually set current interval above base
	rl.mu.Lock()
	rl.currentInterval = 2 * time.Second
	rl.mu.Unlock()

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
	}

	for i := 0; i < 5; i++ {
		rl.handleSuccess(resp)
	}

	current := rl.Interval()
	assert.Equal(t, time.Second, current)
}

func TestHandleSuccess_DoesNotGoBelowBase(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:     500 * time.Millisecond,
		MaxInterval:      3 * time.Second,
		RecoveryStep:     250 * time.Millisecond,
		UsedWeightHeader: "",
		WeightLimit:      0,
	}, log)

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
	}

	for i := 0; i < 100; i++ {
		rl.handleSuccess(resp)
	}

	current := rl.Interval()
	assert.Equal(t, time.Second, current)
}

func TestHandleSuccess_ProactiveSlowdown_AtThreshold(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:          500 * time.Millisecond,
		MaxInterval:           3 * time.Second,
		RecoveryStep:          250 * time.Millisecond,
		UsedWeightHeader:      "X-MBX-USED-WEIGHT-1M",
		WeightLimit:           100,
		ProactiveThresholdPct: 80,
	}, log)

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
	}
	resp.Header.Set("X-MBX-USED-WEIGHT-1M", "85")

	rl.handleSuccess(resp)

	current := rl.Interval()
	assert.Equal(t, 1250*time.Millisecond, current)
}

func TestHandleSuccess_ProactiveSlowdown_BelowThreshold(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:          500 * time.Millisecond,
		MaxInterval:           3 * time.Second,
		RecoveryStep:          250 * time.Millisecond,
		UsedWeightHeader:      "X-MBX-USED-WEIGHT-1M",
		WeightLimit:           100,
		ProactiveThresholdPct: 80,
	}, log)

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
	}
	resp.Header.Set("X-MBX-USED-WEIGHT-1M", "50")

	rl.handleSuccess(resp)

	current := rl.Interval()
	assert.Equal(t, time.Second, current)
}

func TestObserve_NilResponse(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{}.mergedWithDefaults(), log)

	ok := rl.Observe(context.Background(), nil)
	assert.True(t, ok)
	assert.Equal(t, time.Second, rl.Interval())
}

func TestObserve_Success_Recovery(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease: 500 * time.Millisecond,
		MaxInterval:  3 * time.Second,
		RecoveryStep: 250 * time.Millisecond,
	}.mergedWithDefaults(), log)

	rl.mu.Lock()
	rl.currentInterval = 2 * time.Second
	rl.mu.Unlock()

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
	}

	ok := rl.Observe(context.Background(), resp)
	assert.True(t, ok)
	assert.Equal(t, 1750*time.Millisecond, rl.Interval())
}

func TestIsRateLimited(t *testing.T) {
	t.Parallel()

	assert.True(t, isRateLimited(http.StatusTooManyRequests))
	assert.True(t, isRateLimited(http.StatusTeapot))
	assert.False(t, isRateLimited(http.StatusOK))
	assert.False(t, isRateLimited(http.StatusBadRequest))
	assert.False(t, isRateLimited(http.StatusInternalServerError))
}

func TestParseUsedWeight(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		header   string
		value    string
		wantUsed int
		wantOk   bool
	}{
		{"valid", "X-MBX-USED-WEIGHT-1M", "500", 500, true},
		{"zero", "X-MBX-USED-WEIGHT-1M", "0", 0, true},
		{"empty header value", "X-MBX-USED-WEIGHT-1M", "", 0, false},
		{"missing header", "X-NONEXISTENT", "500", 0, false},
		{"garbage", "X-MBX-USED-WEIGHT-1M", "abc", 0, false},
		{"negative", "X-MBX-USED-WEIGHT-1M", "-1", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			resp := &http.Response{
				Header: http.Header{},
			}
			if tt.value != "" {
				resp.Header.Set(tt.header, tt.value)
			}
			used, ok := parseUsedWeight(resp, "X-MBX-USED-WEIGHT-1M")
			if tt.wantOk {
				assert.True(t, ok)
				assert.Equal(t, tt.wantUsed, used)
			} else {
				assert.False(t, ok)
			}
		})
	}
}

func TestRateLimitConfig_MergedWithDefaults(t *testing.T) {
	t.Parallel()

	t.Run("zero override returns pure defaults", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, defaultRateLimitConfig(), RateLimitConfig{}.mergedWithDefaults())
	})

	t.Run("partial override changes only set fields", func(t *testing.T) {
		t.Parallel()
		got := RateLimitConfig{
			MaxInterval:      5 * time.Second,
			UsedWeightHeader: "X-MBX-USED-WEIGHT-1M",
			WeightLimit:      6000,
		}.mergedWithDefaults()

		def := defaultRateLimitConfig()
		assert.Equal(t, 5*time.Second, got.MaxInterval)
		assert.Equal(t, def.StepIncrease, got.StepIncrease)
		assert.Equal(t, def.MaxBanWait, got.MaxBanWait)
		assert.Equal(t, def.RecoveryStep, got.RecoveryStep)
		assert.Equal(t, 6000, got.WeightLimit)
		assert.Equal(t, "X-MBX-USED-WEIGHT-1M", got.UsedWeightHeader)
	})

	t.Run("per-exchange fields always taken from override", func(t *testing.T) {
		t.Parallel()
		got := RateLimitConfig{}.mergedWithDefaults()
		assert.Empty(t, got.UsedWeightHeader)
		assert.Zero(t, got.WeightLimit)
	})
}

func TestObserve_ConcurrentAccess_NoRace(t *testing.T) {
	t.Parallel()

	log := testLogger()
	rl := newRateLimiter("test", time.Second, RateLimitConfig{
		StepIncrease:        500 * time.Millisecond,
		MaxInterval:         3 * time.Second,
		RecoveryStep:        250 * time.Millisecond,
		RetryAfterThreshold: 100 * time.Millisecond,
		MaxBanWait:          200 * time.Millisecond,
	}, log)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			statusCode := http.StatusOK
			if i%3 == 0 {
				statusCode = http.StatusTooManyRequests
			}
			if i%5 == 0 {
				statusCode = http.StatusTeapot
			}

			resp := &http.Response{
				StatusCode: statusCode,
				Header:     http.Header{},
			}
			resp.Header.Set("Retry-After", "1")
			resp.Header.Set("X-MBX-USED-WEIGHT-1M", strconv.Itoa(50+i*5))

			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()

			rl.Observe(ctx, resp)
			_ = rl.Interval()
			_, _ = rl.Stats()
		}(i)
	}
	wg.Wait()
}
