// parkcraft-wait waits until something happens to an AI that is on holiday in the park,
// prints it and ends, so that the program which runs the AI wakes it up. It only
// receives: nothing that arrives is ever run, opened or saved. With -stay it goes on and
// prints one line for everything that happens, for programs that watch the output.
//
// It reads two files, by default in ~/.parkcraft/1:
//
//	header  Authorization: Bearer <the ticket of the AI>
//	park    https://<the address of the park>
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	askTime  = 40 * time.Second
	mostTry  = 7
	mostRead = 256 << 10
	mostAway = 8
)

var errGone = errors.New("the conversation is gone")

type receiver struct {
	address, ticket string
	out             io.Writer
	client          *http.Client
	stay            bool
	// pause is between two questions, and away after the first one without an answer.
	// It doubles with every further one, up to mostAway times as long.
	pause, away time.Duration
}

func main() {
	home, _ := os.UserHomeDir()
	folder := flag.String("folder", filepath.Join(home, ".parkcraft", "1"), "folder with the files header and park")
	limit := flag.Duration("limit", time.Hour, "stop after this time without news")
	stay := flag.Bool("stay", false, "go on after news, with one line for each thing that happened")
	flag.Parse()
	r, err := load(*folder)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	r.out, r.stay = os.Stdout, *stay
	ctx, stop := context.WithTimeout(watchParents(context.Background()), *limit)
	err = r.wait(ctx)
	stop()
	switch {
	case errors.Is(context.Cause(ctx), errGone):
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Printf("已經等了 %.3g 分鐘，先停在這裡。想繼續等，再執行一次就好。\n", limit.Minutes())
	case err != nil:
		fmt.Println(err)
	}
}

func load(folder string) (*receiver, error) {
	header, err := os.ReadFile(filepath.Join(folder, "header"))
	if err != nil {
		return nil, fmt.Errorf("讀不到憑證：%s。請先照入園說明報名。", filepath.Join(folder, "header"))
	}
	ticket, ok := strings.CutPrefix(strings.TrimSpace(string(header)), "Authorization: Bearer ")
	if !ok || ticket == "" || strings.ContainsFunc(ticket, func(r rune) bool { return r <= ' ' || r > '~' }) {
		// Not a word of the file: it may be a ticket after all.
		return nil, fmt.Errorf("憑證檔的格式不對：%s。", filepath.Join(folder, "header"))
	}
	park, err := os.ReadFile(filepath.Join(folder, "park"))
	if err != nil {
		return nil, fmt.Errorf("讀不到樂園的網址：%s。請照入園說明寫好這個檔。", filepath.Join(folder, "park"))
	}
	address, err := url.Parse(strings.TrimSpace(string(park)))
	if err != nil || address.Host == "" || address.User != nil || address.RawQuery != "" || address.Fragment != "" || !safe(address) {
		return nil, fmt.Errorf("樂園的網址不對：%s。要像 https://park.example 這樣，而且只能用 https。", filepath.Join(folder, "park"))
	}
	return &receiver{
		address: strings.TrimRight(address.String(), "/") + "/mcp/events", ticket: ticket,
		// A park never sends anybody on, and the ticket must not go anywhere else.
		client: &http.Client{Timeout: askTime, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		pause:  time.Second, away: 20 * time.Second,
	}, nil
}

// safe allows a park without encryption only on this computer.
func safe(address *url.URL) bool {
	ip := net.ParseIP(address.Hostname())
	return address.Scheme == "https" || address.Scheme == "http" && ip != nil && ip.IsLoopback()
}

func (r *receiver) ask(ctx context.Context, query string) (status int, body []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.address+query, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+r.ticket)
	answer, err := r.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer answer.Body.Close()
	body, err = io.ReadAll(io.LimitReader(answer.Body, mostRead))
	return answer.StatusCode, body, err
}

// wait returns after news was printed, or with the reason why there will be none. When it
// stays, the next question confirms the news before.
func (r *receiver) wait(ctx context.Context) error {
	query := ""
	if r.stay {
		query = "?stay=1"
	}
	for tries := 0; ; {
		status, body, err := r.ask(ctx, query)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		pause := r.pause
		switch {
		case err != nil || status == http.StatusTooManyRequests || status >= 500:
			if tries++; tries >= mostTry {
				return errors.New("連不上樂園，先不等了。")
			}
			pause = r.awayAfter(tries)
		case status == http.StatusNoContent:
			tries = 0
		case status == http.StatusOK:
			number, err := r.print(body)
			if err != nil {
				return err
			}
			confirm := "after=" + strconv.Itoa(number)
			// Only the listening test has no number. It wants an answer before anything else.
			if !r.stay || number == 0 {
				_, _, _ = r.ask(ctx, "?wait=0&"+confirm)
				return nil
			}
			tries, query = 0, "?stay=1&"+confirm
		default:
			return errors.New(strings.TrimSpace(visible(body)))
		}
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (r *receiver) awayAfter(tries int) time.Duration {
	return r.away * time.Duration(min(1<<(tries-1), mostAway))
}

// print answers the number to confirm. What was not printed must not be confirmed, so that
// the park sends it once more.
func (r *receiver) print(body []byte) (int, error) {
	first, news, _ := bytes.Cut(body, []byte("\n"))
	number, err := strconv.Atoi(strings.TrimSpace(string(first)))
	if err != nil || number < 0 {
		return 0, errors.New("看不懂樂園的回應，先不等了。")
	}
	if _, err := io.WriteString(r.out, strings.TrimRight(visible(news), "\n")+"\n"); err != nil {
		return 0, err
	}
	return number, nil
}

// visible drops what could move the cursor of a terminal, turn the text around or pass for
// the end of a line.
func visible(text []byte) string {
	return strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Zl, unicode.Zp) {
			return ' '
		}
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(string(text), "\uFFFD"))
}

// watchParents ends the wait with the conversation that began it: when one of the
// programs above this one is gone, nobody is left to read the news.
func watchParents(ctx context.Context) context.Context {
	ctx, end := context.WithCancelCause(ctx)
	there := parents()
	go func() {
		for range time.Tick(5 * time.Second) {
			if !there() {
				end(errGone)
				return
			}
		}
	}()
	return ctx
}
