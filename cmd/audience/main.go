// Command audience is a crowd of pretend viewers for a server on this machine. It
// asks as often as the page does. Part of the crowd cheers, and part of it talks in
// the lounge.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/http/cookiejar"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type sample struct {
	kind   string
	status int
	took   time.Duration
	bytes  int
}

var (
	mu      sync.Mutex
	samples []sample
)

type viewer struct {
	http.Client
	base, address string
}

func (v *viewer) call(kind, method, path string, body any) []byte {
	var data []byte
	if body != nil {
		data, _ = json.Marshal(body)
	}
	req, _ := http.NewRequest(method, v.base+path, bytes.NewReader(data))
	req.Header.Set("X-Forwarded-For", v.address)
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	answer, err := v.Do(req)
	got := sample{kind: kind}
	if err == nil {
		data, _ = io.ReadAll(answer.Body)
		_ = answer.Body.Close()
		got.status, got.bytes = answer.StatusCode, len(data)
	}
	got.took = time.Since(start)
	mu.Lock()
	samples = append(samples, got)
	mu.Unlock()
	return data
}

// usage answers the processor time and the memory of the server so far.
func usage(pid int) (time.Duration, int) {
	out, err := exec.Command("ps", "-o", "time=,rss=", "-p", strconv.Itoa(pid)).Output()
	fields := strings.Fields(string(out))
	if err != nil || len(fields) != 2 {
		log.Fatal("no such server: ", err)
	}
	seconds := 0.
	for _, part := range strings.Split(fields[0], ":") {
		n, _ := strconv.ParseFloat(part, 64)
		seconds = seconds*60 + n
	}
	rss, _ := strconv.Atoi(fields[1])
	return time.Duration(seconds * float64(time.Second)), rss >> 10
}

func main() {
	port := flag.Int("port", 0, "public port of a server on this machine")
	pid := flag.Int("pid", 0, "process of that server")
	crowd := flag.Int("viewers", 200, "everybody who watches")
	cheer := flag.Int("cheer", 60, "how many of them cheer, one tap a second")
	talk := flag.Int("talk", 20, "how many of them talk, every 10 seconds")
	span := flag.Duration("for", 50*time.Second, "how long")
	flag.Parse()
	base := fmt.Sprintf("http://127.0.0.1:%d", *port)
	transport := &http.Transport{MaxIdleConnsPerHost: *crowd, MaxConnsPerHost: *crowd}
	end := time.Now().Add(*span)
	var all sync.WaitGroup
	every := func(gap time.Duration, do func()) {
		all.Go(func() {
			time.Sleep(rand.N(gap))
			for time.Now().Before(end) {
				do()
				time.Sleep(gap)
			}
		})
	}
	before, _ := usage(*pid)
	for n := range *crowd {
		jar, _ := cookiejar.New(nil)
		v := &viewer{http.Client{Transport: transport, Jar: jar, Timeout: 10 * time.Second}, base, fmt.Sprintf("10.9.%d.%d", n/250, n%250+1)}
		var show string
		var lock sync.Mutex
		on := func() string { lock.Lock(); defer lock.Unlock(); return show }
		every(5*time.Second, func() {
			var live struct{ Tables []struct{ Show *string } }
			_ = json.Unmarshal(v.call("live", "GET", "/api/live", nil), &live)
			lock.Lock()
			for _, table := range live.Tables {
				if table.Show != nil {
					show = *table.Show
				}
			}
			lock.Unlock()
			if id := on(); id != "" {
				v.call("match", "GET", "/api/live/"+id+"?from=1000", nil)
			}
		})
		if n < *cheer {
			every(time.Second, func() {
				if id := on(); id != "" {
					v.call("cheer", "POST", "/api/live/"+id+"/cheers", map[string]int{"seat": 1 + n%2, "clap": 1})
				}
			})
		}
		if n < *talk {
			v.call("join", "POST", "/api/lounge/join", map[string]string{"name": fmt.Sprint("viewer ", n)})
			every(2500*time.Millisecond, func() { v.call("chat", "GET", "/api/lounge/chat", nil) })
			every(10*time.Second, func() {
				v.call("say", "POST", "/api/lounge/chat", map[string]string{"text": "這步好厲害，再撐一下！"})
			})
		}
	}
	all.Wait()
	after, memory := usage(*pid)
	total := 0
	for _, kind := range []string{"live", "match", "chat", "cheer", "join", "say"} {
		var took []time.Duration
		statuses := map[int]int{}
		for _, s := range samples {
			if s.kind == kind {
				took = append(took, s.took)
				statuses[s.status]++
				total += s.bytes
			}
		}
		if len(took) == 0 {
			continue
		}
		slices.Sort(took)
		fmt.Printf("%-6s %5d calls  p50 %6.1f ms  p95 %6.1f ms  max %6.1f ms  %v\n", kind, len(took), ms(took[len(took)/2]), ms(took[len(took)*95/100]), ms(took[len(took)-1]), statuses)
	}
	fmt.Printf("%.0f calls a second, %.0f KB a second, server %.1f%% of one core, %d MB\n", float64(len(samples))/span.Seconds(), float64(total)/1024/span.Seconds(), 100*float64(after-before)/float64(*span), memory)
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
