# DESIGN.md

**The rules for Bone, the Axernel product design system.**

Read it before changing anything visual. If another document and this file
disagree, **this file wins**, and the other document gets corrected. It has
complete authority over every screen: if a rule and the code disagree, **the
code is wrong**.

| Owns | Source |
|---|---|
| **The rules**, what to build and why | **This file** |
| **Colour**, the ladders, the alphas | **The code.** OKLCH in `index.css` is authored; Figma stores a resolved snapshot (§3) |
| **Shell geometry**, the numbers | **The `app shell` board** (§12) |

**Bone** is the warm off-white `#F5F4F1` of the paper frame, and it names the
restraint rule: nothing decorative (§7). *Bone* already means a skeleton-loading
placeholder, so never name the parts of a skeleton loader "bones".

| Document | Role |
|---|---|
| **`.agents/docs/DESIGN.md`** (this file) | **Authority.** The rules |
| `docs/CONTEXT.md`, `.agents/refs/UBIQUITOUS_LANGUAGE.md` | The **words**. What a thing is called on screen |

Working surface: `pnpm --filter @axernel/web storybook`.

---

## 1. Who this is for

The primary user runs and inspects agent executions: they queue a run, watch it
work, and read what it did. **They are not reading a spec while they use the
product**, which settles more arguments than any token.

- **Comfortable over dense.** This is not a trading terminal. Room to read wins.
  A section may go dense where the work genuinely demands it; density is a
  default, not a cage.
- **Screens explain themselves.** Nobody should need documentation open beside
  the product to understand a run's state.
- **Evidence is the headline.** What an agent did and why it stopped is the
  product's central promise. It gets designed like the hero, not like a utility.

## 2. How we work

| Rule | |
|---|---|
| **Artifact → Figma → code** | An artifact to settle the flow, Figma to fix the direction, then expanded in code using these rules. When the picture is not clear, Figma scopes it **fully** before any code |
| **Storybook is the working surface** | Build and judge here, on preview data served by `src/preview/`. Never hand-roll a copy of a component inside a story |
| **Judge against a screen** | A component judged in isolation has no basis to be judged |
| **When to make a new component** | Only when **no Storybook component exists**, or the existing one's look cannot be altered to fit. Otherwise **add a variant**; `pill` and `flat` are variants of Button, not two components |
| **Order of work** | Structure, nav and page shell first. Then page by page, journey by journey. Component changes rippling into other pages is expected |
| **Fix the rule before the pages** | A page-by-page sweep cannot fix a rule, it can only spread it. If a change touches more than two screens, the rule lands here first |
| **Measure, don't eyeball** | Read computed styles in the browser |
| **Research the mechanic before building it** | Copying a look without its mechanism produces the wrong thing convincingly |

---

## 3. Surfaces, white floats, grey recedes

The surface a thing sits on **is** a statement about its scope.

| Plane | What it holds |
|---|---|
| **Paper frame**, sidebar, page background | Navigation, global helpers, the account block |
| **White sheet**, content plane + its top bar | Only what is scoped to the page you are on |

| Rule | |
|---|---|
| Higher elevation = **whiter** | Modals, popovers and the content plane are white |
| Grey never means "a card" | Grey means **pushed back into the frame** |
| Grey wells are for **input** and **reference** | Search fields, code blocks, a machine value you copy. Never a list of things you click |
| **Grounds sit 2 to 4% below white** | Measured as **lightness drop**, not channel alpha. Governs **grounds only**; washes are marks (§4) |

### Measure a ground by lightness, never by channel alpha

Text ink is near-neutral, so expressing a warm grey as a percentage of it
inflates the number and makes a correct grey look too heavy.

| Ground | Value | L\* drop |
|---|---|---|
| `--secondary` | `#FAF9F6` | 2.07% |
| `--control` | `#F7F6F3` | 3.12% |
| `--background`, the paper frame | `#F5F4F1` | 3.81% |
| `--muted` / `--accent`, the hover fill | `#F0EEE9` | **5.88%, out of band deliberately** |

The first three are *levels* you stand things on. `--muted` clears the band
because hover has to be felt as a change, not read as a new level. It is a
**ground**, not the hover wash; `--wash-hover` and friends (§4) are alpha tints
for faces that are transparent at rest. A surface with its own fill hovers to
`--muted`; a surface with none borrows a wash.

### Grounds are solid, marks are alpha

A **ground** is something you stand things on, and it is **opaque**, because it
must be a known colour everything else is measured against. A **mark** is laid
over a ground it does not control, and it is **alpha**, because the same mark
must work on three grounds and still read as one thing.

| | |
|---|---|
| **Solid** | `background` · `card` · `secondary` · `control` · `muted` / `accent` · `code-bg` · every ink tier · the state hues |
| **Alpha** | borders · the `--wash-*` ladder · `--well` · grid dots · press shadows · state fills and borders · scrims · the focus ring |

A `--wash-*` tint is a mark, so it is not bound by the 2 to 4% ground band.

### Dark grounds, one hue, one chroma

Dark cannot be measured by lightness drop: the drops are tiny and the eye reads
colour long before it reads level. **Every ground in dark sits at chroma ~4, hue
~85 (OKLCH).** Level is carried by lightness alone.

| Ground | Value | L | C |
|---|---|---|---|
| `--background`, the frame | `#131210` | 18.3 | 4.3 |
| `--card`, the sheet | `#1C1B19` | 22.2 | 4.1 |
| `--popover` | `#1E1D1B` | 23.2 | 4.1 |
| `--control` / `--input` | `#232220` | 25.2 | 4.0 |
| `--muted` / `--accent`, hover | `#292826` | 27.8 | 4.2 |

**Measure any new dark ground in OKLCH before it lands.** A hand-picked hex that
looks right on its own will carry the wrong warmth next to the ladder.

### A field and a control share one fill

`--input` and `--control` are the **same value in both themes**, `#F7F6F3` light
and `#232220` dark. A field is still a well and a select is still a face; that
difference is carried by the **line** and the **press mechanic**, never by a
second fill. A field's hover moves the border (`border-strong`); a control's
hover moves the fill (`--control-hover`). A theme may change values, never the
relationship between them.

### OKLCH in the code, hex in Figma

The product authors colour in **OKLCH**; Figma stores the resolved sRGB hex, one
way, code → board. Turning `--ground-c` or `--ink-c` does not propagate, so the
Figma variables must be re-derived. **Compute** a new Figma value from the OKLCH
and record the OKLCH it came from. Never store hex in `index.css` to make the two
look alike.

---

## 4. Alpha, lines, washes, dots, states

One line has to sit on the white sheet, the paper frame and a control fill and
still read as the same line, so every line is alpha.

**The line ink is not `--foreground`.** Text ink is near-neutral and composites
to cold grey on a warm palette. The line ink is **derived**: solve for the colour
that, at the smallest alpha keeping every channel in range, composites to the
target line on the sheet.

```
a   = max((bg − target) / bg)        per channel
ink = (target − bg × (1 − a)) / a
```

For an `#E8E6E2` hairline on white that gives **`rgb(53 35 0)`** at 11.37%.
Never hand-write a line colour; derive a new rung from `--line-ink`.

| Token | Light | Dark | ΔL light | ΔL dark | For |
|---|---|---|---|---|---|
| `--border-subtle` | 6% | **6.5%** | 0.039 | 0.062 † | Every **divider**, and every elevated surface's own edge |
| **`--border`** | **11%** | **7.5%** | 0.072 | 0.071 | The hairline that **draws a shape**: a field, an input, a bordered row, a card with no shadow |
| `--border-strong` | 18% | **13%** | 0.119 | 0.120 | Hover and emphasis |

Each dark rung is solved so its ΔL off the dark card matches the light rung's ΔL
off the sheet. **Do not round the dark alphas back up to match light's numbers;
they differ precisely so the line does not.**

† `subtle` is the one deliberate exception. Parity puts it at 4%, and at that
value the divider inside a control cannot be seen in dark. It has a control fill
on both sides rather than open sheet, so it is solved against the real control
and held at 6.5%.

### Every divider is `subtle`. A line that draws a shape is `border`.

The question is not what kind of boundary it is, it is **what the line is
doing**, and whether anything else is already doing the separating.

| The line | Rung |
|---|---|
| **Divides** two things already on one plane | **`subtle` 6%** |
| **Draws** a shape that nothing else is holding together | **`border` 11%** |

A one-sided rule is always a divider, so always 6%: the sheet header's bottom
hairline, a drawer's header and footer rules, a column-header rule, a rail
against the body it filters, `Separator`. **If a surface carries its own shadow,
its edge is 6%** too: cards (`shadow-md`), popovers, menus, tooltips and dialogs
(`shadow-lg`), the chip inside a field, the attached drawer's inner edge
(`--shadow-region`). Still 11%: inputs, selects, section dividers, column-header
rules, which separate on their own with no shadow doing the work.

### A ground that recedes is a TINT, never a picked solid

A solid can only be correct on one surface: a track painted in the frame's own
colour sits 21.3 luminance below the white sheet and **0.0 below the frame**,
where it dissolves. An alpha tint takes the tone of whatever is under it, so one
value holds everywhere.

| | |
|---|---|
| **`--well`** | `rgba(25, 23, 20, 0.04)` light · `rgba(0, 0, 0, 0.16)` dark |

It is **not a `--wash-*` rung**: those are interaction states and a track is a
static ground. **Dark's `--well` stays black while every wash beside it
inverts**, because a well is a hole, not a mark, and a hole is darker than its
ground in both themes. This is the one token in §4 that does not flip.

### An outline dies at a clipping boundary

A hairline that paints outside its box is free of layout and **invisible the
moment an ancestor clips**: `overflow-auto`, `overflow-hidden` and a Radix inline
reset all do it. **A scroll box must reserve its tallest child's outside paint**,
which for a `shadow-sm` card is `pt-px`, since both shadow layers are offset
downward and the outline is the only thing above the box. If the treatment grows
a shadow that rises, the reservation grows with it.

### A Radix surface cannot take an outline, it takes a shadow ring

**Radix writes `outline: none` as an inline style on every portalled `Content`**,
so `outline outline-1` on a menu, popover, tooltip or dialog draws nothing. The
hairline is delivered as a shadow ring composed ahead of the elevation rung:

```
--edge-hairline: 0 0 0 1px var(--border-subtle);

shadow-[var(--edge-hairline),var(--shadow-lg)]    menus, popovers, tooltips
shadow-[var(--edge-hairline),var(--shadow-2xl)]   dialogs
```

