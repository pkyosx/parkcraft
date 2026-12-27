package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	paperSize     = 256 << 10
	paperPatience = 30 * time.Second

	videoSize     = 20 << 20
	posterSize    = 2 << 20
	mediaRoom     = 300 << 20
	mediaPatience = 5 * time.Minute

	mostVideos = 10
	// videosOfSource lets a family watch behind one address.
	videosOfSource = 3
	// videoPatience keeps a slow viewer from holding a place for good. Players ask for the
	// rest again.
	videoPatience = 5 * time.Minute
)

// paperMedia is an uploaded file under a name that the server chose.
type paperMedia struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// mediaKinds are what may be uploaded, by what the content looks like.
var mediaKinds = map[string]struct {
	ending, title string
	most          int64
}{
	"video/mp4":  {".mp4", "影片", videoSize},
	"image/png":  {".png", "封面", posterSize},
	"image/jpeg": {".jpg", "封面", posterSize},
}

func (p *papers) folder() string { return filepath.Join(p.store.dir, "paper", "media") }

func (p *papers) path(m *paperMedia) string { return filepath.Join(p.folder(), m.File) }

// playable tells whether both files are there. A restored backup has none.
func (p *papers) playable(x paperIssue) bool {
	for _, m := range []*paperMedia{x.Video, x.Poster} {
		if m == nil {
			return false
		}
		if _, err := os.Stat(p.path(m)); err != nil {
			return false
		}
	}
	return true
}

func (p *papers) discard(list ...*paperMedia) {
	for _, m := range list {
		if m == nil {
			continue
		}
		if err := os.Remove(p.path(m)); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("paper: not removed: %v", err)
		}
	}
}

// sweep deletes files that no issue has: they are left from an upload that was cut off.
func (p *papers) sweep() {
	if p.store == nil {
		return
	}
	files, _ := os.ReadDir(p.folder())
	for _, file := range files {
		if !slices.ContainsFunc(p.issues, func(x paperIssue) bool {
			return x.Video != nil && x.Video.File == file.Name() || x.Poster != nil && x.Poster.File == file.Name()
		}) {
			p.discard(&paperMedia{File: file.Name()})
		}
	}
}

func (p *papers) room() (left int64, err error) {
	files, err := os.ReadDir(p.folder())
	left = mediaRoom
	for _, file := range files {
		info, bad := file.Info()
		if bad != nil {
			return 0, bad
		}
		left -= info.Size()
	}
	return left, err
}

// upload takes a video or a poster, whichever the content is, for an issue that is not
// published. length is what the request announces, or -1.
func (p *papers) upload(issue string, content io.Reader, length int64) (title string, err error) {
	if !p.uploading.TryLock() {
		return "", told("沒有收下：另一個檔案正在上傳，請等它傳完。")
	}
	defer p.uploading.Unlock()
	p.mu.Lock()
	x, err := p.changeable(issue)
	p.mu.Unlock()
	if err != nil {
		return "", err
	}
	if x.Status == paperBroken {
		return "", told("沒有收下：這一期的檔案讀不出來。")
	}
	in := bufio.NewReader(content)
	head, _ := in.Peek(512)
	kind, fits := mediaKinds[http.DetectContentType(head)]
	if !fits {
		return "", told("沒有收下：影片只收 mp4，封面只收 PNG 或 JPEG，看的是檔案內容，不是檔名。")
	}
	tooLarge := told(fmt.Sprintf("沒有收下：%s最大 %d MB。", kind.title, kind.most>>20))
	full := told(fmt.Sprintf("沒有收下：小報的影片和封面加起來最多 %d MB，已經放不下了。請先把舊的一期撤下，再拿掉它的影片。", mediaRoom>>20))
	if err := os.MkdirAll(p.folder(), 0o700); err != nil {
		return "", err
	}
	left, err := p.room()
	switch {
	case err != nil:
		return "", err
	case length > kind.most:
		return "", tooLarge
	case left <= 0 || length > left:
		return "", full
	}
	draft, err := os.CreateTemp(p.folder(), ".draft-*")
	if err != nil {
		return "", err
	}
	// After the rename there is nothing left to remove.
	defer func() { _ = os.Remove(draft.Name()) }()
	sum := sha256.New()
	size, cut := io.Copy(io.MultiWriter(draft, sum), io.LimitReader(in, min(kind.most, left)+1))
	err = errors.Join(draft.Sync(), draft.Close())
	switch {
	case size > kind.most:
		return "", tooLarge
	case size > left:
		return "", full
	case cut != nil || length >= 0 && size != length:
		return "", told("沒有收下：檔案沒有傳完，請再傳一次。")
	case err != nil:
		return "", err
	}
	m := &paperMedia{File: strings.ToLower(rand.Text()) + kind.ending, SHA256: hex.EncodeToString(sum.Sum(nil)), Size: size}

	p.mu.Lock()
	defer p.mu.Unlock()
	now, err := p.changeable(issue)
	if err != nil {
		return "", err
	}
	if now.Lead.ID != x.Lead.ID {
		return "", told("沒有收下：上傳的時候，這一期換了一篇報導。")
	}
	if err := os.Rename(draft.Name(), p.path(m)); err != nil {
		return "", err
	}
	old := now.Poster
	if kind.most == videoSize {
		old, now.Video = now.Video, m
	} else {
		now.Poster = m
	}
	if err := p.put(now); err != nil {
		p.discard(m)
		return "", err
	}
	p.discard(old)
	return kind.title, nil
}

