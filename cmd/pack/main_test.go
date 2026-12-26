package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestWriteIsTheSameInAnyOrder(t *testing.T) {
	files := []file{{"resort", 0o755, []byte("program")}, {"licences/go/LICENSE", 0o644, []byte("terms")}, {"deploy/linux/install.sh", 0o755, []byte("#!/bin/bash\n")}}
	var one, other bytes.Buffer
	if err := write(&one, "parkcraft", files); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(files)
	if err := write(&other, "parkcraft", files); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(one.Bytes(), other.Bytes()) {
		t.Fatal("the order of the files changes the package")
	}
	zipped, err := gzip.NewReader(&one)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for reader := tar.NewReader(zipped); ; {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		got[header.Name] = header.FileInfo().Mode().String() + " " + string(data)
	}
	want := map[string]string{
		"parkcraft/resort":                  "-rwxr-xr-x program",
		"parkcraft/licences/go/LICENSE":     "-rw-r--r-- terms",
		"parkcraft/deploy/linux/install.sh": "-rwxr-xr-x #!/bin/bash\n",
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s is %q, want %q", name, got[name], value)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the package holds %v", got)
	}
}

// Files that are changed or new on this computer must not get into a package.
func TestExportTakesTheCommitOnly(t *testing.T) {
	repo := t.TempDir()
	t.Chdir(repo)
	put := func(name, text string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	git := func(arguments ...string) {
		t.Helper()
		all := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, arguments...)
		if text, err := exec.Command("git", all...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", arguments, err, text)
		}
	}
	git("init", "-q")
	put("kept.txt", "from the commit\n", 0o644)
	put("run.sh", "#!/bin/sh\n", 0o755)
	git("add", ".")
	git("commit", "-q", "-m", "first")
	put("kept.txt", "changed\n", 0o644)
	put("new.txt", "new\n", 0o644)

	out := filepath.Join(t.TempDir(), "source")
	if err := export("HEAD", out); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, []string{"kept.txt", "run.sh"}) {
		t.Errorf("exported %v", names)
	}
	if text, _ := os.ReadFile(filepath.Join(out, "kept.txt")); string(text) != "from the commit\n" {
		t.Errorf("kept.txt is %q", text)
	}
	if info, err := os.Stat(filepath.Join(out, "run.sh")); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("run.sh cannot be run: %v %v", info, err)
	}
}

func TestSameGoRefusesAnotherVersion(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "go.mod"), []byte("module m\n\ngo 1.0.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := sameGo(source); err == nil {
		t.Fatal("another version of Go is accepted")
	}
	if err := sameGo("../.."); err != nil {
		t.Fatal(err)
	}
}
