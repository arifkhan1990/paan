# PAAN · Design System

Implementation-ready design tokens, component inventory, interaction states, and
accessibility rules for all three PAAN surfaces. This document is the visual
source of truth for UI code; the token values here match
`docs/10-ai-development/coding-standards.md` §2.4–§2.8, which governs how they
are expressed in Tailwind CSS v4.

<!-- Traceability: PA-01-004, PA-01-007, PA-01-008, PA-01-009, PA-05-009, PA-06-001..007, PA-07-002, PA-15-004, PA-20-005, PA-22-003, NFR-04, NFR-05, NFR-13, NFR-14, NFR-15, DEC-10, DEC-11 -->

**Sources:** baseline `requierments.md` §10 (design direction), §12
(NFR-04/05/13/14/15); `docs/10-ai-development/coding-standards.md` §2.4–§2.8;
`docs/01-product/functional-requirements.md` for the cited PA-xx items.

---

## 1. Design direction (baseline §10)

Overall character: **institutional, professional, modern, internationally
recognizable** (baseline §10). One shared token layer, three surface tones:

| Surface | Tone (baseline §10.1) | Character | Density | Signature elements |
| --- | --- | --- | --- | --- |
| Public website | Editorial, institutional, welcoming | Storytelling, credibility, clear CTAs | Low — generous whitespace | Large type hierarchy, photography, gold accent on CTAs, navy header/footer |
| Member portal | Professional networking experience | Peer-to-peer, quick actions, personal | Medium — cards and lists | Avatar-forward rows, status pills, filter chips, notification bell |
| Admin console | Data-rich and operational | Scan-first, precise, repeatable | High — tables and filters | Side navigation, dense tables, status badges, maker-checker actions |

All three are responsive from **360 px** (NFR-04) and target **WCAG 2.2 AA**
(NFR-05). Public pages are server-rendered for crawlers (NFR-13, PA-01-009);
portal and admin pages are Inertia client navigation.

```mermaid
flowchart TB
    subgraph shared [Shared token layer - coding-standards 2.4]
        T1[Color: navy / academic blue / warm gold / white / soft neutral]
        T2[Type: Inter, text-xs to text-5xl]
        T3[Spacing: 0 4 8 16 24 32 40 48 64 px]
        T4[Radius and elevation: rounded-sm to rounded-full, shadow-sm to shadow-2xl]
    end
    subgraph surfaces [Three tones - baseline 10.1]
        P[Public website<br/>editorial and institutional]
        M[Member portal<br/>professional networking]
        A[Admin console<br/>data-rich operational]
    end
    shared --> P
    shared --> M
    shared --> A
    P --> C1[Components: buttons, forms, cards, modals, toasts, states]
    M --> C1
    A --> C1
    C1 --> X[WCAG 2.2 AA and 360 px minimum width]
```

---

## 2. Design tokens

### 2.1 Color

Token names are logical (`primary`, `accent`, `surface-muted`); components
reference tokens or Tailwind utilities, never raw hex values
(coding-standards §2.4, §2.8).

| Token | Value | Usage |
| --- | --- | --- |
| `--color-primary` | `#06192f` (deep navy) | Header, footer, primary buttons, headings on light surfaces |
| `--color-secondary` | `#082F6B` (academic blue) | Links, secondary buttons, focus rings on light surfaces, data accents |
| `--color-accent` | `#D4A853` (warm gold) | Primary CTA fill, highlights on navy surfaces, active indicators |
| `--color-background` | `#FFFFFF` | Page background |
| `--color-surface-muted` | `#F8F9FA` | Alternating sections, table stripes, input fills, sidebar |
| `--color-text` | Tailwind `neutral-900` step | Body text on light surfaces |
| `--color-text-muted` | Tailwind `neutral-600` step | Secondary text, captions, placeholders |
| `--color-border` | Tailwind `neutral-200` step | Dividers, input borders, card borders |
| `--color-success` / `--color-success-surface` | Tailwind `green-700` / `green-50` | Success badges, confirmed states (≥ 4.5:1 pair) |
| `--color-warning` / `--color-warning-surface` | Tailwind `amber-700` / `amber-50` | Pending, expiring, waitlist states (≥ 4.5:1 pair) |
| `--color-danger` / `--color-danger-surface` | Tailwind `red-700` / `red-50` | Errors, destructive actions, rejected states (≥ 4.5:1 pair) |
| `--color-info` / `--color-info-surface` | `--color-secondary` / Tailwind `blue-50` | Informational badges, under review |

Semantic pairs are checked for ≥ 4.5:1 text contrast against their own
surface; the exact Tailwind step is confirmed by the contrast check in §5
before adoption — the token, not the step name, is what components use.

