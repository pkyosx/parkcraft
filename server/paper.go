package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	paperDraft     = "draft"
	paperPublished = "published"
	paperWithdrawn = "withdrawn"
	// paperBroken stands for a file that cannot be read.
	paperBroken = "broken"
	// paperReviewer agrees to every issue before it is published.
	paperReviewer = "人工"
	paperEvery    = time.Minute

	mostParagraphs  = 40
	mostInParagraph = 40
	mostQuotes      = 40
	mostPeople      = 40
	mostOthers      = 20
	mostPlaced      = 20
)

// Paper is one issue of the newspaper as the editors hand it in. What the server fills
// in is accepted and replaced, so that the whole form can be pasted.
type Paper struct {
	Issue       int          `json:"issue"`
	Date        string       `json:"date"`
	Status      string       `json:"status"`
	Lead        PaperStory   `json:"lead"`
	Editor      PaperEditor  `json:"editor"`
	Others      []PaperOther `json:"others"`
	Review      PaperReview  `json:"review"`
	PublishedAt *time.Time   `json:"published_at"`
	CorrectedAt *time.Time   `json:"corrected_at"`
	WithdrawnAt *time.Time   `json:"withdrawn_at"`
}

type PaperStory struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	ScreenTitle string `json:"screen_title"`
	// Video is always null here: the file is uploaded at the console.
	Video        *PaperVideo    `json:"video"`
	NewsPoint    string         `json:"news_point"`
	ReporterID   string         `json:"reporter_id"`
	ReporterName string         `json:"reporter_name"`
	Islands      []string       `json:"islands"`
	Matches      []string       `json:"matches"`
	People       []string       `json:"people"`
	Body         [][]PaperPiece `json:"body"`
	Quotes       []PaperQuote   `json:"quotes"`
}

type PaperVideo struct {
	URL    string `json:"url"`
	Poster string `json:"poster"`
}

// PaperPiece is either narration or the number of a quote.
type PaperPiece struct {
	Text  string `json:"text,omitempty"`
	Quote int    `json:"quote,omitempty"`
}

type PaperQuote struct {
	N           int       `json:"n"`
	SpeakerID   string    `json:"speaker_id"`
	SpeakerName string    `json:"speaker_name"`
	Text        string    `json:"text"`
	At          time.Time `json:"at"`
	Island      string    `json:"island"`
	Source      string    `json:"source"`
}

type PaperEditor struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Comment string `json:"comment"`
}

type PaperOther struct {
	Title        string   `json:"title"`
	ReporterID   string   `json:"reporter_id"`
	ReporterName string   `json:"reporter_name"`
	Islands      []string `json:"islands"`
	WhyNot       string   `json:"why_not"`
}

type PaperReview struct {
	QuotesCheckedAt *time.Time `json:"quotes_checked_at"`
	SafetyCheckedBy *string    `json:"safety_checked_by"`
	SafetyCheckedAt *time.Time `json:"safety_checked_at"`
}

// paperIssue is an issue with what only the server and the console know.
type paperIssue struct {
	Paper
	// Lines are where each quote is from, for stands.
	Lines map[int][]string `json:"lines"`
	// Doubts are the quotes whose speaker a person has confirmed.
	Doubts []PaperDoubt `json:"doubts,omitempty"`
	// Agreed is the message with which the reviewer agreed, as it was typed in.
	Agreed string      `json:"agreed,omitempty"`
	Video  *paperMedia `json:"video,omitempty"`
	Poster *paperMedia `json:"poster,omitempty"`

	// unsaved is set while a withdrawal is only in memory.
	unsaved bool
}

// papers has every issue in a file of its own.
type papers struct {
	resort *Resort
	store  *store
	// uploading lets one file in at a time, so that the room that is left is known.
	uploading sync.Mutex
	// videos counts what is being sent to viewers.
	videos *seats

	// mu may be held while the locks for quotes are taken, never the other way round.
	mu     sync.Mutex
	issues []paperIssue
	looked time.Time
}

