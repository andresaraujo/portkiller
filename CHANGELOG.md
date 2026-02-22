# Changelog

All notable user-facing changes to this project will be documented in this file.

Changes are grouped by release date and category. Only user-facing changes are included — internal refactors, test updates, and CI changes are omitted.

---

## 2026-01-04

### Changed
- Config file is now fully wired in — `refresh_interval`, `favorites`, and `ui.default_view` are applied on startup instead of being ignored.
- Favorites defined in `~/.config/portkiller/config.yaml` are pre-loaded and pinned to the top of the list when the app launches.

---

## 2026-01-02 — v0.1.0

Initial release.

### Added
- Real-time list of all listening TCP ports, auto-refreshed every 2 seconds via `lsof`.
- Process type classification with color-coded badges: Web, DB, Dev, System, Other.
- Keyboard navigation: `j`/`k` (row), `ctrl+u`/`ctrl+d` (page), `g`/`G` (top/bottom).
- Live search with `/` — filters by port number, process name, or address as you type.
- Kill with confirmation (`x` → `y`) or force kill immediately (`X`).
- Detail view on `enter` showing the full command line for the selected process.
- Manual refresh with `r`.
- Favorite toggle with `f` — pins the port to the top of the list with a ★ indicator.
- Tree view grouped by PID — toggle with `t`.
- Config file at `~/.config/portkiller/config.yaml` with support for refresh interval, favorites, watched ports, theme, and default view.
