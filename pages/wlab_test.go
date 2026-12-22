package pages

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph"
)

// optsTypes maps each widget lab to the options it documents.
var optsTypes = map[string]any{
	"avatargroup":      widgets.AvatarGroupOpts{},
	"conversation":     widgets.ConversationOpts{},
	"dashboardgrid":    widgets.DashboardGridOpts{},
	"expressioneditor": widgets.ExpressionEditorOpts{},
	"filterbar":        widgets.FilterBarOpts{},
	"icon":             widgets.IconOpts{},
	"glyph":            glyph.Opts{},
	"imagegallery":     widgets.ImageGalleryOpts{},
	"lightbox":         widgets.LightboxOpts{},
	"matrixtable":      widgets.MatrixTableOpts{},
	"datagrid":         widgets.DataGridOpts[gridLabRecord]{},
	"nodeeditor":       widgets.NodeEditorOpts{},
	"periodpicker":     widgets.PeriodPickerOpts{},
	"recordrow":        widgets.RecordRowOpts{},
	"reviewqueue":      widgets.ReviewQueueOpts{},
	"rulebuilder":      widgets.RuleBuilderOpts{},
	"statuspipeline":   widgets.StatusPipelineOpts{},
	"flowsteps":        widgets.FlowStepsOpts{},
	"transferlist":     widgets.TransferListOpts{},
	"treeselect":       widgets.TreeSelectOpts{},
	"board":            widgets.BoardOpts[string]{},
	"uploadqueue":      widgets.UploadQueueOpts{},
	"importwizard":     widgets.ImportWizardOpts{},
	"repeater":         widgets.RepeaterOpts[int, allocationDemo]{},
	"editablepanel":    widgets.EditablePanelOpts{},
	"sortablelist":     widgets.SortableListOpts[string]{},
	"splitbutton":      widgets.SplitButtonOpts{},
	"tokenfield":       widgets.TokenFieldOpts{},
	"dialog":           widgets.DialogOpts{}, "drawer": widgets.DrawerOpts{}, "popover": widgets.PopoverOpts{}, "tooltip": widgets.TooltipOpts{},
	"command": widgets.CommandOpts{}, "menu": widgets.MenuOpts{}, "contextmenu": widgets.ContextMenuOpts{}, "menubar": widgets.MenubarOpts{},
	"toolbar": widgets.ToolbarOpts{}, "tabs": widgets.TabsOpts{}, "breadcrumbs": widgets.BreadcrumbsOpts{}, "pagination": widgets.PaginationOpts{},
	"stepper": widgets.StepperOpts{}, "tree": widgets.TreeOpts{}, "form": widgets.FormOpts[gaugeFormRecord]{}, "calendar": widgets.CalendarOpts{},
	"taginput": widgets.TagInputOpts{}, "toaster": widgets.ToasterOpts{}, "spotlight": widgets.SpotlightOpts{}, "alert": widgets.AlertOpts{}, "spinner": widgets.SpinnerOpts{},
	"skeleton": widgets.SkeletonOpts{}, "emptystate": widgets.EmptyOpts{}, "badge": widgets.BadgeOpts{}, "avatar": widgets.AvatarOpts{},
	"table": widgets.TableOpts[reading]{}, "stat": widgets.StatOpts{}, "descriptions": widgets.DescriptionsOpts{}, "timeline": widgets.TimelineOpts{},
	"panel": widgets.PanelOpts{}, "splitpane": widgets.SplitOpts{}, "accordion": widgets.AccordionOpts{},
	"datatable": widgets.DataTableOpts[reading]{}, "list": widgets.ListOpts{}, "showmore": widgets.ShowMoreOpts[string]{}, "virtuallist": widgets.VirtualListOpts{}, "card": widgets.CardOpts{}, "featuregrid": widgets.FeatureGridOpts{},
	"callout": widgets.CalloutOpts{}, "banner": widgets.BannerOpts{}, "statgrid": widgets.StatGridOpts{}, "indexlist": widgets.IndexListOpts{}, "carousel": widgets.CarouselOpts{},
	"hovercard": widgets.HoverCardOpts{}, "filedrop": widgets.FileDropOpts{}, "daterange": widgets.DateRangePickerOpts{}, "modetoggle": widgets.ModeToggleOpts{},
	"copyfield": widgets.CopyFieldOpts{}, "codeblock": widgets.CodeBlockOpts{}, "video": widgets.VideoOpts{}, "embed": widgets.EmbedOpts{}, "navbar": widgets.NavBarOpts{}, "languageswitch": widgets.LanguageSwitchOpts{}, "skiplink": widgets.SkipLinkOpts{},
widgets.SkipLinkOpts{}, "backtotop": widgets.BackToTopOpts{},
	"navrail": widgets.NavRailOpts{}, "bottombar": widgets.BottomBarOpts{}, "footer": widgets.FooterOpts{}, "appshell": widgets.AppShellOpts{}, "hero": widgets.HeroOpts{}, "pageheader": widgets.PageHeaderOpts{},
	"copyfield": widgets.CopyFieldOpts{}, "codeblock": widgets.CodeBlockOpts{}, "video": widgets.VideoOpts{}, "embed": widgets.EmbedOpts{}, "navbar": widgets.NavBarOpts{}, "languageswitch": widgets.LanguageSwitchOpts{}, "skiplink": widgets.SkipLinkOpts{}, "backtotop": widgets.BackToTopOpts{}, "sectionnav": widgets.SectionNavOpts{},
	"navrail": widgets.NavRailOpts{}, "footer": widgets.FooterOpts{}, "appshell": widgets.AppShellOpts{}, "hero": widgets.HeroOpts{}, "pageheader": widgets.PageHeaderOpts{},
	"specsection": widgets.SpecSectionOpts{}, "container": widgets.ContainerOpts{}, "grid": widgets.GridOpts{}, "stack": widgets.StackOpts{}, "divider": widgets.DividerOpts{},
}

