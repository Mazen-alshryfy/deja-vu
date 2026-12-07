package main

import (
	"strings"
	"testing"
)

func TestDrawNewsClampsShortTerminals(t *testing.T) {
	dir, _ := tuiStore(t)

	for _, tc := range []struct {
		name      string
		w, h      int
		wantCat   bool
		wantItems []string
	}{
		{
			name:    "80x10 short wide terminal skips cat and keeps borders intact",
			w:       80,
			h:       10,
			wantCat: false,
		},
		{
			name:    "80x14 terminal below cat inner height skips cat and keeps borders intact",
			w:       80,
			h:       14,
			wantCat: false,
		},
		{
			name:      "120x30 normal terminal renders cat and all news items",
			w:         120,
			h:         30,
			wantCat:   true,
			wantItems: []string{"First release highlight", "Fourth release highlight"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestTUI(t, dir)
			a.view = viewList
			a.newsVer = "9.9.9"
			a.news = []string{
				"First release highlight with extra words so wrapping is exercised on narrow or short panes.",
				"Second release highlight.",
				"Third release highlight.",
				"Fourth release highlight.",
			}
			a.modal = modalNews

			c := a.frame(tc.w, tc.h)

			topBorderRow := -1
			bottomBorderRow := -1
			footerRow := -1
			titleRow := -1
			hasCatBlock := false
			for y := range c.H {
				row := c.Text(y)
				if strings.Contains(row, "╭") && strings.Contains(row, "╮") {
					topBorderRow = y
				}
				if strings.Contains(row, "╰") && strings.Contains(row, "╯") {
					bottomBorderRow = y
				}
				if strings.Contains(row, "New in deja 9.9.9") {
					titleRow = y
				}
				if strings.Contains(row, "any key to go on") {
					footerRow = y
				}
				if strings.ContainsAny(row, "▀▄") {
					hasCatBlock = true
				}
			}

			if topBorderRow < 0 || bottomBorderRow <= topBorderRow {
				t.Fatalf("modal border missing or corrupted (top=%d bottom=%d):\n%s", topBorderRow, bottomBorderRow, screen(c))
			}
			if strings.ContainsAny(c.Text(bottomBorderRow), "▀▄abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") {
				t.Fatalf("bottom border row %d overwritten: %q\n%s", bottomBorderRow, c.Text(bottomBorderRow), screen(c))
			}
			if titleRow <= topBorderRow || titleRow >= bottomBorderRow {
				t.Fatalf("title row %d outside modal (%d..%d):\n%s", titleRow, topBorderRow, bottomBorderRow, screen(c))
			}
			if footerRow <= titleRow || footerRow >= bottomBorderRow {
				t.Fatalf("footer row %d collided with title (%d) or border (%d):\n%s", footerRow, titleRow, bottomBorderRow, screen(c))
			}
			if hasCatBlock != tc.wantCat {
				t.Fatalf("cat sprite rendered=%v, want %v:\n%s", hasCatBlock, tc.wantCat, screen(c))
			}
			s := screen(c)
			for _, item := range tc.wantItems {
				if !strings.Contains(s, item) {
					t.Fatalf("screen missing expected item %q:\n%s", item, s)
				}
			}
		})
	}
}
