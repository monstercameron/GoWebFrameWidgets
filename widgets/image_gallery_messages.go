package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() {
	kit.Fallback("wg.gallery.", func(string) map[string]string { return ImageGalleryCatalog("en") })
}

// ImageGalleryCatalog returns the image gallery strings for en, es or ar.
// Merge it into the application catalogue to localize the gallery controls.
func ImageGalleryCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.gallery.label": "Galería de imágenes", "wg.gallery.title": "Vista de imagen", "wg.gallery.close": "Cerrar la vista de imagen", "wg.gallery.failed": "No se pudo cargar la imagen", "wg.gallery.empty": "No hay imágenes para mostrar", "wg.gallery.position": "Imagen {n} de {total}", "wg.gallery.previous": "Imagen anterior", "wg.gallery.next": "Imagen siguiente", "wg.gallery.open": "Abrir imagen",
		}
	case "ar":
		return map[string]string{
			"wg.gallery.label": "معرض الصور", "wg.gallery.title": "عرض الصورة", "wg.gallery.close": "إغلاق عرض الصورة", "wg.gallery.failed": "تعذر تحميل الصورة", "wg.gallery.empty": "لا توجد صور لعرضها", "wg.gallery.position": "الصورة {n} من {total}", "wg.gallery.previous": "الصورة السابقة", "wg.gallery.next": "الصورة التالية", "wg.gallery.open": "فتح الصورة",
		}
	default:
		return map[string]string{
			"wg.gallery.label": "Image gallery", "wg.gallery.title": "Image viewer", "wg.gallery.close": "Close image viewer", "wg.gallery.failed": "Image could not be loaded", "wg.gallery.empty": "There are no images to show", "wg.gallery.position": "Image {n} of {total}", "wg.gallery.previous": "Previous image", "wg.gallery.next": "Next image", "wg.gallery.open": "Open image",
		}
	}
}
