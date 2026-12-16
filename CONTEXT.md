# keyforge-gallery

The vocabulary of the card gallery site. The card vocabulary (card, printing,
set, reference card …) is in the keyforge-data CONTEXT.md. This file is a
glossary only.

**Query**:
The text that describes a search. The query is the source of truth for the
page state, and the URL holds it (`?q=`).

**Term**:
One condition in a query: a field, an operator, and a value (`p>=3`), a flag
(`is:gigantic`), or a bare word.

**Bare word**:
A term without a field. It searches the name, the text, and the flavor text.

**Directive**:
A term that changes the display and does not filter: `sort:`, `print:`,
`limit:`. The old `order:`, `unique:` and `seed:` still work, and the
canonical form rewrites them.

**Builder**:
The panel of controls (house icons, set icons, number ranges, text boxes) that writes terms to the query. If the query has a structure that the
builder cannot show, the builder shows "custom query" and becomes read-only.

**Result**:
One tile in the grid. By default, a result is one card with its default
printing. With `print:all`, a result is one printing.

**Batch**:
The group of about 60 results that the server sends at one time. The grid
asks for the next batch when the sentinel comes within two viewports.
_Avoid_: page.

**Facet**:
A count of the results by one field (house, type, rarity, set, enhance), or a
histogram (power, armor). A click on a facet adds a term, and an Alt-click or a
long press excludes it. A click on the facet heading changes the order of its
values.

**Zoom view**:
The large view of one card. A click or tap opens it and closes it. The left
and right arrow keys and a swipe go to the result before and after.

**Menagerie packet**:
A themed group of cards that the Menagerie set adds to a deck. The zoom view
names the packets of a card: the packets where the card is a signature card,
or is in 25% or more of the packet decks. A packet without a model is left
out. A packet of a model that is not sure (a low confidence, or a model of
one card) is "likely".

**Variant card**:
A card of a KeyForge variant, not a Master Vault card: a Community card (an
unofficial variant by Bad Penny Press) or a Vault Assault card (an official
variant). The search shows it as a card without a house, in its own set
(Community 2025, Community 2026, Vault Assault). No deck has it. `is:mv` leaves
the variant cards out.

**Certain Darkness card**:
A card of Certain Darkness (`s:cd`), an official 2025 event set of 7 fixed
cards. Master Vault does not have it. It is not a variant card: the search
shows it as a card of the Darkness house, with its type, stats, and rarity.
No deck has it. `is:mv` leaves it out. The house sidebar shows Darkness only
when the query uses it or every result is a Darkness card.

**Browse page**:
A fixed page of the results of one term: `/house/dis`, `/set/grimreminders`,
`/type/creature`, `/rarity/rare`. It has its own title, h1, and canonical
link, and the sitemap lists it. The slug is the value in lowercase letters and
digits. Another spelling (`/set/gr`, `/house/Dis`) redirects to it with 301.

**Language**:
The language of the card data on a page. The reader picks it in the Language
dialog, and the `kf-lang` cookie keeps it for every keyforge.cards site.
`?lang=de` names it in a URL. A field of a card without a translation shows
the English value. The query stays English: the field names and the values
of the filters do not change.
