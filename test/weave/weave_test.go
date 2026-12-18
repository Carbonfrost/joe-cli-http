package weave_test

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Carbonfrost/joe-cli-http/internal/cmd/weave"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

// The weave integration tests run the real weave app in-process on a free
// local port, wait until it accepts connections, and then make real HTTP
// requests against it.
var _ = Describe("weave", Label("integration"), func() {

	Describe("serving routes", func() {
		var (
			site string
			h    *weaveHarness
		)

		BeforeEach(func() {
			site = newSite(map[string]string{
				"index.html":      "<h1>home</h1>",
				"a.txt":           "alpha",
				"sub/b.txt":       "beta",
				"nolisting/c.txt": "gamma",
			})
		})

		It("mounts a bare directory argument at its own path", func() {
			h = startWeave(site)
			DeferCleanup(h.Stop)

			Expect(h.Get(filepath.ToSlash(site) + "/sub/b.txt")).To(beResponse(http.StatusOK, Equal("beta")))
		})

		DescribeTable("examples",
			func(args func(site string) []string, path string, expected types.GomegaMatcher) {
				h = startWeave(args(site)...)
				DeferCleanup(h.Stop)

				Expect(h.Get(path)).To(expected, "weave %s; GET %s", strings.Join(h.Args, " "), path)
			},

			Entry("serves a file from a directory argument",
				dirArg, "/a.txt",
				beResponse(http.StatusOK, Equal("alpha")),
			),

			Entry("serves index.html for the directory root",
				dirArg, "/",
				beResponse(http.StatusOK, ContainSubstring("<h1>home</h1>")),
			),

			Entry("serves nested files",
				dirArg, "/sub/b.txt",
				beResponse(http.StatusOK, Equal("beta")),
			),

			Entry("returns 404 for a missing file",
				dirArg, "/missing.txt",
				beResponse(http.StatusNotFound, Not(BeEmpty())),
			),

			Entry("lists a directory without an index",
				dirArg, "/nolisting/",
				beResponse(http.StatusOK, ContainSubstring(`<a href="c.txt">`)),
			),

			Entry("serves a directory with --directory",
				func(site string) []string { return []string{"--directory", site} },
				"/a.txt",
				beResponse(http.StatusOK, Equal("alpha")),
			),

			Entry("mounts a directory on a route ending in a slash",
				func(site string) []string { return []string{"/static/:" + site} },
				"/static/sub/b.txt",
				beResponse(http.StatusOK, Equal("beta")),
			),

			Entry("redirects a route to its trailing slash form",
				func(site string) []string { return []string{"/static:" + site} },
				"/static",
				And(
					HaveField("StatusCode", http.StatusTemporaryRedirect),
					HaveField("Header", HaveKeyWithValue("Location", []string{"/static/"})),
				),
			),

			// A route without a trailing slash only matched exactly
			Entry("mounts a directory on a route",
				func(site string) []string { return []string{"/static:" + site} },
				"/static/sub/b.txt",
				beResponse(http.StatusOK, Equal("beta")),
			),

			Entry("mounts the file handler on a route",
				func(site string) []string { return []string{"-H", "/files:file,directory=" + site} },
				"/files/sub/b.txt",
				beResponse(http.StatusOK, Equal("beta")),
			),

			Entry("handler routes still match exactly",
				func(string) []string { return []string{"-H", "/ping:ping"} },
				"/ping/x",
				HaveField("StatusCode", http.StatusNotFound),
			),

			Entry("ping handler",
				func(string) []string { return []string{"-H", "/ping:ping"} },
				"/ping",
				beResponse(http.StatusOK, Equal("ping\n")),
			),

			Entry("echo handler reflects the request",
				func(string) []string { return []string{"-H", "/echo:echo"} },
				"/echo?q=1",
				beResponse(http.StatusOK, And(
					ContainSubstring(`"method":"GET"`),
					ContainSubstring(`"query":{"q":["1"]}`),
				)),
			),

			Entry("redirect handler defaults",
				func(string) []string { return []string{"-H", "/old:redirect"} },
				"/old",
				And(
					HaveField("StatusCode", http.StatusTemporaryRedirect),
					HaveField("Header", HaveKeyWithValue("Location", []string{"/"})),
				),
			),

			Entry("redirect handler with options",
				func(string) []string { return []string{"-H", "/old:redirect,to=/new,code=301"} },
				"/old",
				And(
					HaveField("StatusCode", http.StatusMovedPermanently),
					HaveField("Header", HaveKeyWithValue("Location", []string{"/new"})),
				),
			),

			Entry("handlers and directories together",
				func(site string) []string { return []string{"-H", "/ping:ping", ":" + site} },
				"/a.txt",
				beResponse(http.StatusOK, Equal("alpha")),
			),
		)
	})
})

func dirArg(site string) []string {
	return []string{":" + site}
}

type weaveHarness struct {
	Args   []string
	Addr   string
	Stdout *bytes.Buffer
	Stderr *bytes.Buffer

	cancel context.CancelFunc
	done   chan struct{}
	err    error
	once   sync.Once
	client *http.Client
}

type response struct {
	StatusCode int
	Header     http.Header
	Body       string
}

// startWeave starts weave with args plus --addr bound to a free port, and
// waits until the server accepts connections.
func startWeave(args ...string) *weaveHarness {
	GinkgoHelper()

	h := &weaveHarness{
		Args:   args,
		Addr:   freeAddr(),
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
		done:   make(chan struct{}),
		client: &http.Client{
			// Report redirects rather than following them
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
			Timeout: 5 * time.Second,
		},
	}

	app := weave.NewApp()
	app.Stdout = h.Stdout
	app.Stderr = h.Stderr

	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel

	argv := append([]string{"weave", "--addr", h.Addr}, args...)
	go func() {
		defer GinkgoRecover()
		defer close(h.done)
		h.err = app.RunContext(ctx, argv...)
	}()

	Eventually(func() error {
		select {
		case <-h.done:
			return StopTrying("weave exited before listening").Wrap(h.err)
		default:
		}
		conn, err := net.DialTimeout("tcp", h.Addr, 100*time.Millisecond)
		if err == nil {
			conn.Close()
		}
		return err
	}).WithTimeout(5 * time.Second).WithPolling(20 * time.Millisecond).Should(Succeed())

	return h
}

// Stop cancels the app context and waits for weave to shut down, returning
// the error from the app.
func (h *weaveHarness) Stop() error {
	GinkgoHelper()

	h.once.Do(func() {
		h.cancel()
		Eventually(h.done).WithTimeout(10*time.Second).Should(BeClosed(), "weave did not shut down")
	})
	return h.err
}

// URL returns the absolute URL for path on the running server
func (h *weaveHarness) URL(path string) string {
	return "http://" + h.Addr + path
}

// Get requests path from the running server
func (h *weaveHarness) Get(path string) response {
	GinkgoHelper()

	resp, err := h.client.Get(h.URL(path))
	Expect(err).NotTo(HaveOccurred())
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	Expect(err).NotTo(HaveOccurred())

	return response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       string(body),
	}
}

func beResponse(status int, body types.GomegaMatcher) types.GomegaMatcher {
	return And(
		HaveField("StatusCode", status),
		HaveField("Body", body),
	)
}

func freeAddr() string {
	GinkgoHelper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	defer l.Close()
	return l.Addr().String()
}

func newSite(files map[string]string) string {
	GinkgoHelper()

	dir := GinkgoT().TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
	return dir
}