**A class list is not a rendered pixel.** Verify an edge by reading computed
styles, not by reading the class.

### Alpha is a function of the shape, not the token's name

A dot has far less area than a line to accumulate contrast, so at hairline alpha
it disappears. **Grid dots run at 16% / 24% in light and 20% / 30% in dark**,
roughly double the line. Any new mark gets its alpha chosen for its own shape and
its own setting.

### Washes and selection are ink tints, never picked greys

A selected row is a percentage of the ink, which is what makes "selected" mean
one thing product-wide and survive a theme flip.

| Rung | Light | Dark | Token |
|---|---|---|---|
| **hover** | 4% | 5% | `--wash-hover` |
| **selected** | 6% | 7% | `--wash-selected` |
| **pressed** | 12% | 13% | `--wash-pressed` |

**Hover sits below selected on purpose**, selection has to stay the stronger
signal. Dark runs a point firmer at every rung.

| Rule | |
|---|---|
| **A selected face takes no hover and no press** | It holds `--wash-selected` at rest, under the pointer and under the finger. The three rungs are three *states*, not three layers |
| **A nav face has only two rungs, reachable and here** | No selected+hover, and **no pressed**: a nav click navigates, so the press tint lands on the same frame the row re-renders as selected, which reads as a flicker. Ghost **buttons** keep `--wash-pressed` |
| **One implementation** | `washes()` in `lib/utils.ts`. Do not express these as stacked Tailwind variants; `hover:` and `aria-selected:` have equal specificity and which one wins is not reliably predictable |
| **Every neutral hover is `--wash-hover`** | `--muted` is a ground for the switch track, the avatar fallback and the table footer. Never use a ground as a wash |

| Deliberately off the rung | Why |
|---|---|
| `Button` → `--control-hover` | A control's hover moves its own fill; a row's hover is a wash on the surface |
| `PickerRow` → `bg-popover` | The row becomes a card on hover, a different treatment rather than a louder wash |
| Chips → `foreground/5`, `/10` | They sit on an already-tinted ground, where a 4% wash may vanish. Solve against the worst ground before moving it |

### And the selected nav row is a CARD, not a tint

| Part | Value | Light | Dark |
|---|---|---|---|
| Ground | `--card`, the sheet | `#FFFFFF` | `oklch(22.2%)` |
| Edge | `--border-subtle`, as `outline: 1px solid` | 6% ink | 6.5% |
| Lift | `shadow-sm` | `0 1px 2px` @ 3.5% | @ 45% |

The sidebar sits on the frame, so the selected row takes the sheet: a different
surface sitting *on top of* the frame, which is what "you are here" means in a
rail of destinations. **The treatment is a function of the GROUND, not of the
component**: a rail that already sits on `bg-card` keeps the wash ladder,
because white does not lift off white. **An outline, never a border**, or the
selected row's label shifts a pixel sideways on every navigation.

### A state colour is one hue on a three-rung ladder

One value thinned for every job cannot work: at the lightness a word needs to be
readable, amber is brown, and at L\* 57 amber is already at the sRGB chroma
ceiling. **Pick L\* first, then take the most chroma that lightness can hold.**

| Rung | L\* | Alpha | Job |
|---|---|---|---|
| **fill** | 82 | 12% | The tint. Light and clean, no grey in it |
| **border** | 63 | 55% | An edge you can see without it fencing the message |
| **ink** | ~55 | opaque | The glyph and the action label |

Light needs all three. **Dark collapses to one**: over a near-black ground the
ink itself at 12% is already the tint, so all four dark tones sit at L\* 77 and
take the same alphas. Every ink rung clears **4.5:1 on its own fill** (success
4.60 · warn 4.65 · danger 4.96 · info 4.71).

**Three rungs available is not three rungs used.** Using all three at once is
what makes a status mark say one fact four times.

---

## 5. Elevation, four shadows, and content gets none of them

Content is **flat**. Shadow is what tells you something is floating over the
page, so anything that is not floating must not have one, including the inset
white "raised" highlight, which is a bevel and reads as one.

There are **four** shadows. `2xs`, `xs`, `shadow` and `xl` alias them.

| Rung | For |
|---|---|
| `shadow-sm` | The one step between flat and an overlay |
| `shadow-md` | Small overlays, and the content sheet |
| `shadow-lg` | Popovers, dropdowns, select panels |
| `shadow-2xl` | Modals and dialogs, the only thing allowed to float this far |

**Every rung is a contact layer plus an ambient one.** A real shadow has a
tight, dark edge where the object meets its surface and a wider, soft falloff
from the light, and one blur can only draw one of them.

| Layer | Geometry | Ink | Job |
|---|---|---|---|
| **Contact** | Small offset, small blur | **The darker of the two** | Seats the object on the surface |
| **Ambient** | Large offset, large blur | Softer | The light's falloff |

### The sheet floats; what sits on it does not

The sheet is a card laid on the paper frame and carries `shadow-md`; that shadow
is what separates the two planes, and it is why the sheet's own edge can drop to
`border-subtle`. **The content plane floats over the frame; nothing floats over
the content plane** unless it is an overlay. Rows, cards, chips and nav items get
nothing.

### A panel with only one free edge casts sideways, `--shadow-region`

The four rungs are downward pools with negative spread, so `lg`'s horizontal
reach is `blur ÷ 2 − spread`, **3px**, which is to say none. An attached drawer
is a **region** of the sheet, full height, flush top and bottom, with exactly one
edge exposed and that edge vertical.

| | |
|---|---|
| Value | `lg` with the offset moved from `y` to `-x`. Same ink, same blur, same spread |
| Reach | **23px** sideways, onto the content it takes its space from |
| Rungs | Still **four**. A named value for one caller, not a fifth step |

**The panel needs a `position` of its own to cast at all.** A positioned sibling
paints in a later stage than a static one whatever its `z-index`, so `relative
z-10` on the region puts it back in front.

### The one piece of content that lifts

A selected segment in a segmented control is a **raised face inside a recessed
track**, and the track's `overflow-hidden` clips its `shadow-sm` on three sides.
What survives is a lift along the **divider** and nowhere else: the divider goes
from `#E2DFD8` to `#DEDAD3`, the two pixels beyond it one level darker, then
nothing. If it is doing more than that, it is wrong. **This does not generalise
to rows, cards, chips or nav items.**

Press is separate and **inset**: `--btn-press-soft` · `--btn-press-mid` ·
`--btn-press-strong`, chosen by how light the face is, never by how important the
button is.

### Focus is a shadow, and it is not elevation

**The focus ring is drawn as a `box-shadow`, never an `outline`.** It is the one
shadow that does not mean "this is floating", so it is exempt from "content is
flat" and it is not a fifth rung. An outline cannot compose; `box-shadow` stacks
with the element's own elevation and press recess and can carry a gap.

**The ring is a solid accent blue**, and it carries **selection and focus**. It
is not a brand colour and not an action colour: blue is a *state* mark, which is
a different job from *press me*.

| Token | Value | |
|---|---|---|
| `--ring` | `#3B6FE0` light · `#6E9BFF` dark | Solid accent. The one mark that is not alpha |
| `--ring-width` | **2px** | One token drives all three ring forms, so the width moves in one place |
| `--ring-offset` | **2px** | The gap |
| `--ring-offset-color` | `var(--card)` | The gap's fill. A ground, so solid |
| `--focus-ring-edge` | one stop, no gap | **The default.** `shadow-focus-edge` |
| `--focus-ring` | two stops, with the gap | `shadow-focus` |
| `--focus-ring-inset` | two stops, inward | `shadow-focus-inset` |

In Figma, `accent/primary` holds the same hexes and `line/ring` and `focus/ink`
alias it, so there is one dial for every blue mark on the board.

| The element | Ring |
|---|---|
| **Anything**: card, field, select, nav row, ghost or secondary button | **`shadow-focus-edge`**, on the element's own edge |
| **A dark face**: `default`, `destructive`, `inverse` buttons | **`shadow-focus`**, with the gap |
| **Flush to its container**: a full-bleed row, a segment in a track | **`shadow-focus-inset`**, or an outside ring loses a side to the clip |

| Rule | |
|---|---|
| **The gap follows the face, not taste** | Dark face → gap. Everything else → flush |
| **A flush ring replaces the hairline** | On focus the border goes **transparent** and keeps its 1px so nothing shifts. An `aria-invalid` border is the exception: that line is reporting something |
| **Press must not eat the ring** | Press and focus are both `box-shadow`, so every variant spells the combined state out; `focus-visible:not-disabled:active:` beats `active:` on specificity, never on declaration order |
| **The gap follows the surface, the geometry never moves** | On the paper frame, re-point `--ring-offset-color` (the rail carries `--sidebar-ring-offset-color`). Never change the width or the offset to compensate |
| **`focus-visible`, not `focus`** | A mouse click must not ring |
| **Never the brand colour** | `--ring` is the accent blue and nothing else may be |
| **One width, product-wide** | `AlertBanner`'s action takes the banner's tone, and **the exception is the colour, not the width** |

---

## 6. Type, named by job, anchored on 13px

Use the token, never `text-[13px]` or `text-sm`.

| Token | Size / line | Job |
|---|---|---|
| `text-label` | 11 / 16 | **Being retired.** Group labels, avatar initials |
| **`text-column`** | **11.5 / 16** | **The floor.** The label above a column of data |
| `text-meta` | 12 / 16 | Row data, ids, counts, status, timestamps |
| **`text-body`** | **13 / 20** | **The base.** Nav, buttons, breadcrumbs, prose, inputs |
| `text-name` | 14 / 20 | The thing you scan a list for, a row's own name |
| `text-title` | 16 / 24 | A **page's** section titles, and a card's own name. A form group inside a drawer is `name/500` (§11) |
| `text-head` | 20 / 28 | Dialog and empty-state headlines |

Every line-height is a multiple of 4. **20px is the ceiling**; if a screen
genuinely demands larger type, add a rung here deliberately.

**11.5 is the floor and 11 is being retired**, call site by call site, not as a
sweep. The half pixel is deliberate: 11 reads too small for a header scanned
across a full-width table, and 12 is `meta`, which is what the **data** in the
column is set in. **A header must not match its own rows.** The line box stays 16,
so the header band does not move.