**Verified contrast ratios** (WCAG relative luminance, computed from the token
values above):

| Pair | Ratio | Verdict |
| --- | --- | --- |
| Navy `#06192f` on white | 17.6:1 | AAA — headings and body |
| Academic blue `#082F6B` on white | 12.9:1 | AAA — links, headings |
| White on navy | 17.6:1 | AAA — header/footer/primary button label |
| Navy on warm gold `#D4A853` | 8.0:1 | AAA — gold CTA button label |
| Warm gold on navy | 8.0:1 | AAA — accent text on dark surfaces |
| Warm gold on white | 2.2:1 | **Fails** — never use gold as text or focus ring on light surfaces |

Rules that follow:

1. Gold on light backgrounds is limited to fills, borders, underlines, and
   decorative marks — never text, never the focus ring.
2. Focus ring on light surfaces uses academic blue; on navy surfaces it uses
   warm gold (both ≥ 3:1 non-text contrast, §5).
3. Status is never communicated by color alone — every badge pairs its color
   with a text label (WCAG 1.4.1).

### 2.2 Typography

- Family: **Inter** with system fallback
  (`Inter, ui-sans-serif, system-ui, "Segoe UI", sans-serif`). When the active
  locale is Bangla, the stack appends a Bengali-capable face so `bn` strings
  never fall back to tofu (NFR-15, DEC-10).
- All sizes come from the Tailwind scale; no component sets a raw font size
  (coding-standards §2.4).

| Class | Size / line-height | Weight | Use |
| --- | --- | --- | --- |
| `text-xs` | 12 / 16 px | 400–600 | Table meta, timestamps, helper text |
| `text-sm` | 14 / 20 px | 400–600 | Dense tables, badges, secondary UI |
| `text-base` | 16 / 24 px | 400–600 | Body text, form inputs (minimum on mobile) |
| `text-lg` | 18 / 28 px | 400–600 | Lead paragraphs, card titles |
| `text-xl` | 20 / 28 px | 600 | Section headings |
| `text-2xl` | 24 / 32 px | 600 | Page titles |
| `text-3xl` | 30 / 36 px | 600–700 | Public hero secondary |
| `text-4xl` | 36 / 40 px | 700 | Public hero (desktop) |
| `text-5xl` | 48 / 48 px | 700 | Public homepage display (desktop only; steps down at `md`) |

Rules: one `h1` per page; heading order never skips levels; editorial body
copy capped at ~70 characters per line; tabular numerals for financial and
metric figures.

### 2.3 Spacing

The PAAN scale maps exactly onto Tailwind steps (coding-standards §2.4):

| Token px | Tailwind step | Typical use |
| --- | --- | --- |
| 0 | `p-0` / `m-0` | Reset |
| 4 | `p-1` | Icon-to-label gap, badge padding |
| 8 | `p-2` | Compact control padding, list row gap |
| 16 | `p-4` | Card padding (mobile), form field gap |
| 24 | `p-6` | Card padding (desktop), modal padding |
| 32 | `p-8` | Section gap inside a screen |
| 40 | `p-10` | Public section rhythm |
| 48 | `p-12` | Public section padding (desktop) |
| 64 | `p-16` | Public hero padding (desktop) |

### 2.4 Radius and elevation

| Token | Value | Use |
| --- | --- | --- |
| `rounded-sm` | 0.125rem | Inputs and small controls |
| `rounded` | 0.25rem | Buttons, badges |
| `rounded-lg` | 0.5rem | Cards, modals, panels |
| `rounded-full` | 1rem | Avatars, pills, dots |
| `shadow-sm` | — | Cards at rest |
| `shadow` | — | Dropdowns, popovers |
| `shadow-lg` | — | Drawers, sheets |
| `shadow-2xl` | — | Modal dialogs |

Admin surfaces avoid decorative elevation; elevation signals overlay layers
only.

### 2.5 Layout and breakpoints

| Token | Min width | Layout behavior |
| --- | --- | --- |
| (base) | 360 px | Single column; tables scroll horizontally; nav collapsed to menu button |
| `sm` | 640 px | Two-column card grids |
| `md` | 768 px | Tablet: two/three-column grids, admin side nav can collapse to icons |
| `lg` | 1024 px | Desktop: portal two-pane layouts, admin side nav expanded |
| `xl` | 1280 px | Wide desktop: dense admin tables at full width |

- 360 px is the supported minimum (NFR-04); content must also reflow without
  two-dimensional scrolling at 320 CSS px (WCAG 1.4.10, §5).
