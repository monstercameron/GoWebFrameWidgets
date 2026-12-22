package pages

// videoRef documents widgets.VideoOpts, which carries the Common options too.
var videoRef = []refRow{
	{"Src", "string", "none", "The file to play. Use Sources for the same video in more formats; the browser picks the first it can play.", ""},
	{"Sources", "[]widgets.VideoSource", "none", "The same video in several formats: Src and MIME Type of each.", ""},
	{"Poster", "string", "none", "An image shown before the video plays. Unsafe URLs are dropped.", "poster"},
	{"Tracks", "[]widgets.VideoTrack", "none", "WebVTT files: Src, Lang, Label, Kind (captions by default), Default.", "captions"},
	{"Aspect", "widgets.VideoAspect", "Aspect16x9", "Aspect16x9, Aspect9x16 (limited in height to fit the screen), Aspect1x1 or Aspect4x3.", "aspect"},
	{"Title", "kit.Text", "required", "The player's accessible name.", "title"},
	{"Loop", "bool", "false", "Starts again when it ends.", "loop"},
	{"Muted", "bool", "false", "Starts with the sound off.", "muted"},
	{"OnPlay", "func()", "nil", "The video started playing.", "onPlay"},
	{"OnPause", "func()", "nil", "The video was paused.", "onPause"},
	{"OnEnded", "func()", "nil", "The video reached its end.", "onEnded"},
}

// embedRef documents widgets.EmbedOpts, which carries the Common options too.
var embedRef = []refRow{
	{"Provider", "widgets.EmbedProvider", "required", "widgets.YouTube or widgets.Vimeo.", "provider"},
	{"ID", "string", "required", "The video's ID: 11 characters for YouTube, digits for Vimeo. Anything else is refused.", "id"},
	{"Start", "int", "0", "Seconds into the video at which playing starts.", "start"},
	{"Title", "kit.Text", "none", "What the video is. The play link reads \"Play {Title}, from {provider}\".", "title"},
	{"Poster", "string", "none", "An image of the video, best served from your own site so the page makes no request to the provider. Empty shows a plain panel.", "poster"},
	{"Vertical", "bool", "false", "A 9:16 frame, for vertical video.", "vertical"},
	{"OnPlay", "func()", "nil", "The reader pressed play, and the provider's player replaces the link.", "onPlay"},
}
