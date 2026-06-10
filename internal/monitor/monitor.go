package monitor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const maxBodySize = 5 * 1024 * 1024

type Monitor struct {
	period time.Duration
	urls   []string
	client *http.Client
}

type PingResult struct {
	URL    string
	Body   string
	Status string
	Err    error
}

func NewMonitor(
	period time.Duration,
	urls []string,
) *Monitor {
	return &Monitor{
		period: period,
		urls:   urls,
		client: &http.Client{
			Timeout: period,
		},
	}
}

func (m *Monitor) Run(ctx context.Context) {
	ticker := time.NewTicker(m.period)
	defer ticker.Stop()

	m.poll(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.poll(ctx)
		}
	}
}

func (m *Monitor) poll(ctx context.Context) {
	pollCtx, cancelPoll := context.WithTimeout(ctx, m.period)
	defer cancelPoll()

	res := m.collectPings(pollCtx)
	m.showResults(res)
}

func (m *Monitor) collectPings(ctx context.Context) []PingResult {
	results := make([]PingResult, len(m.urls))
	var wg sync.WaitGroup

	for i, url := range m.urls {
		wg.Add(1)
		go func(idx int, u string) {
			defer wg.Done()
			results[idx] = m.ping(ctx, u)
		}(i, url)
	}

	wg.Wait()

	return results
}

func (m *Monitor) ping(ctx context.Context, url string) PingResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return PingResult{URL: url, Err: err}
	}

	resp, err := m.client.Do(req)
	if err != nil {
		return PingResult{URL: url, Err: err}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return PingResult{URL: url, Err: err}
	}

	return PingResult{URL: url, Body: string(body), Status: resp.Status}
}

func (m *Monitor) showResults(results []PingResult) {
	fmt.Printf("%s\n", time.Now().Format("2006-01-02 15:04:05 -0700 MST"))

	for _, r := range results {
		if r.Err != nil {
			continue
		}
		fmt.Printf("%s: %s\n", r.URL, r.Body)
	}
}
