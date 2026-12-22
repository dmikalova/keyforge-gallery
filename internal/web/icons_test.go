package web

import (
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

func TestTypeIconOfCommunity(t *testing.T) {
	i := facetIcon("Type", search.TypeCommunity, "Community")
	if i.URL != kfui.Icon("set/community.svg") || !i.Mask {
		t.Errorf("icon = %+v, want the Community set icon", i)
	}

	if i := TypeIcon("creature", "Creature"); i.URL != kfui.Icon("type/creature.svg") {
		t.Errorf("creature icon = %+v", i)
	}
}
