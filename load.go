package env

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
)

// Load loads environment variables from files.
// It sets parsed values with [os.Setenv].
// Duplicated keys are always overwritten.
// See [Parse] for the file format and [Resolve] for variable expressions.
func Load(files ...string) (map[string]string, error) {
	readers := make([]io.Reader, 0, len(files))
	for _, f := range files {
		r, err := os.Open(f)
		if err != nil {
			return nil, &Error{Inner: err, Type: "load", Msg: f}
		}
		readers = append(readers, r)
		defer func() { _ = r.Close() }() // Read-only. The error is negligible.
	}
	return LoadReaders(readers...)
}

// LoadReaders loads environment variables from readers.
// It sets parsed values with [os.Setenv].
// Duplicated keys are always overwritten.
func LoadReaders(readers ...io.Reader) (map[string]string, error) {
	m := map[string]string{}
	for _, r := range readers {
		envs, err := parse(r)
		if err != nil {
			return nil, err
		}
		for k, v := range envs {
			if err := os.Setenv(k, v); err != nil {
				return nil, &Error{Inner: err, Type: "load", Msg: "set env `" + k + "`"}
			}
			m[k] = v
		}
	}
	return m, nil
}

// Parse parses environment variables from the given bytes.
// Typically, b is the content of a file such as a .env file.
// Parse resolves variable expressions embedded in b.
// See [Resolve] for expressions.
// Parse does not modify the environment variables.
// ${parameter:=word} and ${parameter=word} assign the word to the parameter
// only within the input. The assigned value is visible from the following lines.
// If the parameter is also defined in the input, the assigned value is returned.
// Otherwise, the parameter is not included in the returned map.
// An error is returned if substitution adds more than 1 MiB in total.
//
// References:
//   - https://github.com/joho/godotenv
//   - https://github.com/motdotla/dotenv
//
// Input specifications:
//
//	Single line:
//		# Single quotes and double quotes are removed if the entire value is enclosed.
//		# "export" can be placed before the name.
//		# It must be followed by at least one space or tab.
//		FOO=BAR          >> BAR
//		FOO="BAR"        >> BAR
//		FOO='BAR'        >> BAR
//		FOO='B"R'        >> B"R
//		FOO="B'R"        >> B'R
//		export FOO=BAR   >> BAR
//
//	Multiple lines:
//		# The following definition of FOO results in "BARBAZ".
//		# Line breaks of LF and CRLF are removed.
//		# Both single quotes and double quotes can be used to enclose multiple lines.
//		FOO="
//		BAR
//		BAZ
//		"
//
//	Comments:
//		# '#' starts a comment.
//		# It is not treated as a comment inside single or double quotes.
//		# An inline comment must be preceded by at least one space or tab.
//		# comment            >> The line is ignored.
//		FOO=BAR # comment    >> BAR (The comment is ignored.)
//		FOO=BAR# comment     >> BAR# comment ('#' is treated as part of the value.)
//
//	Escapes:
//		# '\\' escapes characters according to the following 3 rules.
//		# 1. '\\' always escapes the special characters ', ", \\ and #.
//		# 2. Otherwise, '\\' is ignored when it is not in the scope of single quotes or double quotes.
//		# 3. '\\'n or "\n" is replaced with LF, '\\'r or "\r" with CR, '\\'t or "\t" with TAB in quotes.
//		FOO=BA\"R      >> BA"R
//		FOO=BA\'R      >> BA'R
//		FOO="BA\"R"    >> BA"R
//		FOO=BA\R       >> BAR (It is not in the scope of single or double quotes.)
//		FOO="BA\nR"    >> BA<LF>R (\n is converted into a line break in quotes.)
//		FOO="BA\rR"    >> BA<CR>R (\r is converted into a carriage return in quotes.)
//		FOO="BA\tR"    >> BA<TAB>R (\t is converted into a tab in quotes.)
//
//	Variable expressions:
//		# Variable expressions are resolved. See [Resolve].
//		# They are resolved after the entire input is parsed,
//		# in the order of the definitions.
//		# They are not resolved in single quotes or in comments.
//		# Quotes, escapes and '#' in resolved values are not interpreted.
//		# Use \$\{BAZ\} to write ${BAZ} literally.
//		FOO=BAR${BAZ}
func Parse(b []byte) (map[string]string, error) {
	return ParseReader(bytes.NewReader(b))
}

