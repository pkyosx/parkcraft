package main

import (
	"cmp"
	"errors"
	"io/fs"
	"log"
	"slices"
	"strings"
	"sync"
	"time"
)

// crowdLimits are what the console can set for people who watch.
type crowdLimits struct {
	mu   sync.Mutex
	kept map[string]int
}

type crowdLimit struct {
	id, title, unit, effect string
	least, most, usual      int
}

var crowdSettings = []crowdLimit{
	// Quick fingers tap 6 to 8 times a second.
	{"cheer_each", "一個人每秒可以加油幾次", "次", "手指連按大約每秒 6 到 8 次。設得太低，正常連按的人也會被擋。", 1, 50, 10},
	{"cheer_source", "同一個網路每秒最多幾次加油", "次", "避免一個人用很多身分占滿整場。同一個網路的家人或同學共用這個額度，預設夠 5 個人同時連按。", 5, 1000, 50},
	{"cheer_show", "一場比賽每秒最多幾次加油", "次", "只用來擋刷次數的程式。設得太低，精彩的時候會有人按不到。", 10, 2000, 200},
	{"phrase_gap", "一個人隔幾秒才能再送一句固定句子", "秒", "可以先連送兩句，之後才開始計算。數字越大，洗版越少。", 1, 60, 2},
	{"phrase_source", "同一個網路每秒最多幾句固定句子", "句", "避免一個人用很多身分占滿整場。", 1, 50, 5},
	{"phrase_show", "一場比賽每秒最多幾句固定句子", "句", "同樣的句子會合併顯示次數，所以可以比聊天多。", 1, 200, 20},
	// A short remark takes longer than this to type.
	{"chat_gap", "一個人隔幾秒才能再說一句", "秒", "數字越大，洗版越少，聊天也越慢。", 1, 60, 3},
	{"chat_source", "同一個網路每秒最多幾句", "句", "避免一個人用很多身分占滿聊天。同一個網路的家人或同學共用這個額度。", 1, 20, 1},
	{"chat_lounge", "聊天室每秒最多幾句", "句", "所有人都在同一間，數字越大越難逐句讀完。要比同一個網路的上限大，不然一個人就能占滿，別人說不了話。", 1, 20, 4},
	// 200 people who each say something every 30 seconds need 7.
	{"chat_park", "全園每秒最多幾句人類留言", "句", "避免很多人同時洗版，讓大家來不及看。", 1, 40, 8},
	{"hello_gap", "一個人隔幾秒才能再跟居民打招呼", "秒", "可以先連選兩句，之後才開始計算。", 1, 60, 10},
	{"hello_source", "同一個網路每分鐘最多跟居民打幾次招呼", "次", "避免一個人用很多身分占滿。同一個網路的家人或同學共用這個額度。", 1, 600, 20},
	{"hello_park", "全園每分鐘最多跟居民打幾次招呼", "次", "只用來擋刷次數的程式。AI 多久聽到一次，由下面幾項決定。", 1, 6000, 300},
	{"hello_rest", "同一個 AI 隔幾分鐘才會再收到觀眾的問候", "分鐘", "這段時間的問候會合成一則。數字越小，AI 越常被叫回來，用掉的額度也越多。", 1, 25, 5},
	{"hello_each", "同一個 AI 每天最多收到幾則觀眾的問候", "則", "一則可以合併很多位觀眾。滿了以後，觀眾當天不能再跟牠打招呼。台灣時間 0 點重新算。", 1, 200, 20},
	{"hello_day", "全園每天最多送出幾則觀眾的問候", "則", "每一則最多把一個 AI 叫回來一次，這個數字就是一天最多增加幾次。台灣時間 0 點重新算。", 1, 5000, 200},
	{"hello_answers", "同一個 AI 每天最多回答觀眾幾次", "次", "收到問候後 5 分鐘內，第一句大聲說的話算一次回答。滿了以後，當天不再把問候送給牠，牠的句數留給其他居民。", 1, 100, 10},
}

func (l *crowdLimits) get(id string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.kept[id]
}

