package env

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/aileron-projects/go-tester"
)

func TestSubst(t *testing.T) {
	t.Setenv("TestSubst", "test")
	t.Setenv("TestSubst_PTR", "TestSubst")
	t.Run("single", func(t *testing.T) {
		txt := `\$\{TestSubst\}=${TestSubst}`
		b, err := Subst([]byte(txt))
		tester.AssertEqual(t, "${TestSubst}=test", string(b))
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("nested", func(t *testing.T) {
		txt := `\$\{\$\{TestSubst_PTR\}\}=${${TestSubst_PTR}}`
		b, err := Subst([]byte(txt))
		tester.AssertEqual(t, "${${TestSubst_PTR}}=test", string(b))
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("max length of substring", func(t *testing.T) {
		txt := "${TestSubst:1:" + strconv.Itoa(math.MaxInt) + "} ${TestSubst}" // MaxInt depends on the size of int.
		b, err := Subst([]byte(txt))
		tester.AssertEqual(t, "est test", string(b))
		tester.AssertEqualErr(t, nil, err)
	})
	t.Run("inner env error", func(t *testing.T) {
		txt := `${${!TestSubst_PTR}}`
		b, err := Subst([]byte(txt))
		tester.AssertEqual(t, "", string(b))
		tester.AssertEqualErr(t, &Error{Type: "expression"}, err)
	})
	t.Run("outer env error", func(t *testing.T) {
		txt := `${!${TestSubst_PTR}}`
		b, err := Subst([]byte(txt))
		tester.AssertEqual(t, "", string(b))
		tester.AssertEqualErr(t, &Error{Type: "expression"}, err)
	})
	t.Run("too large result by repeat", func(t *testing.T) {
		t.Setenv("TestSubst_SELF", strings.Repeat("${TestSubst_SELF}", 5))
		b, err := Subst([]byte("${TestSubst_SELF}"))
		tester.AssertEqual(t, "", string(b))
		tester.AssertEqualErr(t, &Error{Type: "substitution"}, err)
	})
	t.Run("too large result by large value", func(t *testing.T) {
		txt := "${TestSubst_LARGE}"
		t.Setenv("TestSubst_LARGE", strings.Repeat("a", len(txt)+maxSubstGrowth+1))
		b, err := Subst([]byte(txt))
		tester.AssertEqual(t, "", string(b))
		tester.AssertEqualErr(t, &Error{Type: "substitution"}, err)
	})
	t.Run("large result within the limit", func(t *testing.T) {
		txt := "${TestSubst_LARGE}"
		t.Setenv("TestSubst_LARGE", strings.Repeat("a", len(txt)+maxSubstGrowth))
		b, err := Subst([]byte(txt))
		tester.AssertEqual(t, len(txt)+maxSubstGrowth, len(b))
		tester.AssertEqualErr(t, nil, err)
	})
}
