// Command pack makes the packages that others install, one for each processor:
//
//	go run ./cmd/pack -commit <commit> -out <new folder>
//
// The folder also gets install.sh for the first install, and checksums.txt. All of it
// together is one release on GitHub, whose tag is the version.
//
// The same commit gives the same bytes on every computer, so anybody can build a release
// again and compare. For that it builds only what is in the commit, with
// the version of Go that go.mod names and with none of the settings of this computer.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

var processors = []string{"amd64", "arm64"}

func main() {
	log.SetFlags(0)
	commit := flag.String("commit", "", "commit to pack")
	out := flag.String("out", "", "folder to create")
	flag.Parse()
	if *commit == "" || *out == "" || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := pack(*commit, *out); err != nil {
		log.Fatal(err)
	}
}

func pack(commit, out string) error {
	name, err := output("", nil, "git", "rev-parse", "--verify", commit+"^{commit}")
	if err != nil {
		return err
	}
	commit = strings.TrimSpace(string(name))
	work, err := os.MkdirTemp("", "pack-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	source := filepath.Join(work, "source")
	if err := export(commit, source); err != nil {
		return err
	}
	if err := sameGo(source); err != nil {
		return err
	}
	info, err := infoOf(source, commit)
	if err != nil {
		return err
	}
	about, err := json.Marshal(info)
	if err != nil {
		return err
	}
	first, err := installer(source)
	if err != nil {
		return err
	}
	// The server hands out a small program, which has to lie in the source before it is built.
	if _, err := output(source, nil, "sh", "receiver/pack.sh"); err != nil {
		return err
	}
	if err := os.Mkdir(out, 0o755); err != nil {
		return err
	}
	var sums strings.Builder
	for _, processor := range processors {
		files, err := contents(source, work, commit, processor)
		if err != nil {
			return err
		}
		files = append(files, file{"park.json", 0o644, about})
		title := fmt.Sprintf("parkcraft-%s-linux-%s", info.Version, processor)
		var packed bytes.Buffer
		if err := write(&packed, title, files); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, title+".tar.gz"), packed.Bytes(), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%x  %s.tar.gz\n", sha256.Sum256(packed.Bytes()), title)
	}
	fmt.Fprintf(&sums, "%x  install.sh\n", sha256.Sum256(first))
	fmt.Print(sums.String())
	return errors.Join(
		os.WriteFile(filepath.Join(out, "install.sh"), first, 0o755),
		os.WriteFile(filepath.Join(out, "checksums.txt"), []byte(sums.String()), 0o644))
}

// export writes the files of the commit, whatever the working folder looks like.
func export(commit, folder string) error {
	// Without these settings, git would use the line endings and the umask of this computer.
	packed, err := output("", nil, "git", "-c", "core.autocrlf=false", "-c", "core.eol=lf", "-c", "tar.umask=0022", "archive", "--format=tar", commit)
	if err != nil {
		return err
	}
	for reader := tar.NewReader(bytes.NewReader(packed)); ; {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if !filepath.IsLocal(header.Name) {
			return fmt.Errorf("%s leaves the folder", header.Name)
		}
		target := filepath.Join(folder, header.Name)
		switch header.Typeflag {
		case tar.TypeXGlobalHeader:
		case tar.TypeDir:
			err = os.MkdirAll(target, 0o755)
		case tar.TypeReg:
			var data []byte
			if data, err = io.ReadAll(reader); err == nil {
				if err = os.MkdirAll(filepath.Dir(target), 0o755); err == nil {
					err = os.WriteFile(target, data, header.FileInfo().Mode().Perm())
				}
			}
		default:
			err = fmt.Errorf("%s is neither a file nor a folder", header.Name)
		}
		if err != nil {
			return err
		}
	}
}

var goLine = regexp.MustCompile(`(?m)^go (\S+)$`)

func sameGo(source string) error {
	data, err := os.ReadFile(filepath.Join(source, "go.mod"))
	if err != nil {
		return err
	}
	found := goLine.FindSubmatch(data)
	if found == nil {
		return errors.New("go.mod names no version of Go")
	}
	if want := "go" + string(found[1]); runtime.Version() != want {
		return fmt.Errorf("this is %s, but the packages are built with %s", runtime.Version(), want)
	}
	return nil
}

// info is park.json in a package, for deploy/linux/octopark.
type info struct {
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	DataFormat  int    `json:"data_format"`
	ReadsFormat int    `json:"reads_format"`
}

var (
	versionLine = regexp.MustCompile(`parkVersion = "(v[0-9.]+)"`)
	formatLine  = regexp.MustCompile(`(?m)^\s*dataFormat\s*= ([0-9]+)$`)
	readsLine   = regexp.MustCompile(`(?m)^\s*readsFormat\s*= ([0-9]+)$`)
)

func infoOf(source, commit string) (info, error) {
	found := info{Commit: commit}
	var data, reads string
	for _, one := range []struct {
		name string
		line *regexp.Regexp
		into *string
	}{{"server/version.go", versionLine, &found.Version}, {"server/format.go", formatLine, &data}, {"server/format.go", readsLine, &reads}} {
		text, err := os.ReadFile(filepath.Join(source, one.name))
		if err != nil {
			return info{}, err
		}
		match := one.line.FindSubmatch(text)
		if match == nil {
			return info{}, fmt.Errorf("%s has no line like %s", one.name, one.line)
		}
		*one.into = string(match[1])
	}
	found.DataFormat, _ = strconv.Atoi(data)
	found.ReadsFormat, _ = strconv.Atoi(reads)
	return found, nil
}

