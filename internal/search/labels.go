package search

// Labels are the names for people of the data values, by kind and value. They
// come from the dataset (card.Dataset.Labels): "houses", "groups", "types",
// "abilities", "enhance", and "keywords". A value without a label shows with a capital letter.
type Labels map[string]map[string]string

// The label kinds of the dataset.
const (
	labelHouses    = "houses"
	labelGroups    = "groups"
	labelTypes     = "types"
	labelAbilities = "abilities"
	labelEnhance   = "enhance"
	labelKeywords  = "keywords"
)

// houseNoneLabel is the facet label of the cards without a house. It is a
// choice of this site, not data.
const houseNoneLabel = "Other"

func (l Labels) get(kind, v string) string {
	if s, ok := l[kind][v]; ok && s != "" {
		return s
	}

	return capitalize(v)
}

// House returns the printed name of a house slug. HouseNone is "Other".
func (l Labels) House(slug string) string {
	if slug == HouseNone {
		return houseNoneLabel
	}

	return l.get(labelHouses, slug)
}

// Type returns the name of a card type: "action" is "Action".
func (l Labels) Type(t string) string { return l.get(labelTypes, t) }

// Ability returns the printed name of an ability trigger: "beforefight" is
// "Before Fight".
func (l Labels) Ability(a string) string { return l.get(labelAbilities, a) }

// Keyword returns the printed name of a keyword: "splash-attack" is
// "Splash-Attack". A keyword without a label is spelled from its key.
func (l Labels) Keyword(k string) string {
	if s, ok := l[labelKeywords][k]; ok && s != "" {
		return s
	}

	return keywordLabel(k)
}

// Enhance returns the name of an enhance key: an icon ("Capture"), "house"
// ("Any house"), or a house name.
func (l Labels) Enhance(k string) string {
	if k == FieldAmber {
		k = oldAmber
	}

	if s, ok := l[labelEnhance][k]; ok && s != "" {
		return s
	}

	return l.House(k)
}

// Group returns the name of a group of the cards without a house: "thetide"
// is "The Tide".
func (l Labels) Group(g string) string { return l.get(labelGroups, g) }

// Labels returns the labels of the dataset.
func (e *Engine) Labels() Labels { return e.labels }

// flagNames are the names of the flags that the dataset labels do not name.
// They are a choice of this site.
var flagNames = map[string]string{
	FlagTokenCreature: "Token Creature",
	FlagEvilTwin:      "Evil Twin",
	FlagChanged:       "Text Changed",
	FlagMVError:       "Master Vault error",
	FlagNote:          "Has a note",
	FlagPacket:        "Menagerie packet",
	FlagMV:            "Master Vault",
	"copies2":         "Always 2+ copies",
	"copies3":         "Always 3+ copies",
}

// Flag returns the name of an "is:" flag: "tokencreature" is "Token
// Creature". A houseless kind (skybeast) uses its group label.
func (l Labels) Flag(f string) string {
	if s, ok := l[labelGroups][f]; ok && s != "" {
		return s
	}

	if s, ok := flagNames[f]; ok {
		return s
	}

	return capitalize(f)
}
