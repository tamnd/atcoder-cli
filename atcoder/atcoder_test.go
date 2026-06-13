package atcoder

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestClient(url string) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = url
	cfg.Rate = 0
	return NewClient(cfg)
}

func TestGetSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)

	start := time.Now()
	_, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestGetNullReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.get(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

const problemsJSON = `[
  {"id":"abc100_a","contest_id":"abc100","problem_index":"A","name":"Happy Birthday!","title":"A. Happy Birthday!","time_limit":2000,"memory_limit":1024,"url":"","point":100},
  {"id":"abc200_a","contest_id":"abc200","problem_index":"A","name":"Century","title":"A. Century","time_limit":2000,"memory_limit":1024,"url":"","point":100}
]`

const modelsJSON = `{
  "abc100_a": {"difficulty": 100, "is_experimental": false},
  "abc200_a": {"difficulty": 200, "is_experimental": false}
}`

const contestsJSON = `[
  {"id":"abc100","start_epoch_second":1532188800,"duration_second":5400,"title":"AtCoder Beginner Contest 100","rate_change":"~1199"},
  {"id":"abc200","start_epoch_second":1617123600,"duration_second":6000,"title":"AtCoder Beginner Contest 200","rate_change":"~1199"}
]`

func TestProblems(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/resources/problems.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(problemsJSON))
	})
	mux.HandleFunc("/resources/problem-models.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(modelsJSON))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := newTestClient(srv.URL)
	problems, err := c.Problems(context.Background(), ProblemsOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2", len(problems))
	}
	// sorted newest contest first: abc200 > abc100
	if problems[0].Contest != "abc200" {
		t.Errorf("first problem contest = %q, want abc200", problems[0].Contest)
	}
	if problems[0].Difficulty != 200 {
		t.Errorf("difficulty = %d, want 200", problems[0].Difficulty)
	}
	if problems[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", problems[0].Rank)
	}
}

func TestContests(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/resources/contests.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(contestsJSON))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := newTestClient(srv.URL)
	contests, err := c.Contests(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(contests) != 2 {
		t.Fatalf("got %d contests, want 2", len(contests))
	}
	// sorted newest first: abc200 has later start_epoch_second
	if contests[0].ID != "abc200" {
		t.Errorf("first contest = %q, want abc200", contests[0].ID)
	}
	if contests[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", contests[0].Rank)
	}
}

func TestUserACRank(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/atcoder-api/v3/user/ac_rank", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"count":42,"rank":100}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := newTestClient(srv.URL)
	ur, err := c.UserACRank(context.Background(), "tourist")
	if err != nil {
		t.Fatal(err)
	}
	if ur.Handle != "tourist" {
		t.Errorf("handle = %q, want tourist", ur.Handle)
	}
	if ur.Count != 42 {
		t.Errorf("count = %d, want 42", ur.Count)
	}
	if ur.Rank != 100 {
		t.Errorf("rank = %d, want 100", ur.Rank)
	}
}

const submissionsJSON = `[
  {"id":12345678,"epoch_second":1600000000,"problem_id":"abc100_a","contest_id":"abc100","user_id":"tourist","language":"C++ (GCC 9.2.1)","point":100.0,"length":512,"result":"AC","execution_time":12},
  {"id":12345679,"epoch_second":1600000100,"problem_id":"abc100_b","contest_id":"abc100","user_id":"tourist","language":"C++ (GCC 9.2.1)","point":200.0,"length":612,"result":"WA","execution_time":5}
]`

func TestUserSubmissions(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/atcoder-api/v3/user/submissions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(submissionsJSON))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := newTestClient(srv.URL)
	subs, err := c.UserSubmissions(context.Background(), "tourist", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 {
		t.Fatalf("got %d submissions, want 2", len(subs))
	}
	// sorted newest first: epoch 1600000100 > 1600000000
	if subs[0].ID != 12345679 {
		t.Errorf("first submission id = %d, want 12345679", subs[0].ID)
	}
	if subs[0].Time == "" {
		t.Error("time should be non-empty")
	}
	if subs[0].URL == "" {
		t.Error("URL should be non-empty")
	}
}

func TestSearch(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/resources/problems.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(problemsJSON))
	})
	mux.HandleFunc("/resources/problem-models.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(modelsJSON))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := newTestClient(srv.URL)
	// "century" matches abc200_a "A. Century", not abc100_a "A. Happy Birthday!"
	results, err := c.Search(context.Background(), "century", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].ID != "abc200_a" {
		t.Errorf("result id = %q, want abc200_a", results[0].ID)
	}
}

func TestTop(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/resources/problems.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(problemsJSON))
	})
	mux.HandleFunc("/resources/problem-models.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(modelsJSON))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := newTestClient(srv.URL)
	top, err := c.Top(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 {
		t.Fatalf("got %d top problems, want 2", len(top))
	}
	// sorted by difficulty desc: 200 > 100
	if top[0].Difficulty != 200 {
		t.Errorf("top[0].Difficulty = %d, want 200", top[0].Difficulty)
	}
	if top[1].Difficulty != 100 {
		t.Errorf("top[1].Difficulty = %d, want 100", top[1].Difficulty)
	}
}
