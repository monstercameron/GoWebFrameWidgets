package widgets

// UploadQueueCatalog returns the UploadQueue strings for en, es or ar.
func UploadQueueCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.upload.choose": "Elegir archivos", "wg.upload.start": "Iniciar archivos en cola", "wg.upload.cancel": "Cancelar archivo", "wg.upload.retry": "Reintentar archivo", "wg.upload.status.queued": "En cola", "wg.upload.status.running": "En curso", "wg.upload.status.succeeded": "Completado", "wg.upload.status.failed": "Fallido", "wg.upload.status.canceled": "Cancelado"}
	case "ar":
		return map[string]string{"wg.upload.choose": "اختيار الملفات", "wg.upload.start": "بدء الملفات في قائمة الانتظار", "wg.upload.cancel": "إلغاء الملف", "wg.upload.retry": "إعادة محاولة الملف", "wg.upload.status.queued": "في قائمة الانتظار", "wg.upload.status.running": "قيد التنفيذ", "wg.upload.status.succeeded": "اكتمل", "wg.upload.status.failed": "فشل", "wg.upload.status.canceled": "أُلغي"}
	default:
		return map[string]string{"wg.upload.choose": "Choose files", "wg.upload.start": "Start queued files", "wg.upload.cancel": "Cancel file", "wg.upload.retry": "Retry file", "wg.upload.status.queued": "Queued", "wg.upload.status.running": "In progress", "wg.upload.status.succeeded": "Complete", "wg.upload.status.failed": "Failed", "wg.upload.status.canceled": "Canceled"}
	}
}
