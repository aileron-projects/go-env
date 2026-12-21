package autoload

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/aileron-projects/go-env"
)

var (
	EnvDir         = "./"
	EnvPath        = "application.env"
	ProfilePattern = "application-${profile}.env"
	Profile        = os.Getenv("ENV_ACTIVE_PROFILE")
)

// Envs contains the environment variables loaded automatically.
var Envs map[string]string = nil

// FileNotFound optionally handles the case of file not found.
var FileNotFound func(dir, name string) = nil

func init() {
	names := []string{EnvPath}
	if Profile != "" {
		names = append(names, strings.ReplaceAll(ProfilePattern, "${profile}", Profile))
	}
	Envs = loadIfExist(EnvDir, names...)
}

// loadIfExist loads the env files in dir that exist.
// Later files override earlier ones, and they can reference
// the variables in earlier files.
// It panics if a file cannot be loaded.
func loadIfExist(dir string, names ...string) map[string]string {
	paths := make([]string, 0, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if notFound := FileNotFound; notFound != nil {
				notFound(dir, name)
			}
			continue
		}
		paths = append(paths, path)
	}
	envs, err := env.Load(paths...)
	if err != nil {
		panic(err)
	}
	return envs
}
