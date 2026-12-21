package main

import (
	"testing"

	tl "github.com/JoelOtter/termloop"
)

func TestReplay(t *testing.T) {
	screen := tl.NewScreen()
	startRound(screen)
	for _, reason := range []string{"Game Over", "Time up!"} {
		level := screen.Level().(*tl.BaseLevel)
		timer := level.Entities[len(level.Entities)-1].(*RemainingTime)
		timer.s.SetText("15")
		if reason == "Time up!" {
			timer.t = 0
		} else {
			wrong := "hjkl"[(TilePos[0]+1)%4]
			screen.Tick(tl.Event{Type: tl.EventKey, Ch: rune(wrong)})
		}
		timer.Draw(screen)
		if Status != 0 || timer.e.Text() != reason {
			t.Fatalf("expected %q, got %q", reason, timer.e.Text())
		}
		screen.Tick(tl.Event{Type: tl.EventKey, Ch: 'j'})
		if screen.Level() != level || Status != 0 {
			t.Fatal("a movement key restarted the round")
		}
		screen.Tick(tl.Event{Type: tl.EventKey, Ch: 'r'})
		next := screen.Level().(*tl.BaseLevel)
		if next == level || len(next.Entities) != len(level.Entities) {
			t.Fatal("expected a fresh level with the same number of entities")
		}
		fresh := next.Entities[len(next.Entities)-1].(*RemainingTime)
		if Status != 1 || Response != 0 || fresh.t != Time || fresh.s.Text() != "0" || fresh.m.Text() != "" || fresh.e.Text() != "" {
			t.Fatal("round state was not reset")
		}
		screen.Tick(tl.Event{Type: tl.EventKey, Ch: rune("hjkl"[TilePos[0]])})
		fresh.Draw(screen)
		if fresh.s.Text() != "1" {
			t.Fatal("first correct tap after restart did not score")
		}
	}
}