func loadPapers(r *Resort, s *store) *papers {
	p := &papers{resort: r, store: s, videos: &seats{ofSource: videosOfSource, most: mostVideos, taken: map[string]int{}}}
	whole := true
	s.each("paper/*", func(name string, data []byte) error {
		var x paperIssue
		err := json.Unmarshal(data, &x)
		if err == nil && name != strconv.Itoa(x.Issue) {
			err = errors.New("the file name is not its issue")
		}
		if err != nil {
			whole = false
			// The number stays taken; the store never writes over a broken file.
			if n, bad := strconv.Atoi(name); bad == nil {
				p.issues = append(p.issues, paperIssue{Paper: Paper{Issue: n, Status: paperBroken}})
			}
			return err
		}
		p.issues = append(p.issues, x)
		return nil
	})
	slices.SortFunc(p.issues, func(a, b paperIssue) int { return a.Issue - b.Issue })
	if whole {
		p.sweep()
	}
	return p
}

const quoteMarks = "「」『』“”\"｢｣〝〞＂"

var (
	paperMarkup = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://|[a-z0-9-]+\.[a-z]{2,}|<[a-z/!?]|&#?[a-z0-9]+;`)
	storyID     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-[a-z0-9-]{1,40}$`)
	paperRef    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,39}$`)
	messageRef  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:._/#-]{2,99}$`)
)

func refusePaper(format string, values ...any) error {
	return told("沒有收下：" + fmt.Sprintf(format, values...))
}

func plainWords(text string, most int) bool {
	// Other widths of the same letters make an address as well.
	wide := norm.NFKC.String(text)
	return displayable("", text, 1, most) == nil && !strings.ContainsRune(text, utf8.RuneError) && !forbidden.MatchString(wide) && !paperMarkup.MatchString(wide)
}

func paperText(field, text string, most int) error {
	if !plainWords(text, most) {
		return refusePaper("%s 要有 1 到 %d 個字，只能是一行純文字，不能有網址、HTML 或看不見的字元。", field, most)
	}
	if strings.ContainsAny(text, quoteMarks) {
		return refusePaper("%s 裡有引號。居民說過的話要放進 quotes，其他地方不能用引號。", field)
	}
	return nil
}

// PaperDoubt is a quote with somebody else named between its speaker and itself.
type PaperDoubt struct {
	N int `json:"n"`
	// Nearest is empty if a short name fits two residents.
	Nearest string `json:"nearest"`
	Speaker string `json:"speaker"`
}

// doubtful asks for a confirmation of just these quotes.
type doubtful struct {
	quotes []PaperDoubt
	// of is the hash of the draft that the confirmation has to be for.
	of string
}

func (doubtful) Error() string { return "the speakers are not confirmed" }

func (d doubtful) Unwrap() error {
	if len(d.quotes) == 0 {
		return refusePaper("沒有需要確認說話的人的引用，請不要附確認。")
	}
	return refusePaper("請確認說話的人：%s。", doubtsOf(d.quotes))
}

func doubtsOf(quotes []PaperDoubt) string {
	var list []string
	for _, q := range quotes {
		nearest := "最近提到的是" + q.Nearest
		if q.Nearest == "" {
			nearest = "最近的名字分不出是哪一位"
		}
		list = append(list, fmt.Sprintf("第 %d 句%s，稿子寫的是%s", q.N, nearest, q.Speaker))
	}
	return strings.Join(list, "；")
}

func readPaper(data []byte) (x Paper, err error) {
	in := json.NewDecoder(bytes.NewReader(data))
	in.DisallowUnknownFields()
	if err := in.Decode(&x); err != nil {
		if name, unknown := strings.CutPrefix(err.Error(), "json: unknown field "); unknown {
			return x, refusePaper("格式裡沒有 %s 這個欄位。", name)
		}
		var kind *json.UnmarshalTypeError
		if errors.As(err, &kind) {
			return x, refusePaper("%s 的格式不對。", kind.Field)
		}
		return x, refusePaper("這不是完整的 JSON，或時間的寫法不對。")
	}
	if _, err := in.Token(); !errors.Is(err, io.EOF) {
		return x, refusePaper("JSON 後面還有別的內容。")
	}
	return x, nil
}

// ours tells whether an article may be about a resident.
func (r *Resort) ours(who string) bool {
	entrant, _ := r.entrants.get(who)
	return entrant.Kind == "" && r.citable(who)
}

