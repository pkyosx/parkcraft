package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
)

// What an owner decides about reports, see judging.go.

const (
	remarkItem = "remark"

	ownerDecided = "Owner 決定"
)

var (
	errOtherCase = told("沒有改變：這個案件和你看到的不一樣了，可能有新的檢舉，或已經處理過。請重新整理再看一次。")
	errAuthorOut = told("沒有改變：對方已經刪除這些留言，沒有證據可以處罰。可以按「沒有違規，結案」。")
	errNotChosen = told("沒有改變：請選違規類別，並至少勾選一則違規的留言或暱稱。")
)

// fixedCharges are for owners, who may write about whoever reported it, and for cases that
// are over.
var fixedCharges = func() map[string]string {
	charges := map[string]string{harmRule: "留言或暱稱傷到別人"}
	for rule, words := range ruleWords {
		charges[rule] = words
	}
	return charges
}()

// ReportedItem is a reported remark, or a nickname above one.
type ReportedItem struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

func itemsOf(reports []Complaint) []ReportedItem {
	list := []ReportedItem{}
	has := func(kind string, fits func(ReportedItem) bool) bool {
		return slices.ContainsFunc(list, func(o ReportedItem) bool { return o.Kind == kind && fits(o) })
	}
	for _, c := range reports {
		r := c.Remark
		if !has(nameKind, func(o ReportedItem) bool { return o.Text == r.Name }) {
			list = append(list, ReportedItem{nameOf(r.ID), nameKind, r.Name})
		}
		if !has(remarkItem, func(o ReportedItem) bool { return o.ID == r.ID }) {
			list = append(list, ReportedItem{r.ID, remarkItem, r.Text})
		}
	}
	return list
}

// OwnerVerdict is what an owner chose. Seen is everything that was on the page.
type OwnerVerdict struct {
	Seen     []string `json:"seen"`
	Evidence []string `json:"evidence"`
	Rule     string   `json:"rule"`
	Why      string   `json:"why"`
}

// stopped finds a case that waits for a person, as long as it is still what that person
// saw. ending is held, so that it stays like that.
func (d *docket) stopped(id string, seen []string) (*inquiry, []Complaint, error) {
	d.settle()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.expire(d.now())
	d.hold()
	at := slices.IndexFunc(d.inquiries, func(q *inquiry) bool { return q.id == id && q.stuck })
	if at < 0 {
		return nil, nil, errOtherCase
	}
	q := d.inquiries[at]
	var items []string
	for _, item := range itemsOf(q.reports) {
		items = append(items, item.ID)
	}
	if !slices.Equal(slices.Sorted(slices.Values(items)), slices.Sorted(slices.Values(seen))) {
		return nil, nil, errOtherCase
	}
	return q, slices.Clone(q.reports), nil
}

// letStay closes the reports of remarks that an owner found nothing wrong with. What is
// not public any more has nothing to stay. It may be called again after an error.
func (d *docket) letStay(remarks []string) error {
	for _, id := range remarks {
		_, err := d.chat.keep(id)
		if errors.Is(err, errTakenAway) {
			err = d.chat.resolve(id)
		}
		if err != nil && !errors.Is(err, errDecided) {
			log.Printf("the reports of %s were not closed: %v", id, err)
			return errUnsaved
		}
	}
	return nil
}

// over ends a case that an owner decided. The lock is not held.
func (d *docket) over(q *inquiry, kept []string, done ...closing) {
	d.mu.Lock()
	d.inquiries = slices.DeleteFunc(d.inquiries, func(o *inquiry) bool { return o == q })
	d.closings = append(d.closings, done...)
	if len(kept) > 0 {
		d.clean(q.subject.ID, kept)
	}
	d.wake()
	d.mu.Unlock()
	d.settle()
}

// acquit ends a case without a punishment for anybody.
func (d *docket) acquit(id string, seen []string) (Party, error) {
	d.ending.Lock()
	defer d.ending.Unlock()
	q, reports, err := d.stopped(id, seen)
	if err != nil {
		return Party{}, err
	}
	remarks := remarksOf(reports)
	if err := d.letStay(remarks); err != nil {
		return q.subject, err
	}
	d.over(q, remarks)
	return q.subject, nil
}