// installer puts the program that opens packages into the script that people download
// first, so that both ways to install use the same one.
func installer(source string) ([]byte, error) {
	text, err := os.ReadFile(filepath.Join(source, "deploy", "install.sh"))
	if err != nil {
		return nil, err
	}
	unpack, err := os.ReadFile(filepath.Join(source, "deploy", "linux", "unpack.py"))
	if err != nil {
		return nil, err
	}
	const place = "#include linux/unpack.py\n"
	if bytes.Count(text, []byte(place)) != 1 {
		return nil, errors.New("deploy/install.sh has no place for unpack.py")
	}
	return bytes.Replace(text, []byte(place), unpack, 1), nil
}

type file struct {
	name string
	mode int64
	data []byte
}

func contents(source, work, commit, processor string) ([]file, error) {
	settings := []string{"GOOS=linux", "GOARCH=" + processor}
	files, err := licences(source, settings)
	if err != nil {
		return nil, err
	}
	program := filepath.Join(work, "resort-"+processor)
	if _, err := output(source, settings, "go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-X main.commit="+commit[:7], "-o", program, "./server"); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(program)
	if err != nil {
		return nil, err
	}
	files = append(files, file{"resort", 0o755, data})
	add := func(place string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(place)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		inside, err := filepath.Rel(source, place)
		if err != nil {
			return err
		}
		mode := int64(0o644)
		if info.Mode()&0o100 != 0 {
			mode = 0o755
		}
		files = append(files, file{filepath.ToSlash(inside), mode, data})
		return nil
	}
	if err := filepath.WalkDir(filepath.Join(source, "deploy", "linux"), add); err != nil {
		return nil, err
	}
	// The updates and the staff are parts of their own, which a release may be without.
	for _, part := range []string{"updater", "staff"} {
		if err := filepath.WalkDir(filepath.Join(source, part), add); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return files, nil
}

// licences collects the terms of everything that ends up inside the program.
func licences(source string, settings []string) ([]file, error) {
	root, err := output(source, settings, "go", "env", "GOROOT")
	if err != nil {
		return nil, err
	}
	home := strings.TrimSpace(string(root))
	if _, err := os.Stat(filepath.Join(home, "LICENSE")); err != nil {
		home = filepath.Dir(home) // where Homebrew keeps it
	}
	folders := map[string]string{"go": home}
	listed, err := output(source, settings, "go", "list", "-deps", "-json=Module", "./server")
	if err != nil {
		return nil, err
	}
	for decoder := json.NewDecoder(bytes.NewReader(listed)); ; {
		var found struct {
			Module *struct {
				Path, Dir string
				Main      bool
			}
		}
		if err := decoder.Decode(&found); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if found.Module != nil && !found.Module.Main {
			folders[found.Module.Path] = found.Module.Dir
		}
	}
	var files []file
	for module, folder := range folders {
		entries, err := os.ReadDir(folder)
		if err != nil {
			return nil, err
		}
		before := len(files)
		for _, entry := range entries {
			title := strings.ToUpper(entry.Name())
			if entry.IsDir() || !strings.HasPrefix(title, "LICEN") && !strings.HasPrefix(title, "COPYING") && !strings.HasPrefix(title, "NOTICE") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(folder, entry.Name()))
			if err != nil {
				return nil, err
			}
			files = append(files, file{path.Join("licences", module, entry.Name()), 0o644, data})
		}
		if len(files) == before {
			return nil, fmt.Errorf("%s has no licence in %s", module, folder)
		}
	}
	pages, err := filepath.Glob(filepath.Join(source, "web", "*.LEGAL.txt"))
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		data, err := os.ReadFile(page)
		if err != nil {
			return nil, err
		}
		files = append(files, file{"licences/web/" + filepath.Base(page), 0o644, data})
	}
	return files, nil
}

// write leaves out everything that differs between two computers: order, owner and time.
func write(to io.Writer, folder string, files []file) error {
	slices.SortFunc(files, func(a, b file) int { return strings.Compare(a.name, b.name) })
	zipped, err := gzip.NewWriterLevel(to, gzip.BestCompression)
	if err != nil {
		return err
	}
	packed := tar.NewWriter(zipped)
	for _, one := range files {
		header := &tar.Header{
			Typeflag: tar.TypeReg, Name: folder + "/" + one.name, Mode: one.mode, Size: int64(len(one.data)),
			ModTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Uname: "root", Gname: "root", Format: tar.FormatPAX,
		}
		if err := packed.WriteHeader(header); err != nil {
			return err
		}
		if _, err := packed.Write(one.data); err != nil {
			return err
		}
	}
	return errors.Join(packed.Close(), zipped.Close())
}

// output runs a program with the few settings it needs and no others: GOFLAGS or
// GOARM64 of this computer would change the result.
func output(folder string, settings []string, name string, arguments ...string) ([]byte, error) {
	command := exec.Command(name, arguments...)
	command.Dir = folder
	command.Env = append([]string{"GOENV=off", "GOTOOLCHAIN=local", "GOWORK=off", "CGO_ENABLED=0", "LC_ALL=C"}, settings...)
	for _, kept := range []string{"PATH", "HOME", "TMPDIR", "GOCACHE", "GOMODCACHE", "GOPATH", "GOPROXY"} {
		if value, set := os.LookupEnv(kept); set {
			command.Env = append(command.Env, kept+"="+value)
		}
	}
	var problem bytes.Buffer
	command.Stderr = &problem
	data, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w\n%s", name, strings.Join(arguments, " "), err, problem.String())
	}
	return data, nil
}