**A new size token is two edits, not one.** The scale is job-named, so
`tailwind-merge` classifies any unfamiliar `text-*` as a colour and drops it. The
rung must be added to `TEXT_SCALE` in `lib/utils.ts` as well as to `index.css`.

### Two weights only: 400 and 500

Six sizes and three weights is eighteen combinations, and nobody can say which of
`name/600` and `title/500` outranks the other. Two weights makes weight a
**binary**, *this line is the thing, that line is about it*, and leaves ranking
to size and colour. **Where 600 sat, use 500**, never 700.

### The page title is a label, not a headline

**`name/500`, 14px** (§12a). It says which section you are in, and one rung above
the trail with weight 500 against 400 is enough to read as "you are here".
**The content is louder than the frame**: a card's own name outranking the header
is correct, the cards are the page.

Before adding a size, ask whether **weight**, **colour** or **position** can do
the job.

### Typeface

**Geist** for the interface. **JetBrains Mono** for code, strings, IDs and
machine values.

`font-mono` means **a machine produced this and a machine will read it back**:
ids, keys, hashes, env-var names, code, JSON, log lines. **Never for a human
label.** A role, a status word or a plan name is a word, and mono makes it look
like a value the user is not allowed to change.

**`font-mono` follows the CONTENT, never the column.** Two typefaces on one line
is normal and correct.

| Fault | |
|---|---|
| **A whole line set in mono because part of it was machine** | `DataListName`'s `mono` default covers the whole secondary line, so a line pairing a human name with a machine value sets the name in JetBrains too |
| **A column set in mono because it usually holds a value** | A cell holding a machine value when there is one and a sentence when there is not reads the sentence as machine output |

A mixed line cannot use a line-level `mono` flag: pass a node and run `mono` off,
and let `secondaryTitle` carry the plain string for the tooltip. Two views of the
same object have to agree, or switching between them costs a re-read.

### Every paragraph balances its lines

`p { text-wrap: balance }`, globally, in `index.css`, so a hint under a field
stops ending in one orphaned word. Set on `p` and nothing wider: the property
costs a second layout pass and browsers cap it around six lines. `pretty` is a
no-op here, it only asks the engine to avoid orphans and Chromium declines to
reflow a two-line paragraph.

### Copy

| Rule | |
|---|---|
| **Sentence case** | Titles, buttons, headers, labels. "New session", not "New Session" |
| **No uppercase** | Not for eyebrows, not for table headers, not for emphasis. Size and colour already separate a header from its data. The only exceptions are acronyms genuinely uppercase in the world (`API`, `URL`, `JSON`, `ID`) and machine values that are literally uppercase |
| **No em dashes** | Use a colon when the second half explains the first, a full stop when it is a second thought, and a comma or brackets for an aside |
| **Name the thing the user recognises** | Not the thing the system is built from |

The em-dash ban is a **product-copy** rule: strings a user reads. It does not
apply to this document or to code comments.

### Never "(optional)", the red `*` already said it by not being there

A form states required with the red `*`. **Its absence is the statement that the
field is optional**, and a second convention saying the same thing makes the
reader stop to work out which is authoritative, on every unmarked field.

### A placeholder shows a SPECIMEN, never the label again

| ✗ | ✓ |
|---|---|
| `Enter agent name` | `release-notes-writer` |
| `Enter username` | `acme-ci` |
| `Enter token (min 8 characters)` | *(nothing)*, and the length becomes a **hint** |

| Rule | |
|---|---|
| **A specimen, or nothing** | The placeholder's only job is *what does a good answer look like*. Repeating the label adds no fact |
| **A constraint is a hint, not a placeholder** | A rule about the answer has to survive the first keystroke. A placeholder does not |
| **A credential has no specimen** | Password, token, private key: there is no example that is not either a lie or a hint at someone's real one. **No placeholder** |

---

## 7. Colour, three text tiers, one job each

| Token | Job |
|---|---|
| `text-foreground` `#191714` | What you came to find, names, **and every nav label** |
| `text-fg-2` `#5C574E` | Data you read: names, ids, counts, status |
| `text-fg-muted` `#6D675E` | Furniture and time: group labels, ages, separators, **and every placeholder** |
| `text-fg-ghost` | **Disabled only.** Never a placeholder, never any live text |

| Rule | |
|---|---|
| **If a colour doesn't report something, it's a bug** | No decorative colour |
| **Black is the only action colour** | A filled primary is ink |
| **Blue is a STATE, not an action** | `--ring` marks selection and focus (§5). It never fills a button |
| **Orange is visual expression, never interface** | It carries the brand: illustrations, empty-state artwork, the Axernel mark, the eyebrow label, and thresholds such as sign in and 404. **Never a control**, not an action, not a chip, not a status, not a label tint, not a border on a working surface |
| Nav labels are **ink at rest** | The grey is carried by the **icon** |
| Status says it **once** | One *colour channel*, not four. Never a coloured word plus a dot plus a fill plus a border. A **per-state glyph** is not a repeat |
| **A number said in words gets no second picture** | `3 of 5 active` beside a meter is the same rule one level up: the sentence is exact, the bar is approximate. A bar earns its place only where the *shape* is the fact and no sentence is offered: a sparkline, a distribution, a progress bar with no percentage beside it |
| All tiers pass AA at 12px | |
| **Solve a tier against its WORST ground** | The ground that decides is the lightest surface the ink ever lands on, which is the **hover wash**, light `--muted` `#F0EEE9` and dark `--control-hover` `#292826`, not the card and not the page. Light `fg-muted` reads 5.2:1 on white and **4.48:1** under a hovered row; dark reads 4.62:1 on the card and **3.95:1** on a hovered control. Measure every surface, take the minimum |
| **Placeholder is live text and gets no discount** | WCAG exempts *disabled* controls, nothing else. Placeholder needs the full 4.5:1, which is why it sits on `fg-muted`. There is no fourth rung: the lightest grey clearing 4.5:1 is within 9% of `fg-muted`'s luminance. The empty/filled distinction is carried by **what the words say** |

**Expression versus interface** is the whole orange test: if a user has to *read*
it to know what to do, it is not orange.

**`--wire` is not an exception to it.** It is `--line-ink` mixed 34% into
`--surface-canvas`, so it is a line on the §4 ladder and it flips with the theme
for free. A connector between two things is structure, not brand; it never takes
`--brand`, and nothing may alias the two.

### The alert banner is a fill and nothing else

| | |
|---|---|
| **No border** | The fill carries the tone alone. Fill *and* border is the same fact twice, and the edge fences the message off from the page it belongs to |
| **`rounded-lg`, 12px** | Not the 8px control default. Radius is a function of height (§8) and a banner is panel-sized |
| **Padding 16, gaps 8** | Glyph → copy 8, message → action 8 |
| **The action sits BELOW the message** | Right-aligned it competes with the sentence for one line. Under the text it reads as the consequence, and the banner grows down instead of squeezing |
| **Two rungs, not three** | `-bg` for the fill, the opaque ink for glyph and action. The message stays `--foreground` |

**The action is the one place a tone colours a control**, earned by being a text
link inside an already-tinted box: an ink link there reads as body copy and a
filled button reads as the page's primary. Its focus outline matches the tone.

### A glyph earns its place by making a distinction the word cannot

| | |
|---|---|
| **A glyph per STATE** | Earns its place. `CircleCheck` · `TriangleAlert` · `CircleX` · `CircleOff` · `CircleDashed` · `Trash2` · a spinning `Loader2` for in-flight |
| **A glyph per FAMILY** | Does not. It repeats the colour and flattens the word |
| The glyph is **derived**, never passed | An icon that disagrees with its word has to be unbuildable, not merely discouraged |
| One tone | The glyph inherits the word's colour. It is not a second channel |
| **Inline, never inline-flex** | An inline-flex box takes its baseline from its first flex item, so the glyph drags the word off a shared baseline. Inline-block plus an optical nudge holds it |
| In-flight is the only thing that **moves** | And it is `motion-safe:`, so reduced motion still gets the mark, just still |

### A chevron pair PICKS a value; a single chevron OPENS what is under it

| Glyph | Says | Where |
|---|---|---|
| **`chevrons-up-down`** | *This cycles between values* | Every select, filter and sort trigger, combobox, the account switcher |
| **`chevron-down`** | *This reveals what is underneath it* | A disclosure, a section that unfolds in place, a scroll arrow |

**It lives in the primitive, never at the call site.** `SelectTrigger` draws its
own; `DropdownMenuChevron` is exported for triggers built out of a `Button`.

---

## 8. Geometry

### Radius scales with the size of the element

| Token | Value | For |
|---|---|---|
| `rounded-xs` | 4px | A token **inside** a control, ~22px tall |
| `rounded-sm` | 6px | Chips, badges, icon hit-areas |
| `rounded-md` | **8px** | **Default**: list rows, menu items, nav items, inputs |
| `rounded-lg` | 12px | Cards, panels, the content sheet |
| `rounded-xl` | 16px | Modals, dialogs, sheets |

**Radius is a function of HEIGHT.** Anything the same height takes the same
radius, so a 32px button, input and select sit in a row without their corners
disagreeing.

| Control height | Radius |
|---|---|
| ~22px | **4px**, `rounded-xs` |
| 20px | 6px, `rounded-sm`, **chips only** |
| 28px | 6px, `rounded-sm` |
| **32px** | **8px**, `rounded-md` |
| 40px | 12px, `rounded-lg` |

`rounded-xs` is deliberately not `full`: a pill is right for a status word
standing on its own, and a row of pills inside a rounded rectangle reads as
lozenges. `rounded-full` is **not a rung on this ladder**, it is the Button's
`pill` variant declaring itself (§9).

**Inputs match their buttons.** A field and the button beside it are the same
height, whatever rung they are on.

### Control heights, 28 / 32 / 40

| Height | For |
|---|---|
| 28px | Chips, in-row actions, anything inside a dense row |
| **32px** | **The default, and that includes form fields**, toolbars, dialog and drawer footers, sidebar rows, every input, select and switch row |
| 40px | **Rare.** A single major control that has to be the one thing on its surface |

**Height follows density, never importance.** An important button gets
**filled**, not taller. Chrome bands are not on this ladder; §12 owns them.

### Fields sit on a two-column grid and fill their cell

**A control in a form never sizes to its content.** A `Select` ships `w-fit`,
right in a toolbar and wrong in a form, where it puts the field's trailing edge
wherever its longest option lands. Seven such controls measured **five different
trailing edges**, two of them 9px apart, and near-alignment reads as a mistake.
On the grid the same seven have **two**.

