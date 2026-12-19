package mediux

import (
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// The new MediUX API and image hosts, set in tests
var (
	MediuxApiURL = "https://api.mediux.io"
	ImagesURL    = "https://img.mediux.io"
	SiteURL      = "https://mediux.io" // The MediUX site aura links to
)

// How long to wait when MediUX is too busy and doesn't say how long
const floodPause = 10 * time.Minute

// The longest Retry-After a request waits for, longer ones pause every request instead
const maxRetryAfterWait = 60 * time.Second

// How many responses are kept to read again with If-None-Match
const maxCachedResponses = 5000

// apiError is the error MediUX sends with a failed request
type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Docs    string `json:"docs"`
}

type apiEnvelope struct {
	Data  json.RawMessage `json:"data"`
	Meta  json.RawMessage `json:"meta"`
	Error *apiError       `json:"error"`
}

type cachedResponse struct {
	etag   string
	body   []byte
	status int
	err    logging.LogErrorInfo
	until  time.Time // Only missing paths expire without revalidation.
}

var responseCache = struct {
	sync.Mutex
	entries map[string]cachedResponse
}{entries: map[string]cachedResponse{}}

// When MediUX asked aura to stop for a while, requests fail until then
var paused = struct {
	sync.Mutex
	until time.Time
}{}

// getAPI reads a public MediUX API path into data, and meta when given. It returns the HTTP status.
func getAPI(ctx context.Context, apiPath string, data any, meta any) (status int, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("MediUX: GET %s", apiPath), logging.LevelTrace)
	defer logAction.Complete()

	body, status, Err := getAPIBody(ctx, apiPath)
	if Err.Message != "" {
		// Callers decide whether a missing set or optional lookup fails the route.
		logAction.AppendResult("status_code", status)
		return status, Err
	}
	if Err := decodeAPIResponse(apiPath, body, data, meta); Err.Message != "" {
		return status, Err
	}
	if run, ok := ctx.Value(runKey{}).(runResponses); ok {
		responseCache.Lock()
		if len(run) < maxCachedResponses {
			run[MediuxApiURL+apiPath] = cachedResponse{body: body, status: status}
		}
		responseCache.Unlock()
	}
	return status, logging.LogErrorInfo{}
}

// decodeAPIResponse reads a response's data into data, and its meta into meta when given
func decodeAPIResponse(apiPath string, body []byte, data any, meta any) logging.LogErrorInfo {
	var envelope apiEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return logging.LogErrorInfo{Message: "Failed to read the MediUX response", Help: "MediUX may have changed its response",
			Detail: map[string]any{"error": err.Error(), "path": apiPath}}
	}
	if data != nil {
		if err := json.Unmarshal(envelope.Data, data); err != nil {
			return logging.LogErrorInfo{Message: "Failed to read the MediUX response data", Help: "MediUX may have changed its response",
				Detail: map[string]any{"error": err.Error(), "path": apiPath}}
		}
	}
	if meta != nil && len(envelope.Meta) > 0 {
		if err := json.Unmarshal(envelope.Meta, meta); err != nil {
			return logging.LogErrorInfo{Message: "Failed to read the MediUX response meta", Help: "MediUX may have changed its response",
				Detail: map[string]any{"error": err.Error(), "path": apiPath}}
		}
	}
	return logging.LogErrorInfo{}
}

type runKey struct{}
type runResponses map[string]cachedResponse

// OncePerRun lets a job reuse public responses across items, including sets without ETags.
func OncePerRun(ctx context.Context) context.Context {
	if ctx.Value(runKey{}) != nil {
		return ctx
	}
	return context.WithValue(ctx, runKey{}, runResponses{})
}

// SameRun shares a job's responses with a separate item logging context.
func SameRun(parent, ctx context.Context) context.Context {
	if run := parent.Value(runKey{}); run != nil {
		return context.WithValue(ctx, runKey{}, run)
	}
	return ctx
}

var inFlight singleflight.Group

func getAPIBody(ctx context.Context, apiPath string) (body []byte, status int, Err logging.LogErrorInfo) {
	if ctx.Err() != nil {
		return nil, 0, logging.LogErrorInfo{Message: "Stopped waiting for MediUX"}
	}
	url := MediuxApiURL + apiPath
	run, _ := ctx.Value(runKey{}).(runResponses)
	responseCache.Lock()
	cached, ok := run[url]
	responseCache.Unlock()
	if ok {
		return cached.body, cached.status, logging.LogErrorInfo{}
	}

	// A shared request can outlive the first caller and its log. HTTP attempts and retries have their own timeouts.
	results := inFlight.DoChan(url, func() (any, error) {
		body, status, err := fetchAPI(context.Background(), url, apiPath)
		return cachedResponse{body: body, status: status, err: err}, nil
	})
	select {
	case <-ctx.Done():
		return nil, 0, logging.LogErrorInfo{Message: "Stopped waiting for MediUX"}
	case result := <-results:
		resp := result.Val.(cachedResponse)
		resp.err.Detail = maps.Clone(resp.err.Detail)
		return resp.body, resp.status, resp.err
	}
}