// fits checks all that does not depend on what was really said, and answers the quotes
// whose speaker a person has to confirm.
func (r *Resort) fits(x Paper) ([]PaperDoubt, error) {
	lead := x.Lead
	type field struct {
		name, text string
		most       int
	}
	fields := []field{
		{"title", lead.Title, 40}, {"screen_title", lead.ScreenTitle, 10}, {"news_point", lead.NewsPoint, 80}, {"reporter_name", lead.ReporterName, 20},
		{"editor.name", x.Editor.Name, 20}, {"editor.comment", x.Editor.Comment, 300},
	}
	refs := []field{{"reporter_id", lead.ReporterID, 0}, {"editor.id", x.Editor.ID, 0}}
	islands := slices.Clone(lead.Islands)
	for i, o := range x.Others {
		at := fmt.Sprintf("others 第 %d 篇的 ", i+1)
		fields = append(fields, field{at + "title", o.Title, 60}, field{at + "reporter_name", o.ReporterName, 20}, field{at + "why_not", o.WhyNot, 300})
		refs = append(refs, field{at + "reporter_id", o.ReporterID, 0})
		islands = append(islands, o.Islands...)
	}
	for _, id := range lead.Matches {
		refs = append(refs, field{"matches", id, 0})
	}
	for _, f := range fields {
		if err := paperText(f.name, f.text, f.most); err != nil {
			return nil, err
		}
	}
	for _, f := range refs {
		if !paperRef.MatchString(f.text) {
			return nil, refusePaper("%s 只能有英文、數字和連字號，最多 40 個字。", f.name)
		}
	}
	switch {
	case !storyID.MatchString(lead.ID) || !r.pastDay(lead.day()):
		return nil, refusePaper("lead.id 要像 2026-12-24-ninetynine，開頭是新聞那天的日期，不能是以後的日子。")
	case lead.Video != nil:
		return nil, refusePaper("video 要是 null，影片交稿後在這裡上傳。")
	case len(lead.Islands) == 0:
		return nil, refusePaper("islands 至少要有一座島。")
	}
	for _, list := range []struct {
		name        string
		count, most int
	}{{"islands", len(islands), mostPlaced * 2}, {"matches", len(lead.Matches), mostPlaced}, {"people", len(lead.People), mostPeople}, {"others", len(x.Others), mostOthers}, {"quotes", len(lead.Quotes), mostQuotes}, {"body", len(lead.Body), mostParagraphs}} {
		if list.count > list.most {
			return nil, refusePaper("%s 最多 %d 項。", list.name, list.most)
		}
	}
	for _, id := range islands {
		if r.arena.isles.world.Island(id) == nil {
			return nil, refusePaper("islands 裡有一座不在地圖上的島。")
		}
	}
	for i, who := range lead.People {
		if !r.ours(who) {
			return nil, refusePaper("people 第 %d 位不能放進報導。", i+1)
		}
	}
	if name := r.unlisted(x); name != "" {
		return nil, refusePaper("文章裡有%s，但 people 裡沒有。", name)
	}
	return r.fitsBody(lead)
}

// unlisted answers the name of an AI that is written about without being in people: the
// issue would stay when that one is jailed or blocked.
func (r *Resort) unlisted(x Paper) string {
	texts := []string{x.Lead.Title, x.Lead.ScreenTitle, x.Lead.NewsPoint, x.Editor.Comment}
	for _, o := range x.Others {
		texts = append(texts, o.Title, o.WhyNot)
	}
	for _, paragraph := range x.Lead.Body {
		for _, piece := range paragraph {
			texts = append(texts, piece.Text)
		}
	}
	for _, q := range x.Lead.Quotes {
		texts = append(texts, q.Text)
	}
	written := strings.Join(texts, "\n")
	listed := map[string]bool{}
	var names []string
	for _, who := range x.Lead.People {
		entrant, _ := r.entrants.get(who)
		names = append(names, entrant.Name)
		// Somebody else may be called just what everybody calls this one.
		listed[entrant.Name], listed[shortName(entrant.Name)] = true, true
	}
	// A longer name goes first, or a shorter one inside it would leave the rest.
	slices.SortFunc(names, func(a, b string) int { return len(b) - len(a) })
	for _, name := range names {
		written = strings.ReplaceAll(written, name, "\n")
	}
	for _, name := range r.entrants.names() {
		if name != "" && !listed[name] && strings.Contains(written, name) {
			return name
		}
	}
	return ""
}

// shortName is what follows the last 的, or nothing.
func shortName(name string) string {
	if at := strings.LastIndex(name, "的"); at > 0 {
		return name[at+len("的"):]
	}
	return ""
}

