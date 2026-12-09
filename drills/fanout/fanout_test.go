package fanout

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func statusServer(t *testing.T, code int) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(code)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func slowServer(t *testing.T, delay time.Duration) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(delay):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func deadURL(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	return url
}

func TestReturnsStatusCodesInOrder(t *testing.T) {
	urls := []string{
		statusServer(t, http.StatusOK),
		statusServer(t, http.StatusNotFound),
		statusServer(t, http.StatusInternalServerError),
		slowServer(t, 50*time.Millisecond),
	}

	got, err := FetchAll(context.Background(), &http.Client{}, urls, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{200, 404, 500, 200}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRunsConcurrently(t *testing.T) {
	urls := make([]string, 10)
	for i := range urls {
		urls[i] = slowServer(t, 100*time.Millisecond)
	}

	start := time.Now()
	if _, err := FetchAll(context.Background(), &http.Client{}, urls, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 600*time.Millisecond {
		t.Fatalf("10 requests of 100ms took %v; they should run at the same time", elapsed)
	}
}

func TestTimeoutCoversTheWholeCall(t *testing.T) {
	urls := []string{statusServer(t, http.StatusOK), slowServer(t, 5*time.Second)}

	start := time.Now()
	_, err := FetchAll(context.Background(), &http.Client{}, urls, 100*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("returned after %v; the 100ms timeout was not enforced", elapsed)
	}
}

func TestFirstFailureCancelsTheRest(t *testing.T) {
	urls := []string{slowServer(t, 5*time.Second), deadURL(t), slowServer(t, 5*time.Second)}

	start := time.Now()
	_, err := FetchAll(context.Background(), &http.Client{}, urls, 10*time.Second)
	if err == nil {
		t.Fatal("want an error for the unreachable url")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v; the connection error should be returned, not a timeout", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("returned after %v; the slow requests should be cancelled", elapsed)
	}
}
