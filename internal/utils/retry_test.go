package utils

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

func stubSleep(t *testing.T) *[]time.Duration {
	t.Helper()
	var waits []time.Duration
	orig := sleep
	sleep = func(d time.Duration) { waits = append(waits, d) }
	t.Cleanup(func() { sleep = orig })
	return &waits
}

func resp(code int, retryAfter string) *http.Response {
	r := &http.Response{StatusCode: code, Header: http.Header{}}
	if retryAfter != "" {
		r.Header.Set("Retry-After", retryAfter)
	}
	return r
}

func TestIsRetryableResponse(t *testing.T) {
	cases := map[int]bool{429: true, 502: true, 500: false, 503: false, 404: false, 200: false}
	for code, want := range cases {
		if got := IsRetryableResponse(resp(code, "")); got != want {
			t.Errorf("status %d: got %v, want %v", code, got, want)
		}
	}
	if IsRetryableResponse(nil) {
		t.Error("nil response must not be retryable")
	}
}

func TestRetryDelayGrowsAndCaps(t *testing.T) {
	want := []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second, 80 * time.Second, 2 * time.Minute, 2 * time.Minute}
	for i, w := range want {
		if got := retryDelay(resp(502, ""), i); got != w {
			t.Errorf("attempt %d: got %v, want %v", i, got, w)
		}
	}
	if got := retryDelay(resp(502, ""), 1000); got != retryMaxDelay {
		t.Errorf("large attempt: got %v, want %v", got, retryMaxDelay)
	}
}

func TestRetryDelayHonorsLongerRetryAfter(t *testing.T) {
	if got := retryDelay(resp(429, "30"), 0); got != 31*time.Second {
		t.Errorf("got %v, want 31s", got)
	}
	if got := retryDelay(resp(429, "1"), 2); got != 20*time.Second {
		t.Errorf("shorter Retry-After must not shorten backoff: got %v", got)
	}
	if got := retryDelay(resp(429, "abc"), 0); got != retryBaseDelay {
		t.Errorf("invalid Retry-After: got %v", got)
	}
}

func TestRetryOn429RetriesPastOldLimit(t *testing.T) {
	waits := stubSleep(t)
	calls := 0
	result, r, err := RetryOn429(func() (string, *http.Response, error) {
		calls++
		if calls <= 10 {
			code := 429
			if calls%2 == 0 {
				code = 502
			}
			return "", resp(code, ""), errors.New("transient")
		}
		return "ok", resp(200, ""), nil
	})
	if err != nil || result != "ok" || r.StatusCode != 200 {
		t.Fatalf("got %q %v %v", result, r.StatusCode, err)
	}
	if calls != 11 || len(*waits) != 10 {
		t.Fatalf("calls=%d waits=%d", calls, len(*waits))
	}
	for i := 1; i < len(*waits); i++ {
		if (*waits)[i] < (*waits)[i-1] {
			t.Fatalf("wait decreased at %d: %v", i, *waits)
		}
	}
}

func TestRetryOn429StopsOnNonRetryable(t *testing.T) {
	stubSleep(t)
	calls := 0
	_, r, err := RetryOn429(func() (int, *http.Response, error) {
		calls++
		if calls == 1 {
			return 0, resp(502, ""), errors.New("bad gateway")
		}
		return 0, resp(400, ""), errors.New("bad request")
	})
	if calls != 2 || r.StatusCode != 400 || err == nil {
		t.Fatalf("calls=%d status=%d err=%v", calls, r.StatusCode, err)
	}
}

func TestRetryOn429StopsOnNilResponse(t *testing.T) {
	stubSleep(t)
	_, r, err := RetryOn429(func() (int, *http.Response, error) {
		return 0, nil, errors.New("context canceled")
	})
	if r != nil || err == nil {
		t.Fatalf("r=%v err=%v", r, err)
	}
}

func TestRetryOn429Delete(t *testing.T) {
	waits := stubSleep(t)
	calls := 0
	r, err := RetryOn429Delete(func() (*http.Response, error) {
		calls++
		if calls < 8 {
			return resp(502, ""), errors.New("bad gateway")
		}
		return resp(204, ""), nil
	})
	if err != nil || r.StatusCode != 204 || len(*waits) != 7 {
		t.Fatalf("status=%d err=%v waits=%d", r.StatusCode, err, len(*waits))
	}
}
