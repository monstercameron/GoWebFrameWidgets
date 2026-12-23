//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestFileDropDefaultPromptMatchesMultiple(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		cat := Catalog(locale)
		if cat["wg.drop.prompt-one"] == "" {
			t.Errorf("locale %q missing wg.drop.prompt-one", locale)
		}
		if cat["wg.drop.prompt-one"] == cat["wg.drop.prompt"] {
			t.Errorf("locale %q singular and plural FileDrop prompts match: %q", locale, cat["wg.drop.prompt"])
		}
	}
	bundle := i18n.NewBundle("en")
	bundle.AddCatalog("en", i18n.Catalog{Messages: Catalog("en")})
	single := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithBundle(ctx, bundle)
		return FileDrop(ctx, FileDropOpts{Common: kit.Common{ID: "one"}, Title: kit.Lit("Photo")})
	})
	if got := single.QueryAll("#one-prompt")[0].Text(); got != Catalog("en")["wg.drop.prompt-one"] {
		t.Errorf("single prompt = %q, want %q", got, Catalog("en")["wg.drop.prompt-one"])
	}
	many := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithBundle(ctx, bundle)
		return FileDrop(ctx, FileDropOpts{Common: kit.Common{ID: "many"}, Title: kit.Lit("Photos"), Multiple: true})
	})
	if got := many.QueryAll("#many-prompt")[0].Text(); got != Catalog("en")["wg.drop.prompt"] {
		t.Errorf("multiple prompt = %q, want %q", got, Catalog("en")["wg.drop.prompt"])
	}
	if !strings.Contains(many.HTML(), "multiple") {
		t.Errorf("expected multiple attribute when Multiple is true")
	}
}
