package twitch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

type httpError struct {
	host    string
	status  int
	message string // explanation from the server, may be empty
}

func (e *httpError) Error() string {
	return fmt.Sprintf("%s returned HTTP %d %s", e.host, e.status, e.message)
}

func hasStatus(err error, status int) bool {
	var he *httpError
	return errors.As(err, &he) && he.status == status
}

// doJSON sends a request. A nil out ignores the response body.
func doJSON(req *http.Request, out any) error {
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		var body struct{ Message string }
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return &httpError{req.URL.Host, resp.StatusCode, body.Message}
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func getJSON(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	return doJSON(req, out)
}