// day is when the news was, which is how the ID begins.
func (s PaperStory) day() string { return s.ID[:min(len(s.ID), len(time.DateOnly))] }

func (r *Resort) pastDay(day string) bool {
	at, err := time.ParseInLocation(time.DateOnly, day, taiwan)
	return err == nil && !at.After(r.now())
}

func (r *Resort) fitsBody(lead PaperStory) (doubts []PaperDoubt, err error) {
	quotes := map[int]PaperQuote{}
	for _, q := range lead.Quotes {
		entrant, _ := r.entrants.get(q.SpeakerID)
		_, twice := quotes[q.N]
		problem := ""
		switch {
		case q.N < 1 || twice:
			problem = "的號碼重複，或不是正整數"
		case !plainWords(q.Text, talkLength):
			problem = fmt.Sprintf("要有 1 到 %d 個字，只能是一行純文字，不能有網址、HTML 或看不見的字元", talkLength)
		case quotedWords(q.Text) != q.Text:
			problem = "的頭尾不要加引號，網頁會加"
		case !slices.Contains(lead.People, q.SpeakerID):
			problem = "說話的人不在 people 裡"
		case entrant.Name != q.SpeakerName:
			problem = "的 speaker_name 不是說話的人現在的名字"
		case q.At.IsZero():
			problem = "沒有時間"
		case r.arena.isles.world.Island(q.Island) == nil:
			problem = "的島不在地圖上"
		case q.Source != "public_talk" && q.Source != "interview":
			problem = "的 source 要是 public_talk 或 interview"
		}
		if problem != "" {
			return nil, refusePaper("第 %d 句引用%s。", q.N, problem)
		}
		quotes[q.N] = q
	}
	names := map[string][]string{}
	// Speakers are among the people.
	for _, who := range slices.Compact(slices.Sorted(slices.Values(lead.People))) {
		entrant, _ := r.entrants.get(who)
		names[entrant.Name] = append(names[entrant.Name], who)
		if short := shortName(entrant.Name); short != "" {
			names[short] = append(names[short], who)
		}
	}
	if len(lead.Body) == 0 {
		return nil, refusePaper("body 是空的。")
	}
	used := map[int]bool{}
	for i, paragraph := range lead.Body {
		if len(paragraph) == 0 || len(paragraph) > mostInParagraph {
			return nil, refusePaper("body 第 %d 段要有 1 到 %d 個部分。", i+1, mostInParagraph)
		}
		narration := ""
		for _, piece := range paragraph {
			if (piece.Text == "") == (piece.Quote == 0) {
				return nil, refusePaper("body 第 %d 段的每個部分，要是 text 或 quote 其中一種。", i+1)
			}
			if piece.Text != "" {
				if err := paperText(fmt.Sprintf("body 第 %d 段", i+1), piece.Text, 1000); err != nil {
					return nil, err
				}
				// A name does not reach across a quote.
				narration += "\n" + piece.Text
				continue
			}
			q, known := quotes[piece.Quote]
			switch {
			case !known:
				return nil, refusePaper("body 用到第 %d 句引用，但 quotes 裡沒有。", piece.Quote)
			case used[q.N]:
				return nil, refusePaper("第 %d 句引用在 body 裡用了兩次。", q.N)
			case !mentions(narration, q.SpeakerID, names):
				return nil, refusePaper("第 %d 句引用前面，同一段沒有提到說話的人。", q.N)
			}
			if nearest := lastNamed(narration, names); nearest != q.SpeakerID {
				entrant, _ := r.entrants.get(nearest)
				doubts = append(doubts, PaperDoubt{q.N, entrant.Name, q.SpeakerName})
			}
			used[q.N] = true
		}
	}
	for _, q := range lead.Quotes {
		if !used[q.N] {
			return nil, refusePaper("第 %d 句引用沒有用在 body 裡。", q.N)
		}
	}
	return doubts, nil
}

func mentions(text, who string, names map[string][]string) bool {
	for name, list := range names {
		if slices.Contains(list, who) && strings.Contains(text, name) {
			return true
		}
	}
	return false
}