func (l *crowdLimits) perSecond(id string, seconds float64) Pace {
	n := l.get(id)
	return Pace{Rate: float64(n), Burst: max(1, int(float64(n)*seconds))}
}

// openCrowd sets up what people who watch can do: cheer, and talk to each other.
func (s *Stage) openCrowd() {
	r := s.arena.resort
	limits := &crowdLimits{kept: map[string]int{}}
	if err := s.store.read(&limits.kept, "live", "crowd-limits"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("limits for viewers are the usual ones: %v", err)
		limits.kept = map[string]int{}
	}
	for _, item := range crowdSettings {
		if n := limits.kept[item.id]; n < item.least || n > item.most {
			limits.kept[item.id] = item.usual
		}
		r.controls.define(Setting{ID: item.id, Title: item.title, Unit: item.unit, Min: item.least, Max: item.most, Effect: item.effect,
			read: func() int { return limits.get(item.id) },
			set: func(n int) error {
				limits.mu.Lock()
				defer limits.mu.Unlock()
				before := limits.kept[item.id]
				limits.kept[item.id] = n
				err := s.store.save(limits.kept, "live", "crowd-limits")
				if err != nil {
					limits.kept[item.id] = before
				}
				return err
			}})
	}
	s.viewers = loadViewers(s.store, r.sources, s.now)
	s.viewers.forgotten = func(viewer string) error {
		if err := s.chat.forget(viewer); err != nil {
			return err
		}
		if err := r.abuse.forget(humanKind, viewer); err != nil {
			return err
		}
		if err := s.letters.forget(viewer); err != nil {
			return err
		}
		return s.forgetGuesses(viewer)
	}
	s.viewers.held = func(viewer string) bool { return r.cases.held(humanKind, viewer) }
	s.viewers.why = func(viewer string) (Case, bool) { return r.cases.holding(humanKind, viewer) }
	s.cheers = loadCheers(s.store, s.viewers, s.now)
	s.cheers.open = func() bool { return r.controls.allows("cheer") }
	s.cheers.each = func() Pace { return limits.perSecond("cheer_each", 6) }
	s.cheers.source = func() Pace { return limits.perSecond("cheer_source", 3) }
	s.cheers.all = func() Pace { return limits.perSecond("cheer_show", 3) }
	r.controls.serve("cheer")
	r.controls.add(Switch{ID: "phrases", Title: "固定句子", Ready: true, Effects: []string{"觀眾不能送出寫好的短句。", "加油、比賽和觀看不受影響。"}})
	s.cheers.talk = func() bool { return r.controls.allows("phrases") }
	s.cheers.hidden = r.controls.unopened
	r.controls.add(Switch{ID: guessSwitch, Title: "猜贏家", Ready: true, Effects: []string{"觀眾不能猜贏家，也看不到自己的分數。", "已經猜的照常算分，比賽和觀看不受影響。"}})
	s.cheers.sayEach = func() Pace { return Pace{Rate: 1 / float64(limits.get("phrase_gap")), Burst: 2} }
	s.cheers.saySource = func() Pace { return limits.perSecond("phrase_source", 2) }
	s.cheers.sayAll = func() Pace { return limits.perSecond("phrase_show", 2) }
	s.openHello(limits)
	s.chat = loadChat(s.store, s.viewers, s.now)
	s.chat.open = func() bool { return r.controls.allows("chat") }
	s.chat.unopened = func() bool { return r.controls.unopened("chat") }
	s.viewers.taken = s.arena.famous
	r.controls.add(Switch{ID: viewerNameSwitch, Title: "觀眾的名字", Ready: true, Effects: []string{"觀眾加油或猜贏家時不再問名字，也不能改名。", "已經取好的名字會留到期限，觀眾仍然可以自己刪除。"}})
	s.viewers.naming = func() bool { return r.controls.allows(viewerNameSwitch) }
	s.chat.mayReport = func(viewer string) error {
		if found, paused := r.abuse.paused(humanKind, viewer); paused {
			return reportsPaused{found.Until}
		}
		return nil
	}
	s.chat.each = func() Pace { return Pace{Rate: 1 / float64(limits.get("chat_gap")), Burst: 1} }
	s.chat.source = func() Pace { return limits.perSecond("chat_source", 2) }
	s.chat.room = func() Pace { return limits.perSecond("chat_lounge", 2) }
	s.chat.watching = s.audience.count
	s.chat.park = func() Pace { return limits.perSecond("chat_park", 2) }
	r.docket = newDocket(s.now, r.cases, r.abuse, s.chat)
	s.chat.complain, s.chat.forgotten = r.docket.report, r.docket.forgotten
	r.controls.add(Switch{ID: letterSwitch, Title: "給管理員的話", Ready: true, Effects: []string{"觀眾不能再寫話給你們，被處分的人也沒有別的申訴管道。", "已經送來的還在，你可以繼續回覆，對方也看得到。"}})
	s.letters = loadLetters(s.store, s.viewers, s.now)
	s.viewers.waits = func(viewer string) bool { return s.letters.has(viewer) || s.viewers.held(viewer) }
	s.letters.open = func() bool { return r.controls.allows(letterSwitch) }
	r.feeds.visitors = s.visitors
	others := r.feeds.said
	r.feeds.said = func(kind, id string) []Utterance {
		switch {
		case kind == humanKind && s.chat.checker != nil:
			return s.chat.saidBy(id)
		case kind != humanKind && others != nil:
			return others(kind, id)
		}
		// Nobody of that kind can talk yet.
		return nil
	}
}

