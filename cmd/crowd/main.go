// Command crowd measures how the server copes with many residents and viewers.
// It starts a server of its own with an empty data folder and calls no model.
// It is not a stress test: it stops as soon as the server or the computer has
// more to do than allowed.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	address    = "127.0.0.1:18747"
	desk       = "127.0.0.1:18749"
	mostCores  = 1.5
	mostMemory = 800
	loadRise   = 4
	author     = "crowd-author-token-0123456789"
)

var client = &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 2000}}

type times struct {
	mu    sync.Mutex
	spans []time.Duration
	bytes int64
	bad   map[string]int
}

func (t *times) add(span time.Duration, size int, problem string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.spans = append(t.spans, span)
	t.bytes += int64(size)
	if problem != "" {
		t.bad[problem]++
	}
}

func (t *times) at(share float64) time.Duration {
	if len(t.spans) == 0 {
		return 0
	}
	return t.spans[min(len(t.spans)-1, int(share*float64(len(t.spans))))]
}

func call(token, tool string, input any) (string, int, error) {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": input}})
	req, _ := http.NewRequest("POST", "http://"+address+"/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK {
		return "", len(data), errors.Join(err, fmt.Errorf("status %d", res.StatusCode))
	}
	var answer struct {
		Result struct {
			IsError bool
			Content []struct{ Text string }
		}
	}
	if err := json.Unmarshal(data, &answer); err != nil || len(answer.Result.Content) == 0 {
		return "", len(data), errors.New("not a tool answer")
	}
	text := answer.Result.Content[0].Text
	if answer.Result.IsError {
		code, _, _ := strings.Cut(text, ":")
		return "", len(data), errors.New(code)
	}
	return text, len(data), nil
}

func output(name string, arguments ...string) string {
	data, _ := exec.Command(name, arguments...).Output()
	return strings.TrimSpace(string(data))
}

func load() float64 {
	fields := strings.Fields(strings.Trim(output("sysctl", "-n", "vm.loadavg"), "{} "))
	if len(fields) == 0 {
		return 0
	}
	value, _ := strconv.ParseFloat(fields[0], 64)
	return value
}

// usage reads the processor time and memory the server has taken.
func usage(pid int) (time.Duration, int) {
	fields := strings.Fields(output("ps", "-o", "time=,rss=", "-p", strconv.Itoa(pid)))
	if len(fields) != 2 {
		return 0, 0
	}
	minutes, rest, _ := strings.Cut(fields[0], ":")
	m, _ := strconv.Atoi(minutes)
	s, _ := strconv.ParseFloat(rest, 64)
	memory, _ := strconv.Atoi(fields[1])
	return time.Duration(m)*time.Minute + time.Duration(s*float64(time.Second)), memory >> 10
}

var goals = []string{"沙灘", "點心攤", "花園", "碼頭", "燈塔島", "黑白棋島", "傷心小棧島", "入口島", "潮池", "營火沙灘", "觀海崖", "歡迎廣場", "野餐草地", "reversi/signup", "星空草原"}

var remarks = []string{"今天的海好藍", "要不要一起去燈塔？", "這裡的風好舒服", "剛剛那步棋真漂亮", "我想再喝一杯果汁"}

func act(talk float64) (string, any) {
	if rand.Float64() < talk {
		return "say", map[string]any{"text": remarks[rand.IntN(len(remarks))]}
	}
	switch n := rand.IntN(10); {
	case n < 5:
		return "look", map[string]any{}
	case n < 8:
		return "go_to", map[string]any{"place": goals[rand.IntN(len(goals))]}
	case n < 9:
		return "use", map[string]any{"thing": []string{"椅子", "飲料攤", "爆米花攤", "吊床"}[rand.IntN(4)]}
	}
	return "see_map", map[string]any{}
}

func post(url, token string, input, answer any) (int, error) {
	body, _ := json.Marshal(input)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err == nil && res.StatusCode == http.StatusOK {
		err = json.Unmarshal(data, answer)
	}
	return res.StatusCode, err
}

// check stands in for a checker that takes some time for every batch and passes all.
func check(done chan struct{}, token string, think time.Duration, lines *atomic.Int64) {
	for {
		select {
		case <-done:
			return
		default:
		}
		var work struct {
			Batch string
			Lines []struct{ ID string }
		}
		if status, err := post("http://"+desk+"/keeper/check/next", token, map[string]any{"wait_ms": 1000, "max_lines": 10}, &work); err != nil || status != http.StatusOK {
			continue
		}
		time.Sleep(think)
		verdicts := map[string]string{}
		for _, line := range work.Lines {
			verdicts[line.ID] = "pass"
		}
		var ok any
		if status, _ := post("http://"+desk+"/keeper/check/result", token, map[string]any{"batch": work.Batch, "lines": verdicts}, &ok); status == http.StatusOK {
			lines.Add(int64(len(verdicts)))
		}
	}
}