// ParseReader parses environment variables from the reader.
// See [Parse] for more details.
func ParseReader(r io.Reader) (map[string]string, error) {
	envs, err := parse(r)
	if err != nil {
		return nil, err
	}
	return envs, nil
}

// entry is a variable definition parsed from the input.
// The value is not resolved yet.
type entry struct {
	name  string
	value string // Value whose expressions are not resolved yet. See [scanValue].
	line  int    // Line number where the definition starts.
}

// parse parses environment variables from the reader.
// It parses the entire input first with [scan],
// and then resolves variable expressions in the values
// in the order of their definitions.
// It returns only the variables defined in the input.
// Variables assigned by ${parameter:=word} and ${parameter=word}
// are kept in a separate map and are not returned
// unless they are defined in the input.
func parse(r io.Reader) (map[string]string, error) {
	entries, err := scan(r)
	if err != nil {
		return nil, err
	}
	envs := map[string]string{} // Variables defined in the input.
	vars := map[string]string{} // Variables referenced while resolving. It contains envs and assigned variables.
	growth := 0                 // Total bytes added by substitution.
	for _, e := range entries {
		v, err := expand(e.value, vars)
		if err != nil {
			return nil, &Error{Inner: err, Type: "parse", Msg: "line " + strconv.Itoa(e.line)}
		}
		if growth += len(v) - len(e.value); growth > maxSubstGrowth {
			err := errors.New("substitution result too large (limit " + strconv.Itoa(maxSubstGrowth) + " bytes in total)")
			return nil, &Error{Inner: err, Type: "parse", Msg: "line " + strconv.Itoa(e.line)}
		}
		envs[e.name] = v
		vars[e.name] = v
	}
	for k := range envs {
		envs[k] = vars[k] // Reflect values assigned after the definition.
	}
	return envs, nil
}

// scan parses variable definitions from the reader.
// It returns the definitions in the order of appearance.
// Variable expressions in the values are not resolved.
func scan(r io.Reader) ([]entry, error) {
	reader := bufio.NewReader(r)
	var entries []entry
	inSingleQuote, inDoubleQuote := false, false
	multiline := entry{}
	current := 0 // Line number.
	eof := false // End of file flag.
	for !eof {
		current += 1
		line, err := reader.ReadBytes('\n')
		eof = (err == io.EOF)
		if !eof && err != nil {
			return nil, &Error{Inner: err, Type: "parse", Msg: "line " + strconv.Itoa(current)}
		}
		line = bytes.TrimSpace(line)

		if inSingleQuote || inDoubleQuote {
			var val string
			val, inSingleQuote, inDoubleQuote = scanValue(line, inSingleQuote, inDoubleQuote)
			multiline.value += val
			if !inSingleQuote && !inDoubleQuote {
				entries = append(entries, multiline)
				multiline = entry{} // Reset variable.
			}
		} else {
			if rest, ok := bytes.CutPrefix(line, []byte("export")); ok && len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
				line = bytes.TrimLeft(rest, "\t ") // "export" must be followed by white spaces.
			}
			name, rest, err := scanName(line)
			if err != nil {
				return nil, &Error{Inner: err, Type: "parse", Msg: "line " + strconv.Itoa(current)}
			}
			if name == "" {
				continue // Maybe comment line.
			}
			var val string
			val, inSingleQuote, inDoubleQuote = scanValue(rest, inSingleQuote, inDoubleQuote)
			e := entry{name: name, value: val, line: current}
			if inSingleQuote || inDoubleQuote {
				multiline = e
			} else {
				entries = append(entries, e)
			}
		}
	}
	// Reached EOF with an open quotation.
	// This covers both a multiline value and a single line value
	// on the last line without a trailing line break.
	if inSingleQuote || inDoubleQuote {
		err := errors.New("quotation not closed `" + multiline.name + "`")
		return nil, &Error{Inner: err, Type: "parse", Msg: "line " + strconv.Itoa(current)}
	}
	return entries, nil
}