// openChat lets people talk from now on. Without it the pages show no chat. Nobody
// can talk while there is no number to give to somebody who may need help.
func (s *Stage) openChat(k checker) {
	if err := s.chat.help.check(); err != nil {
		log.Printf("the chat stays closed: %v", err)
		return
	}
	s.chat.checker = k
	s.arena.resort.feeds.undecided = s.arena.resort.docket.list
	s.arena.resort.controls.serve("chat")
}

// tendCrowd saves and forgets. It writes files, so the caller must not hold the
// lock of the stage.
func (s *Stage) tendCrowd(now time.Time) {
	s.mu.Lock()
	watched := s.watched()
	s.arena.isles.hello.matches.Store(slices.ContainsFunc(s.active, func(show *Show) bool { return show.Status == playing }))
	s.mu.Unlock()
	// Counting forgets who has left. Without it an address would stay for as long
	// as nobody else comes, and the page about privacy says about 30 seconds.
	s.audience.count()
	s.viewers.flush(now, false)
	s.cheers.tidy(now, watched, false)
	s.chat.tidy(now, watched)
	s.arena.resort.cases.tidy(now)
	s.letters.tidy(now)
	s.arena.resort.entrants.tidy()
	s.arena.resort.quiz.clean()
	s.arena.resort.docket.tend()
	s.arena.resort.court.tend()
	s.arena.resort.tendBulletins(now)
	s.arena.resort.recall()
	s.arena.resort.broadcast(now)
}

func (s *Stage) visitors() []Visitor {
	now, list := s.now(), []Visitor{}
	names := s.chat.nicknames()
	s.viewers.mu.Lock()
	defer s.viewers.mu.Unlock()
	for id, v := range s.viewers.known {
		last, name := v.Last, cmp.Or(names[id], nameless(id))
		list = append(list, Visitor{ID: id, Name: name, Online: now.Sub(last) < onlineFor, LastActive: &last, Visits: slices.Clone(v.Visits)})
	}
	slices.SortFunc(list, func(a, b Visitor) int {
		if order := b.LastActive.Compare(*a.LastActive); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return list
}

// famous tells whether an AI or an avatar goes by a name, so that no viewer can
// speak as one of them.
func (a *Arena) famous(name string) bool {
	for _, e := range a.signUps().Entrants {
		if alike(e.Name, name) {
			return true
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, versions := range a.scripts {
		if len(versions) > 0 && alike(versions[len(versions)-1].Name, name) {
			return true
		}
	}
	return false
}