func (p *papers) removeMedia(issue string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	x, err := p.changeable(issue)
	if err != nil {
		return err
	}
	video, poster := x.Video, x.Poster
	if video == nil && poster == nil {
		return told("沒有改變：這一期沒有影片，也沒有封面。")
	}
	x.Video, x.Poster = nil, nil
	if err := p.put(x); err != nil {
		return err
	}
	p.discard(video, poster)
	return nil
}

// ShownPaper is an issue as readers get it. What is not listed here stays inside.
type ShownPaper struct {
	Issue       int          `json:"issue"`
	Date        string       `json:"date"`
	Status      string       `json:"status"`
	PublishedAt *time.Time   `json:"published_at,omitempty"`
	CorrectedAt *time.Time   `json:"corrected_at,omitempty"`
	Lead        *ShownStory  `json:"lead,omitempty"`
	Editor      *ShownEditor `json:"editor,omitempty"`
	Others      []ShownOther `json:"others,omitempty"`
}

type ShownStory struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	ScreenTitle  string         `json:"screen_title"`
	NewsPoint    string         `json:"news_point"`
	ReporterName string         `json:"reporter_name"`
	Islands      []string       `json:"islands"`
	Matches      []string       `json:"matches"`
	Video        *PaperVideo    `json:"video"`
	Body         [][]PaperPiece `json:"body"`
	Quotes       []ShownQuote   `json:"quotes"`
}

type ShownQuote struct {
	N           int    `json:"n"`
	SpeakerName string `json:"speaker_name"`
	Text        string `json:"text"`
	Island      string `json:"island"`
}

type ShownEditor struct {
	Name    string `json:"name"`
	Comment string `json:"comment"`
}

type ShownOther struct {
	Title        string   `json:"title"`
	ReporterName string   `json:"reporter_name"`
	Islands      []string `json:"islands"`
	WhyNot       string   `json:"why_not"`
}

// PaperRow is an issue in a list.
type PaperRow struct {
	Issue  int    `json:"issue"`
	Date   string `json:"date"`
	Title  string `json:"title"`
	ID     string `json:"id"`
	Status string `json:"status,omitempty"`
}

func (p *papers) shown(x paperIssue) ShownPaper {
	lead := x.Lead
	story := &ShownStory{ID: lead.ID, Title: lead.Title, ScreenTitle: lead.ScreenTitle, NewsPoint: lead.NewsPoint, ReporterName: lead.ReporterName, Islands: lead.Islands, Matches: append([]string{}, lead.Matches...), Body: lead.Body, Quotes: []ShownQuote{}}
	for _, q := range lead.Quotes {
		story.Quotes = append(story.Quotes, ShownQuote{q.N, q.SpeakerName, q.Text, q.Island})
	}
	if p.playable(x) {
		at := fmt.Sprintf("/api/paper/%d/", x.Issue)
		story.Video = &PaperVideo{URL: at + "video", Poster: at + "poster"}
	}
	shown := ShownPaper{Issue: x.Issue, Date: x.Date, Status: x.Status, PublishedAt: x.PublishedAt, CorrectedAt: x.CorrectedAt, Lead: story, Editor: &ShownEditor{x.Editor.Name, x.Editor.Comment}}
	for _, o := range x.Others {
		shown.Others = append(shown.Others, ShownOther{o.Title, o.ReporterName, append([]string{}, o.Islands...), o.WhyNot})
	}
	return shown
}

