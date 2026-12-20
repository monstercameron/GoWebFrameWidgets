package widgets

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// avatarGroupMessages returns the localized accessible label for overflow.
func avatarGroupMessages(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.avatar-group.more": "Mostrar {count} miembros más", "wg.badge.remove-count": "Quitar las {count} notificaciones"}
	case "ar":
		return map[string]string{"wg.avatar-group.more": "إظهار {count} إشعارات", "wg.badge.remove-count": "إزالة {count} من الإشعارات"}
	default:
		return map[string]string{"wg.avatar-group.more": "Show {count} more members", "wg.badge.remove-count": "Remove {count} notifications"}
	}
}

func localizedCount(ctx context.Context, key string, count rx.Getter[int]) rx.Getter[string] {
	locale := i18n.Locale(ctx)
	return func(t *rx.Track) string {
		lang := locale(t)
		n := count(t)
		value := i18n.T(ctx, key, i18n.Int("count", n))
		if value == key {
			value = strings.ReplaceAll(avatarGroupMessages(lang)[key], "{count}", strconv.Itoa(n))
		}
		return value
	}
}