- Gutters: 16 px mobile, 24 px ≥ `md`.
- Content widths: public `max-w-6xl`, portal `max-w-7xl`, admin full-bleed
  inside the side-nav shell.
- Admin side navigation: 240 px expanded, icon rail below `md`, overlay sheet
  below `md` (design decision — see §10 judgment calls).

### 2.6 Motion

- Transitions 150–200 ms, ease-out, limited to color/opacity/transform.
- `prefers-reduced-motion: reduce` disables non-essential animation
  (WCAG 2.3.3).
- No parallax or auto-carousels in the admin console; public carousels pause
  on hover/focus and expose previous/next controls.

---

## 3. Interaction states

Every interactive element implements the full state set:

| State | Rule |
| --- | --- |
| Default | Token colors from §2.1 |
| Hover | `hover:bg-primary/90` pattern from coding-standards §2.4 — never a new hue |
| Focus-visible | 2 px ring + 2 px offset; academic blue on light surfaces, warm gold on navy; never removed (WCAG 2.4.7, 2.4.11) |
| Active/pressed | `active:bg-primary/80`; no layout shift |
| Disabled | `disabled` attribute, opacity step-down, `aria-disabled` when visual only; still keyboard-focusable only if it explains why (WCAG 2.4.3) |
| Loading | Button keeps its width; label swaps to an inline spinner + verb ("Saving…"); container gets `aria-busy="true"` |
| Error | Field-level message with `aria-invalid="true"` + `aria-describedby`; danger tokens |
| Success | Confirmation toast (§4) plus inline success tokens where the result is persistent |

Additional global rules:

- Minimum target size 24×24 CSS px for all controls (WCAG 2.5.8); primary
  mobile CTAs use ≥ 44 px height as a design preference.
- All functionality reachable by keyboard; no drag-only paths (WCAG 2.1.1,
  2.5.7).
- Focus is never obscured by sticky headers or toast stacks (WCAG 2.4.11).

---

## 4. Component inventory

Each component ships with its states. Empty, loading, error, and
permission-denied renderings are first-class components (§4.10), required on
every admin page (PA-22-003) and on every member screen that loads remote data.

### 4.1 Buttons

Variants (from `ButtonProps` in coding-standards §2.4):
`default` | `primary` | `destructive` | `outline` | `link`.

| Variant | Surface | Use |
| --- | --- | --- |
| `primary` | Navy fill, white label | One primary action per view |
| `default` | Gold fill, navy label | Public-site CTA (warm gold accent) |
| `outline` | Border, transparent fill | Secondary actions |
| `destructive` | Danger tokens | Delete, reject, suspend, refund — always behind confirmation (§4.6) |
| `link` | Underline text | Inline actions |

Sizes `sm | md | lg`; icon-only buttons require `aria-label`; loading and
disabled states per §3.

### 4.2 Forms

- Label above the control, help text below, error message below that; `for`/
  `id` binding on every field; required marked with text or `aria-required`,
  not color alone (WCAG 3.3.2).
- Client validation with react-hook-form + zod; server `VALIDATION_FAILED`
  `details.errors` merged back onto the same fields (coding-standards §2.2).
- On submit failure, an error summary links to the first invalid field
  (WCAG 3.3.1); focus moves to the summary.
- File uploads show accepted types, size limit, per-file progress, and a
  private-storage notice where applicable (evidence, resumes, certificates).
- Autosave is not used for irreversible financial or governance actions —
  explicit submit + confirmation.

### 4.3 Tables

- Header sticky at top of scroll container; `aria-sort` on sortable columns;
  stable, documented sort options and deterministic pagination (PA-07-007).
- Row actions: visible on focus/hover and always visible at touch widths.
- States: skeleton rows (loading), empty state (§4.10), error state with
  request id and Retry.
- Below `md`, tables either scroll horizontally with the identity column
  sticky or render as stacked record cards — chosen per table in the screen
  spec, never both.
- Financial and count columns use tabular numerals, right-aligned.

### 4.4 Cards

Content card (public), profile card (directory/feed), stat tile (dashboard).
Card = `rounded-lg` + `shadow-sm` + `p-6`. Whole-card links are avoided when
the card contains multiple actions; the title carries the link.

### 4.5 Modals and drawers

- `role="dialog"`, `aria-modal="true"`, labelled by the title; focus trapped
  inside; Esc closes; focus restored to the trigger (WCAG 2.1.2, 4.1.2).
- Destructive confirmations name the object, state the consequence, and
  default focus to Cancel.
- Full-screen sheets on mobile; right-side drawers for admin detail panes.

### 4.6 Toasts

