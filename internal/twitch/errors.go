package twitch

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// Error is a problem to show to the user. The frontend translates Code (see
// err_* in locales.js). Detail is an explanation from Twitch, shown as it is.
type Error struct{ Code, Detail string }

func (e Error) Error() string {
	if e.Detail == "" {
		return "twitch/" + e.Code
	}
	return "twitch/" + e.Code + ": " + e.Detail
}

var (
	ErrNotConnected = Error{Code: "notConnected"}
	ErrLoggedOut    = Error{Code: "loggedOut"}
)

// explain turns API and network failures into an Error.
func explain(err error) error {
	var known Error
	if err == nil || errors.As(err, &known) {
		return err
	}
	slog.Warn("twitch request failed", "error", err)
	var he *httpError
	if !errors.As(err, &he) {
		return Error{Code: "network"}
	}
	switch he.status {
	case http.StatusUnauthorized:
		return Error{Code: "sessionExpired"}
	case http.StatusForbidden:
		return Error{Code: "notModerator"}
	case http.StatusConflict, http.StatusTooManyRequests:
		return Error{Code: "busy"}
	}
	if he.message == "" {
		he.message = fmt.Sprintf("HTTP %d", he.status)
	}
	return Error{Code: "rejected", Detail: he.message}
}
