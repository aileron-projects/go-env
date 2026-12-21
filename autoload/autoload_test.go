package autoload

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aileron-projects/go-tester"
)

func TestLoadIfExist(t *testing.T) {
	t.Parallel()
	t.Run("file exist", func(t *testing.T) {
		tmp := t.TempDir()
		name := "application.env"
		err := os.WriteFile(filepath.Join(tmp, name), []byte("FOO=bar"), os.ModePerm)
		tester.AssertEqual(t, nil, err)
		envs := loadIfExist(tmp, name)
		tester.AssertDeepEqual(t, map[string]string{"FOO": "bar"}, envs)
		tester.AssertEqual(t, "bar", os.Getenv("FOO"))
		tester.AssertEqual(t, nil, os.Unsetenv("FOO"))
	})
	t.Run("file not exist", func(t *testing.T) {
		tmp := t.TempDir()
		name := "application.env"
		envs := loadIfExist(tmp, name)
		tester.AssertDeepEqual(t, map[string]string{}, envs)
	})
	t.Run("file not found handler", func(t *testing.T) {
		tmp := t.TempDir()
		name := "application.env"
		nfDir, nfName := "", ""
		FileNotFound = func(d, n string) {
			nfDir, nfName = d, n
		}
		defer func() { FileNotFound = nil }()
		envs := loadIfExist(tmp, name)
		tester.AssertDeepEqual(t, map[string]string{}, envs)
		tester.AssertEqual(t, tmp, nfDir)
		tester.AssertEqual(t, name, nfName)
	})
	t.Run("profile overrides and references base", func(t *testing.T) {
		tmp := t.TempDir()
		base := "TEST_AUTOLOAD_BASE=1\nTEST_AUTOLOAD_SHARED=base"
		err := os.WriteFile(filepath.Join(tmp, "application.env"), []byte(base), os.ModePerm)
		tester.AssertEqual(t, nil, err)
		dev := "TEST_AUTOLOAD_SHARED=dev-${TEST_AUTOLOAD_BASE}"
		err = os.WriteFile(filepath.Join(tmp, "application-dev.env"), []byte(dev), os.ModePerm)
		tester.AssertEqual(t, nil, err)
		defer func() {
			_ = os.Unsetenv("TEST_AUTOLOAD_BASE")
			_ = os.Unsetenv("TEST_AUTOLOAD_SHARED")
		}()
		envs := loadIfExist(tmp, "application.env", "application-dev.env")
		want := map[string]string{"TEST_AUTOLOAD_BASE": "1", "TEST_AUTOLOAD_SHARED": "dev-1"}
		tester.AssertDeepEqual(t, want, envs)
		tester.AssertEqual(t, "1", os.Getenv("TEST_AUTOLOAD_BASE"))
		tester.AssertEqual(t, "dev-1", os.Getenv("TEST_AUTOLOAD_SHARED"))
	})
	t.Run("panic", func(t *testing.T) {
		tmp := t.TempDir()
		name := "application.env"
		err := os.WriteFile(filepath.Join(tmp, name), []byte("=test"), os.ModePerm)
		tester.AssertEqual(t, nil, err)
		tester.AssertPanic(t, func() {
			_ = loadIfExist(tmp, name)
		})
	})
}
