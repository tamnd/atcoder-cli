// Package atcoder is the library behind the atcoder command: the HTTP client,
// request shaping, and the typed data models for AtCoder.
//
// Data comes from the kenkoooo.com unofficial community API at
// https://kenkoooo.com/atcoder — open, no key required, widely used by
// tens of thousands of competitive programmers through AtCoder Problems.
package atcoder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the kenkoooo.com API root.
const DefaultBaseURL = "https://kenkoooo.com/atcoder"

// DefaultUserAgent identifies the client to the API.
const DefaultUserAgent = "atcoder/dev (+https://github.com/tamnd/atcoder-cli)"

// ErrNotFound is returned when the API returns a 404 or an empty result for a user.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters for Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults for the kenkoooo.com API.
// A 500 ms rate and 60 s timeout suit the large JSON blobs returned.
func DefaultConfig() Config {
	return Config{
		BaseURL:   DefaultBaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   60 * time.Second,
	}
}

// Client talks to the kenkoooo.com AtCoder API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	userAgent  string
	rate       time.Duration
	retries    int
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		userAgent:  cfg.UserAgent,
		rate:       cfg.Rate,
		retries:    cfg.Retries,
	}
}

// get fetches a URL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, false, ErrNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

// ─── API methods ─────────────────────────────────────────────────────────────

// fetchProblems fetches the full problems list.
func (c *Client) fetchProblems(ctx context.Context) ([]wireProblem, error) {
	var problems []wireProblem
	if err := c.getJSON(ctx, c.baseURL+"/resources/problems.json", &problems); err != nil {
		return nil, fmt.Errorf("problems: %w", err)
	}
	return problems, nil
}

// fetchModels fetches the problem models (difficulty index).
func (c *Client) fetchModels(ctx context.Context) (map[string]wireProblemModel, error) {
	var models map[string]wireProblemModel
	if err := c.getJSON(ctx, c.baseURL+"/resources/problem-models.json", &models); err != nil {
		return nil, fmt.Errorf("problem-models: %w", err)
	}
	return models, nil
}

// fetchContests fetches the full contests list.
func (c *Client) fetchContests(ctx context.Context) ([]wireContest, error) {
	var contests []wireContest
	if err := c.getJSON(ctx, c.baseURL+"/resources/contests.json", &contests); err != nil {
		return nil, fmt.Errorf("contests: %w", err)
	}
	return contests, nil
}

// concurrentProblemsAndModels fetches problems and models concurrently.
func (c *Client) concurrentProblemsAndModels(ctx context.Context) ([]wireProblem, map[string]wireProblemModel, error) {
	var (
		problems []wireProblem
		models   map[string]wireProblemModel
		errP     error
		errM     error
		wg       sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		problems, errP = c.fetchProblems(ctx)
	}()
	go func() {
		defer wg.Done()
		models, errM = c.fetchModels(ctx)
	}()
	wg.Wait()
	if errP != nil {
		return nil, nil, errP
	}
	if errM != nil {
		return nil, nil, errM
	}
	return problems, models, nil
}

// ProblemsOptions controls filtering for Problems.
type ProblemsOptions struct {
	Difficulty string // "low", "mid", "high", or "" for all
	Contest    string // prefix filter, e.g. "abc", "arc", "agc"
	Limit      int
}

// Problems returns problems joined with difficulty, filtered and sorted newest-first.
func (c *Client) Problems(ctx context.Context, opts ProblemsOptions) ([]Problem, error) {
	wps, models, err := c.concurrentProblemsAndModels(ctx)
	if err != nil {
		return nil, err
	}

	var out []Problem
	for _, wp := range wps {
		diff := 0
		if m, ok := models[wp.ID]; ok {
			diff = m.Difficulty
		}
		// contest prefix filter
		if opts.Contest != "" && !strings.HasPrefix(wp.ContestID, opts.Contest) {
			continue
		}
		// difficulty tier filter
		if !matchDifficulty(opts.Difficulty, diff) {
			continue
		}
		out = append(out, wireProblemToRecord(wp, diff, 0))
	}

	// sort newest contest first (lexicographic on contest_id works: abc400 > abc100)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Contest != out[j].Contest {
			return out[i].Contest > out[j].Contest
		}
		return out[i].Index < out[j].Index
	})

	if opts.Limit > 0 && opts.Limit < len(out) {
		out = out[:opts.Limit]
	}
	for i := range out {
		out[i].Rank = i + 1
	}
	return out, nil
}

