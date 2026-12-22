package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() { kit.Fallback("wg.video.", VideoCatalog) }

// VideoCatalog returns the Video strings for English, Spanish or Arabic.
func VideoCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.video.download": "Descargar el vídeo"}
	case "ar":
		return map[string]string{"wg.video.download": "تنزيل الفيديو"}
	default:
		return map[string]string{"wg.video.download": "Download the video"}
	}
}

func init() { kit.Fallback("wg.embed.", EmbedCatalog) }

// EmbedCatalog returns the Embed strings for English, Spanish or Arabic.
func EmbedCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.embed.play":         "Reproducir {title}, desde {provider}",
			"wg.embed.playuntitled": "Reproducir vídeo, desde {provider}",
			"wg.embed.frame":        "Vídeo de {provider}",
			"wg.embed.unavailable":  "Este vídeo no se puede mostrar",
		}
	case "ar":
		return map[string]string{
			"wg.embed.play":         "تشغيل {title} من {provider}",
			"wg.embed.playuntitled": "تشغيل الفيديو من {provider}",
			"wg.embed.frame":        "فيديو من {provider}",
			"wg.embed.unavailable":  "لا يمكن عرض هذا الفيديو",
		}
	default:
		return map[string]string{
			"wg.embed.play":         "Play {title}, from {provider}",
			"wg.embed.playuntitled": "Play video, from {provider}",
			"wg.embed.frame":        "Video from {provider}",
			"wg.embed.unavailable":  "This video cannot be shown",
		}
	}
}