| Rule | |
|---|---|
| **Two columns, 16 apart** | At the drawer's 640 that makes a column **292** |
| **A field takes one column, or spans both** | Span the field that **identifies** the object, and anything whose hint would otherwise wrap to leave one word alone |
| **The grid enforces the fill, not the call site** | `FieldShell` makes any select inside it full-width |
| **Rows are their own grids** | So one section can pair two fields on a line without the next section inheriting the pairing |
| **A derived value sits on the grid too** | Read-only matter lines up with the fields and takes the control rung |

**A hint belongs to its cell.** If it cannot fit the column, shorten the words
before widening the field.

### Spacing, box numbers lie, so measure the ink

The gap between two boxes is not the gap the eye reads. A line of text sits
inside a line box with leading above and below it, so two text nodes set 6px
apart can read as 19px of air while two controls set 16px apart read as exactly
16. **Set spacing by the INK gap and let the box number fall out of it.**

| | |
|---|---|
| **Text ↔ text** | The box number must be **smaller** than you think. `head/600` alone carries **13px** between its own cap lines |
| **Text ↔ control** | About **5px per text edge** of leading is added |
| **Control ↔ control** | Two hard edges, so **ink = box** |

### The ladder, 16 is the default, then eights, then fours

| | |
|---|---|
| **`16`, 1rem** | **The default.** Reach for it first and only leave it for a reason |
| **Multiples of 8** | `8 · 16 · 24 · 32 · 40`, the working scale |
| **Multiples of 4** | `4 · 12 · 20 · 28`, **when required**, not as a first choice |

**The ladder measures perceived space, not the number you type.** A box carries
invisible air, and the eye reads the ink.

| The box says | It carries | The eye reads |
|---|---|---|
| gap `6`, icon → label | a 16px icon box holds 12px of ink | **8** |
| gap `0`, title → description | `head/600` holds 13px between cap lines | **13** |
| gap `4`, label → control | text sits ~4px above its box floor | **~10** |
| gap `16`, control → control | two hard edges, no air | **16** |

**Optical alignment beats the ladder**, which exists to stop numbers being
invented, not to make things look wrong. Earned values: **`6`** icon → label in
`Button` and `Select`, **`0`** title → description, and a **2px** nudge on a 16px
glyph so it centres on the *first line* of 20px copy. **Before calling a number
wrong, measure what it renders as.**

### The body / footer rhythm

**A surface with a commit row is TWO levels, not three bands.** Header and
Content wrap into one **body**; the Footer is a peer of that whole body.

| Gap | Separates | Rung |
|---|---|---|
| **Edge padding** | | **24** |
| **body ↔ Footer** | the work from the commit | **32** |
| **Header ↔ Content** | inside the body | **20** |
| **Title ↔ Description** | a bound pair of text | **0** |
| **Content ↔ a filled block** (the error slot) | | **32** |
| **item ↔ item**, field to field | | **16** |
| **label ↔ its control** | a bound pair | **4** |
| **buttons in a Footer**, a checkbox and its sentence | | **8** |

The footer break is the biggest thing in the object because it is the only
boundary separating *doing* from *committing*. A **filled** block takes the
footer's rung rather than the list's: a heavy neighbour reads closer, so to read
as separated it has to be measurably further.

The pair is `4` and not `8` because grouping is a ratio, not a distance: against
a 22 list gap, a pair at 8 reads 14, a ratio of 1.6, which does not bind; at 4 it
reads 10, a ratio of 2.2, and it holds. **Zero is a real value**; do not
"correct" the title/description `0` back to 4 or 8 without measuring.

**One number per relationship, across every overlay.** "The block is bigger" is
not a reason to invent a second value.

**A cluster of content should feel grouped and somewhat tight, not spread
apart.** White space is not the same thing as pushing related content away from
itself.

---

## 9. Buttons

### The board's "secondary" is code's `outline`

**`secondary` and `outline` are the same fill. Only `outline` has the hairline.**

| Board tone | Code variant | Renders |
|---|---|---|
| primary | `default` | Ink fill, inverse label |
| **secondary** | **`outline`** | **`control` fill + `border` hairline** |
| | `secondary` | `control` fill, **no** hairline |
| ghost | `ghost` | Transparent until hover |

`control` is only 2% off white, so without the hairline there is no button there
at all. **When a Figma button shows a fill *and* a border, it is `outline`.**

### The empty state's action is `outline`, and `flat`

| The case | Why `outline` |
|---|---|
| It **repeats** the page's primary, `New session` in an empty sessions list | The header already has that button, filled. Two identical fills on one screen is duplication in button form |
| It offers **something else**, `Connect a platform` inside new session | It is not the page's primary. A detour must not outrank the thing you came to do |

**And it is `flat`, never a pill**: a pill means *this commits*, and an empty
state's action starts work rather than finishing it. An empty state is loud
enough already.

### Shape says what kind of action this is

| Shape | Means | Where |
|---|---|---|
| **`flat`** | *This is a working control* | Toolbars, dialog footers, row actions, filters, `Save`, `Cancel`, the bulk of every screen |
| **`pill`** | *This commits. It finishes a flow or ships something* | Auth `Continue`, `Start session`, `Send`, a journey's final step |

**At most one pill per screen.** None is often correct. `flat` defers to the
height ladder in §8; `pill` is the one variant that overrides it. The component
default is `flat`.

### Disabled

**Dimmed, plus the not-allowed cursor**, for every disabled control in the
product. The control must still receive the pointer for the cursor to show, so
`pointer-events-none` is wrong; the native `disabled` attribute already blocks
the click.

`loading` is **not** `disabled`: contrast stays at 100%, the content swaps for a
spinner, and `loadingText` says **what is happening**, `"Starting session…"`, not
that something is.

#### Nothing is disabled without saying why

**A disabled control that does not explain itself is a dead end.** This binds
every interactive element: button, input, textarea, select, checkbox, radio,
switch, menu item, row action, tab, link.

| Rule | |
|---|---|
| **Say why, always** | No exceptions for "obvious" cases |
| **List everything outstanding at once** | Never one blocker at a time. Reporting a four-field form one field per hover is four rounds of guessing |
| **Use the verb of the act** | You **enter** and **paste** in a form, you **pick**, **choose** and **add** in a selection, you **connect** an integration. `reasonList()` decides sentence-versus-bullets and supplies no words of its own |

| Where the reason goes | |
|---|---|
| **One control** | `BlockedAction` wraps it, disables it, and shows the reason on hover **and** focus |
| **An item inside a menu or listbox** | Inline in the item, as its second line. A tooltip inside a menu fights the menu's own focus and dismissal, and a wrapper breaks Radix typeahead and arrow keys |
| **A whole region** | **One** explanation at the top, and no per-control reasons inside. Twelve tooltips saying "this session is closed" is one certainty that the user reads none of them. `fieldset disabled` is the tell |