// latest answers the newest issue that is published, or nil. Do not call it while holding
// a lock of the islands: it looks up whether the quotes still stand.
func (p *papers) latest() *ShownPaper {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recheck()
	return p.newest()
}

// out tells whether there is anything to read. The map asks all the time, so it does not
// look the quotes up again and may be a minute late.
func (p *papers) out() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.ContainsFunc(p.issues, func(x paperIssue) bool { return x.Status == paperPublished })
}

// newest is latest for those who hold the lock and have rechecked.
func (p *papers) newest() *ShownPaper {
	for _, x := range slices.Backward(p.issues) {
		if x.Status == paperPublished {
			shown := p.shown(x)
			return &shown
		}
	}
	return nil
}

// front is what the page of the paper shows first.
func (p *papers) front() map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recheck()
	rows, begun := []PaperRow{}, false
	for _, x := range slices.Backward(p.issues) {
		begun = begun || x.Status == paperPublished || x.Status == paperWithdrawn
		if x.Status == paperPublished {
			rows = append(rows, PaperRow{Issue: x.Issue, Date: x.Date, Title: x.Lead.Title, ID: x.Lead.ID})
		}
	}
	return map[string]any{"latest": p.newest(), "issues": rows, "begun": begun}
}

var errNoIssue = errors.New("no such issue")

// public answers an issue that is published, or was. A draft is as unknown as a number
// that was never used.
func (p *papers) public(issue string) (paperIssue, ShownPaper, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recheck()
	x, err := p.find(issue)
	switch {
	case err == nil && x.Status == paperPublished:
		return x, p.shown(x), nil
	case err == nil && x.Status == paperWithdrawn:
		return x, ShownPaper{Issue: x.Issue, Date: x.Date, Status: x.Status}, nil
	}
	return paperIssue{}, ShownPaper{}, errNoIssue
}

func (x paperIssue) media(name string) *paperMedia {
	if name == "video" {
		return x.Video
	}
	return x.Poster
}

// sendMedia answers a file, or the part that is asked for.
func (p *papers) sendMedia(w http.ResponseWriter, req *http.Request, m *paperMedia) {
	var file *os.File
	err := errNoIssue
	if m != nil {
		file, err = os.Open(p.path(m))
	}
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": errNoIssue.Error()})
		return
	}
	defer func() { _ = file.Close() }()
	for kind, about := range mediaKinds {
		if about.ending == filepath.Ext(m.File) {
			w.Header().Set("Content-Type", kind)
		}
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, req, "", time.Time{}, file)
}

func (p *papers) routes(mux *http.ServeMux, viewers *audience) {
	mux.HandleFunc("GET /api/paper", viewers.open(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, p.front())
	}))
	mux.HandleFunc("GET /api/paper/{issue}", viewers.open(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		_, shown, err := p.public(req.PathValue("issue"))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, shown)
	}))
	send := func(w http.ResponseWriter, req *http.Request, name string) {
		w.Header().Set("Cache-Control", "no-store")
		var m *paperMedia
		// Without one of the two files the issue has no video at all.
		if x, shown, err := p.public(req.PathValue("issue")); err == nil && shown.Lead != nil && shown.Lead.Video != nil {
			m = x.media(name)
		}
		p.sendMedia(w, req, m)
	}
	mux.HandleFunc("GET /api/paper/{issue}/poster", func(w http.ResponseWriter, req *http.Request) { send(w, req, "poster") })
	mux.HandleFunc("GET /api/paper/{issue}/video", func(w http.ResponseWriter, req *http.Request) {
		source, _, err := originOf(req)
		if err != nil {
			writeJSON(w, refusal(err), map[string]string{"error": err.Error()})
			return
		}
		leave, ok := p.videos.take("", source)
		if !ok {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Retry-After", "30")
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "too many videos are being sent"})
			return
		}
		defer leave()
		limit := http.NewResponseController(w)
		_ = limit.SetWriteDeadline(time.Now().Add(videoPatience))
		// The connection may be used again for something else.
		defer func() { _ = limit.SetWriteDeadline(time.Time{}) }()
		send(w, req, "video")
	})
}

