package wig_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/Carbonfrost/joe-cli-http/httpserver"
	"github.com/Carbonfrost/joe-cli-http/internal/cmd/wig"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

// The wig integration tests run the real wig app in-process against a local
// echo server.  The echo server reflects the request it received as JSON, so
// the tests assert on what actually went over the wire rather than on
// internal client state.
var _ = Describe("wig", Label("integration"), func() {

	var h *wigHarness

	BeforeEach(func() {
		h = newWigHarness(httpserver.NewEchoHandler(true))
		DeferCleanup(h.Close)
	})

	DescribeTable("request construction",
		func(tc wigCase) {
			res := h.Run(tc.args...)

			Expect(res.Err).NotTo(HaveOccurred(), res.Stderr)
			Expect(res.Echo()).To(tc.expected, "command %s", res.Command)
		},

		Entry("defaults to GET", wigCase{
			args:     []string{"{url}/"},
			expected: HaveField("Method", "GET"),
		}),

		Entry("sends default user agent", wigCase{
			args: []string{"{url}/"},
			expected: HaveField("Header", HaveKeyWithValue(
				"User-Agent", ConsistOf(HavePrefix("Go-http-client/1.1 (wig/")),
			)),
		}),

		Entry("method from -X", wigCase{
			args:     []string{"-X", "DELETE", "{url}/"},
			expected: HaveField("Method", "DELETE"),
		}),

		Entry("custom header", wigCase{
			args:     []string{"-H", "X-Custom", "value", "{url}/"},
			expected: HaveField("Header", HaveKeyWithValue("X-Custom", []string{"value"})),
		}),

		Entry("user agent override", wigCase{
			args:     []string{"-A", "agent/1.0", "{url}/"},
			expected: HaveField("Header", HaveKeyWithValue("User-Agent", []string{"agent/1.0"})),
		}),

		Entry("--json sets Accept", wigCase{
			args:     []string{"--json", "{url}/"},
			expected: HaveField("Header", HaveKeyWithValue("Accept", []string{"application/json"})),
		}),

		Entry("query string from -Q", wigCase{
			args: []string{"-Q", "a", "1", "-Q", "b", "2", "{url}/path"},
			expected: And(
				HaveField("Query", HaveKeyWithValue("a", []string{"1"})),
				HaveField("Query", HaveKeyWithValue("b", []string{"2"})),
			),
		}),

		Entry("query string preserved from URL", wigCase{
			args:     []string{"{url}/path?x=y"},
			expected: HaveField("Query", HaveKeyWithValue("x", []string{"y"})),
		}),

		Entry("URI template expansion with -T", wigCase{
			args:     []string{"-Tuser=octo", "-Trepo=cat", "{url}/{user}/{repo}"},
			expected: HaveField("URL", "/octo/cat"),
		}),

		Entry("basic auth from -u", wigCase{
			args: []string{"-u", "alice:secret", "{url}/"},
			expected: HaveField("Header", HaveKeyWithValue(
				"Authorization", []string{"Basic YWxpY2U6c2VjcmV0"},
			)),
		}),

		Entry("request ID with explicit value", wigCase{
			args:     []string{"--request-id=abc123", "{url}/"},
			expected: HaveField("Header", HaveKeyWithValue("X-Request-Id", []string{"abc123"})),
		}),

		Entry("raw body from -d implies POST", wigCase{
			args: []string{"-d", `{"name":"alice"}`, "{url}/"},
			expected: And(
				HaveField("Method", "POST"),
				HaveField("JSON", HaveKeyWithValue("name", "alice")),
			),
		}),

		Entry("raw body with explicit Content-Type header", wigCase{
			args: []string{"-d", `{"name":"alice"}`, "-H", "Content-Type", "application/json", "{url}/"},
			expected: And(
				HaveField("Header", HaveKeyWithValue("Content-Type", []string{"application/json"})),
				HaveField("JSON", HaveKeyWithValue("name", "alice")),
			),
		}),

		// Fix for --json-content with -d dropped the body
		Entry("raw JSON body with --json-content", wigCase{
			args: []string{"--json-content", "-d", `{"name": "alice"}`, "{url}/"},
			expected: And(
				HaveField("Header", HaveKeyWithValue("Content-Type", []string{"application/json"})),
				HaveField("JSON", HaveKeyWithValue("name", "alice")),
				// sha1 of the exact bytes given to -d: sent verbatim, not re-encoded
				HaveField("Body.SHA1", "d2036c98e39b5a917becb3a6f8056381972c0765"),
			),
		}),

		Entry("raw JSON body with --json-content after -d", wigCase{
			args: []string{"-d", `{"name": "alice"}`, "--json-content", "{url}/"},
			expected: And(
				HaveField("Header", HaveKeyWithValue("Content-Type", []string{"application/json"})),
				HaveField("JSON", HaveKeyWithValue("name", "alice")),
			),
		}),

		// Fix for -F sent the field name as its value
		Entry("JSON body from -F", wigCase{
			args:     []string{"--body-content=json", "-F", "name=alice", "{url}/"},
			expected: HaveField("JSON", HaveKeyWithValue("name", "alice")),
		}),

		Entry("form body from -F defaults to URL-encoded", wigCase{
			args: []string{"-F", "name=alice", "{url}/"},
			expected: And(
				HaveField("Method", "POST"),
				HaveField("Header", HaveKeyWithValue("Content-Type", []string{"application/x-www-form-urlencoded"})),
				HaveField("Form", HaveKeyWithValue("name", []string{"alice"})),
			),
		}),

		Entry("multipart form body from -F", wigCase{
			args: []string{"--body-content=multipart", "-F", "name=alice", "{url}/"},
			expected: And(
				HaveField("Header", HaveKeyWithValue("Content-Type", ConsistOf(HavePrefix("multipart/form-data; boundary=")))),
				HaveField("Form", HaveKeyWithValue("name", []string{"alice"})),
			),
		}),

		Entry("urlencoded form body from -F", wigCase{
			args: []string{"--body-content=urlencoded", "-F", "name=alice", "-F", "role=admin", "{url}/"},
			expected: And(
				HaveField("Form", HaveKeyWithValue("name", []string{"alice"})),
				HaveField("Form", HaveKeyWithValue("role", []string{"admin"})),
			),
		}),
	)

	It("reports an unsupported body content conversion", func() {
		res := h.Run("-d", "a=b", "--body-content=urlencoded", "{url}/")

		Expect(res.Err).To(MatchError(ContainSubstring("conversion not supported")))
	})
})

