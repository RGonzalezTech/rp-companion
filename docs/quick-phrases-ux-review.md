# Quick Phrases UX Review

> **Reviewed:** `frontend/src/features/translate/QuickPhrases.tsx` (237 lines)  
> **CSS:** `frontend/src/styles/theme.css` (§ Quick Phrases, § Context Menu, § Phrase Button)  
> **DTO:** `frontend/bindings/…/models.ts` lines 27–33 (`QuickPhraseDTO`)  
> **Integration:** `frontend/src/App.tsx` lines 204–207  
> **Date:** 2026-12-06

---

## 1. Current State Summary

The Quick Phrases component presents an 8‑slot, 4‑column grid styled as a WoW action bar. Each saved phrase is a button labeled by its user‑defined `label` text with a small slot‑number badge. Clicking a button fires `onSelect(phraseText)`, which the parent (App.tsx) routes into the Translate panel.

**User flow today:**

1. **Add:** Click the dashed `+ Slot` button below the grid → an inline form opens with Label, Phrase, and Sort Order fields → Save commits to the backend; Cancel dismisses.
2. **Use:** Left‑click any filled phrase button → the phrase text fills the translation input and auto‑triggers translation.
3. **Edit/Delete:** Right‑click a phrase button → a dark‑themed context menu appears with `Edit` and `Delete` items. Edit re‑opens the same inline form pre‑filled; Delete removes the phrase immediately (no confirmation). This is the **only** management path.
4. **Slots:** Unfilled slots are ghost placeholders (25 % opacity, pointer‑events disabled). At 8 phrases the `+ Slot` button reads `Full` and is disabled. The `sortOrder` field in the DTO and edit form exists but is dead — display order is strictly array index.

---

## 2. Pain Points

### Critical

| # | What's wrong | Why it hurts | Current workaround |
|---|-------------|-------------|-------------------|
| **C1** | **`sortOrder` is dead code.** The DTO carries it, the edit form collects it, `handleAdd` sets it to `phrases.length`, and `handleSave` persists it — but the render loop uses `phrases[i]` by array index (line 147). Users who change Sort Order in the edit form see zero effect. | Creates false confidence. Users *think* they've reordered their bar but it silently ignores them. Data they typed is persisted yet unused, which is worse than not offering the field at all. | None. Users either don't notice or assume the feature is broken. |
| **C2** | **Edit/Delete hidden behind right‑click.** There is no visible affordance (icon, badge, hover hint) on phrase buttons indicating they can be managed. The only hint is the subtitle "Click to cast · Right‑click to edit" (line 141). | Discoverability crisis. Users who skim past the subtitle — or who never right‑click buttons as a habit — cannot manage phrases after creating them. Right‑click on buttons is a non‑standard pattern for CRUD operations in desktop apps. | Users who discover it learn it once; those who don't are locked out of editing or deleting. |

### Major

| # | What's wrong | Why it hurts | Current workaround |
|---|-------------|-------------|-------------------|
| **M1** | **Empty slots are inert** (`pointerEvents: "none"`, line 170). You cannot click an empty slot to add a phrase at that position. | The grid looks like an interactive action bar but behaves like a passive display. Users expect to click an empty slot to populate it — this is the dominant mental model for action‑bar UIs (WoW itself, other MMO addons). The generic `+ Slot` button at the bottom is less direct and always appends. | Use `+ Slot` at the bottom, which appends to the end regardless of which slot you wanted. |
| **M2** | **Inline edit form breaks the grid layout.** The form (lines 174–201) is a full‑width flex column rendered *inside* `.quick-phrases-grid` with no grid‑column placement. It spans the full container width, breaking the 4‑column rhythm. | Visual jarring. The grid of uniform buttons is disrupted by a tall form that doesn't look like it belongs. Users lose spatial context — which phrase is being edited? | None — the form appears where it appears. |
| **M3** | **No reordering mechanism.** Even if `sortOrder` worked, the only way to reorder is manually typing numbers into the Sort Order field. There is no drag‑and‑drop, no move‑left/move‑right buttons, no keyboard shortcuts. | Mental arithmetic. Reordering 8 items by typing numbers is tedious ("I want this in slot 3… what number do I type? And what does that do to the item currently in slot 3?"). Users will simply delete and re‑create in the desired order, which is destructive and wasteful. | Delete all, re‑add in desired order. |
| **M4** | **No delete confirmation.** `handleDelete` fires immediately on click (line 83). | Accidental data loss. One mis‑click — or a right‑click on the wrong button — destroys a phrase permanently. There is no undo. | Be very careful, or re‑create the phrase from memory. |

