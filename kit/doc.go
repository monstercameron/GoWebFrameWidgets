// Package kit is the controls kit: buttons, checkboxes, switches, radio groups,
// selects, text fields and sliders.
//
// Every control is a function taking a context and an options struct:
//
//   - Size: SizeSm, SizeMd or SizeLg (static), or SizeFn for a reactive size.
//   - Enable and disable: Disabled is a reactive getter; nil means enabled.
//     Feature flags (Clearable, Searchable, Mixed, ReadOnly, Required, ...)
//     switch behaviour on per control.
//   - Select supports Clearable in native and searchable modes. NumberField
//     accepts RawValue for optional numbers and OnInput to report each edit.
//   - Accessibility: every control is labelled (visible Label, or AriaLabel),
//     can carry a Description wired through aria-describedby, reports Invalid
//     and Required state, and announces errors in a polite live region.
//   - i18n: every user-visible and assistive string is a Text, either Lit for a
//     literal or Msg for a catalogue key that follows the active locale. Styles
//     use logical properties so right-to-left works.
//
// All appearance comes from design tokens; sizes are scoped through local --c-*
// variables derived from the token scale.
package kit
