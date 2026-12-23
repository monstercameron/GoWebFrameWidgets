package ds

// The token tables are the single source of truth for the design system.
// Each line is name|light|dark (themed) or name|value (fixed) or name|value
// (contrast override). Every consumer, from the generated CSS to the Design
// tokens page, reads these tables.

// themedTable holds the colour tokens that change per mode.
const themedTable = `--fw-bg|#E8ECEA|#1F2427
--fw-surface|#F2F4F3|#262C30
--fw-surface-alt|#DDE2E0|#2C3337
--fw-surface-elev|#F7F8F7|#30383C
--fw-surface-hover|#D3DAD8|#384146
--fw-code-bg|#1D2327|#171B1E
--fw-code-fg|#DCE3DF|#DCE3DF
--fw-steel|#C2C9CB|#3A4347
--fw-border|#C2C9CB|#3A4347
--fw-border-strong|#5B666C|#8A979D
--fw-fg|#1D2327|#E2E7E1
--fw-fg-soft|#38434A|#C4CDC8
--fw-image-light-display|block|none
--fw-image-dark-display|none|block
--fw-filter-dim|none|brightness(0.82)
--fw-muted|#59656B|#98A5A9
--fw-cyan|#1D2327|#E2E7E1
--fw-cyan-hi|#2148A0|#8FA9F0
--fw-cyan-ink|#F2F4F3|#1F2427
--fw-blue|#2148A0|#8FA9F0
--fw-cobalt|#2148A0|#8FA9F0
--fw-red|#D2291C|#FF5B45
--fw-signal|var(--fw-red)|var(--fw-red)
--fw-emerald|#2D7A4C|#6FBF8A
--fw-emerald-hi|#226239|#93D7AA
--fw-amber|#A86A12|#E0A84A
--fw-amber-hi|#84520B|#F0C27A
--fw-yellow|#F5C400|#F2C94C
--fw-yellow-ink|#1D2327|#1F2427
--fw-rose|#D2291C|#FF5B45
--fw-rose-hi|#A91F14|#FF8A78
--fw-accent-tint|rgba(33, 72, 160, 0.10)|rgba(143, 169, 240, 0.14)
--fw-emerald-tint|rgba(45, 122, 76, 0.12)|rgba(111, 191, 138, 0.14)
--fw-amber-tint|rgba(168, 106, 18, 0.13)|rgba(224, 168, 74, 0.14)
--fw-rose-tint|rgba(210, 41, 28, 0.10)|rgba(255, 91, 69, 0.14)
--fw-subtle-hover|rgba(29, 35, 39, 0.06)|rgba(226, 231, 225, 0.07)
--fw-shadow-float|0 24px 48px -20px rgba(20, 26, 30, 0.45), 0 2px 6px rgba(20, 26, 30, 0.12)|0 24px 48px -16px rgba(0, 0, 0, 0.6), 0 2px 6px rgba(0, 0, 0, 0.3)
--fw-dial-face|#F4F6F5|#252B2F
--fw-focus|#2148A0|#8FA9F0
--fw-red-ink|#F2F4F3|#1F2427
--fw-scrim|rgba(20, 26, 30, 0.42)|rgba(0, 0, 0, 0.6)
--fw-bar-bg|var(--fw-bg)|var(--fw-bg)
--fw-bar-accent|var(--fw-signal)|var(--fw-signal)
--fw-bar-fg|var(--fw-fg)|var(--fw-fg)
--fw-bar-dim|var(--fw-fg-soft)|var(--fw-fg-soft)
--fw-bar-line|var(--fw-border)|var(--fw-border)
--fw-bar-well|var(--fw-surface-elev)|var(--fw-surface-elev)
--fw-bar-hover|var(--fw-subtle-hover)|var(--fw-subtle-hover)
--fw-bar-press|var(--fw-surface-alt)|var(--fw-surface-alt)
--fw-color-scheme|light|dark
--fw-shadow-sm|0 1px 2px rgba(20, 26, 30, 0.18)|0 1px 2px rgba(0, 0, 0, 0.5)
--fw-shadow-md|0 4px 10px -2px rgba(20, 26, 30, 0.25), 0 2px 4px rgba(20, 26, 30, 0.12)|0 4px 10px -2px rgba(0, 0, 0, 0.55), 0 2px 4px rgba(0, 0, 0, 0.3)
--fw-shadow-inset|inset 0 2px 4px rgba(20, 26, 30, 0.25)|inset 0 2px 4px rgba(0, 0, 0, 0.5)`

