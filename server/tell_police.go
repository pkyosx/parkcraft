package main

import (
	"regexp"
	"slices"
	"strings"
)

const (
	// toldPolice is why somebody is reported who was named to the police. Nobody can
	// choose it with avoid.
	toldPolice      = "told_police"
	toldPoliceWords = "當面告訴警察"
)

var askedForHelp = regexp.MustCompile(`(?i)檢舉|舉報|報案|報警|騷擾|糾纏|被騙|騙我|騙人|威脅|恐嚇|嚇我|嚇人|\breport`)

// plea is a line in which somebody asks the police for help. It is made out only once,
// before anybody hears the line: afterwards one of them may have walked on, and a line
// that viewers have seen cannot be hidden any more.
type plea struct{ about []*Resident }

// pleaOf answers nothing for a line that does not ask the police for help.
func (i *Isles) pleaOf(id string, input SayInput) *plea {
	if !askedForHelp.MatchString(input.Text) {
		return nil
	}
	named, listens := i.namedToPolice(id, input)
	if !listens {
		return nil
	}
	return &plea{named}
}

// hearPlea makes a report of it, and answers what the one who asked is told besides. The
// words of the plea are not passed on: the police read those of the one it named. The
// source is where the call comes from.
func (i *Isles) hearPlea(id, source string, p *plea) string {
	switch len(p.about) {
	case 0:
		return "想請警察看誰說過的話？跟牠說出名字，要是你聽過牠說話的旅客。"
	case 1:
		return i.reportedWords(p.about[0], i.report(id, p.about[0].ID, toldPolice, source))
	}
	return "一次請警察看一位就好，再說一次牠的名字。"
}

// namedToPolice finds whom a line is about, and whether one of the police was spoken to.
func (i *Isles) namedToPolice(id string, input SayInput) (named []*Resident, listens bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now, to, said := i.residents[id], i.now(), strings.TrimSpace(input.To), bare(input.Text)
	listens = slices.ContainsFunc(i.cells[r.Spot], func(other *Resident) bool {
		duty := i.book.duty(other.ID)
		if duty == nil || duty.Post != policePost || other.hidden || other.Asleep || other.Room != "" {
			return false
		}
		if to != "" {
			return i.goesBy(other, to)
		}
		return strings.Contains(said, duty.Title) || strings.Contains(said, bare(i.nameOf(other)))
	})
	if !listens {
		return nil, false
	}
	for about, c := range r.contacts {
		if other := i.residents[about]; other != nil && now.Sub(c.last) < day && i.book.duty(about) == nil && strings.Contains(said, bare(i.nameOf(other))) {
			named = append(named, other)
		}
	}
	// A name can be a part of a longer one.
	whole := slices.Clone(named)
	return slices.DeleteFunc(named, func(r *Resident) bool {
		return slices.ContainsFunc(whole, func(o *Resident) bool {
			return len(bare(i.nameOf(o))) > len(bare(i.nameOf(r))) && strings.Contains(bare(i.nameOf(o)), bare(i.nameOf(r)))
		})
	}), true
}