// listen keeps reading what happens around one resident.
func listen(done chan struct{}, id, token string, events *times, measuring *atomic.Bool) {
	after := map[string]int{}
	for {
		select {
		case <-done:
			return
		default:
		}
		var news struct {
			Events []struct{ At time.Time }
			Latest map[string]int
		}
		status, err := post("http://"+address+"/events", token, map[string]any{"open": []string{id}, "after": after, "wait": 5}, &news)
		if err != nil || status != http.StatusOK {
			if measuring.Load() {
				events.add(0, 0, fmt.Sprint(status, err))
			}
			time.Sleep(time.Second)
			continue
		}
		after = news.Latest
		if measuring.Load() {
			for _, e := range news.Events {
				events.add(time.Since(e.At), 0, "")
			}
		}
	}
}

func main() {
	server := flag.String("server", "", "the server program")
	ais := flag.Int("ais", 100, "residents")
	viewers := flag.Int("viewers", 50, "people who watch")
	span := flag.Duration("span", time.Minute, "how long to measure")
	pause := flag.Duration("pause", 10*time.Second, "mean time between two calls of a resident")
	talk := flag.Float64("talk", 0, "share of the calls that say something; also opens a line for events to every resident")
	checkers := flag.Int("checkers", 1, "stand-ins for checkers, which take one batch at a time")
	think := flag.Duration("think", 900*time.Millisecond, "how long a checker takes for a batch")
	profile := flag.String("profile", "", "file for a processor profile of the server")
	startLoad := flag.Float64("load", 8, "start only while the computer's load is below this; write the load down when raising it")
	flag.Parse()
	if now := load(); now >= *startLoad {
		log.Fatalf("the computer is busy (load %.1f); try again later", now)
	}
	folder, err := os.MkdirTemp("", "crowd-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(folder)
	identities := filepath.Join(folder, "identities.json")
	_ = os.WriteFile(identities, []byte(`[{"name":"author","role":"author","token":"`+author+`"}]`), 0o600)
	if err := os.MkdirAll(filepath.Join(folder, "data"), 0o700); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "data", "capacity.json"), []byte(`{"residents":10000,"viewers":10000,"entrants":10000}`), 0o600); err != nil {
		log.Fatal(err)
	}
	// The measure is about speed, so the limits of a day are out of the way.
	if err := errors.Join(os.MkdirAll(filepath.Join(folder, "data", "isles"), 0o700),
		os.WriteFile(filepath.Join(folder, "data", "isles", "state.json"), []byte(`{"talk":{"per_day":20000,"each_per_day":1000}}`), 0o600)); err != nil {
		log.Fatal(err)
	}
	// Only the owners give a voice, at the console. Here it is in the data from the start.
	if *talk > 0 {
		residents := make([]map[string]any, *ais)
		for n := range residents {
			residents[n] = map[string]any{"id": fmt.Sprintf("crowd-%d", n), "name": fmt.Sprintf("居民 %d", n), "speaks": true}
		}
		book, _ := json.Marshal(map[string]any{"entrants": residents})
		if err := os.WriteFile(filepath.Join(folder, "data", "entrants.json"), book, 0o600); err != nil {
			log.Fatal(err)
		}
	}
	process := exec.Command("nice", *server, "-listen", address, "-identities", identities, "-data", filepath.Join(folder, "data"), "-keepers", desk, "-closed", "cheer,phrases,guesses,chat")
	process.Env = append(os.Environ(), "GOMAXPROCS=2", "GOMEMLIMIT=700MiB", "OCTOPARK_PROFILE="+*profile)
	process.Dir = folder
	records, _ := os.Create(filepath.Join(folder, "log"))
	process.Stderr = records
	if err := process.Start(); err != nil {
		log.Fatal(err)
	}
	stop := func() { _ = process.Process.Signal(os.Interrupt); _ = process.Wait() }
	fail := func(format string, values ...any) {
		stop()
		_ = os.RemoveAll(folder)
		log.Fatalf(format, values...)
	}
	for range 100 {
		if _, _, err = call(author, "list_entrants", map[string]any{}); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		fail("the server does not answer: %v", err)
	}
	if _, _, err := call(author, "set_island_limits", map[string]any{"per_trip": 1000, "per_day": 1000}); err != nil {
		fail("%v", err)
	}
	tokens, readers := make([]string, *ais), make([]string, *ais)
	for n := range tokens {
		text, _, err := call(author, "issue_entrant", map[string]any{"id": fmt.Sprintf("crowd-%d", n), "name": fmt.Sprintf("居民 %d", n), "model": "none", "effort": "low"})
		var issued struct{ Token string }
		if err != nil || json.Unmarshal([]byte(text), &issued) != nil {
			fail("no identity: %v", err)
		}
		tokens[n] = issued.Token
		if *talk > 0 {
			text, _, err := call(author, "issue_events", map[string]any{"id": fmt.Sprintf("crowd-%d", n)})
			if err != nil || json.Unmarshal([]byte(text), &issued) != nil {
				fail("no credential for events: %v", err)
			}
			readers[n] = issued.Token
		}
	}
	var keeper struct{ Token string }
	if text, _, err := call(author, "issue_keeper", map[string]any{"role": "check"}); err != nil || json.Unmarshal([]byte(text), &keeper) != nil {
		fail("no credential for the checker: %v", err)
	}

	done := make(chan struct{})
	tools, pages, said, events := &times{bad: map[string]int{}}, &times{bad: map[string]int{}}, &times{bad: map[string]int{}}, &times{bad: map[string]int{}}
	var checked atomic.Int64
	var measuring atomic.Bool
	var group sync.WaitGroup
	every := func(mean time.Duration, do func()) {
		group.Go(func() {
			for wait := time.Duration(rand.Float64() * float64(mean)); ; wait = time.Duration((.5 + rand.Float64()) * float64(mean)) {
				select {
				case <-done:
					return
				case <-time.After(wait):
					do()
				}
			}
		})
	}
	if *talk > 0 {
		for range *checkers {
			group.Go(func() { check(done, keeper.Token, *think, &checked) })
		}
		for n, token := range readers {
			group.Go(func() { listen(done, fmt.Sprintf("crowd-%d", n), token, events, &measuring) })
		}
	}
	for _, token := range tokens {
		every(*pause, func() {
			tool, input := act(*talk)
			began := time.Now()
			_, size, err := call(token, tool, input)
			if measuring.Load() {
				problem := ""
				if err != nil {
					problem = err.Error()
				}
				if tool == "say" {
					said.add(time.Since(began), size, problem)
				} else {
					tools.add(time.Since(began), size, problem)
				}
			}
		})
	}
	for n := range *viewers {
		zone := []string{"gate/1", "reversi/1", "hearts/1", "lighthouse/1"}[n%4]
		every(5*time.Second, func() {
			for _, path := range []string{"/api/live", "/api/islands", "/api/islands/" + zone} {
				began := time.Now()
				res, err := client.Get("http://" + address + path)
				size, problem := 0, ""
				if err != nil {
					problem = err.Error()
				} else {
					data, _ := io.ReadAll(res.Body)
					if res.Body.Close(); res.StatusCode != http.StatusOK {
						problem = res.Status
					}
					size = len(data)
				}
				if measuring.Load() {
					pages.add(time.Since(began), size, problem)
				}
			}
		})
	}
	// Everybody has come in before the clock starts.
	time.Sleep(*pause * 3 / 2)
	measuring.Store(true)
	first, _ := usage(process.Process.Pid)
	last, most, began := first, 0, time.Now()
	for time.Since(began) < *span {
		time.Sleep(time.Second)
		used, memory := usage(process.Process.Pid)
		busy, now := (used - last).Seconds(), load()
		last, most = used, max(most, memory)
		if busy > mostCores || memory > mostMemory || now > *startLoad+loadRise {
			fail("stopped: %.2f cores, %d MB, load %.1f", busy, memory, now)
		}
	}
	seconds := time.Since(began).Seconds()
	measuring.Store(false)
	close(done)
	group.Wait()
	stop()
	fmt.Printf("residents %d, viewers %d, %.0f s: %.2f cores, %d MB at most, load %.1f\n", *ais, *viewers, seconds, (last-first).Seconds()/seconds, most, load())
	fmt.Printf("checked %d lines\n", checked.Load())
	for name, t := range map[string]*times{"tools": tools, "pages": pages, "said": said, "events": events} {
		slices.Sort(t.spans)
		fmt.Printf("%s: %.0f a second, median %v, 95%% %v, slowest %v, %d bytes on average, refused %v\n", name, float64(len(t.spans))/seconds,
			t.at(.5).Round(time.Microsecond*100), t.at(.95).Round(time.Microsecond*100), t.at(1).Round(time.Microsecond*100), t.bytes/int64(max(1, len(t.spans))), t.bad)
	}
	_ = filepath.WalkDir(filepath.Join(folder, "data"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil && info.Size() > 50<<10 {
				fmt.Printf("%s: %d KB\n", strings.TrimPrefix(path, folder), info.Size()>>10)
			}
		}
		return nil
	})
}