// fields lists the exported options of t, looking inside embedded structs but
// leaving out kit.Common, which the API table lists once for everything.
func fields(t reflect.Type) []string {
	var out []string
	for i := range t.NumField() {
		switch f := t.Field(i); {
		case f.Type == reflect.TypeOf(kit.Common{}):
		case f.Anonymous:
			out = append(out, fields(f.Type)...)
		case f.IsExported():
			out = append(out, f.Name)
		}
	}
	return out
}

func TestWidgetAPITablesListEveryOption(t *testing.T) {
	for _, l := range widgetLabs() {
		opts, ok := optsTypes[l.id]
		if !ok {
			t.Errorf("%s: add its options type to optsTypes", l.id)
			continue
		}
		var listed []string
		for _, r := range widgetRef[l.id] {
			listed = append(listed, r.Name)
			if r.Key != "" && l.byKey[r.Key] == nil {
				t.Errorf("%s: row %s names a parameter %q that the lab does not have", l.id, r.Name, r.Key)
			}
		}
		real := fields(reflect.TypeOf(opts))
		for _, f := range real {
			if !slices.Contains(listed, f) {
				t.Errorf("%s: the API table leaves out %s", l.id, f)
			}
		}
		for _, name := range listed {
			// Toast is not an option: it is what Toaster.Show takes.
			if name != "Toast" && !slices.Contains(real, name) {
				t.Errorf("%s: the API table lists %s, which the options do not have", l.id, name)
			}
		}
	}
}

// declared lists the exported names a package's source declares.
func declared(t *testing.T, dir string) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no source in %s: %v", dir, err)
	}
	out := map[string]bool{}
	for _, file := range files {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for name := range f.Scope.Objects {
			out[name] = true
		}
	}
	return out
}

// TestWidgetCodeNamesRealThings keeps the copyable code honest: every widgets
// and kit name it mentions exists, and every field it sets belongs to its type.
func TestWidgetCodeNamesRealThings(t *testing.T) {
	names := map[string]map[string]bool{"widgets": declared(t, "../widgets"), "kit": declared(t, "../kit")}
	types := map[string]reflect.Type{}
	for _, v := range []any{widgets.SurfaceOpts{}, widgets.Action{}, widgets.Command{}, widgets.MenuEntry{}, widgets.BarMenu{}, widgets.ToolItem{}, widgets.Tab{},
		widgets.Crumb{}, widgets.Step{}, widgets.TreeItem{}, widgets.Field{}, widgets.Toast{}, widgets.Description{}, widgets.Moment{}, widgets.Section{},
		widgets.Column[reading]{}, widgets.NavLink{}, widgets.FooterCell{}, widgets.FooterLink{}, widgets.StatItem{}, widgets.ListItem{}, widgets.Slide{},
		widgets.GridItem{}, widgets.NavItem{}, widgets.NavGroup{}, kit.Common{}, kit.Option{}} {
		types[reflect.TypeOf(v).Name()] = reflect.TypeOf(v)
	}
	for _, v := range optsTypes {
		types[reflect.TypeOf(v).Name()] = reflect.TypeOf(v)
	}
	// Generic names carry their type argument.
	for name, typ := range types {
		if i := strings.IndexByte(name, '['); i > 0 {
			types[name[:i]] = typ
		}
	}
	named := func(e ast.Expr) (reflect.Type, bool) {
		if ix, ok := e.(*ast.IndexExpr); ok {
			e = ix.X
		}
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			return nil, false
		}
		typ, ok := types[sel.Sel.Name]
		return typ, ok
	}
	for _, l := range widgetLabs() {
		for _, p := range l.params {
			if p.kind == pFlag {
				p.on.Set(true)
			}
		}
		variants := []map[string]string{{}}
		for _, p := range l.params {
			if p.kind == pChoice {
				for _, o := range p.opts {
					variants = append(variants, map[string]string{p.key: o.Value})
				}
			}
		}
		for _, v := range variants {
			before := map[string]string{}
			for key, value := range v {
				before[key] = l.byKey[key].str.Peek()
				l.byKey[key].str.Set(value)
			}
			code := l.code(rx.Untracked(), l)
			file, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}\n", 0)
			if err != nil {
				t.Fatalf("%s %v: %v\n%s", l.id, v, err, code)
			}
			check := func(lit *ast.CompositeLit, typ reflect.Type) {
				for _, e := range lit.Elts {
					kv, ok := e.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, ok := kv.Key.(*ast.Ident)
					if !ok {
						continue
					}
					if _, has := typ.FieldByName(key.Name); !has {
						t.Errorf("%s %v: %s has no field %s\n%s", l.id, v, typ.Name(), key.Name, code)
					}
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.SelectorExpr:
					if pkg, ok := n.X.(*ast.Ident); ok && names[pkg.Name] != nil && !names[pkg.Name][n.Sel.Name] {
						t.Errorf("%s %v: %s.%s does not exist\n%s", l.id, v, pkg.Name, n.Sel.Name, code)
					}
				case *ast.CompositeLit:
					if typ, ok := named(n.Type); ok {
						check(n, typ)
					}
					if list, ok := n.Type.(*ast.ArrayType); ok {
						if typ, ok := named(list.Elt); ok {
							for _, e := range n.Elts {
								if lit, ok := e.(*ast.CompositeLit); ok && lit.Type == nil {
									check(lit, typ)
								}
							}
						}
					}
				}
				return true
			})
			for key, value := range before {
				l.byKey[key].str.Set(value)
			}
		}
	}
}