// lastNamed answers who is named last in a text. A name inside a longer one does not
// count, and a short name that two residents share stands for nobody.
func lastNamed(text string, names map[string][]string) string {
	last, end := "", 0
	for name := range names {
		at := strings.LastIndex(text, name)
		if at < 0 {
			continue
		}
		if to := at + len(name); to > end || to == end && len(name) > len(last) {
			last, end = name, to
		}
	}
	if len(names[last]) != 1 {
		return ""
	}
	return names[last][0]
}

// readable is the text as readers get it: the title and the paragraphs, with an empty
// line between them. Marks inside a quote become the inner ones, so that nothing but a
// whole quote stands in 「」.
func (x Paper) readable() string {
	quotes := map[int]string{}
	for _, q := range x.Lead.Quotes {
		quotes[q.N] = "「" + strings.NewReplacer("「", "『", "」", "』").Replace(q.Text) + "」"
	}
	parts := []string{x.Lead.Title}
	for _, paragraph := range x.Lead.Body {
		var words strings.Builder
		for _, piece := range paragraph {
			words.WriteString(piece.Text + quotes[piece.Quote])
		}
		parts = append(parts, words.String())
	}
	return strings.Join(parts, "\n\n")
}

// source finds the lines behind the quotes.
func (r *Resort) source(x *paperIssue) error {
	x.Lines = map[int][]string{}
	for _, q := range x.Lead.Quotes {
		found := r.quoted(q.SpeakerID, q.Text, q.At)
		if !found.printable() {
			return refusePaper("第 %d 句引用現在不能用。", q.N)
		}
		x.Lines[q.N] = found.Lines
	}
	now := r.now().UTC()
	x.Review.QuotesCheckedAt = &now
	return nil
}

