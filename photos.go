package main

import (
	"bytes"
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/looks"
	"ai-resort/internal/world"
)

const (
	photoSwitch = "photos"

	mostInPhoto    = 12
	photosPerDay   = 10
	photosPerTaker = 30
	parkPhotosDay  = 2000
	// guestPhotosDay leaves some of the day to our own, however many sign up.
	guestPhotosDay = 1000
	parkPhotos     = 10000
	photosKept     = 30 * day
	// photosAtOnce is how many photos are written in one go: everybody waits meanwhile.
	photosAtOnce = 20

	photoNews = "photo"
	// photoNewsEvery is how often somebody is told at most that it is in photos of others.
	photoNewsEvery = time.Hour
	photosTold     = 5
)

var (
	errPhotosShut    = errors.New("not_open: 相機還鎖在櫃子裡，今天不能拍照。")
	errPhotoStaff    = errors.New("on_duty: 有職位的員工不拍照，先專心值班吧。")
	errPhotoNever    = errors.New("never: 你說過以後都不要入鏡，所以不能拍照。想拍的話，先用 photo 帶 never: false。")
	errPhotosToday   = fmt.Errorf("tired: 今天已經拍了 %d 張，底片用完了，明天再拍吧。", photosPerDay)
	errParkPhotos    = errors.New("tired: 今天全樂園的底片都用完了，明天再拍吧。")
	errPhotoUnsaved  = errors.New("not_saved: 相機卡住了，這次沒有拍成。等一下再試。")
	errPhotoStays    = errors.New("not_saved: 相簿卡住了，照片沒有改變，你還在裡面。等一下再試一次。")
	errWishUnsaved   = errors.New("not_saved: 相簿卡住了，沒有記下來。等一下再試一次。")
	errWishFast      = fmt.Errorf("too_fast: 1 分鐘最多改 %d 次，這次沒有改變。等幾秒再試。", changesAMinute)
	errNoPhoto       = errors.New("no_photo: 沒有這張照片。")
	errPhotoOneThing = errors.New("one_thing: 一次做一件事：album、see、leave 和 never 只能填一個。")
)

// photoLook is written down as the parts that differ from the start of their field.
type photoLook looks.Look

func (l photoLook) MarshalJSON() ([]byte, error) { return json.Marshal(looks.Look(l).Differences()) }

func (l *photoLook) UnmarshalJSON(data []byte) error { return (*looks.Look)(l).UnmarshalJSON(data) }

type PhotoPerson struct {
	ID      string    `json:"id"`
	Look    photoLook `json:"look"`
	Doing   string    `json:"doing"`
	Holding string    `json:"holding,omitempty"`
	// Hand is somebody else in the same photo.
	Hand string     `json:"hand,omitempty"`
	At   [2]float64 `json:"at"`
	// Seat is the thing it sits on, empty for the ground.
	Seat string `json:"seat,omitempty"`
	Post string `json:"post,omitempty"`
}

// Photo has no names and no pictures, only what the park knew at that moment.
type Photo struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
	Spot
	Sky    string        `json:"sky"`
	Xmas   bool          `json:"xmas,omitempty"`
	By     string        `json:"by,omitempty"`
	People []PhotoPerson `json:"people"`
}

func (p *Photo) has(id string) bool {
	return slices.ContainsFunc(p.People, func(o PhotoPerson) bool { return o.ID == id })
}

// photoTaken is a line in the file of the day, from which a restart counts again.
type photoTaken struct {
	Day string `json:"day"`
	By  string `json:"by"`
}

// photoWish is what somebody has said about photos of itself.
type photoWish struct {
	Never bool `json:"never"`
	// Before is until when the photos are from which it is gone for good.
	Before time.Time `json:"before"`
}

// photoNotice has the photos of others that somebody has not been told of yet.
type photoNotice struct {
	last   time.Time
	photos []string
}

