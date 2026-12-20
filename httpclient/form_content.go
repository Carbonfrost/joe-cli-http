// Copyright 2022, 2026 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package httpclient

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/url"
	"strings"
)

// FormDataContent is form data that is sent URL-encoded.  (Multipart
// encoding when files are set is not yet supported.)
type FormDataContent struct {
	URLEncodedFormDataContent
}

// MultipartFormDataContent is form data sent as multipart/form-data
type MultipartFormDataContent struct {
	formValues
	boundary string
}

// URLEncodedFormDataContent is form data sent as application/x-www-form-urlencoded
type URLEncodedFormDataContent struct {
	formValues
}

type formValues struct {
	values url.Values
}

func (c *formValues) Query() (url.Values, error) {
	return c.values, nil
}

func (c *formValues) Set(name, value string) error {
	if c.values == nil {
		c.values = url.Values{}
	}
	c.values.Add(name, value)
	return nil
}

func (c *FormDataContent) SetFile(name, file io.Reader) error {
	panic("not impl")
}

func (c *MultipartFormDataContent) SetFile(name, file io.Reader) error {
	panic("not impl")
}

func (c *MultipartFormDataContent) ContentType() string {
	return "multipart/form-data; boundary=" + c.ensureBoundary()
}

func (c *MultipartFormDataContent) Read() io.Reader {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.SetBoundary(c.ensureBoundary())

	for name, values := range c.values {
		for _, v := range values {
			_ = w.WriteField(name, v)
		}
	}
	_ = w.Close()
	return &buf
}

func (c *MultipartFormDataContent) ensureBoundary() string {
	if c.boundary == "" {
		c.boundary = multipart.NewWriter(io.Discard).Boundary()
	}
	return c.boundary
}

func (c *URLEncodedFormDataContent) SetFile(name, file io.Reader) error {
	panic("not impl")
}

func (c *URLEncodedFormDataContent) ContentType() string {
	return "application/x-www-form-urlencoded"
}

func (c *URLEncodedFormDataContent) Read() io.Reader {
	return strings.NewReader(c.values.Encode())
}
