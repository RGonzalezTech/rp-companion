# Template Residue Audit Report

**Date:** 2026-12-06  
**Branch:** `fix/windows-installer-placeholders`  
**Base commit:** Post-`wails3 task common:update:build-assets` regeneration + MSIX manifest fixes

## Scope

Comprehensive search of **every file** in the repository for GUI template placeholder
values inherited from the `gui-template` bootstrap source. Patterns searched
(case-insensitive):

| Pattern | Meaning |
|---|---|
| `gui-template` / `guitemplate` | App name slug placeholder |
| `changeme` | Go module path placeholder |
| `My Product` / `My Company` | Company/product name placeholders |
| `com.mycompany.myproduct` / `com.mycompany` | Bundle ID placeholders |
| `com.example.guitemplate` | Example bundle ID |
| `my-project` / `my-app` | Project name placeholders |

Directories scanned: `build/` (all subdirs), `docs/`, `.github/`, `internal/`,
`frontend/`, `cmd/`, `tests/`, plus all root files (`*.md`, `*.json`, `*.yaml`,
`*.toml`, `go.mod`, `go.sum`, `Taskfile.yml`).

---

## Results Summary

| Severity | Count | Files |
|---|---|---|
| **CRITICAL** — visible in end-user artifacts | 2 | 2 |
| **LOW** — comments, docs, dev tooling only | 7 | 5 |
| **FALSE POSITIVE** — legitimate context | 6 | 6 |
| **CLEAN** — no residue found | — | all other files |

---

## CRITICAL Findings

These values appear in **non-commented, active code** that feeds directly into
build artifacts visible to end users.

### 1. `build/linux/nfpm/nfpm.yaml:15` — Wrong homepage URL

```yaml
homepage: "https://wails.io"
```

**Severity:** CRITICAL  
**Impact:** This value is embedded in DEB/RPM/AUR package metadata as the
`Homepage` field. End users seeing the package in their system's package manager
will be directed to wails.io instead of the project's actual site.

**Expected:** Project's actual homepage or `https://github.com/RGonzalezTech/rp-companion`.

---

### 2. `build/config.yml:87` — Template placeholder in `other` data

```yaml
other:
  - name: My Other Data
```

**Severity:** CRITICAL (borderline)  
**Impact:** This template placeholder is active (not commented out). It's part of
the `other` section consumed by `wails3 build`. While `other` data is not directly
user-visible in the app UI, it is embedded in the build metadata and could appear
in build logs, error messages, or future features that expose `other` data.

**Expected:** Remove or replace with actual project data.

---

## LOW-Severity Findings

These appear only in **commented-out code**, **build-system fallbacks**, or
**internal documentation** and do not affect end-user artifacts under normal
operation.

### 3. `build/config.yml:21-31` — Commented-out iOS section

Lines 22–31 contain a fully commented-out iOS override block with four template
placeholders:

| Line | Value |
|---|---|
| 23 | `com.mycompany.myproduct` |
| 25 | `My Product` |
| 29 | `My Company` |
| 31 | `Some Product Comments` |

**Severity:** LOW  
**Impact:** None — entirely inside YAML comments. Only a risk if someone
uncomments the block without replacing the values.

---

### 4. `build/config.yml:71` — Placeholder URL in comment

```yaml
# More information at: https://v3.wails.io/noit/done/yet
```

**Severity:** LOW  
**Impact:** Dead URL in a comment — purely cosmetic.

---

### 5. `build/config.yml:75` — Template string in commented example

```yaml
#    description: Wails Application File
```

**Severity:** LOW  
**Impact:** Inside commented-out file association example. Only used if
file associations are uncommented.

---

### 6. `build/windows/nsis/project.nsi:22-26` — Commented-out NSIS defines

Lines 22–26 are commented-out `!define` directives showing template defaults:

| Line | Value |
|---|---|
| 22 | `my-project` / `gui-template` |
| 23 | `My Company` |
| 24 | `My Product Name` / `My Product` |
| 26 | `(c) Now, My Company` / `© 2026, My Company` |

**Severity:** LOW  
**Impact:** None — all behind `##` comment markers. Actual installer metadata
comes from `wails_tools.nsh` (generated from `info.json` / `config.yml`), not
these commented defines. The comment block exists as documentation for manual
NSIS debugging.

---

### 7. `build/ios/Taskfile.yml:15` — Wails default fallback BUNDLE_ID

```yaml
BUNDLE_ID: '{{.BUNDLE_ID | default "com.wails.app"}}'
```

**Severity:** LOW  
**Impact:** This is a Taskfile variable default, not a template placeholder per se.
It only takes effect if `BUNDLE_ID` is completely unset at build time. Since the
actual bundle ID comes from `build/config.yml` via `wails3 ios xcode:gen`, this
default is never reached in practice.

---

### 8. `build/ios/Taskfile.yml:356` — Hardcoded `com.wails` subsystem prefix

```yaml
--predicate '... OR subsystem == "com.wails.{{.APP_NAME | lower}}.dev" ...'
```

**Severity:** LOW  
**Impact:** This is a log-filtering predicate in the `logs:dev` task. It filters
iOS simulator log output — purely a development convenience. Does not affect the
actual app bundle ID or any shipped artifact. However, if the subsystem uses a
different prefix, dev-mode log filtering will miss messages.

---

### 9. `build/Taskfile.yml:353,367` — Example bundle IDs in comments/errors

