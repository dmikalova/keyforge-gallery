package web

import (
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

func variantView(t *testing.T, x *search.Variant) CardView {
	t.Helper()

	c := &card.Card{
		ID: "community-074", Title: "SPIRE", Type: search.TypeCommunity,
		Group: search.GroupCommunity, Text: "Reveal: Gain 3 skip tokens.",
		Printings: []card.Printing{{
			Set: search.SetCommunity2026, Number: "074", Rarity: "Common",
			Image: kfui.ArtURL("community/074-spire.webp"),
		}},
	}
	v := NewCardView(c, 0, search.Labels{},
		func(string) (string, string) { return "Com26", "Community 2026" },
		func(string) *card.Card { return nil })
	v.AddVariant(x)

	return v
}

// TestCardViewOfACommunityCard checks the facts of a Community lore card:
// the ribbons, the writer, the QR link, the skip box, the lore before the
// card text, and no link to the decks.
func TestCardViewOfACommunityCard(t *testing.T) {
	v := variantView(t, &search.Variant{
		Group: search.GroupCommunity, Category: "Discord", Detail: "Est. 2024",
		Skip: "Each opponent draws a card.", LoreEntry: 1, Lore: "First line.\n\nSecond line.",
		Writer: "Flightless Pheasant", Link: "https://www.example.com/",
	})

	var stats []string
	for _, s := range v.Stats {
		stats = append(stats, s.Label+"="+s.Value+"="+s.Href)
	}

	want := "Category=Discord= Detail=Est. 2024= " +
		"Writer=Flightless Pheasant= Link=example.com=https://www.example.com/"
	if got := strings.Join(stats, " "); got != want {
		t.Errorf("stats = %q, want %q", got, want)
	}

	text := v.Prints[0].Text
	if len(text) != 4 || text[0][0].Text != "Lore Entry #1" || !text[0][0].Bold ||
		text[1][0].Text != "First line." || text[2][0].Text != "Second line." {
		t.Errorf("text = %+v, want the lore entry, two lore lines, and the card text", text)
	}

	after := v.Prints[0].After
	if len(after) != 1 || len(after[0]) < 3 || after[0][0].Text != "Skip:" || !after[0][0].Bold ||
		after[0][2].Text != "Each opponent draws a card." {
		t.Errorf("after = %+v, want the bold Skip: and the skip ability", after)
	}

	if v.DecksURL != "" {
		t.Errorf("DecksURL = %q, want none", v.DecksURL)
	}

	if v.Prints[0].Image != kfui.ArtURL("community/074-spire.webp") {
		t.Errorf("image = %q", v.Prints[0].Image)
	}

	if v.Prints[0].SetIcon.URL != kfui.Icon("set/community.svg") ||
		!v.Prints[0].SetIcon.Mask {
		t.Errorf("set icon = %+v, want the Community set icon", v.Prints[0].SetIcon)
	}
}

func TestCardViewOfAVaultAssaultBoon(t *testing.T) {
	v := variantView(t, &search.Variant{Group: search.GroupVaultAssault, Initiative: 3})

	if len(v.Stats) != 1 || v.Stats[0].Label != "Initiative" || v.Stats[0].Value != "3" {
		t.Errorf("stats = %+v, want the initiative", v.Stats)
	}

	if len(v.Prints[0].Text) != 1 {
		t.Errorf("text = %+v, want the card text only", v.Prints[0].Text)
	}
}

func TestAddVariantOfAMasterVaultCard(t *testing.T) {
	v := variantView(t, nil)
	if len(v.Stats) != 0 {
		t.Errorf("stats = %+v, want none", v.Stats)
	}
}

func TestSetIconOfAMasterVaultSet(t *testing.T) {
	if SetIcon("grimreminders", "Grim Reminders").URL == "" {
		t.Error("no icon for Grim Reminders")
	}

	if SetIcon(search.SetVaultAssault, "Vault Assault").URL != "" {
		t.Error("Vault Assault has an icon")
	}
}

func TestLinkLabel(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.example.com/":    "example.com",
		"http://example.com/a/b":      "example.com/a/b",
		"https://discord.gg/Da2nUyKd": "discord.gg/Da2nUyKd",
	} {
		if got := linkLabel(in); got != want {
			t.Errorf("linkLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPrintLabel(t *testing.T) {
	if got := printLabel("GR", "239"); got != "GR #239" {
		t.Errorf("printLabel(GR, 239) = %q", got)
	}

	if got := printLabel("VA", "VA04"); got != "VA04" {
		t.Errorf("printLabel(VA, VA04) = %q", got)
	}
}
