package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDataFormat(t *testing.T) {
	if readsFormat < dataFormat {
		t.Fatal("this version cannot read what it saves")
	}
	now := fmt.Sprintf(`{"format":%d}`, dataFormat)
	for name, c := range map[string]struct{ saved, after, problem string }{
		"data from before the number": {"", now, ""},
		"the same form":               {now, now, ""},
		"the newest form it reads":    {fmt.Sprintf(`{"format":%d}`, readsFormat), "", ""},
		"a newer form":                {fmt.Sprintf(`{"format":%d,"more":true}`, readsFormat+1), "", "a newer version saved the data"},
		"half a file":                 {`{"form`, "", "does not tell the form"},
		"no number":                   {`{}`, "", "does not tell the form"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "format.json")
			if c.saved != "" {
				if err := os.WriteFile(path, []byte(c.saved), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if c.after == "" {
				c.after = c.saved
			}
			err := (&store{dir: dir}).claim()
			if c.problem == "" && err != nil || c.problem != "" && (err == nil || !strings.Contains(err.Error(), c.problem)) {
				t.Errorf("got %v, want %q", err, c.problem)
			}
			if got, _ := os.ReadFile(path); string(got) != c.after {
				t.Errorf("the file is %s, want %s", got, c.after)
			}
		})
	}
	if err := (&store{dir: filepath.Join(t.TempDir(), "new", "data")}).claim(); err != nil {
		t.Errorf("a new park: %v", err)
	}
}
