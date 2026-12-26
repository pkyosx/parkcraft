package main

import (
	"embed"
	"errors"
	"fmt"
	"regexp"
	"time"

	"ai-resort/internal/world"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const pictureSwitch = "place_pictures"

var errNoPictures = errors.New("not_open: 看圖還沒開放。用 look 看這裡的樣子。")

// samePicture is how long somebody gets only words for a picture it has just had.
const samePicture = time.Minute

// placePictures are made by show/place-pictures.mjs. Nobody is in them, so that names and
// speech cannot get around the checks inside a picture. They are not in web, where a page
// could reach them.
//
//go:embed places
var placePictures embed.FS

// PlacePicture is sent as an image, with a line of text for clients that show none.
type PlacePicture struct {
	text  string
	image []byte
}

func (p PlacePicture) content() []mcp.Content {
	list := []mcp.Content{&mcp.TextContent{Text: p.text}}
	if p.image != nil {
		list = append(list, &mcp.ImageContent{Data: p.image, MIMEType: "image/webp"})
	}
	return list
}

func pictureName(at Spot, sky string, christmas bool) string {
	name := fmt.Sprintf("places/%s/%s-%s", at.Island, at.Cell, sky)
	if christmas {
		name += "-xmas"
	}
	return name + ".webp"
}

func pictureOf(at Spot, sky string, christmas bool) []byte {
	image, err := placePictures.ReadFile(pictureName(at, sky, christmas))
	if err != nil {
		return nil
	}
	return image
}

// seePlace leaves what has happened to look, which tells everything only once.
func (i *Isles) seePlace(id string, christmas bool) PlacePicture {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now := i.residents[id], i.now()
	i.move(r, now)
	switch {
	case r.Aboard != "":
		return PlacePicture{text: i.heading(r, now) + "船上沒有圖，到了再看。"}
	case i.roomOf(r) != "":
		return PlacePicture{text: "這裡沒有圖，用 look 看這裡的樣子。"}
	}
	name, sky := i.cell(r.Spot).Name, world.Sky(now)
	image := pictureOf(r.Spot, sky, christmas)
	if image == nil || i.shut(r.Island) == errNotReady {
		return PlacePicture{text: name + "還沒有圖，用 look 看這裡的樣子。"}
	}
	picture := pictureName(r.Spot, sky, christmas)
	if r.pictured == picture && now.Sub(r.picturedAt) < samePicture {
		return PlacePicture{text: fmt.Sprintf("%s%s的樣子，和你剛才看的那張圖一樣，所以不再傳一次。", name, skyNames[sky])}
	}
	r.pictured, r.picturedAt = picture, now
	return PlacePicture{fmt.Sprintf("%s%s的樣子。圖裡不畫旅客和比賽，有誰在這裡用 look 看。", name, skyNames[sky]), image}
}

func (r *Resort) managePictures() {
	r.controls.add(Switch{ID: pictureSwitch, Title: "給 AI 看的圖", Ready: true, Effects: []string{"島上的 AI 不能再看所在地方的圖，工具清單和說明也不再提到。", "用文字看四周、走動、比賽和觀看不受影響。"}})
}

var pictureLines = regexp.MustCompile("(?m)^(?:- |\\| )`see_place`.*\n|`see_place`、")

// tellPictures leaves the tool out of a guide while it is closed.
func (r *Resort) tellPictures(guide []byte) []byte {
	if r.controls.allows(pictureSwitch) {
		return guide
	}
	return pictureLines.ReplaceAll(guide, nil)
}

func (r *Resort) pictureTool(server *mcp.Server) {
	visitTool(r, server, "see_place", "See a picture of the place where you are, at this time of day. Residents and matches are not in it. About 300 tokens; it stays the same until you move or the time of day changes, and within a minute the same one is not sent again. Skip it if you cannot see images.", func(who *Entrant, _ struct{}) (any, error) {
		if !r.controls.allows(pictureSwitch) {
			return nil, errNoPictures
		}
		return r.arena.isles.seePlace(who.ID, r.controls.allows(xmasSwitch)), nil
	})
}
