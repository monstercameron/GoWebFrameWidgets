# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/). While the version is `0.y.z`, a
breaking change is a minor bump and is listed under **Breaking**.

## [Unreleased]

### Changed
- Framework pinned to GoWebFrameWerks v1.6.8 (from v1.6.2). No code changes
  were needed.

## [0.10.0] - 2026-12-19

First public version.

### Added
- **Design system (`ds`):** token tables for colour, type, space, radius,
  border, shadow, layers and motion in light, dark and high-contrast modes; the
  generated global CSS; breakpoints; shared style primitives.
- **Controls kit (`kit`):** `Button`, `Segmented`, `Checkbox`, `Switch`,
  `RadioGroup`, `Select`, `TextField`, `DateField`, `NumberField`, `Slider`,
  `ColorField`, `FileField`, `Progress`, `Meter` and `Disclosure`, each with
  sizes, reactive disabled state, accessibility text, translated strings and a
  per-control colour mode.
- **Widgets gallery (`widgets`):** dialog, drawer, menu, tooltip, accordion,
  stepper, chips, tree, progress and toast, animated with the framework's
  `anim` package and filterable from the top bar.
- **Pages:** the Design tokens page and the Controls page (the control lab, with
  live parameters, an event log, generated Go code and an API reference).
- English, Spanish and Arabic (right-to-left) translations for the kit, the
  control lab and the top bar.