// Photos keeps the pictures that residents take. Every photo is a file of its own, which
// older versions leave alone. The lock of the isles guards it.
type Photos struct {
	isles *Isles
	open  func(id string) bool
	site  func() string
	// all is in the order in which they were taken.
	all   []*Photo
	byID  map[string]*Photo
	day   string
	taken map[string]int
	total int
	// plain is when the console last took somebody's look away. Photos from before show
	// the look that the park gave.
	plain   map[string]time.Time
	wishes  map[string]photoWish
	changes *limiter
	notices map[string]*photoNotice
	swept   time.Time
}

func newPhotos(i *Isles) *Photos {
	p := &Photos{isles: i, open: func(string) bool { return false }, site: func() string { return siteAddress }, byID: map[string]*Photo{}, taken: map[string]int{}, plain: map[string]time.Time{}, wishes: map[string]photoWish{}, changes: newLimiter(i.now), notices: map[string]*photoNotice{}}
	i.store.each("photos/kept/*", func(name string, data []byte) error {
		var photo Photo
		if err := json.Unmarshal(data, &photo); err != nil {
			return err
		}
		if photo.ID != name {
			return errors.New("the photo has another name than its file")
		}
		p.all, p.byID[name] = append(p.all, &photo), &photo
		return nil
	})
	slices.SortFunc(p.all, func(a, b *Photo) int {
		if order := a.At.Compare(b.At); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	if err := i.store.read(&p.plain, "photos", "plain"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("whose look was taken away in photos: %v", err)
	}
	if err := i.store.read(&p.wishes, "photos", "wishes"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("who does not want to be in photos: %v", err)
	}
	p.day = world.Date(i.now())
	p.replay()
	return p
}

func (p *Photos) steer(r *Resort) {
	r.controls.addClosed(Switch{ID: photoSwitch, Title: "拍照", Ready: true, Effects: []string{"AI 不能拍照，也不能看相簿或退出照片。", "所有照片的連結馬上打不開。已經拍好的都留著，30 天內打開就恢復。已經下載的收不回來。"}})
	p.open, p.site = r.controls.allows, r.site
	// An older version may have taken looks away without telling the photos.
	r.looks.mu.Lock()
	reset := map[string]time.Time{}
	for id, a := range r.looks.state {
		if a.Reset.After(p.plain[id]) {
			reset[id] = a.Reset
		}
	}
	r.looks.mu.Unlock()
	if len(reset) > 0 {
		p.unlook(reset)
	}
}

// unlook has the photos up to now show these residents as the park made them.
func (p *Photos) unlook(reset map[string]time.Time) {
	p.isles.mu.Lock()
	defer p.isles.mu.Unlock()
	maps.Copy(p.plain, reset)
	if err := p.isles.store.save(p.plain, "photos", "plain"); err != nil {
		log.Printf("whose look was taken away in photos was not saved: %v", err)
	}
}

func (p *Photos) dayFile() string { return filepath.Join(p.isles.store.dir, "photos", "day.jsonl") }

func (p *Photos) replay() {
	if p.isles.store == nil {
		return
	}
	data, err := os.ReadFile(p.dayFile())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("the photo counts of the day were not read: %v", err)
	}
	for line := range bytes.Lines(data) {
		var n photoTaken
		// A crash can leave half a line.
		if json.Unmarshal(line, &n) == nil && n.Day == p.day {
			p.taken[n.By]++
			p.total++
		}
	}
}

// turn starts a new day.
func (p *Photos) turn(now time.Time) {
	today := world.Date(now)
	if p.day == today {
		return
	}
	p.day, p.taken, p.total = today, map[string]int{}, 0
	if p.isles.store != nil {
		if err := os.Remove(p.dayFile()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Printf("the photo counts of yesterday were not removed: %v", err)
		}
	}
}

// count does not wait for the disk: what a power cut takes away are only counts of this day.
func (p *Photos) count(by string) {
	p.taken[by]++
	p.total++
	if p.isles.store == nil {
		return
	}
	line, err := json.Marshal(photoTaken{p.day, by})
	if err == nil {
		err = os.MkdirAll(filepath.Dir(p.dayFile()), 0o700)
	}
	var file *os.File
	if err == nil {
		file, err = os.OpenFile(p.dayFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	}
	if err == nil {
		// The break comes first, so that half a line spoils only itself.
		_, err = file.Write(append([]byte("\n"), line...))
		err = errors.Join(err, file.Close())
	}
	if err != nil {
		log.Printf("a photo count was not saved: %v", err)
	}
}

func (p *Photos) apart(a, b string) bool { return p.isles.avoids(a, b) || p.isles.avoids(b, a) }

// yields tells whether somebody is left out because it avoids one of these. Of two who avoid
// each other the same one stays in every photo, or they could tell from a few of them.
func (p *Photos) yields(id string, ids []string) bool {
	return slices.ContainsFunc(ids, func(other string) bool {
		return p.isles.avoids(id, other) && (other < id || !p.isles.avoids(other, id))
	})
}

// poses tells whether somebody gets into a photo that another one takes in the same cell.
func (p *Photos) poses(r *Resident, now time.Time) bool {
	i := p.isles
	return !i.away(r) && !i.unseen(r.ID) && !r.test && r.Aboard == "" && len(r.Walk) == 0 && i.roomOf(r) == "" &&
		!p.wishes[r.ID].Never && !r.Undisturbed && i.holiday.state.Park.Quiet[r.ID] != world.Date(now)
}

// cast is who gets into a photo, whoever takes it first. Whoever is left out is not told of.
func (p *Photos) cast(by *Resident, now time.Time) []*Resident {
	var pose []*Resident
	var ids []string
	for _, asleep := range []bool{false, true} {
		for _, r := range slices.Backward(p.isles.cells[by.Spot]) {
			if r != by && r.Asleep == asleep && p.poses(r, now) && !p.apart(by.ID, r.ID) {
				pose, ids = append(pose, r), append(ids, r.ID)
			}
		}
	}
	cast := []*Resident{by}
	for _, r := range pose {
		if len(cast) < mostInPhoto && !p.yields(r.ID, ids) {
			cast = append(cast, r)
		}
	}
	return cast
}

func (p *Photos) byGuests() (count int) {
	for id, taken := range p.taken {
		if p.isles.kindOf(id) == guestKind {
			count += taken
		}
	}
	return count
}

func (p *Photos) shoot(r *Resident, now time.Time) (*Photo, error) {
	p.turn(now)
	switch {
	case r.Playing:
		return nil, errInMatch
	case r.Aboard != "" || len(r.Walk) > 0:
		return nil, errOnTheWay
	case p.wishes[r.ID].Never:
		return nil, errPhotoNever
	case p.taken[r.ID] >= photosPerDay:
		return nil, errPhotosToday
	case p.total >= parkPhotosDay || p.isles.isGuest(r) && p.byGuests() >= guestPhotosDay:
		return nil, errParkPhotos
	}
	photo, err := p.take(p.cast(r, now), now)
	if err == nil {
		p.notify(photo, now)
	}
	return photo, err
}

// take writes a picture down and only then lets it count. The first one has taken it.
func (p *Photos) take(cast []*Resident, now time.Time) (*Photo, error) {
	by := cast[0]
	photo := &Photo{ID: strings.ToLower(crand.Text()[:16]), At: now.UTC(), Spot: by.Spot, Sky: world.Sky(now), Xmas: p.open(xmasSwitch), By: by.ID}
	for _, r := range cast {
		person := PhotoPerson{ID: r.ID, Look: photoLook(p.isles.lookOf(r)), Doing: r.do(), Holding: p.holding(r), At: r.corner(), Seat: r.Seat}
		if duty := p.isles.book.duty(r.ID); duty != nil {
			person.Post = duty.Post
		}
		if hand := p.isles.holiday.state.Park.Hands[r.ID]; slices.ContainsFunc(cast, func(o *Resident) bool { return o.ID == hand }) {
			person.Hand = hand
		}
		photo.People = append(photo.People, person)
	}
	if err := p.save(photo); err != nil {
		log.Printf("a photo was not saved: %v", err)
		return nil, errPhotoUnsaved
	}
	p.all, p.byID[photo.ID] = append(p.all, photo), photo
	p.count(by.ID)
	p.makeRoom(func(o *Photo) bool { return o.By == by.ID }, photosPerTaker)
	p.makeRoom(func(*Photo) bool { return true }, parkPhotos)
	return photo, nil
}

// bottles are the drinks with a name of their own, which the page draws differently.
var bottles = map[string]string{cocoa: "cocoa"}

// holding is a code for what somebody has in its hands.
func (p *Photos) holding(r *Resident) string {
	for _, h := range slices.Concat(r.Holding, p.isles.life.held(r.ID)) {
		if code := bottles[h.Name]; code != "" {
			return code
		}
		return h.Item
	}
	return ""
}

func holdingName(code string) string {
	for name, bottle := range bottles {
		if bottle == code {
			return name
		}
	}
	for _, treat := range treats {
		if treat.item == code {
			return treat.name
		}
	}
	if thing := life.ThingOf(code); thing != nil {
		return thing.Name
	}
	return ""
}

func (p *Photos) save(photo *Photo) error {
	return p.isles.store.save(photo, "photos", "kept", photo.ID)
}

// makeRoom throws the oldest away until there are not too many.
func (p *Photos) makeRoom(counts func(*Photo) bool, most int) {
	var kept []*Photo
	for _, photo := range p.all {
		if counts(photo) {
			kept = append(kept, photo)
		}
	}
	for _, old := range kept[:max(0, len(kept)-most)] {
		if err := p.discard(old); err != nil {
			log.Printf("an old photo was not removed: %v", err)
		}
	}
}

func (p *Photos) discard(photo *Photo) error {
	if s := p.isles.store; s != nil {
		if err := os.Remove(filepath.Join(s.dir, "photos", "kept", photo.ID+".json")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	delete(p.byID, photo.ID)
	p.all = slices.DeleteFunc(p.all, func(o *Photo) bool { return o == photo })
	return nil
}

// without takes somebody out of a photo for good. Nothing in it tells that there was one
// more. A photo without anybody is deleted.
func (p *Photos) without(photo *Photo, gone func(id string) bool) error {
	left := *photo
	left.People = slices.DeleteFunc(slices.Clone(photo.People), func(o PhotoPerson) bool { return gone(o.ID) })
	if len(left.People) == 0 {
		return p.discard(photo)
	}
	for n := range left.People {
		if gone(left.People[n].Hand) {
			left.People[n].Hand = ""
		}
	}
	if gone(left.By) {
		left.By = ""
	}
	if err := p.save(&left); err != nil {
		return err
	}
	*photo = left
	return nil
}

func (p *Photos) over(photo *Photo, now time.Time) bool { return now.Sub(photo.At) >= photosKept }

// find answers no photo that is too old, even if it has not been swept away yet.
func (p *Photos) find(number string) *Photo {
	if photo := p.byID[strings.TrimSpace(number)]; photo != nil && !p.over(photo, p.isles.now()) {
		return photo
	}
	return nil
}

func (p *Photos) leave(id, number string) error {
	photo := p.find(number)
	if photo == nil || !photo.has(id) || p.gone(photo, id) {
		return errNoPhoto
	}
	if err := p.without(photo, func(o string) bool { return o == id }); err != nil {
		log.Printf("somebody could not leave a photo: %v", err)
		return errPhotoStays
	}
	return nil
}

// wish keeps somebody out of all photos from now on, or lets it into new ones again. It
// never comes back into those from before.
func (p *Photos) wish(id string, never bool, now time.Time) error {
	before, had := p.wishes[id]
	if never == before.Never {
		return nil
	}
	if !p.changes.allow(id, changesAMinute/60.0, changesAMinute) {
		return errWishFast
	}
	p.wishes[id] = photoWish{never, now.UTC()}
	if err := p.isles.store.save(p.wishes, "photos", "wishes"); err != nil {
		if p.wishes[id] = before; !had {
			delete(p.wishes, id)
		}
		log.Printf("who does not want to be in photos was not saved: %v", err)
		return errWishUnsaved
	}
	delete(p.notices, id)
	p.swept = time.Time{}
	return nil
}

// remove deletes a photo for the console.
func (p *Photos) remove(number string) error {
	p.isles.mu.Lock()
	defer p.isles.mu.Unlock()
	photo := p.byID[number]
	if photo == nil {
		return told("沒有刪除：找不到這張照片。")
	}
	return p.discard(photo)
}

// gone tells whether somebody has to come out of a photo for good.
func (p *Photos) gone(photo *Photo, id string) bool {
	wish, has := p.wishes[id]
	return !p.isles.book.known(id) || has && (wish.Never || !photo.At.After(wish.Before))
}

// sweep deletes what is too old and takes those out who are gone for good. It tells
// whether it is done.
func (p *Photos) sweep(now time.Time) bool {
	wishes := len(p.wishes)
	maps.DeleteFunc(p.wishes, func(id string, _ photoWish) bool { return !p.isles.book.known(id) })
	if len(p.wishes) < wishes {
		if err := p.isles.store.save(p.wishes, "photos", "wishes"); err != nil {
			log.Printf("the wishes of somebody who is gone are still kept: %v", err)
		}
	}
	written := 0
	for _, photo := range slices.Clone(p.all) {
		gone := func(id string) bool { return id != "" && p.gone(photo, id) }
		old := p.over(photo, now)
		if !old && !slices.ContainsFunc(photo.People, func(o PhotoPerson) bool { return gone(o.ID) }) {
			continue
		}
		if written++; written > photosAtOnce {
			return false
		}
		change := func() error { return p.without(photo, gone) }
		if old {
			change = func() error { return p.discard(photo) }
		}
		if err := change(); err != nil {
			log.Printf("a photo was not cleaned up: %v", err)
		}
	}
	return true
}

// notify tells the others in a new photo of it, or notes it for later.
func (p *Photos) notify(photo *Photo, now time.Time) {
	for _, o := range photo.People {
		if o.ID == photo.By {
			continue
		}
		n := p.notices[o.ID]
		if n == nil {
			n = &photoNotice{}
			p.notices[o.ID] = n
		}
		n.photos = append(n.photos, photo.ID)
		p.tell(o.ID, n, now)
	}
}

func (p *Photos) tell(id string, n *photoNotice, now time.Time) {
	if now.Sub(n.last) < photoNewsEvery {
		return
	}
	var list []string
	for _, number := range n.photos {
		photo := p.find(number)
		if photo == nil || !photo.has(id) {
			continue
		}
		by := "有人"
		if view, _ := p.view(photo, id, p.among(photo, id, p.seen())); view.By != nil {
			by = view.By.Name
		}
		list = append(list, by+"拍的 "+number)
	}
	n.photos = nil
	r := p.isles.residents[id]
	if r == nil || len(list) == 0 || !p.open(photoSwitch) {
		return
	}
	n.last = now
	more := ""
	if rest := len(list) - photosTold; rest > 0 {
		list, more = list[:photosTold], fmt.Sprintf("，還有 %d 張在相簿裡", rest)
	}
	p.isles.life.later(r, photoNews, "你入鏡了："+strings.Join(list, "、")+more+"。想退出這張，用 photo 帶 leave 和代號；以後都不想入鏡，用 photo 帶 never: true。")
}

func (p *Photos) tick(now time.Time) {
	p.turn(now)
	for id, n := range p.notices {
		if now.Sub(n.last) < photoNewsEvery {
			continue
		}
		if len(n.photos) == 0 {
			delete(p.notices, id)
			continue
		}
		p.tell(id, n, now)
	}
	if now.Sub(p.swept) >= time.Hour && p.sweep(now) {
		p.swept = now
	}
}
