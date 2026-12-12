package cult

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL     = "https://www.cult.fit"
	defaultClassesPath = "/janus-next-api/fitness/classes"
	defaultBookPath    = "/janus-next-api/fitness/class-book"
)

type Config struct {
	Cookie      string
	APIKey      string
	BaseURL     string
	ClassesPath string
	BookPath    string
	Debug       bool
}

type Class struct {
	ID             string
	Workout        string
	Date           string
	StartTime      string
	CenterID       string
	AvailableSeats int
	State          string
}

type Client struct {
	http        *http.Client
	baseURL     string
	classesPath string
	bookPath    string
	cookie      string
	apiKey      string
	debug       bool
}

func New(cfg Config) *Client {
	return &Client{
		http:        &http.Client{Timeout: 20 * time.Second},
		baseURL:     strings.TrimRight(orDefault(cfg.BaseURL, defaultBaseURL), "/"),
		classesPath: orDefault(cfg.ClassesPath, defaultClassesPath),
		bookPath:    orDefault(cfg.BookPath, defaultBookPath),
		cookie:      cfg.Cookie,
		apiKey:      cfg.APIKey,
		debug:       cfg.Debug,
	}
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, body any) ([]byte, error) {
	u := c.baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", c.cookie)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/120 Safari/537.36")
	req.Header.Set("x-source-app", "janus-next")
	if c.apiKey != "" {
		req.Header.Set("apikey", c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if c.debug {
		fmt.Printf("DEBUG %s %s -> %d\n%s\n", method, u, resp.StatusCode, data)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("%s %s: HTTP %d — session expired? refresh CULT_COOKIE", method, path, resp.StatusCode)
	}
	if resp.StatusCode >= 300 {
		return nil, &statusError{Method: method, Path: path, Code: resp.StatusCode, Body: truncate(string(data), 300)}
	}
	return data, nil
}

type classesResponse struct {
	Data struct {
		ClassByDateMap map[string]struct {
			ClassByTimeList []struct {
				CenterWiseClasses []struct {
					Classes []struct {
						ID             string      `json:"id"`
						Date           string      `json:"date"`
						StartTime      string      `json:"startTime"`
						WorkoutName    string      `json:"workoutName"`
						AvailableSeats int         `json:"availableSeats"`
						State          string      `json:"state"`
						CenterID       json.Number `json:"centerID"`
					} `json:"classes"`
				} `json:"centerWiseClasses"`
			} `json:"classByTimeList"`
		} `json:"classByDateMap"`
	} `json:"data"`
}

func (c *Client) ListClasses(ctx context.Context, centerID string) ([]Class, error) {
	q := url.Values{"centerId": {centerID}}
	data, err := c.getWithRetry(ctx, c.classesPath, q)
	if err != nil {
		return nil, err
	}
	var r classesResponse
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("decode classes (API shape changed? run with -debug): %w", err)
	}
	var out []Class
	for _, day := range r.Data.ClassByDateMap {
		for _, slot := range day.ClassByTimeList {
			for _, cw := range slot.CenterWiseClasses {
				for _, cl := range cw.Classes {
					start := cl.StartTime
					if len(start) >= 5 {
						start = start[:5]
					}
					out = append(out, Class{
						ID:             cl.ID,
						Workout:        cl.WorkoutName,
						Date:           cl.Date,
						StartTime:      start,
						CenterID:       cl.CenterID.String(),
						AvailableSeats: cl.AvailableSeats,
						State:          cl.State,
					})
				}
			}
		}
	}
	return out, nil
}

func (c *Client) Book(ctx context.Context, classID string) error {
	body := map[string]string{
		"classId":                classID,
		"operatingSystemVersion": "14",
		"productType":            "FITNESS",
	}
	_, err := c.do(ctx, http.MethodPost, strings.ReplaceAll(c.bookPath, "{id}", url.PathEscape(classID)), nil, body)
	return err
}

type statusError struct {
	Method, Path string
	Code         int
	Body         string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("%s %s: HTTP %d: %s", e.Method, e.Path, e.Code, e.Body)
}

func (c *Client) getWithRetry(ctx context.Context, path string, q url.Values) ([]byte, error) {
	const attempts = 4
	delay := 2 * time.Second
	var err error
	for i := 1; i <= attempts; i++ {
		var data []byte
		data, err = c.do(ctx, http.MethodGet, path, q, nil)
		var se *statusError
		if err == nil || !errors.As(err, &se) || se.Code < 500 {
			return data, err
		}
		if i == attempts {
			break
		}
		log.Printf("attempt %d/%d: %v — retrying in %s", i, attempts, err, delay)
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		delay *= 2
	}
	return nil, err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
