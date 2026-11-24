package api

import (
	"context"
	"net/http"

	"github.com/dembygenesis/spine/pkg/observe"

	"github.com/danielgtaylor/huma/v2"
)

// Middleware is a Huma operation middleware.
type Middleware = func(ctx huma.Context, next func(huma.Context))

// Caller is who is calling.
type Caller struct {
	UserID string
}

type callerKey struct{}

// CallerFromContext is the authenticated caller, or nil on an ungated route.
func CallerFromContext(ctx context.Context) *Caller {
	c, _ := ctx.Value(callerKey{}).(*Caller)
	return c
}

// MwAuth requires a valid token and puts the caller on the context. It proves
// identity only, never where the caller may act.
func (m *Mux) MwAuth() Middleware {
	return func(ctx huma.Context, next func(huma.Context)) {
		userID, err := m.auther.Authenticate(ctx.Header("Authorization"))
		if err != nil {
			m.reject(ctx, http.StatusUnauthorized, "authentication required", err)
			return
		}
		next(huma.WithValue(ctx, callerKey{}, &Caller{UserID: userID}))
	}
}

// reject writes an error response from middleware and logs it, the same as a
// handler's error through Err.
func (m *Mux) reject(ctx huma.Context, status int, msg string, err error) {
	m.logger.Error(ctx.Context(), msg, err, observe.F("status", status))
	_ = huma.WriteErr(m.huma, ctx, status, msg) // the response is already committed; nothing to do on failure
}
