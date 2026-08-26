package exchange

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"

	"cvs/pkg/logger"

	"go.uber.org/zap"
)

// RateLimitConfig holds the tunable parameters of the conservative
// fixed backoff strategy used when an exchange reports rate limit violations.
//
// A zero-value field means "not set". Partial configs are turned into
// complete ones via mergedWithDefaults at the configuration boundary
// (ExchangeFactory). The rateLimiter constructor itself performs no
// defaulting and expects a complete config.
type RateLimitConfig struct {
	// StepIncrease is the fixed amount added to the current interval
	// after receiving 429 from the exchange.
	StepIncrease time.Duration

	// MaxInterval is the hard cap for the interval between requests.
	MaxInterval time.Duration

	// RetryAfterThreshold is an extra safety delay added on top of the
	// Retry-After header value before the next request is sent.
	RetryAfterThreshold time.Duration

	// MaxBanWait caps how long a single wait for Retry-After can take,
	// regardless of what the exchange reports. Binance IP bans (418) can
	// last from minutes to days; without a cap the worker would sleep for
	// that entire duration (interruptible only by shutdown).
	MaxBanWait time.Duration

	// RecoveryStep is the fixed amount subtracted from the current interval
	// after each successful request while the interval is above the base value.
	RecoveryStep time.Duration

	// UsedWeightHeader is the response header that reports the used request
	// weight for the current interval (e.g. "X-MBX-USED-WEIGHT-1M" for Binance).
	// When empty, proactive weight monitoring is disabled.
	UsedWeightHeader string

	// WeightLimit is the total request weight allowed per interval for the IP.
	// Used together with UsedWeightHeader to slow down proactively.
	WeightLimit int

	// ProactiveThresholdPct is the used-weight percentage (0-100) at which
	// proactive slowdown kicks in.
	ProactiveThresholdPct int
}

// defaultRateLimitConfig returns the conservative strategy defaults.
func defaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		StepIncrease:          500 * time.Millisecond,
		MaxInterval:           3 * time.Second,
		RetryAfterThreshold:   500 * time.Millisecond,
		MaxBanWait:            5 * time.Minute,
		RecoveryStep:          250 * time.Millisecond,
		ProactiveThresholdPct: 80,
	}
}

// mergedWithDefaults returns the strategy defaults with the non-zero fields
// of override applied on top. UsedWeightHeader and WeightLimit are always
// taken from override: they are per-exchange data, and an empty header means
// "proactive monitoring disabled".
//
// This is the single place where a partial configuration (the one produced
// by exchange providers) is turned into a complete one.
func (override RateLimitConfig) mergedWithDefaults() RateLimitConfig {
	cfg := defaultRateLimitConfig()

	if override.StepIncrease > 0 {
		cfg.StepIncrease = override.StepIncrease
	}
	if override.MaxInterval > 0 {
		cfg.MaxInterval = override.MaxInterval
	}
	if override.RetryAfterThreshold > 0 {
		cfg.RetryAfterThreshold = override.RetryAfterThreshold
	}
	if override.MaxBanWait > 0 {
		cfg.MaxBanWait = override.MaxBanWait
	}
	if override.RecoveryStep > 0 {
		cfg.RecoveryStep = override.RecoveryStep
	}
	if override.ProactiveThresholdPct > 0 {
		cfg.ProactiveThresholdPct = override.ProactiveThresholdPct
	}

	cfg.UsedWeightHeader = override.UsedWeightHeader
	cfg.WeightLimit = override.WeightLimit
	return cfg
}

// rateLimiter is a thread-safe regulator of the delay between exchange requests.
//
// Strategy (conservative fixed backoff):
//   - on 429: wait for min(Retry-After, MaxBanWait) + RetryAfterThreshold
//     (interruptible by ctx) and increase the current interval by StepIncrease
//     (capped by MaxInterval);
//   - on 418 (IP already banned): the interval is pinned to MaxInterval immediately,
//     since gradual increase is meaningless once the ban is already in effect;
//   - on success: if the used weight exceeds ProactiveThresholdPct of WeightLimit,
//     slow down proactively by StepIncrease/2; otherwise gradually recover the
//     base interval by RecoveryStep.
type rateLimiter struct {
	mu sync.Mutex

	cfg             RateLimitConfig
	baseInterval    time.Duration
	currentInterval time.Duration

	exchangeName string
	logger       *logger.Logger
}

// newRateLimiter creates a rateLimiter with a complete configuration
// (see RateLimitConfig.mergedWithDefaults). The constructor performs no
// defaulting: it only clamps the base interval into the valid range.
func newRateLimiter(exchangeName string, baseInterval time.Duration, cfg RateLimitConfig, log *logger.Logger) *rateLimiter {
	if baseInterval <= 0 || baseInterval > cfg.MaxInterval {
		baseInterval = cfg.MaxInterval
	}

	return &rateLimiter{
		cfg:             cfg,
		baseInterval:    baseInterval,
		currentInterval: baseInterval,
		exchangeName:    exchangeName,
		logger:          log,
	}
}