// AdminPaper is an issue at the console, with what the reviewer has to see.
type AdminPaper struct {
	Paper ShownPaper `json:"paper"`
	Text  string     `json:"text"`
	Hash  string     `json:"hash"`
	// Fault is why it could not be published now.
	Fault       string       `json:"fault,omitempty"`
	Doubts      []PaperDoubt `json:"doubts"`
	Review      PaperReview  `json:"review"`
	Agreed      string       `json:"agreed"`
	WithdrawnAt *time.Time   `json:"withdrawn_at"`
	Video       *paperMedia  `json:"video"`
	Poster      *paperMedia  `json:"poster"`
}

func (p *papers) desk(issue string) (any, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recheck()
	x, err := p.find(issue)
	if err != nil {
		return nil, err
	}
	return AdminPaper{Paper: p.shown(x), Text: x.readable(), Hash: x.hash(), Fault: p.fault(x), Doubts: x.Doubts, Review: x.Review, Agreed: x.Agreed, WithdrawnAt: x.WithdrawnAt, Video: x.Video, Poster: x.Poster}, nil
}

func (p *papers) list() []PaperRow {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recheck()
	rows := []PaperRow{}
	for _, x := range slices.Backward(p.issues) {
		rows = append(rows, PaperRow{x.Issue, x.Date, x.Lead.Title, x.Lead.ID, x.Status})
	}
	return rows
}

func (c *admin) paperRoutes(serve func(string, http.HandlerFunc), read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	p := c.resort.papers
	read("paper", func(*http.Request) (any, error) {
		return map[string]any{"issues": p.list(), "reviewer": paperReviewer, "video_size": videoSize, "poster_size": posterSize}, nil
	})
	read("paper/{issue}", func(req *http.Request) (any, error) { return p.desk(req.PathValue("issue")) })
	for _, name := range []string{"video", "poster"} {
		serve("GET /admin/api/paper/{issue}/"+name, c.signedIn(func(w http.ResponseWriter, req *http.Request, _ session) {
			p.mu.Lock()
			x, _ := p.find(req.PathValue("issue"))
			p.mu.Unlock()
			p.sendMedia(w, req, x.media(name))
		}))
	}

	const unsaved = "沒有改變：無法存檔。"
	target := func(req *http.Request) string {
		if n, err := strconv.Atoi(req.PathValue("issue")); err == nil {
			return paperTarget(n)
		}
		return "小報"
	}
	change("paper", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "小報交稿", "小報"
		data, err := io.ReadAll(moreOf(req, paperSize, paperPatience))
		if err != nil {
			return refusePaper("稿子最大 %d KB，或是沒有傳完。", paperSize>>10)
		}
		var confirmed []int
		for _, n := range req.URL.Query()["confirm"] {
			quote, err := strconv.Atoi(n)
			if err != nil {
				return refusePaper("確認的句子編號要是數字。")
			}
			confirmed = append(confirmed, quote)
		}
		x, err := p.handIn(data, confirmed, req.URL.Query().Get("of"))
		if err != nil {
			return err
		}
		action.Target, action.After = paperTarget(x.Issue), x.hash()
		if len(x.Doubts) > 0 {
			action.Detail = "人工確認說話的人：" + doubtsOf(x.Doubts)
		}
		return nil
	})
	change("paper/{issue}/media", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "上傳小報的影片或封面", target(req)
		title, err := p.upload(req.PathValue("issue"), moreOf(req, videoSize+1, mediaPatience), req.ContentLength)
		action.Detail = title
		return err
	})
	change("paper/{issue}/media/remove", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "拿掉小報的影片和封面", target(req)
		return p.removeMedia(req.PathValue("issue"))
	})
	change("paper/{issue}/publish", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "放上小報", target(req)
		var input struct{ Hash, Agreed string }
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		if err := p.publish(req.PathValue("issue"), input.Hash, input.Agreed); err != nil {
			return err
		}
		action.After, action.Detail = input.Hash, paperReviewer+" 同意的訊息："+input.Agreed+"（系統沒有查證）"
		return nil
	})
	change("paper/{issue}/withdraw", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "撤下小報", target(req)
		return p.withdraw(req.PathValue("issue"))
	})
}
