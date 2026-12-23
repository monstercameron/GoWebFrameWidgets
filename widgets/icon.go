package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// IconName selects a built-in, current-colour SVG symbol.
type IconName string

// The symbols available to Icon.
const (
	IconArrowLeft  IconName = "arrow-left"
	IconArrowRight IconName = "arrow-right"
	IconCheck      IconName = "check"
	IconClose      IconName = "close"
	IconClock      IconName = "clock"
	IconCloud      IconName = "cloud"
	IconCloudOff   IconName = "cloud-off"
	IconDevice     IconName = "device"
	IconInfo       IconName = "info"
	IconMenu       IconName = "menu"
	IconRefresh    IconName = "refresh"
	IconSearch     IconName = "search"
	IconWarning    IconName = "warning"
)

// iconNames are the names of the built-in symbols.
var iconNames = []IconName{IconArrowLeft, IconArrowRight, IconCheck, IconClose, IconClock, IconCloud, IconCloudOff,
	IconDevice, IconInfo, IconMenu, IconRefresh, IconSearch, IconWarning}

// checkGlyph warns about the name of a drawn icon in an Icon field that is drawn as
// text: string(IconCheck) would put the word "check" on the page.
func checkGlyph(s string) {
	if ds.Dev && slices.Contains(iconNames, IconName(s)) {
		ds.Warn("widgets: Icon " + strconv.Quote(s) + " is drawn as that word, because the field takes a glyph such as \u2713; draw it with widgets.Icon in Leading.")
	}
}

// IconOpts parameterises Icon. Give Label for a named image, or set Decorative
// when it accompanies text or an already named control.
type IconOpts struct {
	kit.Common
	Name       IconName
	Label      kit.Text
	Decorative bool
	MirrorRTL  bool
}

var iconStyle = ds.Lazy{Build: func() css.Sheet {
	return kit.SizedSheet(css.Decls("display: inline-block; flex: none; width: var(--c-icon); height: var(--c-icon); color: currentColor; vertical-align: middle"),
		css.AttrSel(`[data-mirror-rtl="true"]`, css.Decls("transform: scaleX(-1)")))
}}

// Icon renders a compact SVG without raw markup or external assets. It inherits
// its colour and size from the surrounding control; directional symbols can be
// mirrored in right-to-left locales.
func Icon(ctx context.Context, o IconOpts) h.Node {
	if o.Name == "" {
		o.Name = IconInfo
	}
	switch o.Name {
	case IconArrowLeft:
		return ArrowLeftIcon(ctx, o)
	case IconArrowRight:
		return ArrowRightIcon(ctx, o)
	case IconCheck:
		return CheckIcon(ctx, o)
	case IconClose:
		return CloseIcon(ctx, o)
	case IconClock:
		return ClockIcon(ctx, o)
	case IconCloud:
		return CloudIcon(ctx, o)
	case IconCloudOff:
		return CloudOffIcon(ctx, o)
	case IconDevice:
		return DeviceIcon(ctx, o)
	case IconInfo:
		return InfoIcon(ctx, o)
	case IconMenu:
		return MenuIcon(ctx, o)
	case IconRefresh:
		return RefreshIcon(ctx, o)
	case IconSearch:
		return SearchIcon(ctx, o)
	case IconWarning:
		return WarningIcon(ctx, o)
	default:
		if ds.Dev {
			warn("Icon", o.Common, []string{"Name is not a built-in IconName"})
		}
		return iconNode(ctx, o)
	}
}

func iconNode(ctx context.Context, o IconOpts, shape ...h.Item) h.Node {
	if ds.Dev && !o.Decorative && o.Label.Zero() {
		warn("Icon", o.Common, []string{"set Label for a named image or Decorative for an icon beside a named control"})
	}
	items := []h.Item{iconStyle.Sheet(), o.SizeAttr(), h.Attr("data-icon", string(o.Name)), h.Attr("viewBox", "0 0 24 24"), h.Attr("fill", "none"), h.Attr("stroke", "currentColor"), h.Attr("stroke-width", "2"), h.Attr("stroke-linecap", "round"), h.Attr("stroke-linejoin", "round"), h.Attr("focusable", "false")}
	if o.MirrorRTL {
		locale := i18n.Locale(ctx)
		items = append(items, h.BindAttr("data-mirror-rtl", flag(func(t *rx.Track) bool { return i18n.Dir(locale(t)) == "rtl" })))
	}
	if o.Decorative || o.Label.Zero() {
		items = append(items, h.Aria("hidden", "true"))
	} else {
		items = append(items, h.Role("img"), o.Label.Attr(ctx, "aria-label"))
	}
	if o.ID != "" {
		items = append(items, h.ID(o.ID))
	}
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	items = append(items, shape...)
	return o.Themed(h.Elem("svg", items...), false)
}

