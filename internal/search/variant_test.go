package search

import (
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/fixture"
)

func variantEngine(t *testing.T) *Engine {
	t.Helper()

	ds, err := fixture.WithVariants()
	if err != nil {
		t.Fatal(err)
	}

	e, err := New(ds)
	if err != nil {
		t.Fatal(err)
	}

	return e
}

var variantIDs = []string{"community-001", "community-074", "va-va01", "va-va04"}

func TestVariantCardsSearch(t *testing.T) {
	e := variantEngine(t)
	cases := []struct {
		q    string
		want []string
	}{
		{"is:community", []string{"community-001", "community-074"}},
		{"is:vaultassault", []string{"va-va01", "va-va04"}},
		{"s:com25", []string{"community-001"}},
		{`set:"Community 2026"`, []string{"community-074"}},
		{"s:va", []string{"va-va01", "va-va04"}},
		{"t:community", []string{"community-001", "community-074"}},
		{"t:boon", []string{"va-va04"}},
		{"t:title", []string{"va-va01"}},
		{"#VA04", []string{"va-va04"}},
		{"r:uncommon s:com25,com26", nil},
		{"r:common is:community", []string{"community-001", "community-074"}},
		// The lore and the skip cost are card text.
		{`x:"preliminary results"`, []string{"community-074"}},
		{`x:"cannot be skipped"`, []string{"community-001"}},
		{`art:"Daniel Cotter"`, []string{"va-va04"}},
		{"is:mv is:community", nil},
		{"-is:mv", variantIDs},
	}

	for _, c := range cases {
		r, err := e.Search(c.q)
		if err != nil {
			t.Errorf("%q: %v", c.q, err)

			continue
		}

		got := ids(r)
		slices.Sort(got)

		if !slices.Equal(got, c.want) {
			t.Errorf("%q = %v, want %v", c.q, got, c.want)
		}
	}
}

func TestIsMVKeepsTheGameCards(t *testing.T) {
	e := variantEngine(t)
	all := mustSearch(t, e, "")
	mv := mustSearch(t, e, "is:mv")

	if len(all.Items) != len(mv.Items)+len(variantIDs) {
		t.Errorf("all %d, is:mv %d: want %d more", len(all.Items), len(mv.Items), len(variantIDs))
	}

	for _, it := range mv.Items {
		if IsVariant(it.Card) {
			t.Errorf("is:mv has the variant card %s", it.Card.ID)
		}
	}

	if got, want := e.Len(), len(all.Items); got != want {
		t.Errorf("Len = %d, want %d", got, want)
	}
}

func TestVariantCards(t *testing.T) {
	e := variantEngine(t)

	c := e.Card("community-074")
	if c == nil {
		t.Fatal("no card community-074")
	}

	p := c.Printings[0]
	if c.House != "" || c.Type != TypeCommunity || p.Set != SetCommunity2026 ||
		p.Rarity != "Common" || p.Number != "074" ||
		p.Image != kfui.ArtURL("community/074-spire.webp") {
		t.Errorf("community-074 = %+v", c)
	}

	v := e.Variant("community-074")
	if v == nil || v.Group != GroupCommunity || v.LoreEntry != 1 || v.Writer == "" ||
		v.Skip == "" || v.Link == "" {
		t.Errorf("variant of community-074 = %+v", v)
	}

	b := e.Variant("va-va04")
	if b == nil || b.Group != GroupVaultAssault || b.Initiative != 3 {
		t.Errorf("variant of va-va04 = %+v", b)
	}

	if e.Variant("troll-brobnar") != nil {
		t.Error("a Master Vault card has variant data")
	}
}