// hash covers all that readers get, and who and when the quotes are from.
func (x paperIssue) hash() string {
	sums := [2]string{}
	for i, m := range []*paperMedia{x.Video, x.Poster} {
		if m != nil {
			sums[i] = m.SHA256
		}
	}
	data, _ := json.Marshal([]any{x.Issue, x.Date, x.Lead, x.Editor, x.Others, sums})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (p *papers) save(x paperIssue) error { return p.store.save(x, "paper", strconv.Itoa(x.Issue)) }

// put saves an issue before it counts. The lock is held.
func (p *papers) put(x paperIssue) error {
	x.unsaved = false
	if err := p.save(x); err != nil {
		return err
	}
	if at := p.at(x.Issue); at >= 0 {
		p.issues[at] = x
	} else {
		p.issues = append(p.issues, x)
	}
	return nil
}

func (p *papers) at(issue int) int {
	return slices.IndexFunc(p.issues, func(x paperIssue) bool { return x.Issue == issue })
}

// find answers an issue by the number in an address. The lock is held.
func (p *papers) find(issue string) (paperIssue, error) {
	at := slices.IndexFunc(p.issues, func(x paperIssue) bool { return strconv.Itoa(x.Issue) == issue })
	if at < 0 {
		return paperIssue{}, told("沒有這一期。")
	}
	return p.issues[at], nil
}

// changeable answers an issue that readers do not have. The lock is held.
func (p *papers) changeable(issue string) (paperIssue, error) {
	x, err := p.find(issue)
	if err == nil && x.Status == paperPublished {
		err = told("沒有改變：這一期正在刊出，請先撤下。")
	}
	return x, err
}

// handIn takes a draft. The ID of its story tells which issue it is: one that is known is
// replaced, and otherwise the draft takes the place of one that was never published, so
// that no number is left out. confirmed are the quotes whose speaker a person has looked
// at in the draft with the hash of: just those in doubt, and in this very draft.
func (p *papers) handIn(data []byte, confirmed []int, of string) (paperIssue, error) {
	paper, err := readPaper(data)
	if err != nil {
		return paperIssue{}, err
	}
	x := paperIssue{Paper: paper}
	if x.Doubts, err = p.resort.fits(paper); err != nil {
		return x, err
	}
	x.Review = PaperReview{}
	if err := p.resort.source(&x); err != nil {
		return x, err
	}
	var asked []int
	for _, q := range x.Doubts {
		asked = append(asked, q.N)
	}
	slices.Sort(asked)
	if sum := hashOf(string(data)); !slices.Equal(asked, slices.Sorted(slices.Values(confirmed))) || len(asked) > 0 && of != sum {
		return x, doubtful{x.Doubts, sum}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.resort.now()
	x.Issue, x.Date, x.Status = 1, x.Lead.day(), paperDraft
	x.PublishedAt, x.CorrectedAt, x.WithdrawnAt = nil, nil, nil
	at := slices.IndexFunc(p.issues, func(old paperIssue) bool { return old.Lead.ID == x.Lead.ID })
	var dropped []*paperMedia
	if at >= 0 {
		old, err := p.changeable(strconv.Itoa(p.issues[at].Issue))
		if err != nil {
			return x, err
		}
		x.Issue, x.Date, x.Status, x.Video, x.Poster = old.Issue, old.Date, old.Status, old.Video, old.Poster
		if x.PublishedAt, x.WithdrawnAt = old.PublishedAt, old.WithdrawnAt; old.PublishedAt != nil {
			at := now.UTC()
			x.CorrectedAt = &at
		}
	} else if last := len(p.issues) - 1; last >= 0 {
		x.Issue = p.issues[last].Issue
		if p.issues[last].Status == paperDraft {
			dropped = []*paperMedia{p.issues[last].Video, p.issues[last].Poster}
		} else {
			x.Issue++
		}
	}
	if err := p.put(x); err != nil {
		return x, err
	}
	p.discard(dropped...)
	return x, nil
}

// fault names what keeps an issue from being shown now, but not why.
func (p *papers) fault(x paperIssue) string {
	for _, q := range x.Lead.Quotes {
		if !p.resort.stands(q.SpeakerID, x.Lines[q.N]) {
			return fmt.Sprintf("第 %d 句引用現在不能用。", q.N)
		}
	}
	for i, who := range x.Lead.People {
		if !p.resort.ours(who) {
			return fmt.Sprintf("people 第 %d 位現在不能放進報導。", i+1)
		}
	}
	return ""
}

func (p *papers) publish(issue, hash, agreed string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	x, err := p.changeable(issue)
	if err != nil {
		return err
	}
	switch fault := p.fault(x); {
	case !messageRef.MatchString(agreed):
		return told("沒有刊出：請填 " + paperReviewer + " 同意刊出的訊息編號。")
	case hash != x.hash():
		return told("沒有刊出：內容和你看到的不一樣，請重新看過再放上。")
	case (x.Video == nil) != (x.Poster == nil):
		return told("沒有刊出：影片和封面要一起有，或一起沒有。")
	case x.Video != nil && !p.playable(x):
		return told("沒有刊出：影片或封面的檔案不見了，請重新上傳，或把它們拿掉。")
	case fault != "":
		return told("沒有刊出：" + fault)
	}
	now, by := p.resort.now().UTC(), paperReviewer
	x.Status, x.WithdrawnAt, x.Agreed = paperPublished, nil, agreed
	x.Review.SafetyCheckedBy, x.Review.SafetyCheckedAt = &by, &now
	if x.PublishedAt == nil {
		x.PublishedAt = &now
	}
	return p.put(x)
}

func (p *papers) withdraw(issue string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	x, err := p.find(issue)
	if err != nil {
		return err
	}
	if x.Status != paperPublished {
		return told("沒有改變：這一期沒有在刊出。")
	}
	now := p.resort.now().UTC()
	x.Status, x.WithdrawnAt = paperWithdrawn, &now
	return p.put(x)
}

// recheck withdraws the issues that may no longer be shown. It counts at once, also when
// it cannot be saved: that is tried again each time. The lock is held.
func (p *papers) recheck() {
	for i := range p.issues {
		x := &p.issues[i]
		if x.Status == paperPublished {
			if fault := p.fault(*x); fault != "" {
				now := p.resort.now().UTC()
				x.Status, x.WithdrawnAt, x.unsaved = paperWithdrawn, &now, true
				p.resort.journal.note(Action{Who: "伺服器", Action: "自動撤下小報", Target: paperTarget(x.Issue), OK: true, Detail: fault})
			}
		}
		if x.unsaved {
			err := p.save(*x)
			if x.unsaved = err != nil; err != nil {
				log.Printf("the withdrawal of issue %d was not saved: %v", x.Issue, err)
			}
		}
	}
}

// tend looks once a minute, for when nobody reads the paper.
func (p *papers) tend(now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if now.Sub(p.looked).Abs() < paperEvery {
		return
	}
	p.looked = now
	p.recheck()
}

func paperTarget(issue int) string { return fmt.Sprintf("小報第 %d 期", issue) }