func fetchAPI(ctx context.Context, url, apiPath string) (body []byte, status int, Err logging.LogErrorInfo) {
	responseCache.Lock()
	cached, isCached := responseCache.entries[url]
	responseCache.Unlock()
	if !cached.until.IsZero() {
		if time.Now().Before(cached.until) {
			return nil, cached.status, cached.err
		}
		isCached = false
	}
	if until := pausedUntil(); !until.IsZero() {
		return nil, http.StatusTooManyRequests, logging.LogErrorInfo{
			Message: "MediUX asked aura to slow down",
			Help:    fmt.Sprintf("aura tries MediUX again after %s", until.Format(time.Kitchen)),
		}
	}

	for attempt := 0; ; attempt++ {
		headers := map[string]string{
			"Accept": "application/json",
		}
		if isCached {
			headers["If-None-Match"] = cached.etag
		}

		resp, respBody, Err := httpx.MakeHTTPRequest(ctx, url, http.MethodGet, headers, 60, nil, "MediUX")
		if Err.Message != "" {
			return nil, 0, Err
		}
		status = resp.StatusCode

		switch {
		case status == http.StatusNotModified && isCached:
			return cached.body, http.StatusOK, logging.LogErrorInfo{}
		case status >= 200 && status < 300:
			if etag := resp.Header.Get("ETag"); etag != "" {
				cacheResponse(url, cachedResponse{etag: etag, body: respBody})
			}
			return respBody, status, logging.LogErrorInfo{}
		case status == http.StatusTooManyRequests:
			wait, hasRetryAfter := retryAfter(resp)
			if hasRetryAfter && wait <= maxRetryAfterWait && attempt == 0 {
				select {
				case <-time.After(wait):
					continue
				case <-ctx.Done():
					return nil, status, logging.LogErrorInfo{Message: "Stopped waiting for MediUX"}
				}
			}
			if !hasRetryAfter {
				wait = floodPause
			}
			pauseUntil(time.Now().Add(wait))
			return nil, status, logging.LogErrorInfo{
				Message: "MediUX asked aura to slow down",
				Help:    fmt.Sprintf("aura tries MediUX again after %s", time.Now().Add(wait).Format(time.Kitchen)),
				Detail:  map[string]any{"path": apiPath},
			}
		default:
			info := apiErrorInfo(apiPath, status, respBody)
			if status == http.StatusNotFound || status == http.StatusGone || (status == http.StatusBadRequest && strings.HasPrefix(apiPath, "/users/")) {
				cacheResponse(url, cachedResponse{status: status, err: info, until: time.Now().Add(time.Hour)})
			}
			return nil, status, info
		}
	}
}

// apiErrorInfo describes a failed request, with MediUX's error code
func apiErrorInfo(apiPath string, status int, body []byte) logging.LogErrorInfo {
	var envelope apiEnvelope
	_ = json.Unmarshal(body, &envelope)
	info := logging.LogErrorInfo{
		Message: fmt.Sprintf("MediUX returned %d", status),
		Help:    "Check the response from MediUX for more details",
		Detail:  map[string]any{"path": apiPath, "status_code": status},
	}
	if envelope.Error != nil {
		info.Message = "MediUX: " + envelope.Error.Message
		info.Detail["code"] = envelope.Error.Code
	}
	switch status {
	case http.StatusNotFound:
		info.Help = "It isn't on MediUX, or is no longer public"
	case http.StatusGone:
		info.Help = "It was removed from MediUX"
	}
	return info
}

// retryAfter is how long MediUX asked to wait, in seconds
func retryAfter(resp *http.Response) (time.Duration, bool) {
	seconds, err := strconv.Atoi(resp.Header.Get("Retry-After"))
	if err != nil || seconds < 0 {
		return 0, false
	}
	return time.Duration(seconds) * time.Second, true
}

func pausedUntil() time.Time {
	paused.Lock()
	defer paused.Unlock()
	if time.Now().After(paused.until) {
		return time.Time{}
	}
	return paused.until
}

func pauseUntil(until time.Time) {
	paused.Lock()
	defer paused.Unlock()
	if until.After(paused.until) {
		paused.until = until
	}
}

func cacheResponse(url string, response cachedResponse) {
	responseCache.Lock()
	defer responseCache.Unlock()
	if len(responseCache.entries) >= maxCachedResponses {
		// Make room by dropping any entry
		for key := range responseCache.entries {
			delete(responseCache.entries, key)
			break
		}
	}
	responseCache.entries[url] = response
}