// sentenceBy files a case that an owner decided, with the same punishment as from the
// keepers. What was not chosen stays. The case is empty when there is no new punishment.
func (d *docket) sentenceBy(who, id string, v OwnerVerdict) (Party, Case, error) {
	if !slices.Contains(caseRules, v.Rule) || len(v.Evidence) == 0 {
		return Party{}, Case{}, errNotChosen
	}
	if v.Why == "" {
		v.Why = ownerDecided
	} else if displayable("why", v.Why, 1, reviewNote) != nil {
		return Party{}, Case{}, told(fmt.Sprintf("沒有存檔：理由最多 %d 個字，而且只能一行。", reviewNote))
	}
	d.ending.Lock()
	defer d.ending.Unlock()
	q, reports, err := d.stopped(id, v.Seen)
	if err != nil {
		return Party{}, Case{}, err
	}
	own := Case{Subject: q.subject, Origin: "report", Rule: v.Rule, Charge: fixedCharges[v.Rule], Reason: v.Why, Judge: who, Owner: true, Opened: d.now()}
	var names, kept []string
	for _, item := range itemsOf(reports) {
		if !slices.Contains(v.Evidence, item.ID) {
			continue
		}
		at := slices.IndexFunc(reports, func(c Complaint) bool { return c.Remark.ID == item.ID || nameOf(c.Remark.ID) == item.ID })
		r := reports[at].Remark
		u := Utterance{ID: item.ID, Kind: humanKind, At: r.At, Place: r.Show, From: r.Name, Text: item.Text}
		if item.Kind == nameKind {
			u.Kind, names = nameKind, append(names, item.Text)
		}
		own.Evidence = append(own.Evidence, u)
	}
	if len(own.Evidence) != len(v.Evidence) {
		return q.subject, Case{}, errOtherCase
	}
	// An author may have deleted everything since the reports were read.
	left := d.chat.complaints(func(c Complaint) bool { return !c.Closed && c.Remark.State != withdrawn })
	for _, c := range reports {
		if !slices.ContainsFunc(left, func(o Complaint) bool { return o.Remark.ID == c.Remark.ID }) {
			return q.subject, Case{}, errAuthorOut
		}
		if !slices.Contains(v.Evidence, c.Remark.ID) && !slices.Contains(names, c.Remark.Name) && !slices.Contains(kept, c.Remark.ID) {
			kept = append(kept, c.Remark.ID)
		}
	}
	// This comes first: after a crash nobody would know that these were read.
	if err := d.letStay(kept); err != nil {
		return q.subject, Case{}, err
	}
	for _, id := range remarksOf(reports) {
		if !slices.Contains(kept, id) {
			own.Reported = append(own.Reported, id)
		}
	}
	filed, err := d.file(id, own, reports)
	if err != nil {
		return q.subject, Case{}, err
	}
	done := []closing{closingOf(own, own.Reported)}
	for _, name := range names {
		done = append(done, closing{viewer: q.subject.ID, name: name})
	}
	d.over(q, kept, done...)
	return q.subject, filed, nil
}

// ownerRoutes keep the reason out of the record, which is never deleted.
func (d *docket) ownerRoutes(change func(path, problem string, run func(*http.Request, *Action) error)) {
	const unsaved = "沒有存檔，案件還在，請再按一次。"
	decide := func(path, name string, run func(who, id string, v OwnerVerdict, action *Action) (Party, error)) {
		change("undecided/{case}/"+path, unsaved, func(req *http.Request, action *Action) error {
			id := req.PathValue("case")
			action.Action, action.Target = name, id
			var v OwnerVerdict
			if err := json.NewDecoder(req.Body).Decode(&v); err != nil {
				return told("格式錯誤。")
			}
			subject, err := run(action.Who, id, v, action)
			if err == nil {
				action.Target = caseTarget(id, subject)
			}
			return err
		})
	}
	decide("clear", "判檢舉沒有違規", func(_, id string, v OwnerVerdict, _ *Action) (Party, error) { return d.acquit(id, v.Seen) })
	decide("convict", "判檢舉有違規", func(who, id string, v OwnerVerdict, action *Action) (Party, error) {
		subject, filed, err := d.sentenceBy(who, id, v)
		if err == nil {
			action.After, action.Detail = "案件 "+filed.ID+"："+filed.Charge, "理由寫在案件裡"
			if filed.ID == "" {
				action.After, action.Detail = "只拿掉留言", "都是上次處分以前說的，不再加罰"
			}
		}
		return subject, err
	})
}
