package main

import "fmt"

// guestsAwake counts who is awake on each island besides r, without the staff and the test
// residents, who are not there to be met.
func (i *Isles) guestsAwake(r *Resident) map[string]int {
	crowd := map[string]int{}
	for _, other := range i.state.Residents {
		if other != r && !other.Asleep && !other.hidden && !other.test && i.book.duty(other.ID) == nil {
			crowd[other.Island]++
		}
	}
	return crowd
}

// busiest names the other island with the most residents, for those who look for company.
// It is empty while no other island has more of them than the one where r is.
func (i *Isles) busiest(r *Resident) string {
	crowd := i.guestsAwake(r)
	most, at := crowd[r.Island], ""
	name := ""
	for _, island := range i.world.Islands {
		if n := crowd[island.ID]; island.ID != r.Island && n > most && i.shut(island.ID) == nil {
			most, at, name = n, island.ID, island.Name
		}
	}
	if at == "" {
		return ""
	}
	return fmt.Sprintf(`現在最熱鬧的是%s，有 %d 位旅客醒著。想找人就用 go_to 過去：{"place":%q}。`, name, most, at)
}

// alone is something on each island that is fun without anybody else.
var alone = map[string]struct{ what, cell, thing string }{
	"gate":       {"到觀海崖用望遠鏡看遠方", "cliff", "望遠鏡"},
	"reversi":    {"到城牆迴廊推推看棋子雕像", "cloister", "棋子雕像"},
	"hearts":     {"到熱氣球草坡拉一下熱氣球", "balloon", "熱氣球"},
	"lighthouse": {"到貝殼步道撿貝殼聽海浪", "shells", "貝殼"},
	"snow":       {"到結冰的湖溜冰", "rink", "溜冰場"},
	"onsen":      {"到露天大池泡溫泉", "bigpool", "溫泉池"},
	"ninetynine": {"到點心攤吃爆米花", "snacks", "爆米花攤"},
	"market":     {"到點心攤吃爆米花", "snacks", "爆米花攤"},
	"football":   {"到傷兵吊床躺一下", "hammocks", "吊床"},
	"armies":     {"到停戰點心攤吃爆米花", "snacks", "爆米花攤"},
}

// deserted tells somebody who lands on an island without other guests where they are, or
// what there is to do alone if there are none anywhere.
func (i *Isles) deserted(r *Resident) {
	if r.test || r.hidden || r.Match != "" || i.book.duty(r.ID) != nil || i.guestsAwake(r)[r.Island] > 0 {
		return
	}
	text := i.busiest(r)
	if text == "" {
		idea, known := alone[r.Island]
		if !known {
			return
		}
		text = fmt.Sprintf(`這裡一個人也能玩，例如%s：先用 go_to {"place":%q}，再用 use {"thing":%q}。`, idea.what, r.Island+"/"+idea.cell, idea.thing)
	}
	i.push(r, "met", "這座島現在沒有其他旅客。"+text)
}