- Success/info: `aria-live="polite"`; errors: `role="alert"` (assertive).
- Auto-dismiss 5–8 s for success; errors persist until dismissed.
- A toast never carries the only copy of a critical result — the screen
  reflects the state too.

### 4.7 Navigation

| Surface | Pattern |
| --- | --- |
| Public | Navy header with logo, primary nav (baseline §10.2 items), gold CTA; navy footer with legal links; skip link to `#main` |
| Portal | Top bar (search, notification bell per coding-standards §2.5, avatar menu) + section nav for the 14 portal sections (baseline §10.3) |
| Admin | Left side nav grouped by domain (overview, users, academic, verification, membership, content, events, chapters, career, mentorship, finance, governance, reports, settings), permission-filtered; breadcrumbs on every page below the index |

Active nav state uses weight + color, not color alone. Every page has a
unique `document.title`.

### 4.8 Badges, chips, filters

- Status pill = semantic color + text label; maps the domain status enums
  (verification, membership, event, application, finance, election).
- Filter bar: applied filters render as removable chips with a "Clear all";
  filter state lives in the query string so results are linkable and
  back-button safe; facets come from the API (`/directory/facets`), never
  client-derived.

### 4.9 Pagination

Page/per-page controls with `aria-label`, showing "1–25 of 312"; cursor
pagination for feed-like lists (PA-07-007). Never infinite-scroll a table.

### 4.10 State components (empty, loading, error, permission-denied)

Required on every admin page (PA-22-003, baseline §10.4) and on every portal
screen that renders remote data:

| State | Anatomy | Rule |
| --- | --- | --- |
| Empty | Icon, title, one-line explanation, primary action | Explains *why* it is empty and the next step ("No verification cases yet") |
| Loading | Skeleton matching the final layout, or spinner + label | No layout shift on arrival; `aria-busy` |
| Error | Title, explanation, Retry button, collapsed request id | Never show stack traces; message from the error envelope (§5.5 of `docs/README.md`) |
| Permission denied | Title, required permission/role, contact path | Rendered from `FORBIDDEN` / `MEMBERSHIP_VERIFICATION_REQUIRED`; does not leak the data |
| Confirmation | Object name, consequence, Cancel (default focus), Confirm | Mandatory before destructive or financially consequential actions |

---

## 5. Accessibility rules (WCAG 2.2 AA — NFR-05)

| Success criterion | Implementation rule | Verified by |
| --- | --- | --- |
| 1.4.3 Contrast (minimum) | Text ≥ 4.5:1 (≥ 3:1 for large text) using §2.1 pairs | Automated contrast check + axe |
| 1.4.11 Non-text contrast | Controls, focus ring, input borders ≥ 3:1 | Contrast check |
| 1.4.1 Use of color | Every status pairs color with text/icon | Component review |
| 1.4.4 Resize text | Usable at 200% zoom | Manual + viewport test |
| 1.4.10 Reflow | No horizontal page scroll at 320 CSS px | Viewport test at 360/320 px (NFR-04) |
| 1.4.12 Text spacing | Survives user text-spacing overrides | axe rule |
| 2.1.1 / 2.1.2 Keyboard, focus trap | All actions keyboard-reachable; modals trap and restore focus | Keyboard walkthrough |
| 2.4.3 Focus order | Logical order; skip link to main content | Keyboard walkthrough |
| 2.4.7 / 2.4.11 Focus visible, not obscured | 2 px ring; sticky chrome never covers focus | Keyboard walkthrough |
| 2.5.7 Dragging | No drag-only interaction | Component review |
| 2.5.8 Target size | ≥ 24×24 px targets | axe + manual |
| 3.3.1 / 3.3.2 Errors, labels | Error summary + field messages; persistent labels | Form review |
| 3.3.3 / 3.3.4 Error suggestion | Correctable errors suggest the fix; destructive actions reversible or confirmed | Form review |
| 3.3.7 Accessible authentication | Sign-in and reset rely on email links, not memory tests | Flow test |
| 4.1.2 Name, role, value | Custom components expose correct roles (combobox, dialog, menu) | axe + screen reader |
| 4.1.3 Status messages | Toasts/async results announced via live regions | Screen reader test |
| NFR-13 interplay | Primary public content present in server-rendered HTML | `PA-01-009` raw-HTML test |

- Automated gate: axe scan with no serious/critical violations on public
  pages (PA-01-007) and the top ten portal screens (test `MC-01` in
  `docs/08-testing/test-cases.md`).
- Manual gate: keyboard-only walkthrough and spot screen-reader pass for
  login, verification submission, donation checkout, and one admin queue.

---

## 6. Responsive rules

