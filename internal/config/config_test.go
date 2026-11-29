package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeNames(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "names.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadNames(t *testing.T) {
	path := writeNames(t, `{"AA:BB:CC:DD:EE:FF": "Living", "00:11:22:33:44:55": ""}`)
	names, err := LoadNames(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"aa:bb:cc:dd:ee:ff": "Living", "00:11:22:33:44:55": ""}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
}

func TestLoadNamesRejectsInvalidTables(t *testing.T) {
	cases := map[string]string{
		"empty file":       ``,
		"array":            `["aa:bb:cc:dd:ee:ff"]`,
		"empty object":     `{}`,
		"short MAC":        `{"aa:bb:cc:dd:ee": "x"}`,
		"wrong separator":  `{"aa-bb-cc-dd-ee-ff": "x"}`,
		"non-hex MAC":      `{"gg:bb:cc:dd:ee:ff": "x"}`,
		"duplicate MAC":    `{"aa:bb:cc:dd:ee:ff": "x", "AA:BB:CC:DD:EE:FF": "y"}`,
		"null name":        `{"aa:bb:cc:dd:ee:ff": null}`,
		"numeric name":     `{"aa:bb:cc:dd:ee:ff": 1}`,
		"unterminated":     `{"aa:bb:cc:dd:ee:ff": "x"`,
		"trailing object":  `{"aa:bb:cc:dd:ee:ff": "x"} {}`,
		"trailing garbage": `{"aa:bb:cc:dd:ee:ff": "x"} ]`,
		"broken key":       `{"aa:bb:cc:dd:ee:ff": "x", 1: "y"}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if names, err := LoadNames(writeNames(t, content)); err == nil {
				t.Fatalf("accepted %q: %v", content, names)
			}
		})
	}
}

func TestLoadNamesMissingFile(t *testing.T) {
	if _, err := LoadNames(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("missing file was accepted")
	}
}
