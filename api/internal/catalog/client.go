package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/time/rate"

	"github.com/cjrollo/reading-list/api/internal/library"
)

const maxResponse = 16 << 20

// client fetches JSON from one source, no faster than the source allows.
type client struct {
	http    *http.Client
	limiter *rate.Limiter
	header  http.Header
}

func newClient(perSecond int, header http.Header) *client {
	return &client{
		http:    &http.Client{Timeout: 15 * time.Second},
		limiter: rate.NewLimiter(rate.Limit(perSecond), 1),
		header:  header,
	}
}

func (c *client) get(ctx context.Context, rawURL string, into any) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	for k, v := range c.header {
		req.Header[k] = v
	}
	res, err := c.http.Do(req)
	if err != nil {
		// The error text would repeat the full address, which can hold a key.
		if ue, ok := err.(*url.Error); ok {
			err = ue.Err
		}
		return fmt.Errorf("%s: %w", req.URL.Host, err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return library.ErrNotFound
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", req.URL.Host, res.Status)
	}
	return json.NewDecoder(io.LimitReader(res.Body, maxResponse)).Decode(into)
}
