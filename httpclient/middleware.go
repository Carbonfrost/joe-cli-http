// Copyright 2025 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package httpclient

import (
	"fmt"
	"net/http"
)

// Middleware provides logic that intercepts and processes each
// request. The next function should be called to continue the middleware
// pipeline.
type Middleware interface {
	Handle(req *http.Request, next func(*http.Request) error) error
}

// MiddlewareFunc implements [Middleware] as a function which
// implements the solitary corresponding method of the interface
// and automatically delegates to the next middleware.
type MiddlewareFunc func(req *http.Request) error

type compositeMiddleware []Middleware

// ComposeMiddleware creates middleware from a list
func ComposeMiddleware(mw ...Middleware) Middleware {
	withoutNil := make([]Middleware, 0, len(mw))
	for _, item := range mw {
		if item != nil {
			withoutNil = append(withoutNil, item)
		}
	}
	return compositeMiddleware(withoutNil)
}

func emptyMiddlewareImpl(*http.Request) error {
	return nil
}

// WithMethod sets the specified method.  The value may be:
//   - string
//   - func()string
//   - func(*http.Request)(string, error).
//
// Other types result in an error.
func WithMethod(method any) Middleware {
	return MiddlewareFunc(func(r *http.Request) error {
		switch v := method.(type) {
		case string:
			r.Method = v
		case func() string:
			r.Method = v()
		case func(*http.Request) (string, error):
			mv, err := v(r)
			if err != nil {
				return err
			}
			r.Method = mv
		default:
			return fmt.Errorf("unexpected type for method %T", method)
		}
		return nil
	})
}

// WithHeader sets the specified header.  The value may be:
//   - string
//   - []string
//   - func()string
//   - func()[]string.
//   - func(*http.Request)(string, error).
//   - func(*http.Request)([]string, error).
//
// Other types using their default string format.
func WithHeader(name string, value any) Middleware {
	return MiddlewareFunc(func(r *http.Request) (err error) {
		var headerValue []string
		switch v := value.(type) {
		case string:
			headerValue = []string{v}
		case []string:
			headerValue = v
		case func() string:
			headerValue = []string{v()}
		case func() []string:
			headerValue = v()
		case func(*http.Request) (string, error):
			hv, err := v(r)
			if err != nil {
				return err
			}
			headerValue = []string{hv}
		case func(*http.Request) ([]string, error):
			headerValue, err = v(r)
			if err != nil {
				return
			}
		default:
			headerValue = []string{fmt.Sprint(v)}
		}

		ensureHeader(r)[http.CanonicalHeaderKey(name)] = headerValue
		return
	})
}

// WithHeaders sets the specified headers.
func WithHeaders(headers http.Header) Middleware {
	return MiddlewareFunc(func(r *http.Request) error {
		to := ensureHeader(r)
		for k, v := range headers {
			to[http.CanonicalHeaderKey(k)] = v
		}
		return nil
	})
}

func setupBodyContent(c *Client) MiddlewareFunc {
	return func(r *http.Request) error {
		if len(c.bodyForm) > 0 {
			c.ensureBodyContent()
		}
		if c.BodyContent != nil {
			for _, k := range c.bodyForm {
				err := c.BodyContent.Set(k.Name, k.Value)
				if err != nil {
					return err
				}
			}
			if ensureHeader(r).Get("Content-Type") == "" {
				if ct := c.BodyContent.ContentType(); ct != "" {
					r.Header.Set("Content-Type", ct)
				}
			}
			r.Body = wrapReader(c.BodyContent.Read())
		}
		return nil
	}
}

func setupQueryString(c *Client) MiddlewareFunc {
	return func(r *http.Request) error {
		query := r.URL.Query()
		for k, v := range c.queryString {
			query[k] = append(query[k], v...)
		}

		r.URL.RawQuery = query.Encode()
		return nil
	}
}

func processAuth(c *Client) MiddlewareFunc {
	return func(r *http.Request) error {
		return c.applyAuth(r)
	}
}

func (f MiddlewareFunc) Handle(req *http.Request, next func(*http.Request) error) error {
	if f == nil {
		return next(req)
	}
	err := f(req)
	if err != nil {
		return err
	}
	if next == nil {
		return nil
	}
	return next(req)
}

func (c compositeMiddleware) Handle(req *http.Request, next func(*http.Request) error) error {
	if next == nil {
		next = emptyMiddlewareImpl
	}

	// Once each middleware in the composite has been processed, the pipeline
	// continues with next so that composites can nest within each other
	yielders := make([]func(*http.Request) error, len(c))
	yielderThunk := func(i int) func(*http.Request) error {
		if i >= len(yielders) || yielders[i] == nil {
			return next
		}
		return yielders[i]
	}

	for ik := range c {
		i := ik
		yielders[i] = func(r *http.Request) error {
			return c[i].Handle(r, yielderThunk(i+1))
		}
	}

	return yielderThunk(0)(req)
}
