package rug_test

import (
	"bytes"
	"context"
	"strings"

	"github.com/Carbonfrost/joe-cli-http/internal/cmd/rug"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

var _ = Describe("rug", Label("integration"), func() {

	var runTestCase = func(tc testCase) (out string, stderrstr string, err error) {
		var stdout bytes.Buffer
		var stderr bytes.Buffer

		app := rug.NewApp()
		app.Stdout = &stdout
		app.Stderr = &stderr

		err = app.RunContext(context.Background(), tc.Args()...)

		return strings.TrimSpace(stdout.String()), strings.TrimSpace(stderr.String()), err
	}

	var assertTestCase = func(tc testCase) {
		out, stderr, err := runTestCase(tc)

		Expect(err).NotTo(HaveOccurred(), stderr)
		Expect(out).To(tc.expected, "command %s: did not match %s,", tc.String(), tc.expected)
	}

	DescribeTable("core cases",
		func(tc testCase) {
			assertTestCase(tc)
		},

		Entry("simple string", testCase{
			template: "https://example.com/{name}",
			expected: Equal("https://example.com/alice"),
			args: []string{
				"-Tname=alice",
			},
		}),

		Entry("encoding reserved chars", testCase{
			template: "https://example.com/{path}",
			expected: Equal("https://example.com/request%2Fpath"),
			args: []string{
				"-Tpath=request/path",
			},
		}),

		Entry("multiple vars", testCase{
			template: "https://example.com/{user}/{repo}",
			expected: Equal("https://example.com/octo/cat"),
			args:     []string{"-Tuser=octo", "-Trepo=cat"},
		}),

		Entry("array exploded", testCase{
			template: "https://example.com{/path*}",
			expected: Equal("https://example.com/a/b"),
			args:     []string{"-Tarray,path=a", "-Tarray,path=b"},
		}),

		Entry("map exploded", testCase{
			template: "https://example.com/{?q*}",
			expected: And(
				HavePrefix("https://example.com/?"),
				ContainSubstring("foo=bar"),
				ContainSubstring("baz=qux"),
			),
			args: []string{
				"-Tmap,q=foo=bar",
				"-Tmap,q=baz=qux",
			},
		}),
	)

	DescribeTable("edge cases: empty and missing values", func(tc testCase) {
		assertTestCase(tc)
	},
		Entry("missing variable", testCase{
			template: "https://example.com/{name}",
			expected: Equal("https://example.com/"),
		}),

		Entry("empty string", testCase{
			template: "https://example.com/{name}",
			expected: Equal("https://example.com/"),
			args:     []string{"-Tname="},
		}),

		Entry("empty array (no expansion)", testCase{
			template: "https://example.com{/path*}",
			expected: Equal("https://example.com"),
		}),

		Entry("empty map (no query)", testCase{
			template: "https://example.com{?q*}",
			expected: Equal("https://example.com"),
		}),
	)

	DescribeTable("edge cases: encoding and special characters", func(tc testCase) {
		assertTestCase(tc)
	},
		Entry("space encoding", testCase{
			template: "https://example.com/{name}",
			expected: Equal("https://example.com/a%20b"),
			args:     []string{"-T", `name=a b`},
		}),

		Entry("unicode encoding", testCase{
			template: "https://example.com/{name}",
			expected: Equal("https://example.com/%E2%9C%93"),
			args:     []string{"-T", `name=✓`},
		}),

		Entry("reserved expansion keeps slash", testCase{
			template: "https://example.com/{+path}",
			expected: Equal("https://example.com/a/b"),
			args:     []string{"-Tpath=a/b"},
		}),
	)

	DescribeTable("edge cases: duplicates and overrides", func(tc testCase) {
		assertTestCase(tc)
	},
		Entry("duplicate scalar uses last", testCase{
			template: "https://example.com/{name}",
			expected: Equal("https://example.com/bob"),
			args:     []string{"-Tname=alice", "-Tname=bob"},
		}),

		Entry("array preserves order", testCase{
			template: "https://example.com{/path*}",
			expected: Equal("https://example.com/first/second/third"),
			args: []string{"-Tarray,path=first",
				"-Tarray,path=second",
				"-Tarray,path=third"},
		}),
	)

	DescribeTable("edge cases: modifiers", func(tc testCase) {
		assertTestCase(tc)
	},
		Entry("prefix longer than string", testCase{
			template: "https://example.com/{name:10}",
			expected: Equal("https://example.com/alice"),
			args:     []string{"-Tname=alice"},
		}),

		Entry("prefix exact length", testCase{
			template: "https://example.com/{name:5}",
			expected: Equal("https://example.com/alice"),
			args:     []string{"-Tname=alice"},
		}),

		Entry("prefix shorter", testCase{
			template: "https://example.com/{name:3}",
			expected: Equal("https://example.com/ali"),
			args:     []string{"-Tname=alice"},
		}),
	)

	It("edge cases: malformed input (expected failures)", func() {
		_, _, err := runTestCase(testCase{
			template: "https://example.com/{name",
			args:     []string{"-Tname=alice"},
		})

		Expect(err).To(MatchError("malformed template"))
	})

})

type testCase struct {
	template string
	expected types.GomegaMatcher
	args     []string
}

func (t testCase) Args() []string {
	return append([]string{"rug", t.template}, t.args...)
}

func (t testCase) String() string {
	return strings.Join(t.Args(), " ")
}