```yaml
# line 353: BUNDLE_ID: '{{.BUNDLE_ID}}' # e.g., com.yourco.wails.ios.dev
# line 367: msg: "Set BUNDLE_ID to your app's bundle identifier (e.g., com.yourco.wails.ios.dev)."
```

**Severity:** LOW  
**Impact:** These are example values in comments and error messages for the
`deploy-simulator` and `deploy-device` tasks. Only visible to developers running
those tasks with missing configuration.

---

### 10. `bootstrap.sh` (entire file) — Template bootstrapper script

The file at `bootstrap.sh` is the template initializer itself. It contains
references to `changeme`, `gui-template`, and `my-app` as part of its
sed/perl replacement logic.

**Severity:** LOW  
**Impact:** This file IS the bootstrapper — it's expected to contain these
placeholders. After bootstrapping is complete, the file serves no purpose
and could be deleted or moved to an archive. It does not affect any build
artifact.

---

## CLEAN — No Residue Found

These directories/files were searched exhaustively and contained **zero**
template placeholder matches:

| Directory / File | Status |
|---|---|
| `.github/workflows/*.yml` | CLEAN |
| `.github/release-drafter.yml` | CLEAN |
| `docs/*.md` (all documentation) | CLEAN |
| `internal/**` (all Go source) | CLEAN |
| `cmd/**` | CLEAN |
| `frontend/src/**` (TypeScript source) | CLEAN |
| `tests/**` | CLEAN |
| `go.mod` | CLEAN — correct module path `github.com/RGonzalezTech/rp-companion` |
| `Taskfile.yml` | CLEAN — APP_NAME is `rp-companion` |
| `build/darwin/Info.plist` | CLEAN — all values correct |
| `build/darwin/Info.dev.plist` | CLEAN — all values correct |
| `build/ios/Info.plist` | CLEAN — all values correct |
| `build/ios/Info.dev.plist` | CLEAN — all values correct |
| `build/ios/project.pbxproj` | CLEAN — PRODUCT_NAME "RP Companion", ORGANIZATIONNAME "RGonzalezTech" |
| `build/ios/main.m` | CLEAN |
| `build/ios/app_options_ios.go` | CLEAN |
| `build/ios/entitlements.plist` | CLEAN |
| `build/windows/msix/template.xml` | CLEAN — all values correct |
| `build/windows/msix/app_manifest.xml` | CLEAN — all values correct |
| `build/windows/info.json` | CLEAN — all values correct |
| `build/linux/desktop` | CLEAN — correct Name/Comment/Icon |
| `build/linux/appimage/build.sh` | CLEAN |
| `build/linux/Taskfile.yml` | CLEAN |
| `build/darwin/Taskfile.yml` | CLEAN |
| `build/windows/Taskfile.yml` | CLEAN |
| `build/Taskfile.yml` | CLEAN |
| `build/docker/` | CLEAN |

---

## False Positives

These matches are **legitimate usage** of words that happen to overlap with
template patterns but are not template residue:

| File | Match | Why false positive |
|---|---|---|
| `build/ios/LaunchScreen.storyboard:48` | `placeholder` | iOS Interface Builder XML attribute |
| `build/ios/icon.png:1` | `iOS Icon Placeholder` | Text placeholder in PNG metadata — this is an actual placeholder image |
| `frontend/bindings/.../models.ts:94` | `"Wails application"` | Wails framework API documentation in auto-generated bindings |
| `frontend/src/**` (multiple) | `placeholder=` | HTML/CSS `placeholder` attribute (input fields) |
| `internal/core/characters/service.go:227` | `placeholders` | Go variable for SQL query parameter placeholders |
| `build/Taskfile.yml:316` | `"your app"` | Generic instructional language in build task description |

---

## Recommendations

### Fix now (CRITICAL)

1. **`build/linux/nfpm/nfpm.yaml:15`** — Change `homepage` from `https://wails.io`
   to the actual project URL.

2. **`build/config.yml:87`** — Remove or replace `My Other Data` with real
   project data (or remove the `other` section entirely if unused).

### Fix opportunistically (LOW)

3. **`build/config.yml:21-31`** — Clean up commented-out iOS section or replace
   placeholder values with correct ones so uncommenting is safe.

4. **`build/config.yml:71`** — Update or remove the placeholder URL.

5. **`build/windows/nsis/project.nsi:22-26`** — Replace commented-out template
   defaults with the actual project defaults for documentation accuracy.

6. **`build/ios/Taskfile.yml:356`** — Verify the subsystem prefix matches the
   actual bundle identifier prefix. If the app uses `com.rgonzaleztech.*`, the
   log filter should use that prefix.

7. **`bootstrap.sh`** — Consider archiving or deleting; it has served its purpose.

---

## Verification

The following were confirmed correct across all build platform files:

| Property | Expected Value | Verified |
|---|---|---|
| Company name | `RGonzalezTech` | ✅ All platform files |
| Product name | `RP Companion` | ✅ All platform files |
| Bundle ID | `com.rgonzaleztech.rpcompanion` | ✅ All platform files |
| Copyright | `(c) 2026, Raul A. Gonzalez` | ✅ All platform files |
| Go module | `github.com/RGonzalezTech/rp-companion` | ✅ `go.mod` |
| App slug | `rp-companion` | ✅ `Taskfile.yml`, all build configs |
| Description | WoW chat translation text | ✅ All Info.plist/info.json/nfpm.yaml |
