package cjslexer_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/matryer/is"
	cjslexer "github.com/matthewmueller/cjs-module-lexer"
)

func TestData(t *testing.T) {
	is := is.New(t)
	des, err := os.ReadDir("testdata")
	is.NoErr(err)

	for _, de := range des {
		if de.IsDir() || strings.HasPrefix(de.Name(), "_") || filepath.Ext(de.Name()) != ".js" {
			continue
		}
		scriptPath := filepath.Join("testdata", de.Name())
		data, err := os.ReadFile(scriptPath)
		is.NoErr(err)
		result, err := cjslexer.Parse(string(data))
		is.NoErr(err)
		expectedData, err := os.ReadFile(scriptPath + ".json")
		is.NoErr(err)
		var expected []string
		is.NoErr(json.Unmarshal(expectedData, &expected))
		exports := result.Exports
		sort.Strings(expected)
		sort.Strings(exports)
		is.Equal(len(exports), len(expected))
		for i := range expected {
			is.Equal(exports[i], expected[i])
		}
	}
}