// Interval returns the current delay that should be used between requests.
func (rl *rateLimiter) Interval() time.Duration {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.currentInterval
}

// Stats returns the base and current interval, for logging/metrics.
func (rl *rateLimiter) Stats() (base, current time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.baseInterval, rl.currentInterval
}

// Observe inspects the HTTP response and adjusts the current interval.
//
// The caller is expected to have already drained and closed resp.Body
// before calling Observe, since Observe only inspects the status code
// and headers, and (for 429/418) may block for a while — holding the
// connection open for that entire duration would waste it.
//
// On 429/418 it blocks (interruptibly, via ctx) for the capped Retry-After
// + threshold before returning. Returns false if ctx was cancelled while
// waiting out a ban, so the caller can stop early instead of proceeding
// as if the wait completed normally.
func (rl *rateLimiter) Observe(ctx context.Context, resp *http.Response) bool {
	if resp == nil {
		return true
	}
	if isRateLimited(resp.StatusCode) {
		return rl.handleBan(ctx, resp)
	}
	rl.handleSuccess(resp)
	return true
}

// handleBan implements the reactive part of the strategy.
// Returns false if ctx was cancelled before the wait completed.
func (rl *rateLimiter) handleBan(ctx context.Context, resp *http.Response) bool {
	retryAfter := parseRetryAfter(resp)

	rl.mu.Lock()
	wait := retryAfter + rl.cfg.RetryAfterThreshold
	if wait > rl.cfg.MaxBanWait {
		wait = rl.cfg.MaxBanWait
	}

	if resp.StatusCode == http.StatusTeapot {
		// IP already banned (Binance 418): the ban is already in effect,
		// gradual increase is meaningless — pin to the ceiling immediately.
		rl.currentInterval = rl.cfg.MaxInterval
	} else {
		rl.currentInterval += rl.cfg.StepIncrease
		if rl.currentInterval > rl.cfg.MaxInterval {
			rl.currentInterval = rl.cfg.MaxInterval
		}
	}
	newInterval := rl.currentInterval
	rl.mu.Unlock()

	rl.logger.Error(
		"Exchange rate limit exceeded, backing off",
		zap.String("exchange", rl.exchangeName),
		zap.Int("status", resp.StatusCode),
		zap.Duration("retry_after", retryAfter),
		zap.Duration("wait", wait),
		zap.Duration("new_interval", newInterval),
	)

	select {
	case <-ctx.Done():
		return false
	case <-time.After(wait):
		return true
	}
}

// handleSuccess implements the proactive part of the strategy.
func (rl *rateLimiter) handleSuccess(resp *http.Response) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Proactive slowdown when the exchange reports used weight close to the cap.
	if rl.cfg.UsedWeightHeader != "" && rl.cfg.WeightLimit > 0 {
		if used, ok := parseUsedWeight(resp, rl.cfg.UsedWeightHeader); ok {
			if used*100/rl.cfg.WeightLimit >= rl.cfg.ProactiveThresholdPct {
				rl.currentInterval += rl.cfg.StepIncrease / 2
				if rl.currentInterval > rl.cfg.MaxInterval {
					rl.currentInterval = rl.cfg.MaxInterval
				}
				return
			}
		}
	}

	// Gradual recovery towards the base interval.
	if rl.currentInterval > rl.baseInterval {
		rl.currentInterval -= rl.cfg.RecoveryStep
		if rl.currentInterval < rl.baseInterval {
			rl.currentInterval = rl.baseInterval
		}
	}
}

// isRateLimited reports whether the status code means a rate limit violation.
// 429 - rate limit exceeded, 418 - IP auto-banned (Binance).
func isRateLimited(statusCode int) bool {
	return statusCode == http.StatusTooManyRequests || statusCode == http.StatusTeapot
}

// parseRetryAfter extracts the delay requested by the server from the
// Retry-After header (seconds or HTTP-date). Returns 0 when absent/invalid.
func parseRetryAfter(resp *http.Response) time.Duration {
	raw := resp.Header.Get("Retry-After")
	if raw == "" {
		return 0
	}

	if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}

	if deadline, err := http.ParseTime(raw); err == nil {
		if d := time.Until(deadline); d > 0 {
			return d
		}
	}

	return 0
}

// parseUsedWeight reads the current used weight from the given header.
func parseUsedWeight(resp *http.Response, header string) (int, bool) {
	raw := resp.Header.Get(header)
	if raw == "" {
		return 0, false
	}
	used, err := strconv.Atoi(raw)
	if err != nil || used < 0 {
		return 0, false
	}
	return used, true
}
