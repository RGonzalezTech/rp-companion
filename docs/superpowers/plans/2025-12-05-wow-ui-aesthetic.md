# WoW-Native UI Aesthetic Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the current dark-neon theme with the WoW forged-UI aesthetic from the design spec, matching the authentic Blizzard frame grammar (forged metal window, crimson-gold buttons, unit-frame portrait, action-bar macro slots, tooltip output, chat-log history).

**Architecture:** CSS-only rewrite — all component behavior, state management, data flow, and backend logic remain unchanged. The new `theme.css` replaces the old one with WoW design tokens (CSS variables), font imports, and component CSS classes. Each React component updates its JSX class names and optional structural markup (adding a portrait medallion div, a titlebar, a status bar) while preserving the exact same prop interfaces and hooks.

**Tech Stack:** React 18 + TypeScript + Vite (frontend), Wails v3 (desktop runtime), Vitest (component tests)

**Spec:** `rp_translator_wow_native_ui_ux_prototype_design_spec.html` (at repo root)

## Global Constraints

- Window size: 520×520 default, 440×380 minimum (unchanged from spec)
- Colors: `#FFD100` (gold), `#FF8040` (emote orange), `#A61C1C` (crimson), `#101218` (slate), `#262932` (iron)
- Fonts: Cinzel (display/headers), Crimson Pro (lore/output text), Inter (body/UI), JetBrains Mono (code/tokens)
- Buttons: crimson gradient `.btn-gold` class for primary actions
- Input: dark inset `.input-shell` with emote orange `.emote-active` state
- Output: tooltip-style `.output-card` with `.has-result`, `.is-emote`, `.is-error` states
- Quick phrases: action-bar macro slots in 4-column grid, max 8 per character
- Scrollbar: WoW-style brown/gold (7px wide, dark track, gold thumb)
- All existing component tests must remain passing without modification (they test behavior, not CSS)
- No backend, bridge, or DTO changes — this is frontend-only

## Review Focus