**Empty is not disabled.** A select with no options is *empty*, and the honest
move is to say what is missing and how to get it ("No agents yet, create one
first"), not to grey out a control.

**A field that can never be filled is not a field.** A disabled input dims to
almost exactly the tone its own placeholder uses, so a *filled* one reads as
empty. If it cannot be changed, it is a **value**, not a control.

### A value you copy is a grey WELL, not bare text

A read-only machine string is §3's *reference* job: a platform address, a run id,
a request id, a generated key. Bare text on the sheet reads as prose you scrolled
past; the well says *this is a value, and you can take it*.

| | |
|---|---|
| **Fill `--control`, radius `md`, height 32** | The control rung, so it lines up with the fields on the same grid |
| **The string stays `mono` and `fg-2`** | It is still a machine value (§6) |
| **An action rides inside the well, not beside it** | `Copy`, `Open ↗`. The well grows to 40 to hold a 32 control, and the pair reads as one object |
| **A value with no action is still a well** | Reference is a job on its own |

### Dimming is a tier drop, not an alpha drop

`opacity-50` on a control is the rule above. **`opacity-50` on text you still
want read is a bug.** Measured on unavailable rows against white, the name reads
**3.40:1** at `opacity-50` against **7.17:1** on `fg-2`, and the second line
**2.29:1** against **5.60:1** on `fg-muted`. Both alpha figures fail AA.

| Rule | |
|---|---|
| **Drop the tier, not the alpha** | Ink → `fg-2`, `fg-2` → `fg-muted`. Every rung is already solved against its worst ground (§7) |
| **The gap still reads as "off"** | And it survives the theme flip; dark's near-white ink at 50% is *lighter* than light's, so the alpha bug is invisible in the theme people check second |
| **The glyph may go to alpha** | An icon reports nothing a reader has to decode |

### Press

Depth exists **only while you are touching it**: the face recesses, label and
icon travel **1px down**, the fill darkens. One geometry for every variant, 1px
side walls, 2px top shadow, 2px blur, with intensity set by how light the face
is, never by importance.

### Optical padding

The eye aligns on **centre of mass**, not bounding boxes. A 14px glyph carries
~2.9px of invisible safe area each side; a letterform meets the edge with almost
none.

```
icon side = base − 3      label side = base + 2
```

| Size | Base | Icon side | Label side |
|---|---|---|---|
| sm | 10 | 7 | 12 |
| default | 12 | 9 | 14 |
| lg | 15 | 12 | 17 |

Symmetric where there is nothing to correct against: text-only, icon-only, and
icons on both sides. **The correction rides on a wrapper span**: text nodes
cannot be targeted by `:first-child` and cannot be translated on press, so
`Button` wraps its children. An `asChild` button must clone the child and wrap
*its* children, or a link-shaped button silently loses both.

### A trailing icon modifies the destination; a leading icon names the act

| Side | Says | Example |
|---|---|---|
| **Leading** | *what this is* | `+ New session`, `⭱ Upload` |
| **Trailing** | *where this goes* | `Website ↗`, `Docs ↗`, the external-link mark |

**A control that opens a new tab has to say so**, or it reads as a step in the
flow.

---

## 10. Destructive actions escalate with the blast radius

One `destructive` variant applied to everything trains people to click through
it. **The friction has to be proportional to the damage, or it stops being
read.**

| Level | Gate | Use for |
|---|---|---|
| **1, Confirm** | Red button in a dialog, live immediately | Reversible or cheap: leave without saving, remove a row you can re-add |
| **2, Acknowledge** | A **checkbox** must be ticked before the red button goes live | Something you can make again from what is still on screen |
| **3, Retype** | The user must **type the resource name** | Something other objects point at, or something nobody can restore |

| Rule | |
|---|---|
| Position | Red button **last**, after `Cancel` |
| Treatment | Red **fill**. Not a red outline, not red text |
| Before the gate is met | Rendered **disabled, not hidden**; the cost must be visible before it is payable |
| Shape | `flat`. Destroying is work, not a commitment |
| Never in the sheet header | The bar is on screen the entire time you scroll |

### Where the trigger lives, the blast radius decides

**Does the cost land on anything other than the object itself?**

| | Where the trigger goes |
|---|---|
| **Nothing references it and it can be made again** | Wherever it is convenient: a row action, a header glyph |
| **It has dependents, or it destroys something unrebuildable** | **The page header's overflow action**, never a visible button, opening a `Confirm` at the **ask** width (440) |

The test is not "how scary is the word": the same verb on two objects is not the
same act.

**Closing a session is the shape to copy.** It sits behind the header kebab as
the only item in it, and its confirm names what closing does and what it keeps:
no further runs, the sandbox released, runs and answers and any checkpoint kept,
and a run already working is not ended. It lands on the session alone, so it
takes level 1: a red button live immediately, with no checkbox and no retype.

**The trigger is not the confirm.** Where the trigger sits says how far the cost
reaches; the ladder above still decides what the confirm asks for, and the red
**fill** still governs the confirm's commit button.

**An action that cannot succeed is shown disabled with its reason inline**, not
hidden. A platform that refuses a close while a run is working is a reason, and
§9 binds: say why.

**Say what will break, in plain words**, *"All requests using this key will start
failing"*, not *"This action cannot be undone."*

### A banner never instructs a delete

| | |
|---|---|
| **Name the cause that is the cause** | A branch that fires on a condition the sentence never described is a lie |
| **Never blank a form that is mostly readable** | §9's *empty ≠ disabled* one level up: a region that refuses is not a reason to withhold the rest |
| **A destructive act does not arrive as prose** | Deleting is the escalation ladder's business: a confirmation, a named blast radius, a gate. Written into a banner it is an instruction with **no** friction at all, issued to someone who only came to change a field |

**Say what is true and stop.** If deleting really is the way out, it is an action
with a `Confirm` behind it, not a sentence.

---

## 11. Lists, space, not lines, and no card per row

No box, no shadow, no card per item. **The list is not boxed either**; a border
around the whole table is the same mistake at a larger scale.

A list or picker whose items fit on one screen gets **no search field**. Search
is for a list you cannot see the end of; above a short one it is a control that
answers a question nobody asked. The agent picker on new session is the case:
the agents fit, so they are simply listed.

### The row is ONE component, and it is not `Table`

Every list page renders `components/branded/data-list.tsx`: `DataListRow`,
`DataListHeader`, `DataListName`, `DataListCell`, `DataListActions`,
`DataListSkeleton`. **One implementation**, so every list measures identically in
the browser because it is literally the same code, not the same intention.

`Table` stays for **dense tabular data**, the Usage and Status tables, where rows
are ~40px, a rule between them earns its place, and `text-body` is the size.
Building a list page on `Table` means overriding seven defaults at the call site,
which is a fork wearing a primitive's name.

| | |
|---|---|
| Row | **64px**, `px-2`, no rule, hover wash, inset focus ring |
| Column gap | **20px** |
| Header | `text-column` `fg-muted`, 8 above / 8 sides / 8 below, one 1px rule, **0 gap to the first row** |
| Name | `text-name` **14/20 weight 500** |
| Second line | `text-meta` `fg-muted`, `font-mono` when it is a machine string |
| Every other cell | `text-meta` |
| Tracks | The name is capped, **one** column takes the slack, the rest are pinned. Sessions `minmax(200px,380px)`, agents `minmax(200px,320px)`: the cap is set per page by how long its names actually run, and the floor is shared so two lists do not start their names at different x. **One exported constant**, spent by the header, the row and the skeleton alike, never a number copied between them |

**A page capped at one entry gets the row and NO column header.** A header over
a single row labels nothing and asserts a comparison the page cannot make.

**Status in a row is `StatusText`, never `StatusPill`.** The coloured word plus
the glyph for its state, both derived from domain + state so they cannot
disagree. The bordered chip is for where the word is fixed by the caller.

### One fact per column

**A joined line cannot put a fact in the same place twice.** A column whose cell
starts with a sentence puts its second value at a different x on every row, and
§11 asks for the same fact in the same place on every line so the odd one out
jumps.

**Data is `foreground`; only chrome is muted.** The header stays muted because a
header *is* chrome; what it labels is the thing you came to read. A cell drops to
`fg-2` only where it is genuinely supporting.

**Status sits second, right of the name.** It is the column the page is opened to
read.

**The test before adding a second fact to a cell:** would you ever sort or
compare by it? If yes it is a column. A qualifier that only disambiguates
identity may stay on the second line.

**A card is not a table and does not follow this.** A card stacks the name over
its qualifiers, because a card is read one at a time while a table is read down a
column.

### There is no rule between rows

**A separator has to earn its place by GROUPING**, and in a 64px row with 28px
between rows and 0px inside one, space is already doing all of the work.

| What stays | |
|---|---|
| **The rule under the column header** | Not a separator: it is the chrome/content boundary |
| **The hover wash** | Row extent on approach |
| **The sheet edge** | The list's only outer boundary |

**Bring the rule back if a compact row mode lands.** At ~8px between rows the
grouping argument reverses. The condition is the density, not the taste.

### A form's sections are separated by space, not by a rule

A heading equidistant from the thing above and the thing below belongs to
neither, which leaves the hairline doing a job it is bad at.

| Gap | |
|---|---|
| Heading → its first field | **8** |
| Field → field | **16** |
| Section → section | **32**, no rule |

4 : 2 : 1, and the total is unchanged. **The heading is `name/500` (14), not
`title` (16)**: a form group inside a 480 drawer is not a page section, and 16
there would outrank the drawer's own object name.

**Exactly one line survives in the body**, and it is not a section boundary: the
`collapsible` variant keeps its rule, because a band you can **press** needs an
edge to read as a band. Header and footer hairlines are §13's and are not group
boundaries.

**A section's tools go ON its heading row** (`actions`), right-aligned. The
control that **adds** a member is the exception: an `Add` stays at the foot of
the list it extends, pointing at where the new row appears.

### Row actions, on the row up to two, behind a kebab past that

Row actions appear on **hover**; a control on every row at rest is chrome
competing with content.

| Actions | Shape | |
|---|---|---|
| **1 or 2** | **On the row**, as `ghost` `icon-sm` buttons | A menu that only ever opens two items spends a click and a whole surface to hide what already fits |
| **3 or more** | **A kebab** | Three glyphs in a row is a row of guesses, and a three-word verb is not an icon |

| Rule | |
|---|---|
| **Count the actions, not the page** | The threshold is a property of the row |
| **`DataListActions` does the reveal** | Never hand-rolled. The primitive answers `focus-within` on the **row**; answering `focus-visible` on the button puts a keyboard user one tab behind |
| **The track is sized for the pair** | 32px for one action, **64px for two** |
| **Inline is still `ghost`** | Not `destructive`. A red trash on every hovered row makes deletion the loudest thing on the page |
| **A disabled row action still says why** | §9 binds here too, and the moment an object is already on its way out is when the user most needs telling |

### Columns are labelled

| Rule | |
|---|---|
| Every column gets a header | An unlabelled column makes the reader infer what `2 of 3` is |
| Headers are **sentence case**, `text-column`, `fg-muted` | Size and colour already separate the header from the data |
| One 1px rule under the header | Nothing else |

**The header sits in a uniform 8px inset**: 8 above (a column header is chrome
and sits tighter to the band than content does), 8 each side (the same inset the
rows carry, so label and data share one left edge), 8 below, then the rule, then
the first row with **no gap**. Between columns, **20px**.

### A time column is an AGE, and there is one of them

| Rule | |
|---|---|
| **`relativeAge`, always** | The compact form: `just now`, `5m ago`, `3d ago`. It is in `entity-card.tsx` and already handles clock skew |
| **The exact timestamp is the cell's `title`** | `absoluteAge` |
| **Never a second copy** | A page reaching for `date-fns` directly is how a third spelling appears |

**A column you scan cannot be a value you have to subtract from today.**

### Status is said once

A coloured dot at the left of the row **and** the status word in a column is
saying it twice. **Pick the column.** The dot survives only where there is no
room for a word.

### A card is white, flat and bordered

| Property | Value |
|---|---|
| Fill | **White**, same as the sheet |
| Border | 1px hairline |
| Radius | `rounded-lg` 12px |
| Shadow | **None.** Content is flat |
| Hover | The hairline strengthens. No lift, no scale |

### How the segmented control is built

Both the track and the selected segment carry a hairline, and **the track has no
padding.** A bordered segment inset inside a bordered track puts two edges 2px
apart, which reads as a doubled line rather than a raised surface. The fix is to
drop the track's padding, not the segment's border: the segment runs flush,
`overflow-hidden` trims its square corners to the track's radius, and the only
line you see between two segments is the divider. **The divider belongs to the
selected segment**, drawn as its own left/right edge, or a separate rule
eventually sits next to that edge and doubles it.

| Property | Value |
|---|---|
| Track | `--well` + hairline, radius by height (§8), **no padding** |
| Segment | The sheet's own white when selected |
| **Selected segment, lift** | **`shadow-sm`**, the one raised piece of content in the product (§5). Clipped on three sides, so it reads along the divider only |
| **Selected segment, radius** | The track's rung on the outer corners it owns, so the *shadow* follows the curve |
| Selection | **Ink vs `fg-muted`**, never opacity; a dimmed icon reads as disabled |

The track is **not** a grey well with its own fill: with a hairline around it the
control already reads as a control, and a darker fill under the white segment
makes the unselected side look switched off.

### Toolbars, many ghosts, exactly one fill

| Rule | |
|---|---|
| Secondary actions | `ghost`, icon + label, **no border, no fill** |
| Primary | The page's **one** filled button, last, and only if the page's primary lives here |
| Filters, sorts, searches | `flat`. Working controls, never a pill, never `outline` |
| Disabled secondary | Label and icon grey together. **No box appears** |

Eight actions with eight boxes is a wall with no primary.

---

## 12. The shell, frame, sidebar and sheet

**Source of truth: the `app shell` board in Figma.** If code and the board
disagree, the board wins and the code is fixed.

| Property | Value |
|---|---|
| Sidebar, expanded | **240px** |
| Sidebar, collapsed | **56px** |
| Gap, rail → sheet | **2px** |
| Sheet inset | **12px** on the other three edges |
| **Sheet content inset** | **16px**, the same edge the header uses |
| **Brand lockup ↔ page title** | **Same centreline** |
| Sheet radius | **12px** (`rounded-lg`) |
| Sheet fill | `surface/sheet`, white |
| Sheet edge | 1px `border-subtle`, **as an `outline`** |
| Sheet elevation | **`shadow-md`** |
| Frame fill | `surface/frame` |
| Divider between sidebar and sheet | **None.** The sheet is a card and carries its own edge |

### The sheet's edge is an outline, never a border

A `border` participates in layout, and a 1px border pushes the header row down by
1px and breaks the centreline. **Use `outline`** (Figma: stroke align, outside),
or a `box-shadow` ring: it paints outside the box, follows the radius, and costs
the layout nothing.

- **The 2px gap to the rail is load-bearing, not decorative.** An outline paints
  outside the box, so with the two columns flush its left edge lands under the
  `fixed` sidebar and is clipped away.
- **The edge is `border-subtle` (6%), not the 11% hairline**, because the shadow
  does the separating and the line only describes the shape.

### The two planes line up across the seam

The brand lockup and the page title **share a centreline**, which is the entire
reason the sidebar head and the sheet header are related at all.

```
title  row centre = 12 gutter + 16 padding + 16 = 44
lockup row centre = 28 lead-in             + 16 = 44
```

The sidebar is `fixed` and ignores the wrapper's padding, so it pays its gutter
internally as 28px of lead-in. **The seam carries no border**, which is also what
makes this arithmetic work. If the gutter or the header padding changes, this
number changes with it.

### The sidebar

| Group | Holds |
|---|---|
| *(no label)* | **Sessions · Agents**, these are the product; a label above the first item is furniture |
| **Account** | **Usage · Settings**, what a member configures or reads for themselves |

Grouped by **who touches it** (§1), not by what kind of object it is. The footer
holds **Appearance** and the account block; global helpers live in the frame,
never on the sheet.

**Collapsing the rail changes WIDTH and nothing else.** Every row, group block
and the footer sit on identical y in both states. A label that vacates by
collapsing its own height drags every group below it upward mid-animation, and
two axes moving at once reads as a jump rather than a collapse.

### Collapsing the rail is choreographed, not switched

The rail animates its width over **200ms**. `display` cannot be transitioned, so
anything that has to vacate space animates `max-width` or `max-height` to zero
and is clipped by its own overflow (`rail-x` / `rail-x-in` / `rail-y` /
`rail-y-in` in `index.css`).

| | |
|---|---|
| **Leaving** | Immediate, ~100ms. Holding the column open just means watching the label get guillotined |
| **Arriving** | ~90 to 110ms delay, then ~140ms. Text faded in early lands in a column too narrow to hold it and reflows while you are reading it |

---

## 12a. The sheet header, two parts

**The top of the sheet is the header**, not a bar sitting on it. There is exactly
**one** per screen and it has two parts.

| Part | Job | Holds |
|---|---|---|
| **1, the title row** | *Identifies the section* | The collapse toggle, the page title, the page's actions |
| **2, the toolbar row** | *The tools for that section* | Search, filters, sort, whatever the section needs |

**Part 2 is conditional.** A page with nothing to filter renders the title row
alone. Both are the same component.

| Property | Single row | Double row |
|---|---|---|
| Band height | **64px** | **108px** |
| Row height | 32px | 32px each |
| Padding | 16px top and bottom | 16px top, **12px between rows**, 16px bottom |
| Horizontal inset | **16px** both ends | **16px** both ends |

**The outer padding is 16 and the row gap is 12 on purpose**: 16 is the sheet's
own margin, 12 is the distance between two rows of controls. Making them equal
is what makes the band read as cluttered.

| Property | Value |
|---|---|
| Background | **Opaque** `surface/sheet`; content scrolls **under** the bar |
| Divider | **1px `--border` hairline along the bottom**, full sheet width, not inset to the padding |
| Fade under the bar | **None.** Content is **cut** by the hairline as it scrolls under |
| Position | `sticky top-0`, inside the scroll container |

### The dissolve, parked, not deleted

Instead of a hairline, a bar can let content **dissolve** into it: 8px of the
bar's own colour fading to transparent on its underside, so a row sliding under
is never sliced.

```html
<!-- directly under the bar; `-mb-2` cancels its own height so it costs no flow -->
<div aria-hidden class="pointer-events-none -mb-2 h-2 bg-gradient-to-b from-card to-transparent" />
```

| Use | |
|---|---|
| **Dissolve** | The boundary should be felt, not seen. Nothing below is a separate region |
| **Hairline** | The boundary is structural: chrome above, content below |

**Never both**, the two mechanisms answer the same question and cancel each
other. Reach for the dissolve wherever content scrolls under something that
should not announce an edge: a live activity stream, a log tail, the top of a
long dialog body.

**Title row, left**

| Element | Spec |
|---|---|
| Collapse toggle | 32×32 icon button, 16px glyph, `fg-2`, chrome, not content |
| Toggle → title | **6px** |
| **Page title** | **`name/500`**, 14px medium, ink. One rung above the trail's 13/400, which is the whole requirement: the title is chrome, not a headline (§6) |
| Trail, when nested | 13px weight 400 `fg-2`, `/` separator at `fg-2`/50% |

**Title row, right**

| Element | Spec |
|---|---|
| Actions | 32px on the control ladder |
| Between actions | **8px** |
| Label type | **`text-body`, the Button's own.** The band sets no type: a container rule outranks the button's own class, so a call site cannot opt out, and there is no 14px button |
| Kebab | 32×32 icon button, always last |

**No count.** The rows are the count; a number above them restates what is
already on screen.

**Toolbar row**

| Element | Spec |
|---|---|
| Search field | **300px**, 32px tall |
| Right cluster | Filters, then sort, **6px** between controls |
| Everything here | `flat` (§9) |

The **slots and the spacing** are the rule, not the specific controls.

### Budget, the title row only

**One primary · one secondary · one kebab.** Everything past that goes in the
kebab. The toolbar row has no budget, but §9 still binds: **the page gets one
filled button in total.** If the title row has it, the toolbar row has none.

### What the header never holds

| Not this | Why | Where it goes |
|---|---|---|
| Docs, theme, account, product-wide search | About the **product**, not the page | The paper frame |
| Explanatory sentences | You need the explanation when there is **nothing yet** | The empty state |
| Entity metadata, ids, created date | Reference, not orientation | The page body |
| Back links **on a nested page** (`← Sessions`, `← All agents`) | The breadcrumb **is** the way up | Deleted, but see journeys below |
| Destructive actions | The bar is on screen the entire time you scroll | The kebab |

Filters, sort and search are about the page and survive the scroll, so they
belong in part 2.

### Two tests before anything goes in

| Test | |
|---|---|
| **Does it survive the scroll?** | Anything tied to a scroll position fails |
| **Is it about the page, or the product?** | About the product → the grey frame |
| **Is it already on screen?** | A count of the rows below it is |

### The title names the SECTION, and an in-page selection never renames it

A page with a selector inside it, a rail of objects, a list beside a detail, any
master/detail split, is tempting to title with whatever is selected.

| | |
|---|---|
| **The title is a landmark, not a readout** | A landmark that moves as you click around the page stops being one |
| **The selector already says which one** | Repeating it in the title is duplication one band up |
| **So the selection is named in the BODY** | Lead the body's context line with the object's name at `name/500` ink, with its machine string beside it in `mono/meta` `fg-muted` |

This does not touch journeys or nested pages, which are different places.

### Scaling to a new page

| Page type | Actions |
|---|---|
| **List**: Sessions, Agents | `+ New <thing>` |
| **Detail**: a session, an agent | One primary verb, rest in the kebab. Its status goes **beside the title**, not here |
| **Form / journey** | The footer owns its buttons |
| **Empty or errored** | The recovery action lives in the empty state |

**An empty right side is correct**, not unfinished.

**There is no `Home` crumb.** Every top-level destination is one click away in
the sidebar, and a top-level page shows its title alone. Consequence: **any new
page must be reachable at a named path**; a bare `/` route has nothing to title
itself with.

### A journey has an exit; a nested page has a trail

A **journey** is not a place. It is a task you launched from a main screen and
will either finish or abandon, and the thing it needs is an exit.

| Page type | Header left | The test |
|---|---|---|
| **Journey, one step**, `New session` | **Back arrow, then the title alone. No trail** | You are *leaving a task* |
| **Journey, several steps** | **Back arrow, then the PATH** | You are *inside a task and need to know where* |
| **Nested page**, `Agents / release-notes / Edit` | **Trail, no back arrow** | You are *climbing a hierarchy* |

| | Says | Already covered by |
|---|---|---|
| Crumb | *where you are* | The sidebar, permanently |
| Back arrow | **this is a task you can leave** | Nothing else |

A crumb is a location; an arrow is an exit. **The cost, stated:** on the 56px
collapsed rail the sidebar's word is not visible, only the highlighted icon.
Accepted; the arrow carries the exit.

| Rule | |
|---|---|
| **Order** | Collapse toggle · **hairline divider** · back · title. The divider separates chrome belonging to the **shell** from chrome belonging to **this journey** |
| Divider | 1px `border`, **20px tall**, centred in the 32px row |
| Back | 32×32 icon button, 16px `ArrowLeft`, `fg-2`, same rung as the collapse toggle |
| **Where it goes** | **Back through history**, so it returns you the way you came. Deep-linked with no history, it falls back to the journey's origin |
| Not a journey | A nested page keeps the trail and gets **no** arrow. Never both |

### The journey's path

`Task / Step`: the task, then the step you are on. A step's own name alone does
not say which task you are in, and the sidebar cannot say it either.

| | |
|---|---|
| **In a DRAWER, the path IS the way back** | Every crumb behind the current one is a target. This applies to drawers only |
| **Steps behind you are `fg-muted`, the step you are on is ink** | **Colour alone separates them**; every step is `title/500`. A 400 step beside a 500 one reads as two type styles rather than as one path |
| **Separator is `/`**, the same mark the sheet's trail uses | Nobody sees two marks at once, so nobody can recover a distinction from the glyph; they only register that the product punctuates itself two ways |
| **One step gets no path** | A path of one is a title with punctuation |

**A page-level journey keeps its arrow**, because a page shows the title alone
and has no path to click. The rule is *a path makes the arrow redundant*, not
*arrows are wrong*.

### The drawer's crumbs go back, and the arrow comes off

| | |
|---|---|
| **The path already draws the route** | An arrow sits next to a complete map and can only walk it one step at a time |
| **It names its destination; the arrow named a direction** | "Back" tells you which way; the crumb's own words tell you *which list* |
| **It buys back the 20 column** | The arrow's 32px box pushes the phrase right, so the heading starts at a different x than its own body. With the arrow gone both sit on 20 |
| **Live crumbs stay `fg-muted` at rest** | They ink to `foreground` and underline on approach. The tier **is** the "behind you" signal, and the accent belongs to selection, not navigation |
| **The hit area is the word, not a padded box** | A box would break the phrase into buttons and put the `/` outside them. The row is 32 tall, so the word clears the target floor vertically |
| **The last crumb is never a target** | It is where you already are, and it is the `DrawerTitle` Radix requires |
| **Step one has no back control at all** | It has nowhere to point. The ✕ is the only exit, which is enough for a step that has committed nothing |

A step is `string | { label, onClick }`: the bare string is a dead crumb, the
object is one you can return to. **Nothing else selects which crumbs are live**,
and no index arithmetic at a call site.

**Opening a drawer must not ring the way out of it.** Radix focuses the first
tabbable element programmatically, which counts as `:focus-visible`, so every
open would ring the control that leaves. `DrawerContent` focuses **itself**: not a
control, so no ring, and Esc, Tab and the focus trap are unchanged.

### Close is an icon button, and the header owns the band

A `ghost` icon button at the **32 rung, radius 8**, which is `size="icon"` on the
ordinary Button, not a new component.

| | |
|---|---|
| **The BOX sits on the 20 column, not the glyph** | No negative margin pulling the box out to line the mark up with the body below; a button's own padding is what gives its glyph air. Close at width − 20 − 32 |
| **The PATH starts on 20 too** | The same x as the body's own content |
| **The row is 32, so a header is 72** | Heading and close share one centre line. A header with a description is **94** |
| **The close is IN THE FLOW** | Absolutely positioned it reserves no room, so the header has to dodge it with a magic number. A sibling needs no dodging |

**One component owns the band.** `DrawerHeader` takes `title` **or** `steps`,
plus `description`, and renders the close itself.

---

## 12b. Widths, desktop only

**We are not optimising for mobile.** The target is desktop screen sizes; phone
and tablet layouts are out of scope.

| Width | Sidebar | Sheet |
|---|---|---|
| **≥ 1280** | Expanded, **240px** | Fills the remainder, 12px inset |
| **1024 to 1280** | Collapses to the **56px** rail | Fills the remainder; the rail buys the content 184px |
| **< 1024** | Out of scope | Out of scope |

The collapse is also **manual** at any width.

---

## 13. Overlays

**Reach for a drawer first, a dialog second.** Drawers hold work you return
from; dialogs interrupt.

### Which container

**Ask what the user does between opening it and finishing it.**

| | |
|---|---|
| **Dialog** | They answer and it closes. They never leave |
| **Drawer** | They **leave and come back**: another window, another tab, a wait they cannot control. The page behind stays readable and the flow survives a close |
| **Page** | It has its own address, its own errors, and someone will link to it. New session is the reference |

A "wizard" is not automatically a journey. **Pick a mode, then fill a form** is a
form with a first page, not two phases.

### The dialog is one component, three widths

The width is chosen by the **job**, never by the content.

| | | |
|---|---|---|
| **ask** | **440** | One question, one or two fields, or a confirmation |
| **form** | **560** | A record being created or edited |
| **work** | **760** | Something you read or step through |

**Anything that will not fit 760 is not a dialog.** Reach for a drawer. The size
is a property of the primitive, never a raw max-width at the call site.

| | |
|---|---|
| **Surface** | `surface/popover`, **white**. Higher elevation is whiter (§3) |
| **Corner** | `radius-xl`, 16px |
| **Shadow** | `shadow-2xl`. Not `lg`, or a dialog floats the same distance as the dropdown that opened it |
| **Title** | `head/600`, **sentence case** |
| **Scrim** | **One scrim for every overlay.** A pale wash reads as the app fading out; a scrim reads as the dialog stepping forward |
| **Rhythm** | The body/footer rhythm (§8) |

```
Dialog                     pad 24 · radius xl · surface/popover · shadow-2xl
├─ body                    gap 20   Header → Content
│  ├─ Header               gap 0    Title (head/600) + Description (body/400)
│  └─ Content              gap 32   fields → error slot
│     ├─ fields            gap 16   field → field
│     │   └─ field         gap 4    label → control
│     └─ Error slot        Inline alert, tone=danger
├─ Footer                  gap 8    Cancel, then ONE fill, right
└─ Close ✕                 absolute, on the 24 column, centred on the title line
```

`Confirm` is the same object at the **ask** width, with two differences: there is
**no close ✕** (Cancel is the way out and it holds focus), and the error slot is
present in the layout whether or not it is filled.

**The error stays where the user can act on it.** A toast fires *after* the
dialog closes, taking with it the form the user needs to correct. **Say what
broke and what to do about it**: "an agent named `release-notes` already exists;
pick another name, or edit the existing one", not "failed to create agent".

**The error goes where the thing it invalidates is.** On a form that is beside
the button. On a screen whose whole body is now wrong, that is the **top**, and
the copy it contradicts steps aside rather than arguing with it.

### Delete and Remove are not synonyms

| | |
|---|---|
| **Delete** | The thing and its data cease to exist |
| **Remove** | It is detached from here and survives elsewhere |

Destructive friction still escalates with blast radius (§10) regardless of which
word applies.

### The drawer is three bands, and it is not a wide dialog

Its header and footer are pinned and each carries a hairline, because the content
scrolls under them. A dialog is one padded box whose levels are made of air, and
that works only because its body does not scroll. **The borders are permanent**,
not affordances that appear on overflow: a border that comes and goes moves the
thing you are reading at the moment you start reading it.

| | |
|---|---|
| Width | **480 form** · **640 work**. Nothing wider; 640 is already 44% of 1440 |
| Corner | **Square.** A radius on the inner edge reads as a sheet laid ON the page rather than part of it |
| Title | **`title/500`**, not the dialog's `head`; a band this tall does not carry 28px of type |
| Header | **95**, 20 padding, 2 to a description of **one line**, hairline **below** |
| Body | 20 padding, 16 rhythm, **scrolls** |
| Footer | **81**, 24 padding, 16 above the buttons, hairline **above** |

**A two-line description costs 20 more**, so descriptions are one line.

**The error slot lives in the footer band.** Inside a body that scrolls, a
failure scrolls away from the button that produced it.

**Progress is ink, never orange.** A step pip and a waiting state are interface
(§7). A completed step is a **ticked `Checkbox`**, not a bespoke dot. This is
about a journey's step pip and **does not reach a background process**; see the
readout rule below.

### Adding a thing is a drawer, never a dialog

**A dialog is never an add.** It is a decision: one question, two answers. If the
answer is an *object*, it is a drawer. **A dialog that scrolls has already
answered the question**: grep for `overflow-y-auto` on a `DialogContent` and you
have found a drawer. **And one field is not an argument for a dialog**: the rung
describes the *question* and the rule is about the *answer*.

**Every add is 480.** A drawer picks its rung once; a width that changes mid-task
reads as a different surface opening. `work` (640) is earned by a second column,
never by more content.

### A footer holds the primary alone

**The question is not how many exits there are, it is what `Cancel` offers to
undo.** Before the primary is pressed the answer is nothing, which is exactly
what closing does, so a drawer footer holds one button, right aligned.

| | |
|---|---|
| **This is not "no way to back out"** | The ✕, Esc and the scrim are three ways out before the footer offers a fourth |
| **This is not the dialog's rule** | A `Dialog` and a `Confirm` **keep `Cancel`**: a decision has two answers and both are the point, and `Confirm` has no ✕ at all |

### A mode inside a form is a labelled field

A choice made *among* the fields, which rewrites the ones under it, is a **mode**.

| | |
|---|---|
| **A mode is a labelled field** | Not a `Tabs` strip inside the body with no label, no required mark and no error slot. `Tabs` is navigation everywhere else |
| **Its options are derived** | A literal list of triggers beside the enum is a second copy that ships the wrong number of kinds |
| **A required field is NOT pre-filled with a guess** | It stays empty with a placeholder. Pre-filling required fields is how a wrong value ships without anyone reading it |
| **Two views of one read-only thing are not a mode** | A `SegmentedControl` on the section's heading row switches them. Nothing under it is rewritten, so there is no value to label, require or fail: the input schema beside an Instruction, read as its fields or as it was written |
| **Reference under a body opens one drawer at a time, at one height** | The Instruction box lists what the agent is set up with as `outline` buttons under the body, each with its state word; the open one is `secondary`. Every drawer has the same height and scrolls inside it, so switching drawers, or a schema between Fields and JSON, moves nothing else on the page. Panels inside a drawer are `bare`: the box is already the box. |

### A progress readout may not invent its own granularity

| | |
|---|---|
| **A readout reports what is known** | Three lines over two states is a picture of progress, not a report of it. Never let the screen be more confident than the code |
| **A control that cannot be operated is not a control** | A checkbox that takes no click, takes no focus and changes nothing promises an act it does not have |
| **What survives is the instruction** | Plus the one thing on the screen the user can actually do |

**The wait is a state, the receipt is a toast.** A "done" panel with its own
button is a toast: everything else closes and reports.

### The toast carries its tone in the glyph

| | |
|---|---|
| Position | **Bottom right**, 16 clear of both edges. Top centre lands on the sheet header, where in light the two whites are the same and the toast reads as chrome |
| Width | **380**, sized on the *content* box, or its own 16 of inset is taken out and the number quietly becomes 348 |
| Corner | `radius-lg`, 12 |
| Shadow | `elevation/lg` **plus a contact layer**, `--shadow-toast`. Not a modal, so still not `2xl` |
| Surface | `surface/popover`, white |
| Edge | **`line/strong` (0.18), as an OUTLINE** |
| Padding | **16**, gaps **8** |
| Type | **`body/400`, `ink/primary`. One paragraph** |
| Glyph | 16, tone-coloured, nudged 2 down so it centres on the first line of a 20 line box |
| Close | 16 of glyph in a 24 target; `-m-1 p-1` grows the hit area without moving the layout box |

**The surface cannot separate itself, so the edge has to.** The toast's white and
the sheet's white are the same colour, and unlike a dialog there is no scrim.
Solve the edge against the ground it ships on, not the board's grey frame, and
paint the line **outside**, so it sits on the shadow rather than on the surface.

**The shadow gained a contact layer; the ladder did not gain a rung.**
`--shadow-toast` is `lg` with one more layer, named for its one caller. **Dark
aliases `lg`**: a contact shadow darkens the ground at the edge, and dark's ground
is already near-black, so dark carries its edge on the hairline instead. The
exception is the *surface*, not the component: any surface landing on its own fill
with no scrim behind it may use it.

**The tone is in the glyph alone.** Tinting the border per tone says the severity
twice (§7) and produces four components that look like four different things.

**One paragraph, not a heading over a caption.** A two-tier hierarchy inside a
380px box that disappears in five seconds is hierarchy nobody has time to read.
Titles written as fragments (`Session created`) get the stop the join supplies.

**It dismisses itself, and the clock is a function of the words**: ~1 second per
three words over a 3 second base, clamped to **4 to 10s**, the reading-time
guideline behind WCAG 2.2.1. A fixed number is wrong at both ends. Radix pauses
the clock on hover, focus and window blur.

| | |
|---|---|
| **A toast carrying an action never times out** | The clock exists to clear a message that has been read. A control has to be *found* and *pressed*, and a timer racing the pointer is the failure 2.2.1 is about |
| **Closing is not removing** | Marking a toast closed lets the exit animation run; the store must then drop it, or the limit starts evicting live toasts to make room for dead ones |

**A toast reports something that already happened and that the user can no longer
act on.** If they can still act, the message belongs in the dialog's error slot.

### The destructive button's label flips with the theme

`--danger` is a dark red in light and a light salmon in dark, so a hardcoded
`text-white` measures **2.18:1** in dark against AA's 4.5.
**`--destructive-foreground`** is `#FFFFFF` in light and `#0D0C0A` in dark, and
it is what the label binds to. In Figma the solid `Tone=destructive` binds its
label to `ink/on-primary`, which flips per mode.

---

## 14. Motion

**Best practices for now; decided properly as we go.** Today only the button
press has a rule behind it (§9).

- Respect `prefers-reduced-motion` on everything.
- No ambient movement on a working surface.
- **Use the durations already in the code**, rather than a new number:

| Duration | For |
|---|---|
| **200ms** | **The default.** Width, position, anything that moves a box |
| **150ms** | The short step: colour, opacity, a hover settling |
| ~90 to 140ms | The rail's asymmetric in/out (§12), tuned per direction |

---

## 15. Open, decided as we go

Not omissions. Each is settled when a journey needs it, and lands in this file
when it is.

| Open | Notes |
|---|---|
| Loading and skeletons | Define per journey |
| Failure and error loudness | Per journey, by severity |
| Toast stacking | Duration is settled (§13); how several stack is not |
| Split detail layout | Add if a journey demands it |
| Content column at very wide widths | Figma specifies 1440. Whether the sheet's content caps or spans at 2560 is unanswered |
| Hover, focus and pressed states for the shell | Figma carries rest states only; these are derived in code from §4 and §9 |
| The auth screens | To be decided |
| **The focus gap on dark faces** | It was justified by ink being invisible there. A blue ring is not, so the gap may now be redundant on `default` / `destructive` / `inverse` |
| **The dark region shadow** | In light the shadow does visible work on a white ground; on dark's near-black it does almost none, so the hairline carries the edge alone. Not yet judged in dark |
| **The semibold sweep** | §6 is settled at two weights and the drawer is conformant; roughly sixty call sites still ship 600. The ones to look at rather than replace are where 600 sat beside 500 **at the same size** |
| **The 11px retirement** | `text-label` stays on the scale until its call sites have moved. Explicitly not a sweep |
| **The brand band** | The board says 64px with the lockup centred; the code ships `h-[76px]`, `pt-[28px] pb-4`, not centred. Only the code's version satisfies §12's centreline arithmetic. Resolve against the board before the next shell change; until then the centreline is the thing that must not break |
| **The sheet header band is two numbers** | §12a says 64 single / 108 double at a 16 inset. The board's list-page template ships 100 at a 12 inset. One of the two is stale, and §12's centreline arithmetic is the tiebreak |
| **The drawer title's rung** | §13's table says `title/500` (16); `DrawerHeader` ships `name/500` (14), which ties the drawer's own object name with a `FormSection` heading inside it (§11). The fix touches every drawer's header height, so nobody has called it |
| **Figma's Button is fixed-width** | All 50 variants are `FIXED` at 80, so switching either icon boolean overflows the label. Hugging would reflow every Button instance on the board |

---

## 16. The run timeline, the row, the rail, and what opens

### A row is two lines, grouped by AXIS

| Line | Carries |
|---|---|
| **One** | The disclosure, the identity (`Run 4`), the title, the time |
| **Two** | The state (`Could not complete`) and the detail that explains it, indented under the title |

A state chip on line one puts three axes in a row, strands the sentence that
explains the middle one on the line below, and makes line one **ragged**: a node
with no state has no chip, so the titles never form a column.

### A node's state is ONE channel

The rail dot and a coloured word. No chip, no fill, no border (§7), said once.
The tone is derived from the state, never passed: `success`, `warn`, `danger`,
and `fg-muted` for a state that reports nothing.

### Hollow means UNSETTLED, not "not current"

| Mark | State |
|---|---|
| Solid | It finished. Whether or not it produced what you wanted |
| Hollow ring | It never finished, a failure, or something not yet under way |
| Spinner | In flight. The one thing that moves (§7), `motion-safe:` |

Filling only the current node leaves a rail of identical rings that hides the one
thing worth finding.

### The rail aligns to CAP HEIGHT, and its gutter is 12

| | Wrong because |
|---|---|
| Dot centred on the line box | Text centres on its **cap height**, 2.9px out |
| Line box assumed 20px | A row's first line is **32px**; its height comes from the overflow menu |
| A row with no menu | Its line was 20px where a row with one was 32, so no single offset served both. That row carries `min-h-8` |

Dot, chevron and title sit on one shared axis. The gutter is **12 wide** so the
rail lands on the sheet header's own leading button, 274px in both cases, and the
1px connector is nudged half a pixel so it renders **on** a pixel rather than
across two.

### The disclosure leads the row, and the row indents under it

Chevron first, rotating from `-90°` closed to `0°` open. Line two and the whole
expanded body indent `pl-6`, the chevron (14) plus the row gap (10). A rail of
rows that open into detail **is a tree**.

The overflow menu appears on hover via `opacity`, never `hidden`, so it keeps its
place in the tab order and `focus-within` brings it back for the keyboard.

### The detail is a column, not a bleed

| | |
|---|---|
| Expanded body | Capped at **900** |
| A key/value card | `w-fit`, floored at 280. Spanning the column strands the value from its key |
| A failure banner | `w-fit` **at the call site**, never on `AlertBanner`. A banner that fills its column is right where it is the page's headline and wrong as one line among several |

### A tabbed body is the white sheet

The content plane and its top bar are one surface (§3). Painting a tab body
`--background` makes it match the page ground behind the shell, so only the
header band reads as a sheet.

### Two things a board cannot tell you

- **`toLocaleTimeString()` is 12-hour in some locales.** `5:28:12 PM` is ten
  glyphs where `17:31:12` is eight, and the column wraps.
- **A third-party viewer paints its own chrome.** Literals answering to no token
  are invisible while a panel is dark and wrong the moment it goes white.

---

## Gotchas that cost real time

| Gotcha | |
|---|---|
| **Tailwind silently drops `shadow-[…]` behind a variant** | `focus-visible:shadow-[var(--x)]` is read as a shadow **colour**, not a shadow. The `shadow-[shadow:var(--x)]` type hint fixes the ambiguity but is then not extracted at all in some builds: the class lands, the variable resolves, and **no rule is ever generated**. The focus rings are therefore plain unlayered CSS classes, not utilities |
| **Unlayered CSS beats `@layer utilities`** | Which is what stops `active:shadow-*` overwriting the focus ring mid-press. Anything that must survive a utility goes outside the layers |
| **A `border-b` participates in layout** | It pushes the sheet header from 108 to 109 and moves every row below it. Figma's stroke is align=INSIDE; the CSS equivalent is `box-shadow: inset 0 -1px 0` (`.sheet-edge-b`), which costs the layout nothing |
| **tailwind-merge resolves `px-*` over `pl-*`** | Later class wins, so `cn("pl-6", SOMETHING.inset)` silently deletes the indent and the comment describing it goes on claiming it does. Put the axis class first, or do not mix the two on one element |
| **A component that drops `className` drops a LAYOUT contract** | An early return of `<>{children}</>` reads as harmless skipping of a visual frame, but callers pass `className` to state a box's size, so the frame takes `min-w-0 flex-1` with it and a whole column collapses |
| **tailwind-merge and named sizes** | It classifies any unfamiliar `text-*` as a **colour**, so `cn("text-body","text-fg-2")` silently drops the size. `cn` registers the scale as a `font-size` group in `apps/web/src/lib/utils.ts`. **Any new named utility that shadows a Tailwind prefix must be registered there too** |
| **Tailwind misses new files** | A file created while the dev server is running is skipped by the scan and its arbitrary classes produce no CSS. `touch src/index.css` to force a rescan |
| **`:active` fires while `:hover` is true** | A press that only sets a shadow inherits the hover fill and gets *lighter*. Set the pressed fill explicitly |
| **Text nodes are not elements** | They cannot be transformed or matched by `:first-child`. The Button wraps its children for exactly this reason |
| **`max-height: 0` cannot shrink a box below its own padding** | A collapsed group label keeps its padding in the flow. Collapse the padding with the height |
| **A flex `gap` still reserves space around zero-width children** | And `ml-auto` absorbs the free space centring needs. Both knock collapsed glyphs off the icon column |
| **shadcn's sidebar hides a collapsed group label with `-mt-8`** | It stays in flow and is yanked upward. Stacking your own collapse on top double-counts |
