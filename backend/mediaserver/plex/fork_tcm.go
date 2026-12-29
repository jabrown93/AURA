package plex

import (
	"aura/logging"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type tcmKey struct{}

// WithTCMCards shares one lazy preference lookup across a show's concurrent downloads.
func WithTCMCards(ctx context.Context) context.Context {
	url := os.Getenv("TCM_KOMETA_CARDS_URL")
	if url == "" {
		return ctx
	}
	return context.WithValue(ctx, tcmKey{}, sync.OnceValues(func() (map[string]string, error) {
		return fetchTCMCards(ctx, url)
	}))
}

func keepTCMCard(ctx context.Context, key string, action *logging.LogAction) bool {
	if ctx.Value(tcmKey{}) == nil {
		ctx = WithTCMCards(ctx) // Single-image downloads also reach Plex outside a batch.
	}
	load, ok := ctx.Value(tcmKey{}).(func() (map[string]string, error))
	if !ok {
		return false
	}
	cards, err := load()
	if err != nil {
		action.AppendWarning("tcm_lookup_failed", map[string]any{"reason": err.Error()})
		return true
	}
	if key == "" || cards[key] != "" {
		action.AppendResult("plex_upload_skipped", "Preserving TCM titlecard")
		return true
	}
	return false
}

func fetchTCMCards(ctx context.Context, url string) (map[string]string, error) {
	token := os.Getenv("TCM_OIDC_SERIES_READ_TOKEN")
	if token == "" {
		return nil, errors.New("missing TCM reader token")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TCM returned HTTP %d", resp.StatusCode)
	}
	const limit = 16 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	var cards map[string]string
	if len(body) > limit || json.Unmarshal(body, &cards) != nil || cards == nil {
		return nil, errors.New("invalid TCM card response")
	}
	return cards, nil
}
