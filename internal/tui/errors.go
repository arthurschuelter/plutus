package tui

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"syscall"

	"github.com/arthurschuelter/plutus/internal/i18n"
)

// apiUnreachable reports whether err means the API could not be reached at
// all: nothing listening, the host unknown, or no answer in time. Errors the
// API itself returned are not included.
func apiUnreachable(err error) bool {
	if errors.Is(err, syscall.ECONNREFUSED) {
		return true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var urlErr *url.Error
	return errors.As(err, &urlErr) && urlErr.Timeout()
}

// errorText is the message a screen shows for err. When the API cannot be
// reached it says where it looked and how to start it, instead of the raw
// network error.
func errorText(ctx *appContext, err error) string {
	if !apiUnreachable(err) {
		return errorStyle.Render(err.Error())
	}
	tr := ctx.tr
	return errorStyle.Render(fmt.Sprintf(tr.T(i18n.APIUnreachable), ctx.apiURL)) + "\n" +
		mutedStyle.Render(tr.T(i18n.APIUnreachableHint))
}