- Scrollbar CSS uses `::-webkit-scrollbar` selectors which Vitest/jsdom ignores — visual verification only
- Font imports from Google Fonts (@import in CSS) must not block rendering; use `font-display: swap`
- The `--wails-draggable: no-drag` rules must be preserved on all interactive elements (buttons, inputs, selects, textareas)
- `.emote-active` class toggling on the input shell must work for all three emote prefixes (`/em`, `/e`, `/me`)
- The output card must show the correct visual state for success (gold border), emote (orange border/background), and error (red border/background)
- The character portrait medallion color must map class name to WoW class color (paladin=#F48CBA, druid=#FF7C0A, etc.) — the design spec provides the full CLASS_COLORS map

---

### Task 1: WoW Theme CSS Foundation

**Files:**
- Create: `frontend/public/fonts/` (directory for font files, or switch to CSS @import)
- Rewrite: `frontend/src/styles/theme.css` → complete replacement
- Remove: `frontend/src/styles/demo.css` (merged into new theme.css)

**Interfaces:**
- Consumes: nothing (foundation task)
- Produces: CSS variables (--wow-gold, --wow-gold-dim, --wow-emote, --wow-say, --wow-crimson-top, --wow-crimson-bot, --wow-slate, --wow-iron, --wow-iron-border, --wow-bronze-border, --wow-tooltip-bg), CSS classes (`.app-window`, `.wow-titlebar`, `.wow-body-surface`, `.wow-portrait-ring`, `.btn-gold`, `.input-shell`, `.output-card`, `.phrase-btn`, `.history-row`, `.section-label`, `.section-sub`, `.wow-scrollbar`, `.status-bar`, `.summon-pulse`, state variants, modal classes)

- [ ] **Step 1: Write the complete `theme.css`**

Replace `frontend/src/styles/theme.css` with the full WoW forged-UI theme. Source all CSS variable values, gradients, shadows, and class definitions from `rp_translator_wow_native_ui_ux_prototype_design_spec.html` lines 13-307.

Include:
- CSS variables block (all `--wow-*` tokens)
- Font imports: Cinzel, Crimson Pro, Inter, JetBrains Mono via `@import url(...)` with `font-display: swap`
- `body` reset with dark background, no margin, flex column
- `.app-window` forged frame (gradient bg, gold border, multi-layer box-shadow, corner rivets via pseudo-elements)
- `.wow-titlebar` gradient bar with gold text
- `.wow-body-surface` scrollable body
- `.wow-portrait-ring` circular medallion with class-color support
- `.btn-gold` crimson-gold button with hover/active/disabled states
- `.input-shell` dark inset text area with focus/emote-active states
- `.output-card` tooltip-style panel with has-result/is-emote/is-error states
- `.phrase-btn` action-bar macro slots with hover/active states
- `.history-row` chat-log entries
- `.section-label` / `.section-sub` label helpers
- `.status-bar` bottom status bar
- `.wow-scrollbar` custom scrollbar
- `.summon-pulse` animation keyframes
- `.loading-shimmer` animation
- Modal classes (`.modal-overlay`, `.modal`, `.modal-header`, `.modal-body`, `.modal-footer`)
- Toast (`.app-toast`)
- Context menu (`.context-menu`)
- Hotkey overlay
- `--wails-draggable: no-drag` on all interactive elements
- Responsive breakpoints at 520px and 440px

Also merge any still-needed utility classes from `demo.css` (`.save-bar`, `.input-row`, `.feedback-ok`, `.feedback-fail`, `.hotkey-overlay`, `.hotkey-dialog`, `.form-section`, `.form-section-title`, `.form-group`) into theme.css, then delete `demo.css`.

- [ ] **Step 2: Verify CSS parses without errors**

Run: `npx tsc --noEmit` from `frontend/` — should pass since CSS is not type-checked. CSS syntax errors will surface at Vite build or visually.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/styles/theme.css frontend/src/styles/demo.css
git commit -m "feat: WoW forged-UI theme CSS foundation"
```

---

### Task 2: App Shell Restructure (App.tsx + main.tsx)

**Files:**
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/main.tsx` (update CSS import, remove demo.css import)

**Interfaces:**
- Consumes: `.app-window`, `.wow-titlebar`, `.wow-body-surface`, `.status-bar`, `.gear-btn` classes from Task 1
- Produces: App level markup with forged window frame, titlebar with gear and pin buttons, body surface, status bar

- [ ] **Step 1: Update `main.tsx`**

Change the CSS import from `'./styles/theme.css'` to just that (remove any demo.css import if present — currently only imports theme.css).

- [ ] **Step 2: Restructure `App.tsx`**

Replace the current flat `main.container` layout with the WoW window frame structure:

```
<div className="app-window">
  <div className="wow-titlebar"> (RP Translator title + settings gear button + pin toggle)
  <div className="character-bar"> (CharacterSelect moved here)
  <div className="wow-body-surface">
    <TranslatePanel />
    <QuickPhrases />
    <HistoryList />
  </div>
  <div className="status-bar"> (hotkey status + provider info)
</div>
```

Settings and editor views still replace the main content area but keep the window frame (titlebar + body + status bar). When settingsOpen, show SettingsPage inside the window frame. When editorOpen, show CharacterEditor inside the window frame.

- [ ] **Step 3: Run vitest to confirm existing tests still pass**

Run: `npm test` from `frontend/`
Expected: 8 test files pass, 79+ tests pass (tests check behavior, not CSS)
If any test fails, it's because markup structure changed — update the test queries to match new structure while preserving behavioral assertions.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/App.tsx frontend/src/main.tsx
git commit -m "feat: WoW forged-UI app shell with titlebar and status bar"
```

---

### Task 3: Unit-Frame Character Select

**Files:**
- Modify: `frontend/src/features/characters/CharacterSelect.tsx`

**Interfaces:**
- Consumes: `.wow-portrait-ring`, `.character-bar` classes; `CharacterDTO` type (unchanged)
- Produces: same props interface (selectedCharacterId, onChange, onManageCharacters, refreshKey)

- [ ] **Step 1: Rewrite CharacterSelect JSX**

Replace the current `<select>` dropdown with the WoW unit-frame style:
- Circular portrait medallion with class-colored monogram (extract initials from name)
- Class color dot indicator
- Custom dropdown button showing character info (name, race/class, voice example count)
- Dropdown menu with character list (class-colored names)
- "New Character…" button at bottom of dropdown
- "Voice" button to open character editor

The component must still expose the same Props interface. Extract monogram via `getMonogram(name)` helper (first letter of first two words, or first two letters of single name). Map class to color using the CLASS_COLORS map from the design spec (paladin=#F48CBA, druid=#FF7C0A, warrior=#C69B6D, mage=#3FC7EB, priest=#FFFFFF, warlock=#8788EE, rogue=#FFF468, hunter=#AAD372, shaman=#0070DD, death knight=#C41E3A, monk=#00FF98, demon hunter=#A330C9, evoker=#33937F, default=#ffd100).

- [ ] **Step 2: Run vitest**

Run: `npx vitest run --reporter=verbose src/features/characters/CharacterSelect.test.tsx`
Expected: all CharacterSelect tests pass (update queries to match new structure)

- [ ] **Step 3: Commit**

```bash
git add frontend/src/features/characters/CharacterSelect.tsx
git commit -m "feat: WoW unit-frame character selector with portrait medallion"
```

---

### Task 4: Translate Panel (Input + Output)

**Files:**
- Modify: `frontend/src/features/translate/TranslatePanel.tsx`

**Interfaces:**
- Consumes: `.input-shell`, `.emote-active`, `.output-card`, `.has-result`, `.is-emote`, `.is-error`, `.btn-gold`, `.section-label`, `.section-sub` classes; same Props
- Produces: same Props interface

- [ ] **Step 1: Restructure TranslatePanel JSX**

Replace the current layout with the design spec's input/output pattern:
- Section label "Chat Intent" with emote pill badge (hidden unless emote mode)
- Token hint (`/em · %t %f %n`)
- Input shell (`textarea` inside `.input-shell`) with emote-active class toggle
- Bottom bar with `/em` chip, `%t` chip, "Ctrl+Enter" hint, and crimson `.btn-gold` Translate button
- Output card (`.output-card`) with:
  - Label "In-Character Output" + auto-copy badge + Copy button
  - Output text area with `font-lore` styling
  - State classes: `has-result` (when result exists), `is-emote` (when emote output), `is-error` (when error)

The emote detection logic (`isEmoteInput`) stays the same — just map it to CSS classes.

- [ ] **Step 2: Run vitest**

Run: `npx vitest run --reporter=verbose src/features/translate/TranslatePanel.test.tsx`
Expected: all TranslatePanel tests pass

- [ ] **Step 3: Commit**

```bash
git add frontend/src/features/translate/TranslatePanel.tsx
git commit -m "feat: WoW input-shell and output-card for translate panel"
```

---

### Task 5: Action-Bar Quick Phrases

**Files:**
- Modify: `frontend/src/features/translate/QuickPhrases.tsx`

**Interfaces:**
- Consumes: `.phrase-btn`, `.section-label`, `.section-sub` classes; same Props
- Produces: same Props interface (selectedCharacterId, onSelect)

- [ ] **Step 1: Restructure QuickPhrases JSX**

Replace the current layout with action-bar macro slot styling:
- Section label "Macro Phrases" with count badge (e.g., "6/8")
- Hint text "Click to cast · Right-click to edit"
- 4-column grid of `.phrase-btn` slots
- Each slot shows label + slot number (1-8) in monospace
- "Empty" slots at the end: when < 8 phrases, show "+ Slot" button with dashed border
- At cap (8): button reads "Full", disabled
- Right-click context menu (Edit, Delete) in WoW tooltip style

The edit form (label + phrase + sort order inputs) appears inline below the grid when in edit mode. Use the WoW modal styling if opened, but the design spec shows inline editing in the phrase grid.

- [ ] **Step 2: Run vitest**

Run: `npx vitest run --reporter=verbose src/features/translate/QuickPhrases.test.tsx`
Expected: all QuickPhrases tests pass

- [ ] **Step 3: Commit**

```bash
git add frontend/src/features/translate/QuickPhrases.tsx
git commit -m "feat: WoW action-bar macro slot quick phrases"
```

---

### Task 6: Chat-Log History

**Files:**
- Modify: `frontend/src/features/history/HistoryList.tsx`

**Interfaces:**
- Consumes: `.history-row`, `.section-label`, `.section-sub`, `.history-char`, `.history-orig`, `.history-trans` classes
- Produces: no props (standalone component, unchanged)

- [ ] **Step 1: Restructure HistoryList JSX**

Replace the collapsible toggle with always-visible chat-log format:
- Section label "Chat Log History" with count badge + "Double-click to copy" hint + "Clear" button
- Scrollable list of `.history-row` entries
- Each row: `[HH:MM] CharacterName: original → translated` (truncated at ~80 chars)
- Emote lines show in `#ff8040` italic
- Double-click copies translated text
- Tooltip shows full text on hover
- Clear button guarded by confirmation

- [ ] **Step 2: Run vitest**

Run: `npx vitest run --reporter=verbose src/features/history/HistoryList.test.tsx`
Expected: all HistoryList tests pass

- [ ] **Step 3: Commit**

```bash
git add frontend/src/features/history/HistoryList.tsx
git commit -m "feat: WoW chat-log translation history"
```

---

### Task 7: WoW-Themed Modals (Character Editor + Settings + Voice Examples)

**Files:**
- Modify: `frontend/src/features/characters/CharacterEditor.tsx`
- Modify: `frontend/src/features/characters/VoiceExamplesEditor.tsx`
- Modify: `frontend/src/features/settings/SettingsPage.tsx`

**Interfaces:**
- Consumes: `.modal-overlay`, `.modal`, `.wow-titlebar`, `.modal-header`, `.modal-body`, `.modal-footer`, `.btn-gold`, `.input-shell` classes
- Produces: same Props for all three components

- [ ] **Step 1: Restructure CharacterEditor modal**

Replace the current modal with WoW tooltip-style:
- Modal overlay backdrop (`.modal-backdrop` with blur)
- Inner modal with `.wow-titlebar` header (gold title + X close button)
- Body with WoW-styled inputs (dark bg, gold focus border)
- 3-column grid for Name/Race/Class
- 2-column grid for Backstory/Voice Notes
- Voice Examples section with Generate 3 button (wand icon) and +Add button
- Footer with Delete button (left, rose-colored) and Cancel/Save buttons (right, btn-gold)
- Delete confirmation inline in footer

- [ ] **Step 2: Restructure VoiceExamplesEditor inline**

Replace with the design spec's voice example rows:
- Each row: `[before input] → [after input] [X remove button]`
- Generate button at top with "Generate 3" label
- +Add button to add empty row
- "Unsaved draft" badge when generated but not saved

- [ ] **Step 3: Restructure SettingsPage modal**

WoW tooltip-style modal:
- Titlebar with "Interface Options" title
- Hotkey recorder (click to capture, shows current keybind)
- Always-on-top toggle switch (gold when active)
- Save button (btn-gold)

- [ ] **Step 4: Run all vitest tests**

Run: `npm test` from `frontend/`
Expected: all 8 test files pass, 79+ tests pass

- [ ] **Step 5: Commit**

```bash
git add frontend/src/features/characters/CharacterEditor.tsx frontend/src/features/characters/VoiceExamplesEditor.tsx frontend/src/features/settings/SettingsPage.tsx
git commit -m "feat: WoW-themed modals for character editor, voice examples, and settings"
```

---

### Task 8: Final Integration & Verification

**Files:**
- Modify: `frontend/src/styles/theme.css` (final polish from integration findings)
- No new files

**Interfaces:**
- Consumes: all classes from Task 1, all components from Tasks 2-7
- Produces: passing verification gate

- [ ] **Step 1: Full test suite**

Run: `npm test` from `frontend/`
Expected: all tests pass

- [ ] **Step 2: TypeScript check**

Run: `npx tsc --noEmit` from `frontend/`
Expected: no type errors

- [ ] **Step 3: Go verify**

Run: `export PATH="/c/Program Files/Go/bin:$HOME/go/bin:$PATH" && go vet ./... && go test ./internal/... && go build -tags server`
Expected: all pass

- [ ] **Step 4: Wails verify gate**

Run: `wails3 task verify` from repo root
Expected: all checks pass (go vet, go test, bindings drift, tsc, vitest)

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "chore: final integration polish for WoW UI aesthetic"
```
