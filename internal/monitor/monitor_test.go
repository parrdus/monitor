package monitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func mockFastServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("fast response"))
	}))
}

func mockSlowServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("slow response"))
	}))
}

func TestPing(t *testing.T) {
	fastServer := mockFastServer()
	defer fastServer.Close()

	slowServer := mockSlowServer()
	defer slowServer.Close()

	tests := []struct {
		name        string
		url         string
		period      time.Duration
		expectedErr bool
	}{
		{"Быстрый сервер", fastServer.URL, 1 * time.Second, false},
		{"Медленный сервер", slowServer.URL, 1 * time.Second, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			ctx, cancel := context.WithTimeout(context.Background(), tt.period)
			defer cancel()
			m := NewMonitor(tt.period, []string{})

			res := m.ping(ctx, tt.url)

			if tt.expectedErr {
				if res.Err == nil {
					t.Logf("Result: %v \n", res)
					t.Errorf("Ожидали ошибку превышения таймаута от долгого сервера")
				}
			} else {
				if res.Err != nil {
					t.Errorf("Ожидали прохождение запроса без ошибок от быстрого сервера, получили Error: %v", res.Err)
				}
				if res.Body != "fast response" {
					t.Errorf("Ожидали тело 'fast response', получили %q", res.Body)
				}
			}

		})
	}
}

func TestCollectPings(t *testing.T) {

	fastServer := mockFastServer()
	defer fastServer.Close()

	slowServer := mockSlowServer()
	defer slowServer.Close()

	tests := []struct {
		name           string
		urls           []string
		period         time.Duration
		expectedLenRes int
		expectedBody   string
	}{
		{"Два быстрых сервера", []string{fastServer.URL, fastServer.URL}, 1 * time.Second, 2, "fast response"},
		{"Два медленных сервера", []string{slowServer.URL, slowServer.URL}, 1 * time.Second, 0, ""},
		{"Два разных сервера", []string{fastServer.URL, slowServer.URL}, 1 * time.Second, 1, "fast response"},
	}

	for _, tt := range tests {

		ctx, cancel := context.WithTimeout(context.Background(), tt.period)
		defer cancel()

		m := NewMonitor(tt.period, tt.urls)
		results := m.collectPings(ctx)

		if tt.expectedLenRes != len(results) {
			t.Errorf("Число ответов не совпадает: ожидали %d, получили %d", tt.expectedLenRes, len(results))
		}
		for _, r := range results {
			if r.Body != tt.expectedBody {
				t.Errorf("Ожидали тело '%s', получили '%q'", tt.expectedBody, r)
			}
		}

	}

}
