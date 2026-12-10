package web

import (
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

func TestTypeIconOfCommunity(t *testing.T) {
	i := facetIcon("Type", search.TypeCommunity, "Community")
	if !strings.HasSuffix(i.URL, "/set/community.svg") || !i.Mask {
		t.Errorf("icon = %+v, want the Community set icon", i)
	}

	if i := TypeIcon("creature", "Creature"); !strings.HasSuffix(i.URL, "/type/creature.svg") {
		t.Errorf("creature icon = %+v", i)
	}
}
