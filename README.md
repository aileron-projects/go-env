<!-- markdownlint-disable MD013 MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-env?sort=semver)](https://github.com/aileron-projects/go-env/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-env.svg)](https://pkg.go.dev/github.com/aileron-projects/go-env)
[![Test](https://github.com/aileron-projects/go-env/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-env/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-env)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-env)

</div>

# go-env

**Go library for dealing with environment variables.**

- **Typed getters**: read values as `int`, `bool`, slices, maps and more with generics.
- **Bash-like expansion**: resolve `${FOO:-default}`, `${FOO//a/b}`, `${FOO^^}` and more.
- **Env files**: load `.env`-style files with quotes, comments, escapes and multi-line values.
- **Autoload**: load `application.env` just by importing a package.
- **Zero dependency**: only the Go standard library.

> [!NOTE]
> This README covers the basics.
> See [GoDoc](https://pkg.go.dev/github.com/aileron-projects/go-env) for the full specification.

## Installation

```sh
go get github.com/aileron-projects/go-env
```

## Usage

### Getting typed values

```go
port, err := env.Getenv[int]("PORT")                       // "8080"           -> 8080
debug, err := env.Getenv[bool]("DEBUG")                    // "true"           -> true
hosts, err := env.GetenvSlice[string]("HOSTS", ",")        // "a,b"            -> [a b]
limits, err := env.GetenvMap[int]("LIMITS", ",", "=")      // "cpu=2,mem=512"  -> map[cpu:2 mem:512]
```

- Supported types: `bool`, `string`, `int*`, `uint*`, `float*` and `complex*`.
- Empty delimiter and separator default to `,` and `=`.

### Expanding variables

`env.Resolve` resolves a single expression and `env.Subst` replaces all expressions in text.
Nested expressions like `${FOO_${BAR}}` are also supported.
Use `\$\{FOO\}` to write an expression literally.

```go
value, err := env.Resolve("${FOO:-default}")

out, err := env.Subst([]byte("Hello, ${USER:-guest}!"))
```

| Expression                                          | Description                                    |
| --------------------------------------------------- | ---------------------------------------------- |
| `${FOO}`                                            | Value of `FOO`                                 |
| `${FOO:-word}` / `${FOO-word}`                      | Use `word` if empty or unset / unset           |
| `${FOO:=word}` / `${FOO=word}`                      | Same as above, and assign `word` to `FOO`      |
| `${FOO:?word}` / `${FOO?word}`                      | Error if empty or unset / unset                |
| `${FOO:+word}` / `${FOO+word}`                      | Use `word` if set and not empty / set          |
| `${FOO:offset}` / `${FOO:offset:length}`            | Substring                                      |
| `${#FOO}`                                           | Length of the value                            |
| `${!PREFIX*}` / `${!PREFIX@}`                       | Names of variables starting with `PREFIX`      |
| `${FOO#pattern}` / `${FOO##pattern}`                | Remove matched prefix                          |
| `${FOO%pattern}` / `${FOO%%pattern}`                | Remove matched suffix                          |
| `${FOO/pat/str}` / `${FOO//pat/str}`                | Replace first / all matches                    |
| `${FOO/#pat/str}` / `${FOO/%pat/str}`               | Replace matched prefix / suffix                |
| `${FOO^pat}` / `${FOO^^pat}`                        | Upper case first / all matched characters      |
| `${FOO,pat}` / `${FOO,,pat}`                        | Lower case first / all matched characters      |
| `${FOO@U}` / `${FOO@u}` / `${FOO@L}` / `${FOO@l}`   | Upper / upper first / lower / lower first      |

Behavior is based on bash, but not exactly the same.
`env.Resolve` and `env.Subst` assign `word` with `os.Setenv`.
In env files, `word` is assigned only within the file. See [Loading env files](#loading-env-files).
See [Resolve](https://pkg.go.dev/github.com/aileron-projects/go-env#Resolve) for the detailed rules.

### Loading env files

```go
envs, err := env.Load("common.env", "dev.env") // Parse files and set values with os.Setenv.
envs, err := env.Parse(data)                   // Parse only. os.Setenv is not called.
```

`env.LoadReaders` and `env.ParseReader` accept `io.Reader` instead.
Later files overwrite duplicated keys.
`${FOO:=word}` and `${FOO=word}` in a file assign `word` only within the file.
The following lines see the assigned value, but `FOO` is returned only if it is also defined in the file.

```sh
# Comment. Inline comments need a space or tab before '#'.
FOO=bar           # bar
export FOO=bar    # bar ("export" is optional)
FOO = bar         # bar (spaces around '=' are allowed)
FOO='b"r'         # b"r
FOO="b\"r"        # b"r
FOO="line1\nline2" # \n, \r and \t are converted in quotes
FOO="
one
two
"                 # onetwo (line breaks are removed)
URL=http://${HOST:-localhost}:${PORT} # Expressions are expanded
FOO='${BAR}'       # ${BAR} (not expanded in single quotes)
FOO=${BAR}        # Expanded value is used as is. '#' and quotes in it are not interpreted
```

See [Parse](https://pkg.go.dev/github.com/aileron-projects/go-env#Parse) for the detailed format.

### Autoloading env files

Import `autoload` to load env files at initialization.

```go
import _ "github.com/aileron-projects/go-env/autoload"
```

1. `./application.env` is loaded if it exists.
2. `./application-${profile}.env` is loaded if it exists,
   where `${profile}` is the value of `ENV_ACTIVE_PROFILE`.
   It overrides the values in `application.env` and can reference them.

The loaded values are set with `os.Setenv`. A file with an invalid format causes a panic.

### Error handling

All errors returned by this package are `*env.Error`.
The underlying error, if any, can be retrieved with `errors.Unwrap`, `errors.Is` or `errors.As`.

```go
var e *env.Error
if errors.As(err, &e) {
    fmt.Println(e.Type, e.Msg)
}
```

## Examples

- [example_test.go](./example_test.go)
- [examples/dotenv/](./examples/dotenv/): loading env files
- [examples/autoloading/](./examples/autoloading/): autoloading env files

## References

- [joho/godotenv](https://github.com/joho/godotenv)
- [sethvargo/go-envconfig](https://github.com/sethvargo/go-envconfig)
- [Shell Parameter Expansion](https://www.gnu.org/software/bash/manual/html_node/Shell-Parameter-Expansion.html)
- [Parameter Substitution - Advanced Bash-Scripting Guide](https://tldp.org/LDP/abs/html/parameter-substitution.html)
- [Parameter Expansion - POSIX](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html#tag_18_06_02)