// Contests returns contests sorted newest-first.
func (c *Client) Contests(ctx context.Context, limit int) ([]Contest, error) {
	wcs, err := c.fetchContests(ctx)
	if err != nil {
		return nil, err
	}

	sort.Slice(wcs, func(i, j int) bool {
		return wcs[i].StartEpochSecond > wcs[j].StartEpochSecond
	})

	if limit > 0 && limit < len(wcs) {
		wcs = wcs[:limit]
	}

	out := make([]Contest, len(wcs))
	for i, wc := range wcs {
		out[i] = wireContestToRecord(wc, i+1)
	}
	return out, nil
}

// UserACRank fetches the AC rank for a user handle.
func (c *Client) UserACRank(ctx context.Context, handle string) (UserRank, error) {
	rawURL := c.baseURL + "/atcoder-api/v3/user/ac_rank?user=" + url.QueryEscape(handle)
	var wr wireACRank
	if err := c.getJSON(ctx, rawURL, &wr); err != nil {
		return UserRank{}, fmt.Errorf("ac_rank %q: %w", handle, err)
	}
	return UserRank{
		Handle: handle,
		Rank:   wr.Rank,
		Count:  wr.Count,
		URL:    "https://atcoder.jp/users/" + url.PathEscape(handle),
	}, nil
}

// UserSubmissions fetches a user's submission page (page is 1-indexed).
func (c *Client) UserSubmissions(ctx context.Context, handle string, page int) ([]Submission, error) {
	rawURL := fmt.Sprintf("%s/atcoder-api/v3/user/submissions?user=%s&page=%d",
		c.baseURL, url.QueryEscape(handle), page)
	var wss []wireSubmission
	if err := c.getJSON(ctx, rawURL, &wss); err != nil {
		return nil, fmt.Errorf("submissions %q: %w", handle, err)
	}

	// sort newest first
	sort.Slice(wss, func(i, j int) bool {
		return wss[i].EpochSecond > wss[j].EpochSecond
	})

	out := make([]Submission, len(wss))
	for i, ws := range wss {
		out[i] = wireSubmissionToRecord(ws, i+1)
	}
	return out, nil
}

// Search returns problems matching keyword (case-insensitive substring), newest-first.
func (c *Client) Search(ctx context.Context, keyword string, limit int) ([]Problem, error) {
	wps, models, err := c.concurrentProblemsAndModels(ctx)
	if err != nil {
		return nil, err
	}

	kw := strings.ToLower(keyword)
	var out []Problem
	for _, wp := range wps {
		if !strings.Contains(strings.ToLower(wp.Title), kw) {
			continue
		}
		diff := 0
		if m, ok := models[wp.ID]; ok {
			diff = m.Difficulty
		}
		out = append(out, wireProblemToRecord(wp, diff, 0))
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Contest != out[j].Contest {
			return out[i].Contest > out[j].Contest
		}
		return out[i].Index < out[j].Index
	})

	if limit > 0 && limit < len(out) {
		out = out[:limit]
	}
	for i := range out {
		out[i].Rank = i + 1
	}
	return out, nil
}

// Top returns the hardest problems by difficulty descending.
func (c *Client) Top(ctx context.Context, limit int) ([]Problem, error) {
	wps, models, err := c.concurrentProblemsAndModels(ctx)
	if err != nil {
		return nil, err
	}

	var out []Problem
	for _, wp := range wps {
		m, ok := models[wp.ID]
		if !ok || m.Difficulty == 0 {
			continue
		}
		out = append(out, wireProblemToRecord(wp, m.Difficulty, 0))
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Difficulty > out[j].Difficulty
	})

	if limit > 0 && limit < len(out) {
		out = out[:limit]
	}
	for i := range out {
		out[i].Rank = i + 1
	}
	return out, nil
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func matchDifficulty(tier string, diff int) bool {
	switch tier {
	case "low":
		return diff > 0 && diff < 1000
	case "mid":
		return diff >= 1000 && diff < 2000
	case "high":
		return diff >= 2000
	default:
		return true
	}
}