// fixedTable holds the tokens that do not change per mode: type, space, radius,
// sizing, borders, focus, motion and layers.
const fixedTable = `--fw-font-display|"Barlow Condensed", "Bahnschrift SemiCondensed", "Arial Narrow", sans-serif
--fw-font-body|"Barlow", "Bahnschrift", "Segoe UI", system-ui, sans-serif
--fw-font-code|"Cascadia Code", "JetBrains Mono", "SF Mono", ui-monospace, Consolas, monospace
--fw-space-xs|0.375rem
--fw-space-sm|0.625rem
--fw-space-md|1rem
--fw-space-lg|1.5rem
--fw-space-xl|clamp(2.5rem, 6vw, 5rem)
--fw-space-section|2.4rem
--fw-radius-sm|3px
--fw-radius-md|4px
--fw-radius-lg|4px
--fw-space-2xs|0.25rem
--fw-text-xs|0.75rem
--fw-text-sm|0.8125rem
--fw-text-md|0.875rem
--fw-text-base|0.9375rem
--fw-text-lg|1.0625rem
--fw-text-xl|1.25rem
--fw-text-2xl|1.625rem
--fw-weight-regular|400
--fw-weight-medium|500
--fw-weight-semibold|600
--fw-weight-bold|700
--fw-leading-none|1
--fw-leading-display|1.05
--fw-tracking-numeric|0.01em
--fw-text-display|clamp(2.25rem, 5vw, 3.5rem)
--fw-text-lead|1.125rem
--fw-tracking-display|-0.015em
--fw-space-column|clamp(1.5rem, 4vw, 3rem)
--fw-leading-tight|1.2
--fw-leading-normal|1.5
--fw-control-px-sm|0.6rem
--fw-control-px-md|0.95rem
--fw-control-px-lg|1.35rem
--fw-control-py-sm|0.3rem
--fw-control-py-md|0.5rem
--fw-control-py-lg|0.7rem
--fw-control-icon|2.4rem
--fw-check-size|1.2rem
--fw-switch-w|2.6rem
--fw-switch-h|1.4rem
--fw-control-icon-sm|2rem
--fw-control-icon-lg|3rem
--fw-check-size-sm|1rem
--fw-check-size-lg|1.5rem
--fw-switch-w-sm|2.1rem
--fw-switch-h-sm|1.15rem
--fw-switch-w-lg|3.2rem
--fw-switch-h-lg|1.75rem
--fw-radius-full|999px
--fw-border-width|1px
--fw-border-width-strong|2px
--fw-border-width-accent|3px
--fw-focus-width|2px
--fw-focus-offset|2px
--fw-focus-halo|0 0 0 3px var(--fw-accent-tint)
--fw-opacity-disabled|0.45
--fw-opacity-hint|0.75
--fw-opacity-pulse|0.55
--fw-opacity-dot|0.25
--fw-filter-hover|brightness(1.15)
--fw-filter-press|brightness(0.9)
--fw-duration-fast|120ms
--fw-duration-base|160ms
--fw-duration-slow|240ms
--fw-duration-spin|800ms
--fw-duration-instant|60ms
--fw-duration-quick|90ms
--fw-duration-moderate|200ms
--fw-duration-long|320ms
--fw-duration-pulse|1600ms
--fw-duration-spin-calm|3200ms
--fw-ease-out|cubic-bezier(0.16, 1, 0.3, 1)
--fw-ease-in|cubic-bezier(0.7, 0, 0.84, 0)
--fw-ease-in-out|cubic-bezier(0.65, 0, 0.35, 1)
--fw-ease-spring|cubic-bezier(0.34, 1.56, 0.64, 1)
--fw-ease-linear|linear
--fw-delay-short|50ms
--fw-delay-stagger|80ms
--fw-delay-dot|120ms
--fw-delay-search|400ms
--fw-delay-feedback|1800ms
--fw-delay-confirm|2500ms
--fw-delay-toast|4000ms
--fw-delay-clock|10000ms
--fw-motion-lift|-0.125rem
--fw-motion-nudge|0.125rem
--fw-motion-rise|0.375rem
--fw-motion-shake|0.375rem
--fw-motion-settle|0.25rem
--fw-motion-turn|45deg
--fw-motion-slide-sm|14px
--fw-motion-slide-md|28px
--fw-motion-collapse-sm|120px
--fw-motion-collapse|160px
--fw-scale-press|0.97
--fw-scale-settle|0.97
--fw-scale-hover|1.03
--fw-scale-pop|1.08
--fw-scale-enter|0.96
--fw-scale-from|0.7
--fw-scale-dot|0.6
--fw-scale-squash-x|0.96
--fw-scale-squash-y|0.92
--fw-scale-wide|1.06
--fw-scale-flat|0.88
--fw-scale-narrow|0.97
--fw-scale-tall|1.05
--fw-transition-color|color var(--fw-duration-fast) var(--fw-ease)
--fw-transition-fill|background-color var(--fw-duration-fast) var(--fw-ease), border-color var(--fw-duration-fast) var(--fw-ease), color var(--fw-duration-fast) var(--fw-ease)
--fw-transition-transform|transform var(--fw-duration-base) var(--fw-ease-out)
--fw-transition-spring|transform var(--fw-duration-moderate) var(--fw-ease-spring)
--fw-transition-shadow|box-shadow var(--fw-duration-base) var(--fw-ease)
--fw-transition-opacity|opacity var(--fw-duration-base) var(--fw-ease)
--fw-transition-focus|border-color var(--fw-duration-quick) var(--fw-ease), box-shadow var(--fw-duration-quick) var(--fw-ease)
--fw-transition-slide|inset-inline-start var(--fw-duration-moderate) var(--fw-ease-spring), background-color var(--fw-duration-fast) var(--fw-ease)
--fw-transition-control|background-color var(--fw-duration-fast) var(--fw-ease), border-color var(--fw-duration-fast) var(--fw-ease), color var(--fw-duration-fast) var(--fw-ease), box-shadow var(--fw-duration-base) var(--fw-ease), transform var(--fw-duration-base) var(--fw-ease-out), filter var(--fw-duration-fast) var(--fw-ease)
--fw-anim-pop|fw-pop var(--fw-duration-moderate) var(--fw-ease-spring) backwards
--fw-anim-rise|fw-rise var(--fw-duration-base) var(--fw-ease-out) backwards
--fw-anim-fade|fw-fade var(--fw-duration-base) var(--fw-ease) backwards
--fw-anim-draw|fw-draw var(--fw-duration-long) var(--fw-ease-in-out) backwards
--fw-anim-spin|fw-spin var(--fw-duration-spin) linear infinite
--fw-anim-pulse|fw-pulse var(--fw-duration-pulse) var(--fw-ease-in-out) infinite
--fw-bp-sm|30rem
--fw-bp-md|48rem
--fw-bp-lg|64rem
--fw-bp-xl|90rem
--fw-bp-2xl|120rem
--fw-bp-3xl|160rem
--fw-bp-short|36rem
--fw-gutter|clamp(0.75rem, 3vw, 3rem)
--fw-inset-x|max(var(--fw-gutter), env(safe-area-inset-left), env(safe-area-inset-right))
--fw-touch-target|2.75rem
--fw-page-max|75rem
--fw-page-wide|100rem
--fw-page-ultra|130rem
--fw-ease|cubic-bezier(0.2, 0, 0, 1)
--fw-size-spinner|1em
--fw-size-dot|0.35em
--fw-size-badge|1.5em
--fw-size-underline-offset|0.22em
--fw-size-mark|1.75rem
--fw-size-reveal|4.8rem
--fw-size-textarea|5.4rem
--fw-size-popup|12rem
--fw-size-chip-input|8ch
--fw-size-menu|9.6rem
--fw-size-tooltip|14.4rem
--fw-size-measure|64ch
--fw-size-dialog|27.5rem
--fw-size-drawer|min(21.25rem, 88vw)
--fw-size-toast|20rem
--fw-size-toast-narrow|14rem
--fw-inset-toast|0rem
--fw-inset-bar|0rem
--fw-size-panel|25rem
--fw-size-panel-tall|70vh
--fw-size-viewport|100dvh
--fw-size-col-card|14.5rem
--fw-size-review-list|12rem
--fw-size-review-value|10rem
--fw-size-col-widget|18.75rem
--fw-size-col-form|16rem
--fw-size-col-name-min|7rem
--fw-size-col-name|14rem
--fw-size-swatch|4.2rem
--fw-size-sample|5.4rem
--fw-size-track|9.6rem
--fw-size-bar|3.84rem
--fw-size-bar-wrapped|6rem
--fw-size-bottom-bar|3.5rem
--fw-size-browse|8rem
--fw-size-stage|12rem
--fw-size-stage-compact|7.2rem
--fw-size-log|9.6rem
--fw-size-log-min|7.2rem
--fw-size-log-short|4.8rem
--fw-size-dialog-sm|20rem
--fw-size-dialog-lg|40rem
--fw-size-dialog-top|10vh
--fw-size-drawer-sm|min(16rem, 88vw)
--fw-size-drawer-lg|min(32rem, 92vw)
--fw-size-sheet|60vh
--fw-size-sheet-compact|36vh
--fw-size-sheet-tall|82vh
--fw-size-video-fit|70vh
--fw-size-play|4rem
--fw-size-sheet-full|100dvh
--fw-size-popover|18rem
--fw-size-command|36rem
--fw-size-handle|0.5rem
--fw-size-editor-node|9rem
--fw-size-symbol|2.5rem
--fw-size-table|24rem
--fw-size-table-compact|16rem
--fw-size-table-tall|36rem
--fw-size-skeleton|6rem
--fw-size-skeleton-line|0.75em
--fw-size-split|16rem
--fw-size-calendar|17.5rem
--fw-size-calendar-days|11.5rem
--fw-size-calendar-days-wide|calc(20rem - 32px)
--fw-size-calendar-narrow|15rem
--fw-size-calendar-roomy|30rem
--fw-size-calendar-fluid|60rem
--fw-size-calendar-cell|4.5rem
--fw-size-calendar-week|22rem
--fw-size-calendar-week-col|6rem
--fw-ratio-well|1.5
--fw-ratio-square|1/1
--fw-ratio-4-3|4/3
--fw-ratio-3-2|3/2
--fw-ratio-16-9|16/9
--fw-ratio-16-10|16/10
--fw-ratio-9-16|9/16
--fw-z-raised|10
--fw-z-sticky|50
--fw-z-overlay|60
--fw-z-toast|70
--fw-shadow-glow|0 0 0 0.25rem var(--fw-accent-tint), 0 0 1rem var(--fw-accent-tint)
--fw-line-clear|var(--fw-border-width) solid transparent
--fw-line-subtle|var(--fw-border-width) solid var(--fw-border)
--fw-line-default|var(--fw-border-width) solid var(--fw-border-strong)
--fw-line-heavy|var(--fw-border-width-strong) solid var(--fw-border-strong)
--fw-line-dashed|var(--fw-border-width-strong) dashed var(--fw-border-strong)
--fw-line-focus|var(--fw-focus-width) solid var(--fw-focus)
--fw-line-rule|var(--fw-border-width) solid var(--fw-fg)
--fw-shadow-current|inset 0 calc(-1 * var(--fw-border-width-strong)) 0 var(--fw-bar-accent)
--fw-cols-one|minmax(0, 1fr)
--fw-cols-bench|minmax(0, 17rem) minmax(0, 1fr)
--fw-cols-stats|repeat(4, minmax(0, 1fr))
--fw-cols-stats-narrow|repeat(2, minmax(0, 1fr))
--fw-pad-inset-xs|var(--fw-space-xs)
--fw-pad-inset-sm|var(--fw-space-sm)
--fw-pad-inset-md|var(--fw-space-md)
--fw-pad-inset-lg|var(--fw-space-lg)
--fw-pad-control-sm|var(--fw-control-py-sm) var(--fw-control-px-sm)
--fw-pad-control-md|var(--fw-control-py-md) var(--fw-control-px-md)
--fw-pad-control-lg|var(--fw-control-py-lg) var(--fw-control-px-lg)`

