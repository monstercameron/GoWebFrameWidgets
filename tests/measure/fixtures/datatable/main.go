//go:build js && wasm

package main

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type row struct {
	ID    string
	Label string
}

func main() {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return widgets.DataTable(ctx, widgets.DataTableOpts[row]{
			Title: kit.Lit("Records"),
			Rows:  nil,
			Key:   func(r row) string { return r.ID },
			Columns: []widgets.Column[row]{{
				ID: "label", Title: kit.Lit("Label"), Value: func(r row) string { return r.Label },
			}},
		})
	})
	_ = app.New(mux).Mount("#app")
}
