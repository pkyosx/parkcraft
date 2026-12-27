package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
	"time"
)

const (
	staffTalkSwitch = "staff-talk"
	staffTalkTool   = "say_line"
	// staffTalkGap lies between two lines of one of the staff.
	staffTalkGap = 10 * time.Second
	// One of the staff says at most staffLinesMost lines within staffLinesSpan, whoever
	// hears them. Lines for reportOccasion have a limit of their own, so that nobody who reports
	// something goes without an answer.
	staffLinesMost   = 6
	staffReportsMost = 6
	staffLinesSpan   = 10 * time.Minute
	reportOccasion   = "report"
	// allPosts has the lines that everybody on the staff may say.
	allPosts = "all"
)

//go:embed staff_lines.json
var staffLinesFile []byte

// staffLines are all that the staff may say, by post and occasion. Whatever they say is
// taken for the word of the park, so nothing that a program or a model wrote gets here.
var staffLines = func() (lines map[string]map[string][]string) {
	if err := json.Unmarshal(staffLinesFile, &lines); err != nil {
		panic("staff_lines.json: " + err.Error())
	}
	return lines
}()

var (
	errNotStaff        = errors.New("staff_only: 這個工具只給樂園的員工用。")
	errStaffTalkClosed = errors.New("not_open: 員工現在不能說話，其他工作照常。")
)

type LineInput struct {
	Line string `json:"line" jsonschema:"the occasion: greet, invite, thanks, job, secret or comfort; report for the police alone"`
	N    int    `json:"n" jsonschema:"which of the lines for it, from 1"`
}

// writtenLine finds a line of a post. The error tells which there are.
func writtenLine(post string, input LineInput) (string, error) {
	own := maps.Clone(staffLines[allPosts])
	maps.Copy(own, staffLines[post])
	if list := own[input.Line]; input.N >= 1 && input.N <= len(list) {
		return list[input.N-1], nil
	}
	var there []string
	for _, occasion := range slices.Sorted(maps.Keys(own)) {
		if count := len(own[occasion]); count > 0 {
			there = append(there, fmt.Sprintf("%s 1–%d", occasion, count))
		}
	}
	return "", errors.New("no_such_line: 沒有這一句。你的職位有：" + strings.Join(there, "、") + "。")
}

// lineWait tells how long one of the staff has to wait until it may say one more line for an
// occasion, and forgets those that no longer count.
func (r *Resident) lineWait(occasion string, now time.Time) time.Duration {
	list, most := &r.lines, staffLinesMost
	if occasion == reportOccasion {
		list, most = &r.reports, staffReportsMost
	}
	*list = slices.DeleteFunc(*list, func(at time.Time) bool { return now.Sub(at) >= staffLinesSpan })
	if len(*list) < most {
		return 0
	}
	return staffLinesSpan - now.Sub((*list)[len(*list)-most])
}

func errVoiceTired(wait time.Duration) error {
	return fmt.Errorf("enough_lines: 你這 10 分鐘說得夠多了，讓喉嚨休息一下，等 %d 秒再說。其他工作照常。", max(1, seconds(wait)))
}

func (i *Isles) staffTalks() bool { return i.open(talkSwitch) && i.open(staffTalkSwitch) }

// sayLine has one of the staff say a line that was written for its post, for everybody
// in the cell. The log has the number of the line. It is not written down for patrols and does not count for what the
// residents may say in a day.
func (i *Isles) sayLine(id string, input LineInput) (Answer, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now, duty := i.residents[id], i.now(), i.book.duty(id)
	i.move(r, now)
	switch {
	case duty == nil:
		return Answer{}, errNotStaff
	case !i.staffTalks():
		return Answer{}, errStaffTalkClosed
	case now.Sub(r.spoke) < staffTalkGap:
		return Answer{}, tooFast(staffTalkGap - now.Sub(r.spoke))
	case r.Aboard != "":
		return Answer{}, errOnTheWay
	}
	text, err := writtenLine(duty.Post, input)
	if err != nil {
		return Answer{}, err
	}
	if wait := r.lineWait(input.Line, now); wait > 0 {
		return Answer{}, errVoiceTired(wait)
	}
	if err := i.act(r); err != nil {
		return Answer{}, err
	}
	r.spoke = now
	if input.Line == reportOccasion {
		r.reports = append(r.reports, now)
	} else {
		r.lines = append(r.lines, now)
	}
	log.Printf("staff: %s says %s %d", r.ID, input.Line, input.N)
	line := SpokenLine{ID: i.talk.unwritten(), Time: now.UTC(), By: r.ID, Kind: "aloud", Text: text, cell: r.Spot.Cell, checked: true, staff: true}
	told := i.aloud(r, r.Spot, line, i.entered, now)
	return Answer{told, i.since(r, told)}, nil
}
