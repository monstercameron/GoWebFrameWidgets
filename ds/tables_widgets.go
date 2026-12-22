package ds

// The widgets tables hold the tokens only the widgets in widgets use, in the same formats as the
// core tables: name|light|dark, name|value, and name|contrast value. Keep a
// token here only while one area uses it; move it to ds/tables.go when a second
// area needs it.
//
// Most of these are the measurements of the GoWebFrameWerks site (the nav bar,
// the hero, the ruled spec sections and the title block), so a page rebuilt from
// the widgets looks the same as the original.

const widgetsThemedTable = ``

const widgetsFixedTable = `--fw-text-body|1rem
--fw-text-flow|initial
--fw-pad-page-head|2rem
--fw-space-foot|0.15rem
--fw-pad-flat-fill|0.05rem
--fw-pad-foot|0.6rem 0.75rem
--fw-leading-spec|1.1
--fw-text-brand|1.3125rem
--fw-text-brand-narrow|1.3125rem
--fw-weight-brand|600
--fw-text-hero|clamp(2.75rem, 6.4vw, 4.75rem)
--fw-text-spec|1.5rem
--fw-text-figure|1.375rem
--fw-leading-hero|0.98
--fw-leading-page|1.02
--fw-tracking-page|-0.01em
--fw-leading-snug|1.1
--fw-leading-body|1.55
--fw-space-rule|1.25rem
--fw-space-block|2.5rem
--fw-space-hero|clamp(2rem, 5vw, 4.5rem)
--fw-space-copy|1.25rem
--fw-space-cell|0.75rem
--fw-space-nav|1.5rem
--fw-space-actions|0.5rem
--fw-space-brand|0.6rem
--fw-pad-nav-link|0.4rem 0.7rem
--fw-pad-nav-link-slim|0.4rem 0.3rem
--fw-pad-code|var(--fw-space-md)
--fw-size-hero-title|13ch
--fw-size-title|22ch
--fw-size-lead|62ch
--fw-size-note|34ch
--fw-size-install|35rem
--fw-size-bar-mark|1.75rem
--fw-size-col-cell|9.375rem
--fw-size-page-site|80rem
--fw-size-nav-rail|14rem
--fw-size-nav-rail-slim|3.5rem
--fw-size-dropzone|9rem
--fw-size-slide|10rem
--fw-size-hovercard|20rem
--fw-size-code|24rem
--fw-gutter-site|clamp(1rem, 4vw, 2.5rem)
--fw-size-lamp|0.5rem
--fw-opacity-lamp|0.18
--fw-scale-lamp|1.4
--fw-duration-lamp|900ms
--fw-cols-strip|repeat(3, minmax(0, 1fr)) minmax(0, 1.45fr)
--fw-bp-strip|77.5rem
--fw-pad-cell-ruled|0.5rem 0.6rem
--fw-pad-head-ruled|0.55rem 0.6rem
--fw-pad-record|0.8rem
--fw-pad-record-cell|0.1rem 0
--fw-text-result|1.5rem
--fw-size-col-key|30%
--fw-pad-nav-narrow|0.2rem 0.2rem 0.475rem
--fw-bp-key|56.25rem
--fw-bp-record|40rem
--fw-radius-xs|2px
--fw-cols-index|44px minmax(0, 1fr) minmax(0, 0.9fr)
--fw-cols-index-narrow|36px minmax(0, 1fr)
--fw-pad-index|0.85rem 0.25rem
--fw-space-index|0.25rem 1.25rem
--fw-pad-tag|0.08rem 0.4rem
--fw-bp-index|45rem
--fw-space-links|1.25rem
--fw-space-icon|0.45rem
--fw-size-bar-button|34px
--fw-size-bar-icon|14px
--fw-pad-bar-button|0 0.7rem
--fw-space-note|0.5rem
--fw-pad-strip|0.6rem
--fw-space-strip|0.1rem
--fw-onblock-rule|rgba(220, 227, 223, 0.35)
--fw-onblock-hover|rgba(220, 227, 223, 0.08)
--fw-space-install|0.35rem
--fw-space-install-start|0.85rem
--fw-cols-hero|minmax(0, 6fr) minmax(0, 5fr)
--fw-cols-spec|minmax(0, 3fr) minmax(0, 9fr)
--fw-cols-two|repeat(2, minmax(0, 1fr))
--fw-cols-three|repeat(3, minmax(0, 1fr))
--fw-cols-cards|repeat(auto-fit, minmax(min(var(--fw-size-col-card), 100%), 1fr))
--fw-cols-cells|repeat(auto-fit, minmax(min(var(--fw-size-col-cell), 100%), 1fr))
--fw-bp-split|56.25rem
--fw-bp-title|68.75rem
--fw-bp-narrow|32.5rem
--fw-delay-hover|300ms
--fw-delay-carousel|6000ms`

const widgetsContrastTable = ``
