package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() {
	kit.Fallback("wg.lightbox.", func(string) map[string]string { return LightboxCatalog("en") })
}

// LightboxCatalog returns the lightbox strings for en, es or ar. The viewer's
// other labels are the image gallery's, so they are not repeated here.
func LightboxCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.lightbox.loading": "Cargando la imagen"}
	case "ar":
		return map[string]string{"wg.lightbox.loading": "جارٍ تحميل الصورة"}
	default:
		return map[string]string{"wg.lightbox.loading": "Loading the picture"}
	}
}
