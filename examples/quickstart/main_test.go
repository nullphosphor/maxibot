package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Keep all copy-paste snippets identical to the program built in CI.
func TestReadmeExamples(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(data), "\r\n", "\n")
	}
	block := "```go\n" + read("main.go") + "```"
	for _, name := range []string{"README.md", "README.en.md", "QUICKSTART.ru.md"} {
		if !strings.Contains(read(filepath.Join("..", "..", name)), block) {
			t.Errorf("update the quick start in %s to match examples/quickstart/main.go", name)
		}
	}
}

func TestExampleIndex(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "*", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		name := filepath.Base(filepath.Dir(file))
		if !strings.Contains(string(index), "`go run ./examples/"+name+"`") {
			t.Errorf("missing example %s in examples/README.md", name)
		}
	}
}