### Minor

| # | What's wrong | Why it hurts | Current workaround |
|---|-------------|-------------|-------------------|
| **m1** | **`+ Slot` always appends, never inserts.** `handleAdd` sets `sortOrder = phrases.length` (line 89). | Users who want a phrase in slot 1 when slots 1–4 are already taken must add it to the end, then somehow reorder it (which doesn't work — see C1). | None. |
| **m2** | **Edit form shows no visual link to the edited slot.** When you click Edit on phrase #3, the edit form appears at the end of the grid. There is no highlight, border, or arrow connecting the form to slot 3. | Lost context. Users must remember which slot they clicked 2 seconds ago. In a sea of similar‑looking buttons this is easy to forget. | Remember. |
| **m3** | **Sort Order field is a bare number input with no validation.** Typing `999` or `-5` is accepted without feedback. The field is meaningless because display ignores it (see C1), but even if fixed, there's no clamping or guidance. | When fixed, out‑of‑range values will produce confusing results (phrases sorted to invisible positions). | n/a (field is currently dead). |
| **m4** | **No keyboard shortcuts.** No way to trigger a phrase via keyboard (e.g., 1‑8), no Escape to close the context menu or cancel edit, no Enter to save. | Stops power users. WoW players are keyboard‑heavy. Requiring mouse clicks for every phrase use slows workflow significantly. | Use mouse only. |
| **m5** | **Context menu uses `position: fixed` with `e.clientX/clientY`.** If the window is scrolled or resized, the menu stays pinned to absolute viewport coordinates from click time. | The menu can appear off‑screen or disconnect from its trigger button on scroll. | Don't scroll while the menu is open (the click‑outside handler closes it, mitigating part of this). |
| **m6** | **No phrase text preview.** The button shows only `label`, not `phrase`. Two phrases with the same label (e.g., "Greeting" with different text) are indistinguishable. | Confusion. Users can't tell which "Greeting" button is which without clicking or editing. | Use unique labels, or hover and hope for a tooltip (no tooltip exists). |

---

## 3. Recommendations

### R1 — Make `sortOrder` drive display order (C1)

**Priority:** P0 (blocks all reordering work).  
**Effort:** ~10 lines changed.

**What:** Sort the phrases array by `sortOrder` before rendering. In `loadPhrases`, sort the server result; after `handleSave`, sort the local state.

**Implementation:**

```tsx
// In loadPhrases (line 39):
const result = await AppService.GetQuickPhrases(selectedCharacterId);
const sorted = (result ?? []).slice().sort((a, b) => a.sortOrder - b.sortOrder);
setPhrases(sorted);
```

```tsx
// After handleSave creates/updates (lines 104, 116):
setPhrases((prev) => {
  const updated = /* ... new array ... */;
  return updated.slice().sort((a, b) => a.sortOrder - b.sortOrder);
});
```

Also sort in `handleDelete`'s setter for consistency.

**Expected benefit:** Users who set Sort Order in the edit form see immediate, correct reordering. Unblocks R3 (DnD) and R4 (insert‑at‑slot).

---

### R2 — Add visible edit/delete affordance (C2)

**Priority:** P1.  
**Effort:** Medium — ~30 lines TSX + ~15 lines CSS.

**What:** Add a small icon button (gear `⚙` or pencil `✎`) on each phrase button, visible on hover. Clicking it opens the inline edit form (or a contextual dropdown). Right‑click keeps working for power users but is no longer the only path.

**Implementation options (pick one):**

- **Option A (simplest):** Add a `✎` icon in the top‑right of `.phrase-btn`, shown only on `.phrase-btn:hover`. Clicking it calls `handleEdit(phrase)`.
- **Option B (richer):** A small `⋯` (kebab) button that opens a mini dropdown with Edit/Delete. Avoids the full right‑click weirdness while staying compact.

```tsx
// Inside the phrase button (line 152–161):
<button className="phrase-btn" ...>
  <span className="phrase-label">{phrase.label}</span>
  <span className="phrase-slot-num">{slotNum}</span>
  <button
    className="phrase-edit-trigger"
    onClick={(e) => { e.stopPropagation(); handleEdit(phrase); }}
    title="Edit phrase"
  >✎</button>
</button>
```

```css
.phrase-edit-trigger {
  display: none;
  /* … position absolute top-right, tiny size, muted color, gold on hover */
}
.phrase-btn:hover .phrase-edit-trigger { display: block; }
```

**Expected benefit:** 100 % of users can discover phrase management. The right‑click path remains for speed but is no longer a gatekeeper.

---

### R3 — Clickable empty slots (M1)

**Priority:** P1.  
**Effort:** Small — ~15 lines changed.

**What:** Remove `pointerEvents: "none"` from empty slots. Make them clickable — clicking an empty slot opens the inline add form with `sortOrder` pre‑set to that slot's index.

**Implementation:**

```tsx
// Replace the empty div (line 166–172) with a button:
<button
  key={`empty-${i}`}
  type="button"
  className="phrase-btn phrase-btn--empty"
  onClick={() => setEdit({id: null, label: "", phrase: "", sortOrder: i})}
  title={`Add phrase to slot ${slotNum}`}
/>
```

Add hover styles for `.phrase-btn--empty` — dashed border that turns gold on hover, matching the `+ Slot` button aesthetic but contextualized to the grid.

**Expected benefit:** Matches the WoW action‑bar mental model. Users click the slot they want, add a phrase there. Reduces reliance on the bottom `+ Slot` button. The `+ Slot` button can remain as a secondary path.

---

### R4 — Drag‑and‑drop reordering (M3)

**Priority:** P2 (after R1 is fixed; R1 alone enables manual sortOrder editing, which is a partial solution).  
**Effort:** Large — may need a library or ~80 lines of custom DnD.

**What:** Let users drag phrase buttons within the grid to reorder. On drop, recompute `sortOrder` values and persist via `UpdateQuickPhrase`.

**Implementation options:**

- **Option A (lightweight):** HTML5 native drag‑and‑drop. Set `draggable` on `.phrase-btn`, handle `onDragStart`/`onDragOver`/`onDrop` on the grid. Swap `sortOrder` values on drop, call `UpdateQuickPhrase` for both affected phrases.
- **Option B (polished):** Use `@dnd-kit/core` (or similar). Adds ~15 kB but gives smooth animations and accessibility. Overkill for 8 items but delivers a premium feel.

**Fallback if DnD is too heavy:** Add `◀` `▶` arrow buttons to the context menu that decrement/increment `sortOrder` (with wrap‑around). This is cheap and works, though less satisfying.

**Expected benefit:** Reordering becomes fast, visual, and intuitive. Users drag to where they want the button, just like arranging action bar slots in WoW.

---

### R5 — Improve inline edit form layout (M2)

**Priority:** P2.  
**Effort:** Medium — ~30 lines TSX + ~25 lines CSS.

**What:** Two distinct improvements:

**5a — Grid integration:** Place the edit form in a specific grid cell span. Use `grid-column: 1 / -1` (span all 4 columns) with proper padding to keep the edit form aligned with the grid rather than breaking flow.

```css
.phrase-edit-form {
  grid-column: 1 / -1;
  display: grid;
  grid-template-columns: 1fr 2fr 80px auto auto;
  gap: 6px;
  align-items: center;
}
```

**5b — Highlight the edited slot:** When editing an existing phrase, add a `.phrase-btn--editing` class to that slot's button so users see which one they're working on.

```tsx
className={`phrase-btn${edit && edit.id === phrase.id ? ' phrase-btn--editing' : ''}`}
```

```css
.phrase-btn--editing {
  border-color: var(--wow-gold);
  box-shadow: 0 0 8px rgba(255, 209, 0, 0.4);
}
```

**5c — Remove Sort Order from the inline form** once R4 (DnD) lands. With drag‑and‑drop, typing sort order numbers becomes noise. If DnD is deferred, keep the field but add min/max clamping (0 to `MAX_SLOTS - 1`).

**Expected benefit:** The edit form feels part of the grid, not a foreign object. Users see exactly which phrase they're editing.

---

### R6 — Delete confirmation (M4)

**Priority:** P2.  
**Effort:** Trivial — ~5 lines.

**What:** Add a simple confirm step. Options:

- **Inline confirm:** Replace the Delete button text with "Confirm?" on first click; require a second click.
- **Modal/dialog:** Show a tiny modal: "Delete 'Greeting'? This cannot be undone." with Cancel/Delete buttons.

**Implementation (cheapest):**

```tsx
const [confirmDelete, setConfirmDelete] = useState<number | null>(null);

// In handleDelete:
if (confirmDelete !== phrase.id) {
  setConfirmDelete(phrase.id);  // first click — flag for confirmation
  return;
}
// second click — actually delete
setConfirmDelete(null);
await AppService.DeleteQuickPhrase(phrase.id);
```

**Expected benefit:** Eliminates accidental deletions. Cost: one extra click for intentional deletes, which is the right tradeoff for a destructive action.

---

### R7 — Phrase tooltip on hover (m6)

**Priority:** P3.  
**Effort:** Trivial — 1 attribute.

**What:** Add `title={phrase.phrase}` to each phrase button so hovering shows the full phrase text.

```tsx
<button className="phrase-btn" title={phrase.phrase} ...>
```

**Expected benefit:** Users can distinguish same‑label phrases and preview text without clicking.

---

### R8 — Keyboard shortcuts (m4)

**Priority:** P3.  
**Effort:** Medium — ~20 lines + event listener.

**What:** Number keys 1–8 trigger the corresponding phrase slot. Escape closes the context menu or edit form. Enter saves the edit form.

```tsx
useEffect(() => {
  const handler = (e: KeyboardEvent) => {
    if (edit) {
      if (e.key === 'Escape') setEdit(null);
      if (e.key === 'Enter') handleSave();
      return;
    }
    if (contextMenu && e.key === 'Escape') { setContextMenu(null); return; }
    const num = parseInt(e.key, 10);
    if (num >= 1 && num <= MAX_SLOTS && phrases[num - 1]) {
      onSelect(phrases[num - 1].phrase);
    }
  };
  window.addEventListener('keydown', handler);
  return () => window.removeEventListener('keydown', handler);
}, [edit, contextMenu, phrases, onSelect, handleSave]);
```

**Expected benefit:** Power users trigger phrases without leaving the keyboard. Matches WoW's action‑bar keybind model.

---

### Summary of Recommendations (Priority Order)

| # | Recommendation | Targets | Effort | Risk |
|---|---------------|---------|--------|------|
| R1 | Sort by `sortOrder` | C1 | Tiny | None |
| R2 | Visible edit affordance (hover icon) | C2 | Medium | CSS tuning |
| R3 | Clickable empty slots | M1 | Small | None |
| R4 | Drag‑and‑drop reordering | M3 | Large | Requires R1 first |
| R5 | Edit form grid integration + slot highlight | M2 | Medium | None |
| R6 | Delete confirmation | M4 | Trivial | None |
| R7 | Phrase tooltip on hover | m6 | Trivial | None |
| R8 | Keyboard shortcuts (1‑8, Escape, Enter) | m4 | Medium | Focus/scope issues |

**Quick wins (under 1 hour):** R1, R3, R6, R7 — these four alone fix a critical bug and three major annoyances with minimal code.

---

## 4. Design Constraints

These must be preserved in any redesign:

- **WoW action‑bar aesthetic.** The 4‑column grid, slot number badges (monospace, right‑aligned), and the forged‑metal button look (dark gradient, gold hover glow, subtle lift on hover) are intentional and must survive any layout changes.
- **8‑slot max** (or at minimum a configurable cap). The `MAX_SLOTS = 8` constant drives the grid and the "Full" state. If making this configurable, keep the action‑bar metaphor (12‑slot bars are canon in WoW, but 8 is fine for a sidebar widget).
- **Dark theme (`#0b0d12`–`#1b1e28` range).** All new UI elements must match the existing palette. Gold accents (`var(--wow-gold)` / `#ffd100`) for interactive highlights, dimmed grays for inert states.
- **Phrase button look.** The gradient, border, box‑shadow inset, and hover transform (`translateY(-1px)`) are tuned for the WoW UI feel. New elements (edit trigger icon, empty‑slot buttons) should use the same visual language — dashed borders for "empty/available," solid borders for "filled."
- **Desktop‑first (no mobile).** This is a Wails desktop app. No responsive breakpoints below 1024px needed. The existing 3‑column media query at narrow widths is fine.
- **No Wails v2 code.** All React components use Wails v3 runtime APIs via `AppService`. Generated bindings under `frontend/bindings/` are never hand‑edited.
- **Character‑scoped phrases.** `selectedCharacterId` is required; the component returns `null` when none is selected. Any new interactions must respect this gating.
