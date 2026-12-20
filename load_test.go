package env_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/aileron-projects/go-env"
	"github.com/aileron-projects/go-tester"
)

// errReader is an [io.Reader] that always returns the error.
type errReader struct {
	err error
}

func (r errReader) Read([]byte) (int, error) {
	return 0, r.err
}

// unsetenv unsets the environment variables during the test.
// The original values are restored after the test.
func unsetenv(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "") // Register restoring the original value.
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoad(t *testing.T) {
	t.Run("assignment is set only if defined", func(t *testing.T) {
		unsetenv(t, "TEST_LOAD_ASSIGN_HOST", "TEST_LOAD_ASSIGN_FOO", "TEST_LOAD_ASSIGN_URL")
		txt := `
		TEST_LOAD_ASSIGN_FOO=
		TEST_LOAD_ASSIGN_URL=http://${TEST_LOAD_ASSIGN_HOST:=localhost}/${TEST_LOAD_ASSIGN_FOO:=foo}
		`
		got, err := env.LoadReaders(bytes.NewReader([]byte(txt)))
		want := map[string]string{"TEST_LOAD_ASSIGN_FOO": "foo", "TEST_LOAD_ASSIGN_URL": "http://localhost/foo"}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		_, ok := os.LookupEnv("TEST_LOAD_ASSIGN_HOST")
		tester.AssertEqual(t, false, ok)
	})
	t.Run("directory", func(t *testing.T) {
		got, err := env.Load("testdata")
		tester.AssertDeepEqual(t, nil, got)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("empty", func(t *testing.T) {
		got, err := env.Load("testdata/empty.txt")
		want := map[string]string{}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("non empty", func(t *testing.T) {
		got, err := env.Load("testdata/comment.txt")
		want := map[string]string{"FOO": "foo"}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("multiple files", func(t *testing.T) {
		got, err := env.Load("testdata/single-line-foo.txt", "testdata/single-line-bar.txt")
		want := map[string]string{"FOO": "foo", "BAR": "bar"}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("duplication", func(t *testing.T) {
		got, err := env.Load("testdata/single-line-foo.txt", "testdata/single-line-bar.txt", "testdata/single-line-override.txt")
		want := map[string]string{"FOO": "foooo", "BAR": "baaar", "BAZ": "baz"}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("env subst error", func(t *testing.T) {
		got, err := env.Load("testdata/env-subst-error.txt")
		tester.AssertDeepEqual(t, nil, got)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("read file error", func(t *testing.T) {
		got, err := env.Load("testdata/not-exist.txt")
		tester.AssertDeepEqual(t, nil, got)
		tester.AssertEqualErr(t, &env.Error{Type: "load"}, err)
	})
}

func TestLoadReader(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		f, err := os.Open("testdata/empty.txt")
		tester.AssertEqualErr(t, nil, err)
		got, err := env.LoadReaders(f)
		want := map[string]string{}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("non empty", func(t *testing.T) {
		f, err := os.Open("testdata/comment.txt")
		tester.AssertEqualErr(t, nil, err)
		got, err := env.LoadReaders(f)
		want := map[string]string{"FOO": "foo"}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("multiple files", func(t *testing.T) {
		f1, err := os.Open("testdata/single-line-foo.txt")
		tester.AssertEqualErr(t, nil, err)
		f2, err := os.Open("testdata/single-line-bar.txt")
		tester.AssertEqualErr(t, nil, err)
		got, err := env.LoadReaders(f1, f2)
		tester.AssertEqualErr(t, nil, err)
		want := map[string]string{"FOO": "foo", "BAR": "bar"}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("duplication", func(t *testing.T) {
		f1, err := os.Open("testdata/single-line-foo.txt")
		tester.AssertEqualErr(t, nil, err)
		f2, err := os.Open("testdata/single-line-bar.txt")
		tester.AssertEqualErr(t, nil, err)
		f3, err := os.Open("testdata/single-line-override.txt")
		tester.AssertEqualErr(t, nil, err)
		got, err := env.LoadReaders(f1, f2, f3)
		tester.AssertEqualErr(t, nil, err)
		want := map[string]string{"FOO": "foooo", "BAR": "baaar", "BAZ": "baz"}
		for k, v := range want {
			tester.AssertEqual(t, v, os.Getenv(k))
		}
		tester.AssertDeepEqual(t, want, got)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("env subst error", func(t *testing.T) {
		f, err := os.Open("testdata/env-subst-error.txt")
		tester.AssertEqualErr(t, nil, err)
		got, err := env.LoadReaders(f)
		tester.AssertDeepEqual(t, nil, got)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
}

func TestParse(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		txt := ``
		m, err := env.Parse([]byte(txt))
		want := map[string]string{}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("basic syntax", func(t *testing.T) {
		txt := `
		abcdefghijklmnopqrstuvwxyz = ok
		ABCDEFGHIJKLMNOPQRSTUVWXYZ = OK
		1234567890 = ok
		test_underscore = ok
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"abcdefghijklmnopqrstuvwxyz": "ok",
			"ABCDEFGHIJKLMNOPQRSTUVWXYZ": "OK",
			"1234567890":                 "ok",
			"test_underscore":            "ok",
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("comment", func(t *testing.T) {
		txt := `
		# comment line
		FOO=foo # inline comment
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "foo"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("comment after tab", func(t *testing.T) {
		txt := "TAB=foo\t# comment\nTABS=foo \t # comment\nQUOTED=\"foo\"\t# comment\n"
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"TAB": "foo", "TABS": "foo", "QUOTED": "foo"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("empty value with comment", func(t *testing.T) {
		txt := "SPACE= # comment\nTAB=\t# comment\nAROUND = # comment\nEMPTY=\n"
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"SPACE": "", "TAB": "", "AROUND": "", "EMPTY": ""}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("leading spaces of value", func(t *testing.T) {
		txt := "NONE= foo\nDOUBLE= \" foo\"\nSINGLE=\t' foo'\n"
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"NONE": "foo", "DOUBLE": " foo", "SINGLE": " foo"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("trailing spaces before comment", func(t *testing.T) {
		txt := `
		NONE=foo  # comment
		DOUBLE="foo " # comment
		SINGLE='foo	' # comment
		MIXED="foo "bar  # comment
		ESCAPED=foo\  # comment
		ESCAPED_TAB="foo\t" # comment
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"NONE":        "foo",
			"DOUBLE":      "foo ",
			"SINGLE":      "foo\t",
			"MIXED":       "foo bar",
			"ESCAPED":     "foo ",
			"ESCAPED_TAB": "foo\t",
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("sharp in quotations", func(t *testing.T) {
		txt := `
		DOUBLE_HEAD="#abc"
		DOUBLE_MIDDLE="ab#c"
		DOUBLE_TAIL="abc#"
		DOUBLE_SPACE="ab #c"
		SINGLE_HEAD='#abc'
		SINGLE_MIDDLE='ab#c'
		SINGLE_TAIL='abc#'
		SINGLE_SPACE='ab #c'
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"DOUBLE_HEAD":   "#abc",
			"DOUBLE_MIDDLE": "ab#c",
			"DOUBLE_TAIL":   "abc#",
			"DOUBLE_SPACE":  "ab #c",
			"SINGLE_HEAD":   "#abc",
			"SINGLE_MIDDLE": "ab#c",
			"SINGLE_TAIL":   "abc#",
			"SINGLE_SPACE":  "ab #c",
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("sharp in multiline", func(t *testing.T) {
		txt := `
		FOO="
		one # not a comment
		two
		" # comment
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "one # not a commenttwo"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("sharp without space", func(t *testing.T) {
		txt := `
		HEAD=#abc
		MIDDLE=ab#c
		TAIL=abc#
		AFTER_QUOTE="ab"#c
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"HEAD":        "#abc",
			"MIDDLE":      "ab#c",
			"TAIL":        "abc#",
			"AFTER_QUOTE": "ab#c",
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("sharp in quotations does not affect next line", func(t *testing.T) {
		txt := `
		PASS="p#ss"
		MSG="hello
		C=3
		`
		m, err := env.Parse([]byte(txt))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("assignment does not call os.Setenv", func(t *testing.T) {
		unsetenv(t, "TEST_PARSE_ASSIGN_A", "TEST_PARSE_ASSIGN_B", "TEST_PARSE_ASSIGN_C")
		txt := `
		A=${TEST_PARSE_ASSIGN_A:=a}
		B=${TEST_PARSE_ASSIGN_B=b}
		C=${TEST_PARSE_ASSIGN_A}${TEST_PARSE_ASSIGN_B}
		# ${TEST_PARSE_ASSIGN_C:=c}
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"A": "a", "B": "b", "C": "ab"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
		for _, k := range []string{"TEST_PARSE_ASSIGN_A", "TEST_PARSE_ASSIGN_B", "TEST_PARSE_ASSIGN_C"} {
			_, ok := os.LookupEnv(k)
			tester.AssertEqual(t, false, ok)
		}
	})
	t.Run("assignment to defined variable", func(t *testing.T) {
		unsetenv(t, "TEST_PARSE_DEF_A", "TEST_PARSE_DEF_B")
		txt := `
		TEST_PARSE_DEF_A=
		BAR=${TEST_PARSE_DEF_A:=def}
		BAZ=${TEST_PARSE_DEF_A}
		TEST_PARSE_DEF_B=
		QUX=${TEST_PARSE_DEF_B=def}
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"TEST_PARSE_DEF_A": "def", "BAR": "def", "BAZ": "def", "TEST_PARSE_DEF_B": "", "QUX": ""}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("assignment before definition", func(t *testing.T) {
		unsetenv(t, "TEST_PARSE_BEFORE")
		txt := `
		BAR=${TEST_PARSE_BEFORE:=def}
		TEST_PARSE_BEFORE=foo
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"TEST_PARSE_BEFORE": "foo", "BAR": "def"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("assignment in multiline", func(t *testing.T) {
		unsetenv(t, "TEST_PARSE_ASSIGN_M")
		txt := `
		FOO="
		${TEST_PARSE_ASSIGN_M:=one}
		${TEST_PARSE_ASSIGN_M}
		"
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "oneone"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
		_, ok := os.LookupEnv("TEST_PARSE_ASSIGN_M")
		tester.AssertEqual(t, false, ok)
	})
	t.Run("resolved values are inserted literally", func(t *testing.T) {
		t.Setenv("TEST_PARSE_LIT_HASH", "a #b")
		t.Setenv("TEST_PARSE_LIT_QUOTE", `x"y'z`)
		t.Setenv("TEST_PARSE_LIT_ESC", `p\nq`)
		t.Setenv("TEST_PARSE_LIT_SPACE", "s ")
		txt := `
		HASH=${TEST_PARSE_LIT_HASH}
		QUOTE=${TEST_PARSE_LIT_QUOTE}
		ESC=${TEST_PARSE_LIT_ESC}
		SPACE=${TEST_PARSE_LIT_SPACE} # comment
		WORD=${TEST_PARSE_LIT_UNDEF:-'a #b'}
		NEXT=next
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"HASH":  "a #b",
			"QUOTE": `x"y'z`,
			"ESC":   `p\nq`,
			"SPACE": "s ",
			"WORD":  "a #b",
			"NEXT":  "next",
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("expressions in single quotations", func(t *testing.T) {
		t.Setenv("TEST_PARSE_QUOTE", "abc")
		txt := `
		SINGLE='${TEST_PARSE_QUOTE}'
		MIXED='${TEST_PARSE_QUOTE}'${TEST_PARSE_QUOTE}"${TEST_PARSE_QUOTE}"
		MULTI='
		${TEST_PARSE_QUOTE}
		'
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"SINGLE": "${TEST_PARSE_QUOTE}",
			"MIXED":  "${TEST_PARSE_QUOTE}abcabc",
			"MULTI":  "${TEST_PARSE_QUOTE}",
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("quotations and escapes in expressions", func(t *testing.T) {
		t.Setenv("TEST_PARSE_QUOTE", "abc")
		txt := `
		DOUBLE="${TEST_PARSE_QUOTE}"
		WORD1="${TEST_PARSE_QUOTE_UNDEF:-"a b"}"
		WORD2=${TEST_PARSE_QUOTE_UNDEF:-'a #b'}
		WORD3=${TEST_PARSE_QUOTE_UNDEF:-\$\\}
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"DOUBLE": "abc",
			"WORD1":  "a b",
			"WORD2":  "a #b",
			"WORD3":  `$\`,
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("expressions are not resolved in comments", func(t *testing.T) {
		unsetenv(t, "TEST_PARSE_CMT_UNDEF", "TEST_PARSE_CMT_SIDE")
		txt := `
		# ${TEST_PARSE_CMT_UNDEF:?required}
		# ${TEST_PARSE_CMT_SIDE:=side}
		FOO=foo # ${TEST_PARSE_CMT_UNDEF:?required}
		BAR=${TEST_PARSE_CMT_SIDE}
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "foo", "BAR": ""}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("escaped and incomplete expressions", func(t *testing.T) {
		t.Setenv("TEST_PARSE_ESC", "abc")
		txt := `
		ESC1=\$\{TEST_PARSE_ESC\}
		ESC2=\${TEST_PARSE_ESC}
		DOLLAR=$5 $ ${
		OPEN=${TEST_PARSE_ESC
		CLOSE=${TEST_PARSE_ESC}}
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{
			"ESC1":   "${TEST_PARSE_ESC}",
			"ESC2":   "${TEST_PARSE_ESC}",
			"DOLLAR": "$5 $ ${",
			"OPEN":   "${TEST_PARSE_ESC",
			"CLOSE":  "abc}",
		}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("nested expressions", func(t *testing.T) {
		t.Setenv("TEST_PARSE_NEST_N", "abc")
		txt := `
		SUFFIX=N
		FOO=${TEST_PARSE_NEST_${SUFFIX}}
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"SUFFIX": "N", "FOO": "abc"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("substitution error", func(t *testing.T) {
		unsetenv(t, "TEST_PARSE_ERR")
		m, err := env.Parse([]byte("A=1\nB=${TEST_PARSE_ERR:?required}\n"))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
		var e *env.Error
		tester.AssertEqual(t, true, errors.As(err, &e))
		tester.AssertEqual(t, "line 2", e.Msg)
	})
	t.Run("substitution error in multiline", func(t *testing.T) {
		unsetenv(t, "TEST_PARSE_ERR")
		m, err := env.Parse([]byte("A=0\nB=\"1\n${TEST_PARSE_ERR:?required}\"\n"))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
		var e *env.Error
		tester.AssertEqual(t, true, errors.As(err, &e))
		tester.AssertEqual(t, "line 2", e.Msg) // The line where the definition starts.
	})
	t.Run("too large result in a line", func(t *testing.T) {
		unsetenv(t, "X", "Y")
		txt := `
		X=\$\{X\}\$\{X\}\$\{X\}\$\{X\}\$\{X\}
		Y=${X}
		`
		m, err := env.Parse([]byte(txt))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("too large result in total", func(t *testing.T) {
		var b bytes.Buffer
		b.WriteString("TEST_PARSE_LARGE_0=")
		b.WriteString(strings.Repeat("a", 1024))
		b.WriteString("\n")
		for i := 1; i <= 1100; i++ { // Each line adds 1 KiB.
			fmt.Fprintf(&b, "TEST_PARSE_LARGE_%d=${TEST_PARSE_LARGE_0}\n", i)
		}
		m, err := env.Parse(b.Bytes())
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("large result within the limit", func(t *testing.T) {
		var b bytes.Buffer
		b.WriteString("TEST_PARSE_LARGE_0=")
		b.WriteString(strings.Repeat("a", 1024))
		b.WriteString("\n")
		for i := 1; i <= 1000; i++ { // Each line adds 1 KiB.
			fmt.Fprintf(&b, "TEST_PARSE_LARGE_%d=${TEST_PARSE_LARGE_0}\n", i)
		}
		m, err := env.Parse(b.Bytes())
		tester.AssertEqual(t, 1001, len(m))
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("reader error", func(t *testing.T) {
		inner := errors.New("read error")
		r := io.MultiReader(strings.NewReader("A=1\nB=2\n"), errReader{err: inner}) // Fails at line 3.
		m, err := env.ParseReader(r)
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
		tester.AssertEqual(t, true, errors.Is(err, inner))
		var e *env.Error
		tester.AssertEqual(t, true, errors.As(err, &e))
		tester.AssertEqual(t, "line 3", e.Msg)
	})
	t.Run("export", func(t *testing.T) {
		txt := `
		export FOO=foo
		export B_A_R=bar
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "foo", "B_A_R": "bar"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("export with white spaces", func(t *testing.T) {
		txt := "export\tTAB=tab\nexport  SPACES=spaces\n"
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"TAB": "tab", "SPACES": "spaces"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("name starting with export", func(t *testing.T) {
		txt := `
		exporter=1
		export_path=2
		EXPORT=3
		export=4
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"exporter": "1", "export_path": "2", "EXPORT": "3", "export": "4"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("export without name", func(t *testing.T) {
		m, err := env.Parse([]byte("export =1\n")) // Same as bash.
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("char escape", func(t *testing.T) {
		txt := `FOO=\f\o\o`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "foo"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("quotations", func(t *testing.T) {
		txt := `
		NONE=none
		SINGLE='single'
		DOUBLE="double"
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"NONE": "none", "SINGLE": "single", "DOUBLE": "double"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("quotations in quotations", func(t *testing.T) {
		txt := `
		SINGLE='single and "double"'
		DOUBLE="'single' and double"
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"SINGLE": "single and \"double\"", "DOUBLE": "'single' and double"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("quotations escape", func(t *testing.T) {
		txt := `
		SINGLE='single \'escape\''
		DOUBLE="double \"escape\""
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"SINGLE": "single 'escape'", "DOUBLE": "double \"escape\""}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("quotations sequence", func(t *testing.T) {
		txt := `
		SEQ1='Single'"Double"
		SEQ2='Single' and "Double"
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"SEQ1": "SingleDouble", "SEQ2": "Single and Double"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("multiline", func(t *testing.T) {
		txt := `
		MULTI1='
		line1
		line2
		'
		MULTI2="
		line1
		line2
		"
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"MULTI1": "line1line2", "MULTI2": "line1line2"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("multiline with line break", func(t *testing.T) {
		txt := `
		MULTI1='
		line1\n
		line2
		'
		MULTI2="
		line1\n
		line2
		"
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"MULTI1": "line1\nline2", "MULTI2": "line1\nline2"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("replace LF", func(t *testing.T) {
		txt := `FOO="alice\nbob"`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "alice\nbob"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("replace CR", func(t *testing.T) {
		txt := `FOO="alice\rbob"`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "alice\rbob"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("replace TAB", func(t *testing.T) {
		txt := `FOO="alice\tbob"`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "alice\tbob"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("end with escape", func(t *testing.T) {
		txt := `FOO=foo\`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "foo\\"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("duplication", func(t *testing.T) {
		txt := `
		FOO=bar
		FOO=foo
		`
		m, err := env.Parse([]byte(txt))
		want := map[string]string{"FOO": "foo"}
		tester.AssertDeepEqual(t, want, m)
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("env not found", func(t *testing.T) {
		txt := `=foo`
		m, err := env.Parse([]byte(txt))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("invalid char", func(t *testing.T) {
		txt := `***=foo`
		m, err := env.Parse([]byte(txt))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("invalid line format", func(t *testing.T) {
		txt := `foo`
		m, err := env.Parse([]byte(txt))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("quotation not closed", func(t *testing.T) {
		txt := `
		MULTI='
		line1
		line2
		`
		m, err := env.Parse([]byte(txt))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
	t.Run("multiline closed on last line without line break", func(t *testing.T) {
		for _, txt := range []string{"FOO=\"a\nb\"", "FOO='a\nb'", "FOO=\"a\nb\" # comment"} {
			m, err := env.Parse([]byte(txt))
			tester.AssertDeepEqual(t, map[string]string{"FOO": "ab"}, m)
			tester.AssertEqualErr(t, nil, err)
		}
	})
	t.Run("quotation not closed on last line without line break", func(t *testing.T) {
		testCases := map[string]string{ // Input to the line number of the error.
			"FOO=\"abc":      "line 1",
			"FOO='abc":       "line 1",
			"A=1\nFOO=\"abc": "line 2",
			"FOO=\"a\nb":     "line 2",
		}
		for txt, line := range testCases {
			m, err := env.Parse([]byte(txt))
			tester.AssertDeepEqual(t, nil, m)
			tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
			tester.AssertEqual(t, true, strings.Contains(err.Error(), "`FOO`"))
			var e *env.Error
			tester.AssertEqual(t, true, errors.As(err, &e))
			tester.AssertEqual(t, line, e.Msg)
		}
	})
	t.Run("env subst error", func(t *testing.T) {
		txt := `FOO=${!FOO}`
		m, err := env.Parse([]byte(txt))
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, &env.Error{Type: "parse"}, err)
	})
}

func TestParseReader(t *testing.T) {
	t.Run("read error", func(t *testing.T) {
		txt := `
			FOO=foo
			BAR=bar
		`
		r := tester.MaxErrorReader(bytes.NewReader([]byte(txt)), 5)
		m, err := env.ParseReader(r)
		tester.AssertDeepEqual(t, nil, m)
		tester.AssertEqualErr(t, tester.ErrMaxRead, err)
	})
}
