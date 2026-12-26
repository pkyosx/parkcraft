package looks

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	for _, test := range []struct {
		text string
		want map[string]string
		left []string
	}{
		{"戴毛線帽、有雀斑、愛笑的短髮女生", map[string]string{"hat": "beanie", "marks": "freckles", "mouth": "smile", "hair": "short", "sex": "female"}, nil},
		{"藍色雙馬尾，穿紅色洋裝，戴圓框眼鏡", map[string]string{"hair": "twintails", "hair_color": "blue", "top": "dress", "top_color": "red", "glasses": "round"}, nil},
		{"黑色的貓，沒有帽子", map[string]string{"kind": "cat", "skin": "ink", "hat": "none"}, nil},
		{"頭髮是紫色，白襯衫配黑色長褲", map[string]string{"hair_color": "purple", "top": "shirt", "top_color": "cream", "bottom": "trousers", "bottom_color": "ink"}, []string{"配"}},
		{"旁分短髮的男生，大鬍子", map[string]string{"hair": "parted", "sex": "male", "marks": "beard"}, nil},
		{"A tall girl with blond long hair and sunglasses", map[string]string{"build": "tall", "sex": "female", "hair": "long", "hair_color": "blond", "glasses": "sun"}, nil},
		{"騎著噴火龍的兔子", map[string]string{"kind": "rabbit"}, []string{"騎著噴火龍"}},
		{"毛線帽和蝴蝶結都要", map[string]string{"hat": "beanie"}, []string{"蝴蝶結都"}},
		{"皮膚曬成焦糖色、圓滾滾的女生，一頭被海風吹得亂蓬蓬的紫色捲髮，笑到眼睛瞇成一條線，臉頰紅紅的還有雀斑，穿著像熟透梅子一樣紫的花襯衫、米白短褲和踩得到沙的涼鞋，脖子掛著貝殼項鍊，耳邊別一朵大紅花",
			map[string]string{"skin": "caramel", "build": "round", "hair": "curly", "hair_color": "purple", "eyes": "smiling", "mouth": "grin", "top": "aloha", "top_color": "plum", "bottom": "shorts", "shoes": "sandals", "neck": "shell", "hat": "flower"}, []string{"被海風吹得亂蓬蓬", "熟透梅子", "踩得到沙"}},
		{"今天很高興", map[string]string{"mouth": "smile", "build": "regular"}, []string{"今天"}},
	} {
		look := Look{}
		left := look.Read(test.text)
		for field, part := range test.want {
			if got := look.one(field); got != part {
				t.Errorf("%s: %s is %q, want %q", test.text, field, got, part)
			}
		}
		if !slices.Equal(left, test.left) {
			t.Errorf("%s: left %q, want %q", test.text, left, test.left)
		}
	}
}

// Every word in the list has to lead to its own part.
func TestWords(t *testing.T) {
	for _, f := range fields {
		for _, p := range f.Parts {
			for _, word := range p.Words {
				text, field := word, f.ID
				if strings.HasSuffix(f.ID, "_color") {
					text += map[string]string{"hair_color": "頭髮", "top_color": "上衣", "bottom_color": "褲子"}[f.ID]
				}
				look := Look{}
				if look.Read(text); !slices.Contains(append(look[field], look.one(field)), p.ID) {
					t.Errorf("%s: %s is %v, want %s", text, field, look[field], p.ID)
				}
			}
		}
	}
}

// The words have to name every part that is drawn.
func TestText(t *testing.T) {
	for _, f := range fields {
		seen := map[string]string{}
		for _, p := range f.Parts {
			look := Look{f.ID: {p.ID}}
			if f.ID == "hair_color" {
				look["hair"] = []string{"long"}
			}
			text := look.Text()
			said := p.say()
			if f.ID == "skin" {
				said = look.skin()
			}
			if !strings.Contains(text, said) {
				t.Errorf("%s %s is missing in %q", f.ID, p.ID, text)
			}
			if other := seen[text]; other != "" && f.ID != "sex" {
				t.Errorf("%s: %s and %s read the same", f.ID, other, p.ID)
			}
			seen[text] = p.ID
		}
	}
}

func TestDefault(t *testing.T) {
	seen := map[string]bool{}
	for n := range 1000 {
		look := Default(fmt.Sprintf("guest-%d", n))
		seen[look.Text()] = true
		extras := len(look["marks"])
		for _, field := range []string{"hat", "glasses", "neck", "back", "hand"} {
			if look.one(field) != none {
				extras++
			}
		}
		if extras > 2 {
			t.Errorf("guest-%d has %d extras", n, extras)
		}
		if again := Default(fmt.Sprintf("guest-%d", n)); again.Text() != look.Text() {
			t.Fatal("a default look changed")
		}
	}
	if len(seen) < 999 {
		t.Errorf("only %d of 1000 defaults differ", len(seen))
	}
}

func TestChoose(t *testing.T) {
	look := Look{}
	problems := look.Choose(map[string]any{"hair": "馬尾", "marks": []any{"freckles", "mole", "blush"}, "hat": "<script>", "nose": "big", "outfit": "none"})
	if look.one("hair") != "ponytail" || len(look["marks"]) != 2 || look.one("hat") != "none" || len(problems) != 4 {
		t.Errorf("got %v with %q", look, problems)
	}
	data, _ := json.Marshal(look)
	var back Look
	if err := json.Unmarshal(data, &back); err != nil || back.Text() != look.Text() {
		t.Errorf("%s came back as %v (%v)", data, back, err)
	}
}

func TestChangeAnimal(t *testing.T) {
	for _, test := range []struct {
		text    string
		choices map[string]any
		hair    string
	}{
		{"黑色的貓", nil, none}, {"", map[string]any{"kind": "fox"}, none}, {"長髮的貓", nil, "long"},
		{"長髮", map[string]any{"kind": "cat"}, "long"}, {"貓", map[string]any{"hair": "bob"}, "bob"}, {"女生", nil, "curly"},
	} {
		look := Look{"hair": {"curly"}}
		if look.Change(test.text, test.choices); look.one("hair") != test.hair {
			t.Errorf("%s %v: hair is %s, want %s", test.text, test.choices, look.one("hair"), test.hair)
		}
	}
}

func FuzzRead(f *testing.F) {
	f.Add("戴毛線帽、有雀斑")
	f.Add("a no- <svg onload=x> \x00 不")
	f.Fuzz(func(t *testing.T, text string) {
		look := Look{}
		look.Read(text)
		data, _ := json.Marshal(look)
		var got map[string]any
		_ = json.Unmarshal(data, &got)
		for _, field := range fields {
			value, _ := got[field.ID].(string)
			if field.Many == 0 && field.part(value) == nil {
				t.Errorf("%s holds %q", field.ID, value)
			}
		}
	})
}

func TestChangePerson(t *testing.T) {
	look := Look{"kind": {"fox"}, "skin": {"ginger"}}
	if look.Change("", map[string]any{"kind": "person"}); look.furry() {
		t.Error("a person got fur:", look.Text())
	}
	look = Look{"kind": {"fox"}, "skin": {"ginger"}}
	if look.Change("", map[string]any{"kind": "person", "skin": "ginger"}); !look.furry() {
		t.Error("it was asked for:", look.Text())
	}
}