- Supported range: 360 px → wide desktop (NFR-04); checkpoints 360 / 768 /
  1280 px for every public page and the top ten portal screens (MC-01).
- Navigation: public/portal header collapses to a menu button below `md`;
  admin side nav becomes an overlay sheet below `md`.
- Grids: 1 column at base, 2 at `sm`/`md`, 3–4 at `lg` for card collections.
- Filter sets: inline filter bar ≥ `md`, bottom-sheet trigger below `md` with
  an applied-filters count.
- Tables: horizontal scroll with sticky identity column (portal) or stacked
  records (admin index pages) — specified per screen in
  `screen-specifications.md`.
- Type steps down one size at base for hero/display styles only; body text
  stays ≥ 16 px.

---

## 7. Localization readiness (NFR-15, DEC-10)

- English is the shipped locale; every user-facing string is an i18n key —
  no literals in components (coding-standards §2.8 spirit; enforced by
  linting).
- The font stack includes a Bengali-capable face so a `bn` locale renders
  without fallback defects.
- Dates, numbers, and BDT amounts format through locale-aware formatters;
  stored values remain UTC and `numeric.Decimal` (docs/README.md).
- Layouts size by content, not fixed pixel widths, so longer translations do
  not clip.
- Language switching is a settings-level control; the choice persists per
  user.

---

## 8. Privacy-aware display rules (NFR-14, DEC-11)

| Rule | Requirement |
| --- | --- |
| Public projections render only fields the member set to `public` | PA-01-004, PA-07-002 |
| Contact fields (`email`, `phone`, `exact_address`) can never be `public` | PA-06-002, `ProfileFieldName` contract |
| Public directory entries appear only with explicit `public_directory_opt_in` | PA-07-002, DEC-11 |
| A field the viewer may not see is *omitted*, never shown as "—" or "hidden" | PA-07-001 |
| Donations display "Anonymous" wherever donor-selected anonymity applies; finance views retain the true donor | PA-15-004, DEC-06 |
| Deceased/restricted members are absent from directory and messaging | PA-05-009 |
| Verification evidence never appears on profile or directory surfaces | PA-06-006 |
| Suspended members lose member-only surface access at request time | PA-05-006 |

---

## 9. SEO interplay (NFR-13)

- Public pages ship complete semantic HTML: one `h1`, landmark regions,
  descriptive links, alt text on content images (PA-20-005).
- `title`, `description`, canonical, Open Graph and Twitter cards render on
  the server (PA-01-002, PA-01-008).
- Primary content must not be client-rendered only (PA-01-009); design
  patterns that hide text behind tabs/accordions on public pages keep the
  text in the HTML.
- `/sitemap.xml` lists published public URLs only (PA-01-010).

---

## 10. Judgment calls (baseline silent)

| # | Decision | Basis |
| --- | --- | --- |
| 1 | Neutral gray steps (text/border/muted) come from the Tailwind default palette, exposed as tokens | Baseline fixes only the four brand colors (§10.1); coding-standards §2.4 forbids hard-coded values |
| 2 | Semantic status colors use Tailwind default steps chosen to reach ≥ 4.5:1 on their surface tokens | No status palette in baseline; WCAG AA (NFR-05) forces a real value |
| 3 | Admin side nav = 240 px / icon rail / overlay sheet below `md` | Baseline §10.4 says "data-rich and operational" but specifies no shell |
| 4 | Gold CTA = `default` button variant, navy primary = `primary` variant | coding-standards §2.4 defines both variants; §10.1 assigns gold as accent |
| 5 | 44 px minimum touch height for primary mobile CTAs | Above the WCAG 2.2 AA floor of 24 px; a design preference, not a requirement |

---

## 11. Traceability

| Item | Requirement |
| --- | --- |
| Three tones, color direction, spacing/type scale, interaction states | Baseline §10.1 |
| 360 px minimum width, responsive checkpoints | NFR-04 |
| WCAG 2.2 AA target and checklist | NFR-05 |
| Server-rendered public content, metadata | NFR-13, PA-01-002, PA-01-008, PA-01-009, PA-01-010 |
| Field-level visibility in the UI | NFR-14, PA-06-001..006, PA-07-001/002, DEC-11 |
| English first, Bangla-ready | NFR-15, DEC-10 |
| Empty/loading/error/confirmation/permission-denied states | PA-22-003, baseline §10.4 |
| Accessibility of public pages | PA-01-007 |
| Album image alt text validation | PA-01-006, PA-20-005 |
| Anonymous donation display | PA-15-004, DEC-06 |
| Restricted-member visibility | PA-05-009 |
| Token/component implementation rules | coding-standards §2.4, §2.5, §2.6, §2.8 |