// contrastTable overrides the themed tokens for data-theme="contrast". A token
// missing here falls back to its light value.
const contrastTable = `--fw-bg|#000000
--fw-surface|#0B0B0B
--fw-surface-alt|#1A1A1A
--fw-surface-elev|#111111
--fw-surface-hover|#262626
--fw-code-bg|#000000
--fw-code-fg|#FFFFFF
--fw-steel|#FFFFFF
--fw-border|#FFFFFF
--fw-border-strong|#FFFFFF
--fw-fg|#FFFFFF
--fw-fg-soft|#F2F2F2
--fw-image-light-display|none
--fw-image-dark-display|block
--fw-filter-dim|none
--fw-muted|#D9D9D9
--fw-cyan|#FFFFFF
--fw-cyan-hi|#FFE14D
--fw-cyan-ink|#000000
--fw-blue|#FFE14D
--fw-cobalt|#FFE14D
--fw-red|#FF5A4D
--fw-emerald|#4DFF9A
--fw-emerald-hi|#7DFFB5
--fw-amber|#FFD60A
--fw-amber-hi|#FFE680
--fw-yellow|#FFE14D
--fw-yellow-ink|#000000
--fw-rose|#FF6B5E
--fw-rose-hi|#FF9A90
--fw-accent-tint|rgba(255, 225, 77, 0.22)
--fw-emerald-tint|rgba(77, 255, 154, 0.20)
--fw-amber-tint|rgba(255, 214, 10, 0.20)
--fw-rose-tint|rgba(255, 90, 77, 0.22)
--fw-subtle-hover|rgba(255, 255, 255, 0.16)
--fw-shadow-float|0 0 0 2px #FFFFFF
--fw-dial-face|#000000
--fw-focus|#FFE14D
--fw-red-ink|#000000
--fw-scrim|rgba(0, 0, 0, 0.85)
--fw-color-scheme|dark
--fw-shadow-sm|0 0 0 1px #FFFFFF
--fw-shadow-md|0 0 0 2px #FFFFFF
--fw-shadow-inset|inset 0 0 0 2px #FFFFFF`

