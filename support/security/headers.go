package security

import "go.laravel.com/web"

// Headers adds the security headers Laravel doesn't set by default.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)

	res.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	res.Header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	res.Header.Set("X-Permitted-Cross-Domain-Policies", "none")

	return res
}