// TestVariantFacets checks the names and the order of the variant values in
// the facets: the variant types after the Master Vault types, the variant sets after the Master Vault sets, and the Master
// Vault flag.
func TestVariantFacets(t *testing.T) {
	e := variantEngine(t)
	f := mustSearch(t, e, "").Facets

	var types []string
	for _, c := range f.Types {
		types = append(types, c.Label)
	}

	// The fixture has no card of the type reference.
	want := []string{"Boon", "Community", "Title"}
	if len(types) < 3 || !slices.Equal(types[len(types)-3:], want) {
		t.Errorf("types = %v, want %v last", types, want)
	}

	var setList []string
	for _, c := range f.Sets {
		setList = append(setList, c.Value+"="+c.Label+"="+c.Key)
	}

	wantSets := []string{
		"Com25=Community 2025=community2025",
		"Com26=Community 2026=community2026",
		"VA=Vault Assault=vaultassault",
	}
	if got := setList[len(setList)-3:]; !slices.Equal(got, wantSets) {
		t.Errorf("last sets = %v, want %v", got, wantSets)
	}

	i := slices.IndexFunc(f.Flags, func(c Count) bool { return c.Value == FlagMV })
	if i < 0 || f.Flags[i].Label != "Master Vault" ||
		f.Flags[i].N != e.Len()-len(variantIDs) {
		t.Errorf("flags = %+v, want Master Vault with the Master Vault cards", f.Flags)
	}

	if got := e.Labels().Group(GroupVaultAssault); got != "Vault Assault" {
		t.Errorf("group label = %q, want Vault Assault", got)
	}
}

// TestVariantCardsSortBeforeReference checks the default sort: the variant
// cards come after the houseless cards and before the reference cards.
func TestVariantCardsSortBeforeReference(t *testing.T) {
	e := variantEngine(t)
	got := ids(mustSearch(t, e, "h:none"))

	want := []string{
		"cloudrunner", "ghostform",
		"va-va04", "va-va01", "community-001", "community-074",
		"expect-the-unexpected",
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("h:none = %v, want %v", got, want)
	}
}

func TestWithVariantLabelsKeepsTheDatasetLabels(t *testing.T) {
	in := Labels{labelTypes: {"boon": "Boon card"}}
	out := withVariantLabels(in)

	if out.Type("boon") != "Boon card" || out.Type(TypeCommunity) != "Community" {
		t.Errorf("types = %v", out[labelTypes])
	}

	if len(in[labelTypes]) != 1 {
		t.Errorf("the dataset labels changed: %v", in)
	}

	if got := withVariantLabels(nil).Group(GroupCommunity); got != "Community" {
		t.Errorf("group = %q, want Community", got)
	}
}

func TestArtURL(t *testing.T) {
	if artURL("") != "" || artURL("a/b.webp") != kfui.ArtURL("a/b.webp") {
		t.Error("artURL")
	}

	if !strings.Contains(artURL("a/b.webp"), "/images/art/a/b") {
		t.Errorf("artURL = %q", artURL("a/b.webp"))
	}
}

func TestTypeRank(t *testing.T) {
	got := []int{
		typeRank("action"),
		typeRank("tide"),
		typeRank("token creature"),
		typeRank("prophecy"),
		typeRank("archon power"),
		typeRank("boon"),
		typeRank(TypeCommunity),
	}
	if !slices.Equal(got, []int{0, 1, 2, 3, 4, 5, 5}) {
		t.Errorf("type ranks = %v", got)
	}
}

// TestVariantCardIsInNoPacket checks a Community card with the title of a
// Master Vault card of a packet: it is in no packet, and the title finds
// the Master Vault card first.
func TestVariantCardIsInNoPacket(t *testing.T) {
	e, err := New(&card.Dataset{
		Cards: []card.Card{{
			ID: "clock-logos", Title: "Clock", House: "logos", Type: "artifact",
			Printings: []card.Printing{{Set: "menagerie", Number: "001"}},
		}},
		Packets: []card.Packet{{
			Name: "Clocks", Confidence: "high", MinScore: 1,
			Cards: []card.PacketCard{{Title: "Clock", Weight: 1}},
		}},
		Community: []card.CommunityCard{{Number: "001", Name: "Clock", Year: 2025}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := ids(mustSearch(t, e, "is:packet")); !slices.Equal(got, []string{"clock-logos"}) {
		t.Errorf("is:packet = %v, want the Master Vault card", got)
	}

	if got := ids(mustSearch(t, e, "packet:clocks")); !slices.Equal(got, []string{"clock-logos"}) {
		t.Errorf("packet:clocks = %v, want the Master Vault card", got)
	}

	if c := e.CardByKey("Clock"); c == nil || c.ID != "clock-logos" {
		t.Errorf("CardByKey(Clock) = %+v, want the Master Vault card", c)
	}
}
