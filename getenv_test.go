package env_test

import (
	"testing"
	"time"

	"github.com/aileron-projects/go-env"
	"github.com/aileron-projects/go-tester"
)

func TestGetenv(t *testing.T) {
	const envName = "TestGetenv"
	t.Run("bool", func(t *testing.T) {
		t.Setenv(envName, "true")
		v, err := env.Getenv[bool](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, true, v)
	})
	t.Run("int", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[int](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("int8", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[int8](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("int16", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[int16](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("int32", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[int32](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("int64", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[int64](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("uint", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[uint](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("uint8", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[uint8](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("uint16", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[uint16](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("uint32", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[uint32](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("uint64", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[uint64](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("float32", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[float32](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("float64", func(t *testing.T) {
		t.Setenv(envName, "123")
		v, err := env.Getenv[float64](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123, v)
	})
	t.Run("complex64", func(t *testing.T) {
		t.Setenv(envName, "123+456i")
		v, err := env.Getenv[complex64](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123+456i, v)
	})
	t.Run("complex128", func(t *testing.T) {
		t.Setenv(envName, "123+456i")
		v, err := env.Getenv[complex128](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 123+456i, v)
	})
	t.Run("complex64 overflow", func(t *testing.T) {
		t.Setenv(envName, "1e300")
		_, err := env.Getenv[complex64](envName)
		tester.AssertEqualErr(t, &env.Error{Type: "getenv"}, err)
	})
	t.Run("complex128 precision", func(t *testing.T) {
		t.Setenv(envName, "1.1+2.2i")
		v, err := env.Getenv[complex128](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, 1.1+2.2i, v)
	})
	t.Run("string", func(t *testing.T) {
		t.Setenv(envName, "string")
		v, err := env.Getenv[string](envName)
		tester.AssertEqual(t, nil, err)
		tester.AssertEqual(t, "string", v)
	})
	t.Run("named types", func(t *testing.T) {
		type myString string
		type myBool bool
		type myInt int
		type myUint8 uint8
		type myFloat64 float64
		type myComplex128 complex128
		cases := []struct {
			value string
			want  any
			get   func() (any, error)
		}{
			{"test", myString("test"), mustGetenv[myString]},
			{"true", myBool(true), mustGetenv[myBool]},
			{"-123", myInt(-123), mustGetenv[myInt]},
			{"123", myUint8(123), mustGetenv[myUint8]},
			{"123.45", myFloat64(123.45), mustGetenv[myFloat64]},
			{"123+456i", myComplex128(123 + 456i), mustGetenv[myComplex128]},
			// time.Duration is parsed as int64 (nanoseconds).
			{"10", 10 * time.Nanosecond, mustGetenv[time.Duration]},
		}
		for _, c := range cases {
			t.Setenv(envName, c.value)
			v, err := c.get()
			tester.AssertEqual(t, nil, err)
			tester.AssertEqual(t, c.want, v)
		}
	})
	t.Run("named type parse error", func(t *testing.T) {
		type myInt8 int8
		t.Setenv(envName, "10s")
		d, err := env.Getenv[time.Duration](envName)
		tester.AssertEqualErr(t, &env.Error{Type: "getenv"}, err)
		tester.AssertEqual(t, 0, d)
		t.Setenv(envName, "128")
		i, err := env.Getenv[myInt8](envName)
		tester.AssertEqualErr(t, &env.Error{Type: "getenv"}, err)
		tester.AssertEqual(t, 0, i)
	})
	t.Run("error", func(t *testing.T) {
		t.Setenv(envName, "string")
		v, err := env.Getenv[int](envName)
		tester.AssertEqualErr(t, &env.Error{Type: "getenv"}, err)
		tester.AssertEqual(t, 0, v)
	})
}

// mustGetenv returns the value of the environment variable
// "TestGetenv" converted to T as any.
func mustGetenv[T env.ValueType]() (any, error) {
	return env.Getenv[T]("TestGetenv")
}

func TestGetenvSlice(t *testing.T) {
	const envName = "TestGetenvSlice"
	t.Run("empty", func(t *testing.T) {
		t.Setenv(envName, "")
		v, err := env.GetenvSlice[string](envName, "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, []string{}, v)
	})
	t.Run("single", func(t *testing.T) {
		t.Setenv(envName, "foo")
		v, err := env.GetenvSlice[string](envName, "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, []string{"foo"}, v)
	})
	t.Run("multiple", func(t *testing.T) {
		t.Setenv(envName, "foo,bar")
		v, err := env.GetenvSlice[string](envName, "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, []string{"foo", "bar"}, v)
	})
	t.Run("custom delim", func(t *testing.T) {
		t.Setenv(envName, "foo|bar")
		v, err := env.GetenvSlice[string](envName, "|")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, []string{"foo", "bar"}, v)
	})
	t.Run("type conversion", func(t *testing.T) {
		t.Setenv(envName, "true,false")
		v, err := env.GetenvSlice[bool](envName, "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, []bool{true, false}, v)
	})
	t.Run("named type", func(t *testing.T) {
		type myInt int
		t.Setenv(envName, "1,2")
		v, err := env.GetenvSlice[myInt](envName, "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, []myInt{1, 2}, v)
	})
	t.Run("error", func(t *testing.T) {
		t.Setenv(envName, "string")
		v, err := env.GetenvSlice[int](envName, "")
		tester.AssertEqualErr(t, &env.Error{Type: "getenv"}, err)
		tester.AssertDeepEqual(t, nil, v)
	})
}

func TestGetenvMap(t *testing.T) {
	const envName = "TestGetenvMap"
	t.Run("empty", func(t *testing.T) {
		t.Setenv(envName, "")
		v, err := env.GetenvMap[string](envName, "", "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]string{}, v)
	})
	t.Run("single", func(t *testing.T) {
		t.Setenv(envName, "foo=bar")
		v, err := env.GetenvMap[string](envName, "", "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]string{"foo": "bar"}, v)
	})
	t.Run("multiple", func(t *testing.T) {
		t.Setenv(envName, "foo=bar,alice=bob")
		v, err := env.GetenvMap[string](envName, "", "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]string{"foo": "bar", "alice": "bob"}, v)
	})
	t.Run("key only", func(t *testing.T) {
		t.Setenv(envName, "foo=bar,alice")
		v, err := env.GetenvMap[string](envName, "", "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]string{"foo": "bar", "alice": ""}, v)
	})
	t.Run("custom delim", func(t *testing.T) {
		t.Setenv(envName, "foo=bar|alice=bob")
		v, err := env.GetenvMap[string](envName, "|", "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]string{"foo": "bar", "alice": "bob"}, v)
	})
	t.Run("custom sep", func(t *testing.T) {
		t.Setenv(envName, "foo-bar,alice-bob")
		v, err := env.GetenvMap[string](envName, "", "-")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]string{"foo": "bar", "alice": "bob"}, v)
	})
	t.Run("type conversion", func(t *testing.T) {
		t.Setenv(envName, "foo=true,bar=false")
		v, err := env.GetenvMap[bool](envName, "", "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]bool{"foo": true, "bar": false}, v)
	})
	t.Run("named type", func(t *testing.T) {
		type myInt int
		t.Setenv(envName, "foo=1,bar=2")
		v, err := env.GetenvMap[myInt](envName, "", "")
		tester.AssertEqual(t, nil, err)
		tester.AssertDeepEqual(t, map[string]myInt{"foo": 1, "bar": 2}, v)
	})
	t.Run("error", func(t *testing.T) {
		t.Setenv(envName, "foo=string")
		v, err := env.GetenvMap[int](envName, "", "")
		tester.AssertEqualErr(t, &env.Error{Type: "getenv"}, err)
		tester.AssertDeepEqual(t, nil, v)
	})
}
