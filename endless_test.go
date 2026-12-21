package main

import (
	"testing"

	tl "github.com/JoelOtter/termloop"
)

func TestEndlessMode(t *testing.T) {
	oldMode, oldStatus, oldResponse := *endless, Status, Response
	defer func() { *endless, Status, Response = oldMode, oldStatus, oldResponse }()

	screen := tl.NewScreen()
	label := func(text string) *tl.Text {
		return tl.NewText(0, 0, text, tl.ColorRed, tl.ColorDefault)
	}
	timer := &RemainingTime{r: label(""), s: label("4"), m: label(""), e: label("")}
	*endless, Status, Response = true, 1, 1
	timer.Draw(screen)
	if Status != 1 || timer.s.Text() != "5" || timer.t != 0 || timer.r.Text() != "Endless" {
		t.Fatal("endless mode should score without expiring or awarding bonus time")
	}
	Response = 2
	timer.Draw(screen)
	if Status != 0 || timer.e.Text() != "Game Over" {
		t.Fatal("a wrong tap should end endless mode")
	}

	*endless, Status, Response = false, 1, 1
	timer.t = Time
	timer.s.SetText("4")
	timer.Draw(screen)
	if timer.t != Time+1 || timer.s.Text() != "5" {
		t.Fatal("timed mode should award bonus time every five taps")
	}
	timer.t = 0
	timer.Draw(screen)
	if Status != 0 || timer.e.Text() != "Time up!" {
		t.Fatal("timed mode should still expire")
	}
}