func iconPath(d string) h.Item { return h.Elem("path", h.Attr("d", d)) }

// ArrowLeftIcon builds only the left arrow SVG and its shared accessible wrapper.
func ArrowLeftIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconArrowLeft
	return iconNode(ctx, o, iconPath("M19 12H5 M12 19l-7-7 7-7"))
}

// ArrowRightIcon builds only the right arrow SVG and its shared accessible wrapper.
func ArrowRightIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconArrowRight
	return iconNode(ctx, o, iconPath("M5 12h14 M12 5l7 7-7 7"))
}

// CheckIcon builds only the check SVG and its shared accessible wrapper.
func CheckIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconCheck
	return iconNode(ctx, o, iconPath("m5 12 4 4L19 6"))
}

// CloseIcon builds only the close SVG and its shared accessible wrapper.
func CloseIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconClose
	return iconNode(ctx, o, iconPath("M18 6 6 18 M6 6l12 12"))
}

// ClockIcon builds only the clock SVG and its shared accessible wrapper.
func ClockIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconClock
	return iconNode(ctx, o, h.Elem("circle", h.Attr("cx", "12"), h.Attr("cy", "12"), h.Attr("r", "9")), iconPath("M12 7v5l3 2"))
}

// CloudIcon builds only the cloud SVG and its shared accessible wrapper.
func CloudIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconCloud
	return iconNode(ctx, o, iconPath("M7 18h10a4 4 0 0 0 .4-8A6 6 0 0 0 6 9a4.5 4.5 0 0 0 1 9Z"))
}

// CloudOffIcon builds only the disconnected cloud SVG and its shared accessible wrapper.
func CloudOffIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconCloudOff
	return iconNode(ctx, o, iconPath("m3 3 18 18 M10 6.3A6 6 0 0 1 17.4 10a4 4 0 0 1-.4 8H8a4.5 4.5 0 0 1-3.5-7.3"))
}

// DeviceIcon builds only the device SVG and its shared accessible wrapper.
func DeviceIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconDevice
	return iconNode(ctx, o, h.Elem("rect", h.Attr("x", "5"), h.Attr("y", "2"), h.Attr("width", "14"), h.Attr("height", "20"), h.Attr("rx", "2")), iconPath("M11 18h2"))
}

// InfoIcon builds only the information SVG and its shared accessible wrapper.
func InfoIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconInfo
	return iconNode(ctx, o, h.Elem("circle", h.Attr("cx", "12"), h.Attr("cy", "12"), h.Attr("r", "10")), iconPath("M12 11v5 M12 8h.01"))
}

// MenuIcon builds only the menu SVG and its shared accessible wrapper.
func MenuIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconMenu
	return iconNode(ctx, o, iconPath("M4 6h16 M4 12h16 M4 18h16"))
}

// RefreshIcon builds only the refresh SVG and its shared accessible wrapper.
func RefreshIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconRefresh
	return iconNode(ctx, o, iconPath("M20 7v5h-5 M4 17v-5h5 M5.6 9A7 7 0 0 1 18 6l2 6 M4 12l2 6a7 7 0 0 0 12.4-3"))
}

// SearchIcon builds only the search SVG and its shared accessible wrapper.
func SearchIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconSearch
	return iconNode(ctx, o, h.Elem("circle", h.Attr("cx", "11"), h.Attr("cy", "11"), h.Attr("r", "7")), iconPath("m20 20-4-4"))
}

// WarningIcon builds only the warning SVG and its shared accessible wrapper.
func WarningIcon(ctx context.Context, o IconOpts) h.Node {
	o.Name = IconWarning
	return iconNode(ctx, o, iconPath("M10.3 3.9 2.7 17a2 2 0 0 0 1.7 3h15.2a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0Z M12 9v4 M12 17h.01"))
}