// scanName scans a line and looks for the variable name.
// If the line is a comment, it returns an empty name.
// If a name is found, it returns the name and the rest of the line after '='.
//
// Example input patterns:
//   - FOO=bar
//   - FOO="bar"
//   - FOO="bar" #comment
//   - FOO="bar
//   - #comment
func scanName(b []byte) (name string, rest []byte, err error) {
	if len(b) == 0 || b[0] == '#' {
		return "", nil, nil
	}
	if b[0] == '=' {
		return "", nil, errors.New("key not found")
	}
	before, after, found := bytes.Cut(b, []byte("="))
	if !found {
		return "", nil, errors.New("key-value separator `=` not found")
	}
	before = bytes.TrimSpace(before)
	for _, c := range before {
		switch {
		case '0' <= c && c <= '9':
		case 'a' <= c && c <= 'z':
		case 'A' <= c && c <= 'Z':
		case c == '_':
		default:
			return "", nil, errors.New("invalid character `" + string(c) + "`")
		}
	}
	return string(before), after, nil
}

// scanValue scans the value part of a line.
// It returns the value and the flags that tell whether
// a single quote or a double quote is still open.
// isq and idq are never true at the same time.
//
// Example input patterns:
//
//	foobar        <-- Non quoted value
//	"foobar"      <-- Quoted value
//	"foobar       <-- Quoted value. Double quote is not closed.
//	'foobar       <-- Quoted value. Single quote is not closed.
//	"foo"'bar     <-- Quoted value. Single quote is not closed.
//	"foo"'bar'    <-- Non quoted value. All quotes are closed.
//	foo#comment   <-- Non quoted value. The '#' is treated as a value.
//	#foo          <-- Non quoted value. The '#' is treated as a value.
//	foo #comment  <-- Commented value. Comments are ignored.
//	 #comment     <-- Commented value. Comments are ignored.
//
// Leading white spaces are ignored unless in quotes.
// The '#' is treated as a comment only when it is preceded by
// a white space and is not in quotes.
//
// Variable expressions are not resolved.
// The '$' that must not start an expression (escaped ones and
// ones in single quotes) is replaced with [literalDollar].
func scanValue(b []byte, sq, dq bool) (val string, isq, idq bool) {
	v := make([]byte, 0, len(b))
	escaped := false
	inSingleQuote := sq
	inDoubleQuote := dq
	protected := 0 // v[:protected] is not trimmed before a comment.
	start := 0
	if !sq && !dq {
		start = len(b) - len(bytes.TrimLeft(b, " \t"))
	}
	for i := start; i < len(b); i++ {
		c := b[i]
		if escaped {
			escaped = false
			if inSingleQuote || inDoubleQuote {
				switch c {
				case 'n':
					c = '\n'
				case 't':
					c = '\t'
				case 'r':
					c = '\r'
				}
			}
			if c == '$' {
				c = literalDollar // Escaped '$' does not start an expression.
			}
			v = append(v, c)
			protected = len(v) // Escaped characters are not trimmed before a comment.
			continue
		}
		switch c {
		case '\\':
			escaped = true
		case '\'':
			if inDoubleQuote {
				v = append(v, c)
			} else {
				inSingleQuote = !inSingleQuote
				protected = len(v)
			}
		case '"':
			if inSingleQuote {
				v = append(v, c)
			} else {
				inDoubleQuote = !inDoubleQuote
				protected = len(v)
			}
		case '#':
			if !inSingleQuote && !inDoubleQuote && i > 0 && (b[i-1] == ' ' || b[i-1] == '\t') {
				n := max(protected, len(bytes.TrimRight(v, " \t")))
				return string(v[:n]), inSingleQuote, inDoubleQuote
			}
			v = append(v, c)
		case '$':
			if inSingleQuote {
				c = literalDollar // Not resolved in single quotes.
			}
			v = append(v, c)
		default:
			v = append(v, c)
		}
	}
	if escaped {
		v = append(v, '\\')
	}
	return string(v), inSingleQuote, inDoubleQuote
}

// literalDollar is a '$' that is not treated as the start of
// variable expressions. It is replaced with '$' by [expand].
// As a limitation, NUL characters in the input are also treated as '$'.
const literalDollar = 0

// expand resolves variable expressions in the value scanned by [scanValue].
func expand(s string, vars map[string]string) (string, error) {
	b, err := subst([]byte(s), vars)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(b), string(rune(literalDollar)), "$"), nil
}
