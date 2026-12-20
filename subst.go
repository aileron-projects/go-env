package env

import (
	"regexp"
	"strconv"
)

// maxSubstGrowth is the maximum number of bytes that
// substitution can add to the input.
// It prevents excessive memory use caused by expressions
// that expand to large values repeatedly.
const maxSubstGrowth = 1 << 20 // 1 MiB

var (
	// envPattern = `(` +
	// 	`[0-9a-zA-Z_]+[@]?[UuLl]?` + `|` +
	// 	`[#!][0-9a-zA-Z_]+[*@]?` + `|` +
	// 	`[0-9a-zA-Z_]+[:\-=?+#%/,^][^\$]*` + `)`
	envRe    = regexp.MustCompile(`\$\{\s*[^{}]*?\s*\}`)
	envEscRe = regexp.MustCompile(`\\\$\\\{\s*.*?\s*\\\}`)
)

// Subst substitutes all variable expressions in the given bytes.
// See [Resolve] for the available expressions.
// Subst supports nested expressions like ${FOO_${BAR}}.
// Use '\\' to escape an expression, e.g. \$\{FOO\}.
// ${parameter:=word} and ${parameter=word} assign the word with [os.Setenv].
// An error is returned if the result exceeds the input by more than 1 MiB.
func Subst(b []byte) ([]byte, error) {
	return subst(b, nil)
}

func subst(b []byte, priority map[string]string) ([]byte, error) {
	sb := b
	limit := len(b) + maxSubstGrowth
	for range 10 { // Max repeat.
		matches := envRe.FindAllIndex(sb, -1)
		if len(matches) == 0 {
			break
		}
		out := make([]byte, 0, len(sb))
		last := 0 // End of the previous match.
		for _, m := range matches {
			v, err := resolve(string(sb[m[0]:m[1]]), priority)
			if err != nil {
				return nil, err
			}
			out = append(out, sb[last:m[0]]...)
			out = append(out, v...)
			last = m[1]
			if len(out)+len(sb)-last > limit {
				return nil, &Error{Type: "substitution", Msg: "result too large (limit " + strconv.Itoa(limit) + " bytes)"}
			}
		}
		sb = append(out, sb[last:]...)
	}
	left := 10 // Max repeat.
	found := true
	for left > 0 && found {
		left -= 1
		found = false
		sb = envEscRe.ReplaceAllFunc(sb, func(b []byte) []byte {
			found = true
			b = b[2 : len(b)-1] // Reuse the buffer.
			b[0], b[1], b[len(b)-1] = '$', '{', '}'
			return b
		})
	}
	return sb, nil
}