// The tables below hold the alternatives a Config can choose. A column for the
// stock choice is never written here: the stock value is the one in the tables
// above, so it cannot drift.

// cornerTable holds the radius scale for each Corners choice: name|soft|round.
const cornerTable = `--fw-radius-sm|6px|10px
--fw-radius-md|8px|14px
--fw-radius-lg|12px|20px`

// densityTable holds the control padding for each Density choice:
// name|compact|comfortable|touch.
const densityTable = `--fw-control-px-sm|0.45rem|0.8rem|0.8rem
--fw-control-px-md|0.7rem|1.2rem|1.2rem
--fw-control-px-lg|1rem|1.7rem|1.7rem
--fw-control-py-sm|0.2rem|0.4rem|0.5rem
--fw-control-py-md|0.35rem|0.7rem|0.7rem
--fw-control-py-lg|0.5rem|0.95rem|0.95rem
--fw-control-icon-sm|2rem|2rem|2.5rem
--fw-control-icon|2.4rem|2.4rem|2.75rem
--fw-control-icon-lg|3rem|3rem|3.25rem`

// accentTable holds the accent presets: id|light|dark. Each passes WCAG AA as
// text on --fw-bg in its mode. The first row is the stock accent.
const accentTable = `cobalt|#2148A0|#8FA9F0
teal|#0F6B6B|#5CC8C0
violet|#5B3FB5|#B9A6F5
graphite|#1D2327|#E2E7E1`

// signalTable holds the signal presets: id|light|dark. Each passes WCAG AA as
// text on --fw-bg and under --fw-red-ink in its mode. The first row is the
// stock signal red.
const signalTable = `red|#D2291C|#FF5B45
amber|#A35200|#FFB547
magenta|#B0186B|#FF6FB5`

// tintMix derives --fw-accent-tint from the accent: light|dark, with %s for the
// accent colour.
const tintMix = `color-mix(in srgb, %s 12%, transparent)|color-mix(in srgb, %s 16%, transparent)`

// systemFonts is the type set built from the fonts every system already has:
// display|body|code.
const systemFonts = `system-ui, "Segoe UI", Roboto, sans-serif|system-ui, "Segoe UI", Roboto, sans-serif|ui-monospace, "SF Mono", Consolas, monospace`
