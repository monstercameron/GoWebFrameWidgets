package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() {
	kit.Fallback("wg.conversation.", ConversationCatalog)
}

// ConversationCatalog returns translated labels used by Conversation.
func ConversationCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.conversation.label":       "Conversación",
			"wg.conversation.assistant":   "Asistente",
			"wg.conversation.more":        "Más acciones",
			"wg.conversation.system":      "Sistema",
			"wg.conversation.user":        "Tú",
			"wg.conversation.cancel":      "Detener respuesta",
			"wg.conversation.cancelled":   "Respuesta detenida",
			"wg.conversation.latest":      "Ir al mensaje más reciente",
			"wg.conversation.placeholder": "Escribe un mensaje",
			"wg.conversation.remove":      "Quitar {item}",
			"wg.conversation.retry":       "Reintentar",
			"wg.conversation.send":        "Enviar mensaje",
			"wg.conversation.streaming":   "Generando respuesta",
		}
	case "ar":
		return map[string]string{
			"wg.conversation.label":       "محادثة",
			"wg.conversation.assistant":   "المساعد",
			"wg.conversation.more":        "إجراءات أخرى",
			"wg.conversation.system":      "النظام",
			"wg.conversation.user":        "أنت",
			"wg.conversation.cancel":      "إيقاف الرد",
			"wg.conversation.cancelled":   "تم إيقاف الرد",
			"wg.conversation.latest":      "انتقل إلى أحدث رسالة",
			"wg.conversation.placeholder": "اكتب رسالة",
			"wg.conversation.remove":      "إزالة {item}",
			"wg.conversation.retry":       "إعادة المحاولة",
			"wg.conversation.send":        "إرسال الرسالة",
			"wg.conversation.streaming":   "جارٍ إنشاء الرد",
		}
	default:
		return map[string]string{
			"wg.conversation.label":       "Conversation",
			"wg.conversation.assistant":   "Assistant",
			"wg.conversation.more":        "More actions",
			"wg.conversation.system":      "System",
			"wg.conversation.user":        "You",
			"wg.conversation.cancel":      "Stop response",
			"wg.conversation.cancelled":   "Response stopped",
			"wg.conversation.latest":      "Go to latest message",
			"wg.conversation.placeholder": "Write a message",
			"wg.conversation.remove":      "Remove {item}",
			"wg.conversation.retry":       "Retry response",
			"wg.conversation.send":        "Send message",
			"wg.conversation.streaming":   "Generating response",
		}
	}
}
