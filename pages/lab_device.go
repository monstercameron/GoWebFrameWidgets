package pages

import (
	"context"
	"errors"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// devicePicture is a picture the visitor picks from their own device, for the
// labs that show an h.PreviewURL.
type devicePicture struct {
	file *rx.Signal[[]device.File]
	url  *rx.Signal[h.PreviewURL]
}

// newDevicePicture keeps the URL of the picked file. The effect's own scope owns
// it, so picking another file, or leaving the lab, revokes it.
func newDevicePicture(ctx context.Context) *devicePicture {
	p := &devicePicture{file: rx.NewEqual[[]device.File](nil, func(_, _ []device.File) bool { return false }), url: rx.New(h.PreviewURL{})}
	rx.Effect(ctx, func(ctx context.Context, t *rx.Track) {
		var url h.PreviewURL
		if files := p.file.Get(t); len(files) > 0 {
			url = files[0].PreviewURL(ctx)
		}
		p.url.Set(url)
	})
	return p
}

// load makes the URL when a viewer asks for it, in the viewer's scope.
func (p *devicePicture) load(ctx context.Context) (h.PreviewURL, error) {
	files := p.file.Peek()
	if len(files) == 0 {
		return h.PreviewURL{}, errors.New("no picture was chosen")
	}
	return files[0].PreviewURL(ctx), nil
}

// field is the file picker beside the demo.
func (p *devicePicture) field(ctx context.Context, id string) h.Node {
	return kit.FileField(ctx, kit.FileFieldOpts{Common: kit.Common{ID: id}, Label: kit.Lit("Picture from your device"), Accept: "image/*", OnFiles: p.file.Set})
}

// The start of the generated code that shows a picture from the device: the
// chosen file, then the URL the application owns, the function a viewer calls,
// or both.
const (
	deviceFileCode = `// The server needs app.WithImagePreviews(), or the browser blocks the picture.
file := rx.New[*device.File](nil) // set it from kit.FileFieldOpts.OnFiles
`
	devicePictureCode = `picture := rx.New(h.PreviewURL{})
rx.Effect(ctx, func(ctx context.Context, t *rx.Track) {
	var url h.PreviewURL
	if f := file.Get(t); f != nil {
		url = f.PreviewURL(ctx) // revoked when file changes or the page is left
	}
	picture.Set(url)
})
`
	deviceLoadCode = `load := func(ctx context.Context) (h.PreviewURL, error) {
	f := file.Peek()
	if f == nil {
		return h.PreviewURL{}, errors.New("no picture was chosen")
	}
	return f.PreviewURL(ctx), nil // the viewer revokes it
}
`
)