type wigHarness struct {
	Server *httptest.Server
}

type wigResult struct {
	Command string
	Stdout  string
	Stderr  string
	Err     error
}

type echoedRequest struct {
	Method string              `json:"method"`
	URL    string              `json:"url"`
	Header map[string][]string `json:"headers"`
	Query  map[string][]string `json:"query"`
	JSON   any                 `json:"json"`
	Form   map[string][]string `json:"form"`
	Body   struct {
		SHA1 string `json:"sha1"`
	} `json:"body"`
	Errors []string `json:"errors"`
}

type wigCase struct {
	args     []string
	expected types.GomegaMatcher
}

func newWigHarness(handler http.Handler) *wigHarness {
	return &wigHarness{
		Server: httptest.NewServer(handler),
	}
}

func (h *wigHarness) Close() {
	h.Server.Close()
}

// Run executes wig with the given arguments.  The placeholder {url} is
// replaced with the base URL of the test server in each argument.
func (h *wigHarness) Run(args ...string) wigResult {
	var stdout, stderr bytes.Buffer

	argv := []string{"wig"}
	for _, a := range args {
		argv = append(argv, strings.ReplaceAll(a, "{url}", h.Server.URL))
	}

	app := wig.NewApp()
	app.Stdout = &stdout
	app.Stderr = &stderr

	err := app.RunContext(context.Background(), argv...)
	return wigResult{
		Command: strings.Join(argv, " "),
		Stdout:  strings.TrimSpace(stdout.String()),
		Stderr:  strings.TrimSpace(stderr.String()),
		Err:     err,
	}
}

// Echo decodes stdout as the echo server's reflected request.
func (r wigResult) Echo() echoedRequest {
	GinkgoHelper()

	var e echoedRequest
	Expect(json.Unmarshal([]byte(r.Stdout), &e)).To(Succeed(), "stdout was not echo JSON: %q", r.Stdout)
	Expect(e.Errors).To(BeEmpty(), "echo server reported errors")
	return e
}
