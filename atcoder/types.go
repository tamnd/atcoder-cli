package atcoder

import (
	"fmt"
	"time"
)

// ─── exported record types ────────────────────────────────────────────────────

// Problem is the record emitted for AtCoder problems.
type Problem struct {
	Rank       int    `json:"rank"       table:"RANK"`
	ID         string `json:"id"         table:"ID"`
	Contest    string `json:"contest"    table:"CONTEST"`
	Index      string `json:"index"      table:"IDX"`
	Title      string `json:"title"      table:"TITLE"`
	Difficulty int    `json:"difficulty" table:"DIFF"`
	Point      int    `json:"point"      table:"POINT"`
	URL        string `json:"url"        table:"URL"`
}

// Contest is the record emitted for AtCoder contests.
type Contest struct {
	Rank       int    `json:"rank"        table:"RANK"`
	ID         string `json:"id"          table:"ID"`
	Title      string `json:"title"       table:"TITLE"`
	StartTime  string `json:"start_time"  table:"START"`
	Duration   string `json:"duration"    table:"DURATION"`
	RateChange string `json:"rate_change" table:"RATED"`
	URL        string `json:"url"         table:"URL"`
}

// UserRank is the record emitted for a user's global AC rank.
type UserRank struct {
	Handle string `json:"handle" table:"HANDLE"`
	Rank   int    `json:"rank"   table:"RANK"`
	Count  int    `json:"count"  table:"AC_COUNT"`
	URL    string `json:"url"    table:"URL"`
}

// Submission is the record emitted for a user's submission.
type Submission struct {
	Rank      int    `json:"rank"       table:"RANK"`
	ID        int64  `json:"id"         table:"ID"`
	ProblemID string `json:"problem_id" table:"PROBLEM"`
	ContestID string `json:"contest_id" table:"CONTEST"`
	Language  string `json:"language"   table:"LANGUAGE"`
	Result    string `json:"result"     table:"RESULT"`
	Point     int    `json:"point"      table:"POINT"`
	Length    int    `json:"length"     table:"LENGTH"`
	Time      string `json:"time"       table:"TIME"`
	URL       string `json:"url"        table:"URL"`
}

// ─── wire types ──────────────────────────────────────────────────────────────

type wireProblem struct {
	ID           string `json:"id"`
	ContestID    string `json:"contest_id"`
	ProblemIndex string `json:"problem_index"`
	Name         string `json:"name"`
	Title        string `json:"title"`
	TimeLimit    int    `json:"time_limit"`
	MemoryLimit  int    `json:"memory_limit"`
	URL          string `json:"url"`
	Point        int    `json:"point"`
}

type wireContest struct {
	ID               string `json:"id"`
	StartEpochSecond int64  `json:"start_epoch_second"`
	DurationSecond   int64  `json:"duration_second"`
	Title            string `json:"title"`
	RateChange       string `json:"rate_change"`
}

type wireProblemModel struct {
	Slope            float64 `json:"slope"`
	Intercept        float64 `json:"intercept"`
	Variance         float64 `json:"variance"`
	Difficulty       int     `json:"difficulty"`
	Discrimination   float64 `json:"discrimination"`
	IrtLoglikelihood float64 `json:"irt_loglikelihood"`
	IrtUsers         int     `json:"irt_users"`
	IsExperimental   bool    `json:"is_experimental"`
}

type wireSubmission struct {
	ID            int64   `json:"id"`
	EpochSecond   int64   `json:"epoch_second"`
	ProblemID     string  `json:"problem_id"`
	ContestID     string  `json:"contest_id"`
	UserID        string  `json:"user_id"`
	Language      string  `json:"language"`
	Point         float64 `json:"point"`
	Length        int     `json:"length"`
	Result        string  `json:"result"`
	ExecutionTime int     `json:"execution_time"`
}

type wireACRank struct {
	Count int `json:"count"`
	Rank  int `json:"rank"`
}

// ─── converters ──────────────────────────────────────────────────────────────

const timeLayout = "2006-01-02 15:04"

func formatTime(epochSec int64) string {
	return time.Unix(epochSec, 0).UTC().Format(timeLayout)
}

func formatDuration(sec int64) string {
	h := sec / 3600
	m := (sec % 3600) / 60
	return fmt.Sprintf("%d h %02d m", h, m)
}

func problemURL(contestID, problemID string) string {
	return fmt.Sprintf("https://atcoder.jp/contests/%s/tasks/%s", contestID, problemID)
}

func submissionURL(contestID string, id int64) string {
	return fmt.Sprintf("https://atcoder.jp/contests/%s/submissions/%d", contestID, id)
}

func wireProblemToRecord(wp wireProblem, diff, rank int) Problem {
	u := wp.URL
	if u == "" {
		u = problemURL(wp.ContestID, wp.ID)
	}
	return Problem{
		Rank:       rank,
		ID:         wp.ID,
		Contest:    wp.ContestID,
		Index:      wp.ProblemIndex,
		Title:      wp.Title,
		Difficulty: diff,
		Point:      wp.Point,
		URL:        u,
	}
}

func wireContestToRecord(wc wireContest, rank int) Contest {
	return Contest{
		Rank:       rank,
		ID:         wc.ID,
		Title:      wc.Title,
		StartTime:  formatTime(wc.StartEpochSecond),
		Duration:   formatDuration(wc.DurationSecond),
		RateChange: wc.RateChange,
		URL:        "https://atcoder.jp/contests/" + wc.ID,
	}
}

func wireSubmissionToRecord(ws wireSubmission, rank int) Submission {
	return Submission{
		Rank:      rank,
		ID:        ws.ID,
		ProblemID: ws.ProblemID,
		ContestID: ws.ContestID,
		Language:  ws.Language,
		Result:    ws.Result,
		Point:     int(ws.Point),
		Length:    ws.Length,
		Time:      formatTime(ws.EpochSecond),
		URL:       submissionURL(ws.ContestID, ws.ID),
	}
}
