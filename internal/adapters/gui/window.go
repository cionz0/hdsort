package gui

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	gioapp "gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/cionz0/hdsort/assets/icon"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

// Deps is every port the window calls. The composition root fills it.
type Deps struct {
	Pick    interface{ Pick() (string, error) }
	Launch  app.Launcher
	Walk    app.Walker
	Files   app.FileReader
	ID      app.Identifier
	Similar app.Similarizer
	Library app.LibraryRepository
	Trash   app.Trasher
	Disk    app.Relocator
	DataDir string
	Version string
	Built   string
}

// Run opens the review window and blocks until it closes.
// app.Main runs on the calling goroutine, which must be the process main.
func Run(d Deps) error {
	w := new(gioapp.Window)
	w.Option(gioapp.Title("hdsort"), gioapp.Size(unit.Dp(960), unit.Dp(720)))
	ui := newUI(d, w)
	installAboutMenu(func() {
		app.RequestAbout(ui.openAbout)
	})
	go func() {
		err := ui.loop(w)
		if err != nil {
			fmt.Fprintf(os.Stderr, "hdsort: %s\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	gioapp.Main()
	return nil
}

type choiceButtons struct {
	launch             widget.Clickable
	choice             widget.Enum
	keep, del, skipHit widget.Clickable
}

type rowButtons struct {
	open, skip, apply widget.Clickable
}

type outlineButtons struct {
	disclosure, name widget.Clickable
}

type ui struct {
	deps Deps
	win  *gioapp.Window
	th   *material.Theme

	pick, start, dry, apply widget.Clickable
	exactOnly               widget.Bool
	fileConfirms            map[string]*widget.Clickable
	list                    widget.List
	copies                  widget.List
	clicks                  map[string]*choiceButtons
	rows                    map[string]*rowButtons
	outline                 map[string]*outlineButtons
	toolClick               map[string]*widget.Clickable
	groupCompare            map[string]*widget.Clickable
	back                    widget.Clickable
	folderTrash             widget.Clickable
	keepScan                widget.Clickable
	rememberOriginals       widget.Clickable
	stopOriginals           widget.Clickable
	aboutBtn                widget.Clickable
	copyInfo                widget.Clickable
	checkUpdate             widget.Clickable
	downloadUpdate          widget.Clickable
	closeAbout              widget.Clickable
	suggestList             widget.List
	emptyList               widget.List
	tempList                widget.List
	brokenList              widget.List
	moveList                widget.List
	arrangeType             widget.Clickable
	suggestTrash            map[string]*widget.Clickable
	moveConfirm             map[string]*widget.Clickable
	spaceOrder              widget.Enum
	spaceShow               widget.Editor
	spaceMin                widget.Editor
	spaceAge                widget.Editor

	mu           sync.Mutex
	root         string
	scanning     bool
	applying     string
	applyBusy    bool
	drying       bool
	note         string
	warnings     [][]string
	confirmed    [][]string
	applyWaiting bool
	view         app.ScanView
	board        app.FolderBoard
	review       app.ReviewModel
	session      domain.Session
	files        []domain.FileRef
	totals       map[string]int64
	remembered   []string
	emptyDirs    []string
	broken       []domain.FileRef
	selected     string
	selectedDir  string
	toolName     string
	compareKey   string
	expanded     map[string]bool
	thumbs       map[string]image.Image
	palette      app.Palette
	themeAt      time.Time
	ops          op.Ops
	aboutWin     *gioapp.Window
	offer        app.ReleaseOffer
	notice       string
	updateBusy   bool
	appIcon      paint.ImageOp
	hasIcon      bool
}

func newUI(d Deps, w *gioapp.Window) *ui {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	appearance, colors := readSystem()
	ui := &ui{
		deps:         d,
		win:          w,
		th:           th,
		list:         widget.List{List: layout.List{Axis: layout.Vertical}},
		copies:       widget.List{List: layout.List{Axis: layout.Horizontal}},
		clicks:       map[string]*choiceButtons{},
		rows:         map[string]*rowButtons{},
		fileConfirms: map[string]*widget.Clickable{},
		outline:      map[string]*outlineButtons{},
		toolClick:    map[string]*widget.Clickable{},
		groupCompare: map[string]*widget.Clickable{},
		toolName:     app.ReviewTools()[0].Name,
		expanded:     map[string]bool{},
		thumbs:       map[string]image.Image{},
		palette:      paintTheme(th, appearance, colors),
		suggestList:  widget.List{List: layout.List{Axis: layout.Vertical}},
		emptyList:    widget.List{List: layout.List{Axis: layout.Vertical}},
		tempList:     widget.List{List: layout.List{Axis: layout.Vertical}},
		brokenList:   widget.List{List: layout.List{Axis: layout.Vertical}},
		moveList:     widget.List{List: layout.List{Axis: layout.Vertical}},
	}
	ui.spaceShow.SingleLine = true
	ui.spaceShow.SetText("20")
	ui.spaceMin.SingleLine = true
	ui.spaceMin.SetText("0")
	ui.spaceAge.SingleLine = true
	ui.spaceAge.SetText("0")
	ui.spaceOrder.Value = app.OrderDefault
	if img, err := png.Decode(bytes.NewReader(icon.PNG)); err == nil {
		ui.appIcon = paint.NewImageOp(img)
		ui.hasIcon = true
	}
	return ui
}

func (u *ui) loop(w *gioapp.Window) error {
	for {
		switch e := w.Event().(type) {
		case gioapp.DestroyEvent:
			return e.Err
		case gioapp.FrameEvent:
			gtx := gioapp.NewContext(&u.ops, e)
			u.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (u *ui) buttons(path string) *choiceButtons {
	b, ok := u.clicks[path]
	if !ok {
		b = &choiceButtons{}
		u.clicks[path] = b
	}
	return b
}

func (u *ui) layout(gtx layout.Context) layout.Dimensions {
	u.refreshTheme()
	u.mu.Lock()
	slot := app.SlotFrom(u.root, u.view, u.applying)
	if u.drying {
		slot.DryDisabled = true
	}
	if u.applyBusy && u.applying == "" {
		slot.ApplyDisabled = true
		if slot.Label == "" {
			slot.Label = "Apply"
		}
	}
	rows := append([]app.FolderRow(nil), u.board.Rows...)
	files := append([]domain.FileRef(nil), u.files...)
	emptyDirs := append([]string(nil), u.emptyDirs...)
	broken := append([]domain.FileRef(nil), u.broken...)
	moves := append([]domain.LayoutMove(nil), u.session.Moves...)
	totals := copyTotals(u.totals)
	exact := append([]domain.ExactGroup(nil), u.session.Exact...)
	similar := append([]domain.SimilarGroup(nil), u.session.Similar...)
	originals := append(append([]string(nil), u.remembered...), u.session.Originals...)
	decisions := append([]domain.Decision(nil), u.session.Decisions...)
	note, banner, selected, selectedDir, root := u.note, u.review.Banner, u.selected, u.selectedDir, u.root
	toolName, compareKey := u.toolName, u.compareKey
	scanning := u.scanning
	trashBusy := u.applying != ""
	warnings := cloneGroups(u.warnings)
	confirmed := cloneGroups(u.confirmed)
	scanned := u.view.Total > 0 || u.view.Done > 0
	u.mu.Unlock()
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
	if !slot.Determinate && (slot.StartDisabled || slot.ApplyDisabled) {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(100 * time.Millisecond)})
	}
	paint.Fill(gtx.Ops, u.palette.Background)
	if u.pick.Clicked(gtx) {
		u.choose()
	}
	if !slot.StartDisabled && u.start.Clicked(gtx) {
		u.begin()
	}
	if !slot.DryDisabled && u.dry.Clicked(gtx) {
		u.dryRun()
	}
	if !slot.ApplyDisabled && u.apply.Clicked(gtx) {
		u.applyPlan()
	}
	if u.aboutBtn.Clicked(gtx) {
		u.openAbout()
	}
	return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(material.H6(u.th, "hdsort").Layout),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(material.CheckBox(u.th, &u.exactOnly, "Exact duplicates only").Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(u.quietButton(&u.pick, "Choose folder")),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(u.quietButton(&u.aboutBtn, "About")),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Flexed(1, u.hint(u.labelRoot())),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return u.body(gtx, rows, files, totals, exact, similar, originals, decisions, emptyDirs, broken, moves, note, banner, selected, selectedDir, root, toolName, compareKey, scanned, scanning, trashBusy, warnings, confirmed)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return u.actionRow(gtx, slot)
			}),
		)
	})
}

func (u *ui) refreshTheme() {
	if !u.themeAt.IsZero() && time.Since(u.themeAt) < time.Second {
		return
	}
	u.themeAt = time.Now()
	appearance, colors := readSystem()
	next := paintTheme(u.th, appearance, colors)
	if next != u.palette {
		u.palette = next
		u.win.Invalidate()
	}
}

func (u *ui) actionRow(gtx layout.Context, slot app.ActionSlot) layout.Dimensions {
	frac := slot.Fraction
	if !slot.Determinate && (slot.StartDisabled || slot.ApplyDisabled) {
		frac = float32(time.Now().UnixMilli()%800) / 800
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(u.command(gtx, &u.start, "Start scan", slot.StartDisabled, false)),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			bar := material.ProgressBar(u.th, frac)
			bar.Color = u.palette.Accent
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(u.hint(slot.Label)),
				layout.Rigid(bar.Layout),
			)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Rigid(u.command(gtx, &u.dry, "Dry run", slot.DryDisabled, false)),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Rigid(u.command(gtx, &u.apply, "Apply", slot.ApplyDisabled, true)),
	)
}

func (u *ui) command(gtx layout.Context, click *widget.Clickable, label string, disabled, accent bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if disabled {
			gtx = gtx.Disabled()
		}
		if accent {
			return u.accentButton(click, label)(gtx)
		}
		return u.quietButton(click, label)(gtx)
	}
}

func (u *ui) quietButton(click *widget.Clickable, label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		btn := material.Button(u.th, click, label)
		btn.Background = u.palette.Control
		btn.Color = u.palette.Text
		btn.CornerRadius = unit.Dp(8)
		return widget.Border{
			Color:        u.palette.Separator,
			CornerRadius: unit.Dp(8),
			Width:        unit.Dp(1),
		}.Layout(gtx, btn.Layout)
	}
}

func (u *ui) accentButton(click *widget.Clickable, label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		btn := material.Button(u.th, click, label)
		btn.Background = u.palette.Accent
		btn.Color = u.palette.OnAccent
		btn.CornerRadius = unit.Dp(8)
		return btn.Layout(gtx)
	}
}

func (u *ui) hint(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		label := material.Body2(u.th, text)
		label.Color = u.palette.Secondary
		return label.Layout(gtx)
	}
}

func (u *ui) fill(c color.NRGBA, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		macro := op.Record(gtx.Ops)
		dims := w(gtx)
		call := macro.Stop()
		defer clip.Rect(image.Rectangle{Max: dims.Size}).Push(gtx.Ops).Pop()
		paint.ColorOp{Color: c}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		call.Add(gtx.Ops)
		return dims
	}
}

func (u *ui) labelRoot() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.root == "" {
		return "No folder chosen"
	}
	return u.root
}

func (u *ui) rowButtons(key string) *rowButtons {
	b, ok := u.rows[key]
	if !ok {
		b = &rowButtons{}
		u.rows[key] = b
	}
	return b
}

func (u *ui) body(gtx layout.Context, rows []app.FolderRow, files []domain.FileRef, totals map[string]int64, exact []domain.ExactGroup, similar []domain.SimilarGroup, originals []string, decisions []domain.Decision, emptyDirs []string, broken []domain.FileRef, moves []domain.LayoutMove, note, banner, selected, selectedDir, root, toolName, compareKey string, scanned, scanning, trashBusy bool, warnings, confirmed [][]string) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if note == "" {
				return layout.Dimensions{}
			}
			return u.noteLines(note)(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if banner == "" {
				return layout.Dimensions{}
			}
			return material.Body2(u.th, banner).Layout(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(unit.Dp(168))
					gtx.Constraints.Max.X = gtx.Dp(unit.Dp(168))
					return u.toolRail(gtx, toolName)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
				layout.Rigid(u.vline),
				layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return u.toolBody(gtx, rows, files, totals, exact, similar, originals, decisions, emptyDirs, broken, moves, selectedDir, root, toolName, compareKey, scanned, scanning, trashBusy, warnings, confirmed)
				}),
			)
		}),
	)
}

func (u *ui) toolRail(gtx layout.Context, selected string) layout.Dimensions {
	tools := app.ReviewTools()
	children := make([]layout.FlexChild, 0, len(tools))
	for _, tool := range tools {
		tool := tool
		click := u.toolButton(tool.Name)
		if click.Clicked(gtx) {
			u.mu.Lock()
			u.toolName = tool.Name
			u.compareKey = ""
			u.mu.Unlock()
		}
		label := tool.Name
		if tool.Name == selected {
			label = "● " + label
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(4)}.Layout(gtx, u.quietButton(click, label))
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (u *ui) toolButton(name string) *widget.Clickable {
	b := u.toolClick[name]
	if b == nil {
		b = &widget.Clickable{}
		u.toolClick[name] = b
	}
	return b
}

func (u *ui) toolBody(gtx layout.Context, rows []app.FolderRow, files []domain.FileRef, totals map[string]int64, exact []domain.ExactGroup, similar []domain.SimilarGroup, originals []string, decisions []domain.Decision, emptyDirs []string, broken []domain.FileRef, moves []domain.LayoutMove, selectedDir, root, toolName, compareKey string, scanned, scanning, trashBusy bool, warnings, confirmed [][]string) layout.Dimensions {
	if root == "" {
		return material.Body2(u.th, "Choose a folder and start a scan.").Layout(gtx)
	}
	tool := reviewTool(toolName)
	if !tool.Directory {
		kind := app.RowExact
		empty := "No duplicate files."
		if tool.Name == "Similar" {
			kind = app.RowSimilar
			empty = "No similar files."
		}
		listed := rowsOfKind(rows, kind)
		if compareKey != "" {
			if row := rowByKey(listed, compareKey); row != nil {
				return u.groupCover(gtx, root, *row, trashBusy, warnings, confirmed)
			}
		}
		return u.groupList(gtx, listed, empty, scanned, scanning)
	}
	folder := selectedDir
	if folder == "" {
		folder = root
	}
	return u.folderPane(gtx, root, folder, files, totals, rows, exact, similar, originals, decisions, emptyDirs, broken, moves, trashBusy, tool.Name)
}

func (u *ui) vline(gtx layout.Context) layout.Dimensions {
	w := gtx.Dp(unit.Dp(1))
	h := gtx.Constraints.Max.Y
	if h < 1 {
		h = 1
	}
	defer clip.Rect(image.Rectangle{Max: image.Pt(w, h)}).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: u.palette.Separator}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	return layout.Dimensions{Size: image.Pt(w, h)}
}

func reviewTool(name string) app.ReviewTool {
	for _, tool := range app.ReviewTools() {
		if tool.Name == name {
			return tool
		}
	}
	return app.ReviewTools()[0]
}

func rowsOfKind(rows []app.FolderRow, kind string) []app.FolderRow {
	var out []app.FolderRow
	for _, row := range rows {
		if row.Kind == kind {
			out = append(out, row)
		}
	}
	return out
}

func (u *ui) groupList(gtx layout.Context, rows []app.FolderRow, empty string, scanned, scanning bool) layout.Dimensions {
	if len(rows) == 0 {
		if scanning {
			return material.Body2(u.th, "Scanning.").Layout(gtx)
		}
		if scanned {
			return material.Body2(u.th, empty).Layout(gtx)
		}
		return material.Body2(u.th, "Start a scan.").Layout(gtx)
	}
	return material.List(u.th, &u.list).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
		row := rows[i]
		click := u.compareButton(row.Key)
		if click.Clicked(gtx) {
			u.mu.Lock()
			u.compareKey = row.Key
			u.selected = row.Key
			u.mu.Unlock()
		}
		return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, material.Body1(u.th, row.Title).Layout),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(u.quietButton(click, "Compare")),
			)
		})
	})
}

func (u *ui) compareButton(key string) *widget.Clickable {
	b := u.groupCompare[key]
	if b == nil {
		b = &widget.Clickable{}
		u.groupCompare[key] = b
	}
	return b
}

func (u *ui) groupCover(gtx layout.Context, root string, current app.FolderRow, trashBusy bool, warnings, confirmed [][]string) layout.Dimensions {
	if u.back.Clicked(gtx) {
		u.mu.Lock()
		u.compareKey = ""
		u.mu.Unlock()
	}
	controls := u.rowButtons(current.Key)
	if controls.skip.Clicked(gtx) {
		u.skipSet(memberPaths(current))
	}
	if current.Kind == app.RowExact && controls.apply.Clicked(gtx) {
		u.applyFolder(current)
	}
	hint := current.Text
	if current.Kind == app.RowExact && !current.HasRecommendation {
		hint = "No suggestion. The copies tie."
	}
	if current.Kind == app.RowSimilar {
		hint = "Similar files. No delete suggestion."
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(u.quietButton(&u.back, "Back")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(material.H6(u.th, current.Title).Layout),
		layout.Rigid(u.hint(hint)),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			children := []layout.FlexChild{
				layout.Rigid(u.quietButton(&controls.skip, "Skip set")),
			}
			if current.Kind == app.RowExact {
				label := "Apply to all files of this type in " + filepath.Base(current.Folder)
				children = append(children,
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Rigid(u.accentButton(&controls.apply, label)),
				)
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.lastCopyWarnings(gtx, root, current, warnings, confirmed)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return material.List(u.th, &u.copies).Layout(gtx, len(current.Members), func(gtx layout.Context, i int) layout.Dimensions {
				return u.copyColumn(gtx, root, current, current.Members[i])
			})
		}),
	)
}

func (u *ui) copyColumn(gtx layout.Context, root string, row app.FolderRow, member app.FileSize) layout.Dimensions {
	b := u.buttons(member.Path)
	if b.launch.Clicked(gtx) {
		u.openCopy(member.Path)
	}
	shown := u.shownChoice(row, member.Path)
	if b.choice.Update(gtx) {
		u.decide(member.Path, domain.Choice(b.choice.Value))
	} else if b.choice.Value != string(shown) {
		b.choice.Value = string(shown)
	}
	gtx.Constraints.Min.X = gtx.Dp(unit.Dp(200))
	gtx.Constraints.Max.X = gtx.Dp(unit.Dp(240))
	return layout.Inset{Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return widget.Border{
			Color:        u.palette.Separator,
			CornerRadius: unit.Dp(8),
			Width:        unit.Dp(1),
		}.Layout(gtx, u.fill(u.palette.Surface, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(10)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lines := []layout.FlexChild{
					layout.Rigid(u.thumb(member.Path)),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Rigid(u.hint(app.DisplayPath(root, member.Path))),
					layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
					layout.Rigid(u.hint(app.FormatSize(member.Size))),
					layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
					layout.Rigid(u.quietButton(&b.launch, "Open")),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return u.choiceRadio(gtx, b, member.Path, string(domain.ChoiceKeep), "Keep", &b.keep)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return u.choiceRadio(gtx, b, member.Path, string(domain.ChoiceDelete), "Delete", &b.del)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return u.choiceRadio(gtx, b, member.Path, string(domain.ChoiceSkip), "Skip", &b.skipHit)
					}),
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, lines...)
			})
		}))
	})
}

func (u *ui) choiceRadio(gtx layout.Context, b *choiceButtons, path, key, label string, click *widget.Clickable) layout.Dimensions {
	if click.Clicked(gtx) {
		b.choice.Value = key
		u.decide(path, domain.Choice(key))
	}
	return click.Layout(gtx, u.radio(&b.choice, key, label))
}

func (u *ui) radio(group *widget.Enum, key, label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		btn := material.RadioButton(u.th, group, key, label)
		btn.Color = u.palette.Text
		btn.IconColor = u.palette.Text
		return btn.Layout(gtx)
	}
}

func (u *ui) shownChoice(row app.FolderRow, path string) domain.Choice {
	u.mu.Lock()
	defer u.mu.Unlock()
	return app.ShownChoice(u.session, row.HasRecommendation, row.Keeper, row.Deletes, path)
}

func memberPaths(row app.FolderRow) []string {
	paths := make([]string, len(row.Members))
	for i, member := range row.Members {
		paths[i] = member.Path
	}
	return paths
}

func (u *ui) thumb(path string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		width := gtx.Constraints.Max.X
		height := gtx.Dp(unit.Dp(140))
		size := image.Pt(width, height)
		return widget.Border{
			Color:        u.palette.Separator,
			CornerRadius: unit.Dp(4),
			Width:        unit.Dp(1),
		}.Layout(gtx, u.fill(u.palette.Surface, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = size
			gtx.Constraints.Max = size
			u.mu.Lock()
			img := u.thumbs[path]
			u.mu.Unlock()
			if img == nil {
				caption := material.Caption(u.th, "No preview")
				caption.Color = u.palette.Secondary
				return layout.Center.Layout(gtx, caption.Layout)
			}
			return widget.Image{
				Src:   paint.NewImageOp(img),
				Fit:   widget.Contain,
				Scale: 1,
			}.Layout(gtx)
		}))
	}
}

func (u *ui) openCopy(path string) {
	go func() {
		u.mu.Lock()
		session := u.session
		u.mu.Unlock()
		_, err := app.OpenCopy(session, u.deps.Launch, path)
		u.mu.Lock()
		if err != nil {
			u.note = err.Error()
		}
		u.mu.Unlock()
		u.win.Invalidate()
	}()
}

func (u *ui) decide(path string, choice domain.Choice) {
	u.mu.Lock()
	next, err := domain.RecordDecision(u.session, path, choice)
	if err != nil {
		u.note = err.Error()
	} else {
		u.session = next
		u.dropLastCopy(path)
	}
	u.mu.Unlock()
	u.storeWarnings()
	u.win.Invalidate()
}

func (u *ui) choose() {
	root, err := u.deps.Pick.Pick()
	u.mu.Lock()
	if err != nil {
		u.note = err.Error()
	} else {
		u.root = root
		u.selectedDir = root
		u.note = ""
		u.warnings = nil
		u.confirmed = nil
		u.applyWaiting = false
	}
	u.mu.Unlock()
	u.win.Invalidate()
}

func (u *ui) begin() {
	u.mu.Lock()
	if u.scanning || u.root == "" {
		u.mu.Unlock()
		return
	}
	root := u.root
	exactOnly := u.exactOnly.Value
	u.scanning = true
	u.view = app.ScanView{}
	u.board = app.FolderBoard{}
	u.review = app.ReviewModel{}
	u.session = domain.Session{}
	u.files = nil
	u.totals = nil
	u.remembered = nil
	u.emptyDirs = nil
	u.broken = nil
	u.selected = ""
	u.selectedDir = filepath.Clean(root)
	u.toolName = app.ReviewTools()[0].Name
	u.compareKey = ""
	u.expanded = map[string]bool{filepath.Clean(root): true}
	u.thumbs = map[string]image.Image{}
	u.note = ""
	u.warnings = nil
	u.confirmed = nil
	u.applyWaiting = false
	u.mu.Unlock()
	go u.scan(root, exactOnly)
}

func (u *ui) scan(root string, exactOnly bool) {
	result, err := app.Scan(root, u.deps.DataDir, u.deps.Walk, u.deps.Files, u.deps.ID, u.deps.Similar, exactOnly, func(ev app.ProgressEvent) {
		u.mu.Lock()
		u.view.Apply(ev)
		u.board.Apply(ev)
		u.mu.Unlock()
		u.win.Invalidate()
	})
	var broken []domain.FileRef
	var berr error
	if err == nil {
		broken, berr = app.UndecodableImages(root, result.Files, nil, u.deps.Files)
	}
	u.mu.Lock()
	u.scanning = false
	if err != nil {
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	remembered, oerr := u.deps.Library.Originals()
	if oerr != nil && u.note == "" {
		u.note = oerr.Error()
	}
	u.remembered = append([]string(nil), remembered...)
	ranked, merr := app.Match(result.Files, u.deps.Library)
	if merr != nil {
		u.note = merr.Error()
	} else if oerr == nil {
		ranked, merr = app.ProtectOriginals(ranked, append(remembered, result.Session.Originals...))
		if merr != nil {
			u.note = merr.Error()
		} else {
			result.Session.Exact = ranked
		}
	}
	entries, lerr := u.deps.Library.List()
	if lerr != nil && u.note == "" {
		u.note = lerr.Error()
	}
	u.session = result.Session
	u.files = result.Files
	u.emptyDirs = nil
	if dirs, derr := u.deps.Walk.EmptyDirectories(root, u.deps.DataDir); derr != nil && u.note == "" {
		u.note = derr.Error()
	} else {
		u.emptyDirs = dirs
	}
	u.broken = nil
	if berr != nil && u.note == "" {
		u.note = berr.Error()
	} else if berr == nil {
		u.broken = broken
	}
	u.review = app.Review(result.Session, entries)
	u.board.UseReview(u.review)
	u.totals = app.FolderTotals(outlineRoots(root, u.board.Rows)...)
	if len(u.board.Rows) > 0 {
		u.selected = u.board.Rows[0].Key
	}
	u.mu.Unlock()
	u.storeWarnings()
	u.win.Invalidate()
	u.loadThumbs()
}

func (u *ui) loadThumbs() {
	u.mu.Lock()
	var members []app.FileSize
	for _, group := range u.review.Exact {
		members = append(members, group.Members...)
	}
	for _, group := range u.review.Similar {
		members = append(members, group.Members...)
	}
	u.mu.Unlock()
	for _, member := range members {
		f, err := u.deps.Files.Open(member.Path)
		if err != nil {
			continue
		}
		body, ok, err := app.LoadPreview(member.Path, f, member.Size, osPreview{})
		f.Close()
		if err != nil || !ok {
			continue
		}
		img, _, err := image.Decode(bytes.NewReader(body))
		if err != nil {
			continue
		}
		u.mu.Lock()
		u.thumbs[member.Path] = img
		u.mu.Unlock()
		u.win.Invalidate()
	}
}

func (u *ui) noteLines(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		parts := strings.Split(text, "\n")
		lines := make([]layout.FlexChild, len(parts))
		for i, part := range parts {
			part := part
			lines[i] = layout.Rigid(material.Body2(u.th, part).Layout)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, lines...)
	}
}

func (u *ui) dryRun() {
	u.mu.Lock()
	if u.drying {
		u.mu.Unlock()
		return
	}
	u.drying = true
	session := u.session
	files := append([]domain.FileRef(nil), u.files...)
	u.mu.Unlock()
	next, err := app.RecordShownChoices(session)
	if err != nil {
		u.mu.Lock()
		u.drying = false
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	u.mu.Lock()
	u.session = next
	session = next
	u.mu.Unlock()
	go func() {
		report, err := app.DryRun(session, files, u.deps.Library, u.deps.Trash, u.deps.Disk)
		u.mu.Lock()
		u.drying = false
		if errors.Is(err, domain.ErrLastCopy) {
			u.note = app.NothingChanged
		} else if err != nil {
			u.note = err.Error() + "\n" + app.NothingChanged
		} else {
			u.note = app.FormatDryRun(report)
		}
		u.mu.Unlock()
		u.storeWarnings()
		u.win.Invalidate()
	}()
}

func (u *ui) folderPane(gtx layout.Context, root, folder string, files []domain.FileRef, totals map[string]int64, rows []app.FolderRow, exact []domain.ExactGroup, similar []domain.SimilarGroup, originals []string, decisions []domain.Decision, emptyDirs []string, broken []domain.FileRef, moves []domain.LayoutMove, trashBusy bool, tool string) layout.Dimensions {
	name := app.DirectoryName(root, folder)
	if u.spaceOrder.Value == "" {
		u.spaceOrder.Value = app.OrderDefault
	}
	if u.folderTrash.Clicked(gtx) && !trashBusy {
		u.toggleFolder(folder)
	}
	if u.keepScan.Clicked(gtx) && !trashBusy {
		u.keepOriginals(folder, false)
	}
	if u.rememberOriginals.Clicked(gtx) && !trashBusy {
		u.keepOriginals(folder, true)
	}
	if u.stopOriginals.Clicked(gtx) && !trashBusy {
		u.clearOriginals(folder)
	}
	if u.arrangeType.Clicked(gtx) && !trashBusy {
		u.arrangeByType(folder)
	}
	kept, total := directorySize(root, folder, rows, files, totals, emptyDirs)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(u.th, name).Layout),
		layout.Rigid(u.hint(app.FolderSizeLabel(kept, total))),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Flexed(0.4, func(gtx layout.Context) layout.Dimensions {
			return u.directoryList(gtx, root, folder, rows, files, totals, emptyDirs)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.hint("Trash this folder and everything inside it.")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if trashBusy {
				gtx = gtx.Disabled()
			}
			if decisionIsDelete(decisions, folder) {
				return u.accentButton(&u.folderTrash, app.FolderTrashLabel(name))(gtx)
			}
			return u.quietButton(&u.folderTrash, app.FolderTrashLabel(name))(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.quietButton(&u.keepScan, "Keep for this scan")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.quietButton(&u.rememberOriginals, "Remember as originals")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.quietButton(&u.stopOriginals, "Stop keeping this folder")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if tool != "Arrange by type" {
				return layout.Dimensions{}
			}
			if trashBusy {
				gtx = gtx.Disabled()
			}
			return u.quietButton(&u.arrangeType, "Arrange by type")(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if tool != "Arrange by type" {
				return layout.Dimensions{}
			}
			return u.hint("Confirm one move. Apply runs the confirmed moves.")(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			switch tool {
			case "Arrange by type":
				listed := movesUnder(folder, moves)
				return material.List(u.th, &u.moveList).Layout(gtx, len(listed), func(gtx layout.Context, i int) layout.Dimensions {
					move := listed[i]
					click := u.moveButton(move.From)
					if click.Clicked(gtx) && !trashBusy {
						u.confirmMove(move.From)
					}
					label := app.DisplayPath(root, move.From) + " → " + app.DisplayPath(root, move.Destination)
					button := u.quietButton(click, "Confirm")
					if move.Confirmed {
						button = u.accentButton(click, "Confirm")
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, material.Body1(u.th, label).Layout),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if trashBusy {
								gtx = gtx.Disabled()
							}
							return button(gtx)
						}),
					)
				})
			case "Make space":
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(u.hint("Delete marks a file. Apply removes the marked files.")),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(material.RadioButton(u.th, &u.spaceOrder, app.OrderDefault, "Default").Layout),
							layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
							layout.Rigid(material.RadioButton(u.th, &u.spaceOrder, app.OrderCleanup, "Cleanup").Layout),
							layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
							layout.Rigid(material.RadioButton(u.th, &u.spaceOrder, app.OrderSpace, "Space").Layout),
						)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, u.spaceField(&u.spaceShow, "Show")),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							layout.Flexed(1, u.spaceField(&u.spaceMin, "Minimum bytes")),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							layout.Flexed(1, u.spaceField(&u.spaceAge, "Minimum days")),
						)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						listed := app.MakeSpace(folder, files, exact, similar, originals, u.spaceQuery(gtx.Now))
						return material.List(u.th, &u.suggestList).Layout(gtx, len(listed), func(gtx layout.Context, i int) layout.Dimensions {
							row := listed[i]
							return u.deleteRow(gtx, row.File.Path, app.DisplayPath(root, row.File.Path)+"  "+app.FormatSize(row.File.Size)+"  "+spaceKind(row), decisions, trashBusy, func() {
								u.toggleSpaceFile(row.File.Path)
							})
						})
					}),
				)
			case "Empty":
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(u.hint("Delete marks an empty file or folder. Apply removes it.")),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						emptyFiles := app.EmptyFiles(folder, files)
						emptyFolders := app.DirectoriesUnder(folder, emptyDirs)
						n := len(emptyFiles) + len(emptyFolders)
						return material.List(u.th, &u.emptyList).Layout(gtx, n, func(gtx layout.Context, i int) layout.Dimensions {
							if i < len(emptyFiles) {
								file := emptyFiles[i]
								label := app.DisplayPath(root, file.Path) + "  " + app.FormatSize(file.Size)
								return u.deleteRow(gtx, file.Path, label, decisions, trashBusy, func() {
									u.toggleSpaceFile(file.Path)
								})
							}
							dir := emptyFolders[i-len(emptyFiles)]
							return u.deleteRow(gtx, dir, app.DisplayPath(root, dir), decisions, trashBusy, func() {
								u.toggleFolder(dir)
							})
						})
					}),
				)
			case "Temporary":
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(u.hint("Delete marks a temporary file. Apply removes it.")),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						listed := app.TemporaryFiles(folder, files, originals)
						return material.List(u.th, &u.tempList).Layout(gtx, len(listed), func(gtx layout.Context, i int) layout.Dimensions {
							file := listed[i]
							return u.deleteRow(gtx, file.Path, app.DisplayPath(root, file.Path), decisions, trashBusy, func() {
								u.toggleSpaceFile(file.Path)
							})
						})
					}),
				)
			default:
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(u.hint("Delete marks an image that does not open. Apply removes it.")),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						listed := app.UndecodableUnder(folder, broken, originals)
						return material.List(u.th, &u.brokenList).Layout(gtx, len(listed), func(gtx layout.Context, i int) layout.Dimensions {
							file := listed[i]
							return u.deleteRow(gtx, file.Path, app.DisplayPath(root, file.Path), decisions, trashBusy, func() {
								u.toggleSpaceFile(file.Path)
							})
						})
					}),
				)
			}
		}),
	)
}

func directorySize(root, folder string, rows []app.FolderRow, files []domain.FileRef, totals map[string]int64, emptyDirs []string) (int64, int64) {
	for _, node := range directoryNodes(root, rows, files, totals, emptyDirs) {
		if node.Path == filepath.Clean(folder) {
			return node.Kept, node.Total
		}
	}
	return 0, 0
}

func (u *ui) directoryList(gtx layout.Context, root, selected string, rows []app.FolderRow, files []domain.FileRef, totals map[string]int64, emptyDirs []string) layout.Dimensions {
	nodes := directoryNodes(root, rows, files, totals, emptyDirs)
	return material.List(u.th, &u.list).Layout(gtx, len(nodes), func(gtx layout.Context, i int) layout.Dimensions {
		node := nodes[i]
		b := u.outlineButtons(node.Path)
		if b.name.Clicked(gtx) {
			u.mu.Lock()
			u.selectedDir = node.Path
			u.mu.Unlock()
		}
		name := node.Name
		if node.Path == filepath.Clean(selected) {
			name = "● " + name
		}
		return layout.Inset{Left: unit.Dp(16 * node.Depth), Bottom: unit.Dp(2)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return b.name.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(material.Body1(u.th, name).Layout),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := material.Body2(u.th, app.FolderSizeLabel(node.Kept, node.Total))
						size.Color = u.palette.Secondary
						return size.Layout(gtx)
					}),
				)
			})
		})
	})
}

func directoryNodes(root string, rows []app.FolderRow, files []domain.FileRef, totals map[string]int64, emptyDirs []string) []app.OutlineNode {
	expanded := map[string]bool{filepath.Clean(root): true}
	add := func(path string) {
		path = filepath.Clean(path)
		for path != "" {
			expanded[path] = true
			if path == filepath.Clean(root) {
				return
			}
			next := filepath.Dir(path)
			if next == path {
				return
			}
			path = next
		}
	}
	for _, file := range files {
		add(filepath.Dir(file.Path))
	}
	for _, dir := range emptyDirs {
		add(dir)
	}
	for _, row := range rows {
		add(row.Folder)
	}
	open := make([]string, 0, len(expanded))
	for path := range expanded {
		open = append(open, path)
	}
	var nodes []app.OutlineNode
	for _, node := range app.Outline(root, rows, files, totals, open) {
		if node.Directory {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func spaceKind(row app.SpaceFile) string {
	if row.Kind == app.ReferenceUnknown || row.Instant.IsZero() {
		return row.Kind
	}
	return row.Kind + " " + row.Instant.Local().Format("2006-01-02 15:04")
}

func (u *ui) deleteRow(gtx layout.Context, path, label string, decisions []domain.Decision, trashBusy bool, toggle func()) layout.Dimensions {
	click := u.suggestButton(path)
	if click.Clicked(gtx) && !trashBusy {
		toggle()
	}
	button := u.quietButton(click, "Delete")
	if decisionIsDelete(decisions, path) {
		button = u.accentButton(click, "Delete")
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, material.Body1(u.th, label).Layout),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if trashBusy {
				gtx = gtx.Disabled()
			}
			return button(gtx)
		}),
	)
}

func (u *ui) spaceField(ed *widget.Editor, hint string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		field := material.Editor(u.th, ed, hint)
		field.Color = u.palette.Text
		field.HintColor = u.palette.Secondary
		return field.Layout(gtx)
	}
}

func (u *ui) spaceQuery(now time.Time) app.SpaceList {
	return app.SpaceList{
		K:       parseCount(u.spaceShow.Text(), 20),
		MinSize: int64(parseCount(u.spaceMin.Text(), 0)),
		MinAge:  time.Duration(parseCount(u.spaceAge.Text(), 0)) * 24 * time.Hour,
		Order:   u.spaceOrder.Value,
		Now:     now,
	}
}

func parseCount(text string, fallback int) int {
	text = strings.TrimSpace(text)
	if text == "" {
		return fallback
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func decisionIsDelete(decisions []domain.Decision, path string) bool {
	key := filepath.Clean(path)
	for _, decision := range decisions {
		if filepath.Clean(decision.Path) == key && decision.Choice == domain.ChoiceDelete {
			return true
		}
	}
	return false
}

func (u *ui) suggestButton(path string) *widget.Clickable {
	if u.suggestTrash == nil {
		u.suggestTrash = map[string]*widget.Clickable{}
	}
	click, ok := u.suggestTrash[path]
	if !ok {
		click = &widget.Clickable{}
		u.suggestTrash[path] = click
	}
	return click
}

func (u *ui) moveButton(path string) *widget.Clickable {
	if u.moveConfirm == nil {
		u.moveConfirm = map[string]*widget.Clickable{}
	}
	click, ok := u.moveConfirm[path]
	if !ok {
		click = &widget.Clickable{}
		u.moveConfirm[path] = click
	}
	return click
}

func (u *ui) arrangeByType(folder string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.applying != "" || u.applyBusy || u.scanning || u.session.Status() != domain.StatusOpen {
		return
	}
	originals := append(append([]string(nil), u.remembered...), u.session.Originals...)
	proposed, err := app.ArrangeByType(u.root, folder, u.files, originals)
	if err != nil {
		u.note = err.Error()
		return
	}
	folder = filepath.Clean(folder)
	var kept []domain.LayoutMove
	for _, move := range u.session.Moves {
		from := filepath.Clean(move.From)
		if from != folder && domain.PathInside(folder, from) {
			continue
		}
		kept = append(kept, move)
	}
	u.session.Moves = append(kept, proposed...)
}

func (u *ui) confirmMove(from string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.applying != "" || u.applyBusy || u.scanning {
		return
	}
	next, err := domain.ConfirmMove(u.session, from)
	if err != nil {
		u.note = err.Error()
		return
	}
	u.session = next
}

func movesUnder(folder string, moves []domain.LayoutMove) []domain.LayoutMove {
	folder = filepath.Clean(folder)
	var picked []domain.LayoutMove
	for _, move := range moves {
		from := filepath.Clean(move.From)
		if from == folder || !domain.PathInside(folder, from) {
			continue
		}
		picked = append(picked, move)
	}
	return picked
}

func (u *ui) toggleSpaceFile(path string) {
	u.mu.Lock()
	if u.applying != "" || u.applyBusy || u.scanning {
		u.mu.Unlock()
		return
	}
	var (
		next domain.Session
		err  error
	)
	if decisionIsDelete(u.session.Decisions, path) {
		next, err = app.UnmarkSpaceFile(u.session, path)
	} else {
		next, err = app.MarkSpaceFile(u.session, path)
	}
	if err != nil {
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	u.session = next
	u.mu.Unlock()
	u.win.Invalidate()
}

func (u *ui) keepOriginals(folder string, remember bool) {
	u.mu.Lock()
	if remember {
		if err := u.deps.Library.RememberOriginal(folder); err != nil {
			u.note = err.Error()
			u.mu.Unlock()
			u.win.Invalidate()
			return
		}
	} else {
		next, err := app.KeepForThisScan(u.session, folder)
		if err != nil {
			u.note = err.Error()
			u.mu.Unlock()
			u.win.Invalidate()
			return
		}
		u.session = next
	}
	err := u.reprotect()
	if err != nil {
		u.note = err.Error()
	}
	if paths, err := u.deps.Library.Originals(); err == nil {
		u.remembered = paths
	}
	u.mu.Unlock()
	u.win.Invalidate()
}

func (u *ui) clearOriginals(folder string) {
	u.mu.Lock()
	next, err := app.DropScanOriginal(u.session, folder)
	if err != nil {
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	u.session = next
	if err := u.deps.Library.ForgetOriginal(folder); err != nil {
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	if err := u.reprotect(); err != nil {
		u.note = err.Error()
	}
	if paths, err := u.deps.Library.Originals(); err == nil {
		u.remembered = paths
	}
	u.mu.Unlock()
	u.win.Invalidate()
}

// reprotect ranks the current files again and applies kept originals folders.
// The caller holds u.mu.
func (u *ui) reprotect() error {
	ranked, err := app.Match(u.files, u.deps.Library)
	if err != nil {
		return err
	}
	remembered, err := u.deps.Library.Originals()
	if err != nil {
		return err
	}
	ranked, err = app.ProtectOriginals(ranked, append(remembered, u.session.Originals...))
	if err != nil {
		return err
	}
	u.session.Exact = ranked
	entries, err := u.deps.Library.List()
	if err != nil {
		return err
	}
	u.review = app.Review(u.session, entries)
	u.board.UseReview(u.review)
	return nil
}

func (u *ui) toggleFolder(folder string) {
	u.mu.Lock()
	if u.applying != "" || u.applyBusy || u.scanning {
		u.mu.Unlock()
		return
	}
	var (
		next domain.Session
		err  error
	)
	if decisionIsDelete(u.session.Decisions, folder) {
		next, err = app.UnmarkFolder(u.session, folder)
	} else {
		next, err = app.MarkFolder(u.session, folder, u.remembered)
	}
	if err != nil {
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	u.session = next
	u.mu.Unlock()
	u.win.Invalidate()
}

func (u *ui) outlineButtons(key string) *outlineButtons {
	b := u.outline[key]
	if b == nil {
		b = &outlineButtons{}
		u.outline[key] = b
	}
	return b
}

func rowByKey(rows []app.FolderRow, key string) *app.FolderRow {
	for i := range rows {
		if rows[i].Key == key {
			return &rows[i]
		}
	}
	return nil
}

func (u *ui) skipSet(paths []string) {
	u.mu.Lock()
	next, err := app.SkipSet(u.session, paths)
	if err != nil {
		u.note = err.Error()
	} else {
		u.session = next
		u.note = ""
		for _, path := range paths {
			u.dropLastCopy(path)
		}
	}
	u.mu.Unlock()
	u.storeWarnings()
	u.win.Invalidate()
}

func (u *ui) applyFolder(row app.FolderRow) {
	open := ""
	if len(row.Members) > 0 {
		open = row.Members[0].Path
	}
	if row.Keeper != "" {
		open = row.Keeper
	}
	u.mu.Lock()
	next, err := app.ApplySameTypeInFolder(u.session, row.Folder, open)
	if err != nil {
		u.note = err.Error()
	} else {
		u.session = next
		u.note = ""
		for _, member := range row.Members {
			u.dropLastCopy(member.Path)
		}
	}
	u.mu.Unlock()
	u.storeWarnings()
	u.win.Invalidate()
}

func (u *ui) applyPlan() {
	u.mu.Lock()
	if u.applyBusy {
		u.mu.Unlock()
		return
	}
	session := u.session
	files := append([]domain.FileRef(nil), u.files...)
	confirmed := cloneGroups(u.confirmed)
	u.mu.Unlock()
	session, err := app.RecordShownChoices(session)
	if err != nil {
		u.mu.Lock()
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	groups, err := app.LastCopyGroups(session, files, u.deps.Library)
	u.mu.Lock()
	u.session = session
	if err != nil {
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	u.warnings = groups
	if len(app.UnconfirmedLastCopies(groups, confirmed)) > 0 {
		u.applyWaiting = true
		u.note = ""
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	u.applyWaiting = false
	u.applyBusy = true
	u.mu.Unlock()
	u.finishApply(session, files, confirmed)
}

func (u *ui) finishApply(session domain.Session, files []domain.FileRef, confirmed [][]string) {
	go func() {
		_, err := app.ApplyIfLastCopiesConfirmed(session, files, u.deps.Library, progressTrash{inner: u.deps.Trash, ui: u}, u.deps.Disk, confirmed)
		u.mu.Lock()
		u.applyBusy = false
		u.applying = ""
		if errors.Is(err, domain.ErrLastCopy) {
			u.applyWaiting = true
			u.note = ""
			u.mu.Unlock()
			u.storeWarnings()
			u.win.Invalidate()
			return
		}
		if err != nil {
			u.note = err.Error()
			u.mu.Unlock()
			u.storeWarnings()
			u.win.Invalidate()
			return
		}
		u.mu.Unlock()
		u.begin()
	}()
}

func (u *ui) confirmFile(paths []string) {
	u.mu.Lock()
	if u.applyBusy {
		u.mu.Unlock()
		return
	}
	u.confirmed = append(u.confirmed, append([]string(nil), paths...))
	waiting := u.applyWaiting
	session := u.session
	files := append([]domain.FileRef(nil), u.files...)
	confirmed := cloneGroups(u.confirmed)
	u.mu.Unlock()
	if !waiting {
		u.win.Invalidate()
		return
	}
	groups, err := app.LastCopyGroups(session, files, u.deps.Library)
	if err != nil {
		u.mu.Lock()
		u.note = err.Error()
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	if len(app.UnconfirmedLastCopies(groups, confirmed)) > 0 {
		u.mu.Lock()
		u.warnings = groups
		u.mu.Unlock()
		u.win.Invalidate()
		return
	}
	u.mu.Lock()
	u.warnings = groups
	u.applyWaiting = false
	u.applyBusy = true
	u.mu.Unlock()
	u.finishApply(session, files, confirmed)
}

func (u *ui) storeWarnings() {
	u.mu.Lock()
	session := u.session
	files := append([]domain.FileRef(nil), u.files...)
	u.mu.Unlock()
	if session.Status() != domain.StatusOpen {
		return
	}
	groups, err := app.LastCopyGroups(session, files, u.deps.Library)
	if err != nil {
		return
	}
	u.mu.Lock()
	u.warnings = groups
	u.mu.Unlock()
}

func (u *ui) lastCopyWarnings(gtx layout.Context, root string, row app.FolderRow, warnings, confirmed [][]string) layout.Dimensions {
	pending := app.UnconfirmedLastCopies(warnings, confirmed)
	var blocks []layout.FlexChild
	for _, group := range pending {
		if !rowCovers(row, group) {
			continue
		}
		group := append([]string(nil), group...)
		click := u.fileConfirm(strings.Join(group, "\n"))
		if click.Clicked(gtx) {
			u.confirmFile(group)
		}
		blocks = append(blocks, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(12)}.Layout(gtx, u.fill(u.palette.Accent, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					lines := []layout.FlexChild{
						layout.Rigid(u.onAccent("These are the last copies of this file.")),
						layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					}
					for _, path := range group {
						path := path
						lines = append(lines, layout.Rigid(u.onAccent(app.DisplayPath(root, path))))
					}
					lines = append(lines,
						layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							btn := material.Button(u.th, click, "Delete these copies")
							btn.Background = u.palette.OnAccent
							btn.Color = u.palette.Accent
							return btn.Layout(gtx)
						}),
					)
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, lines...)
				})
			}))
		}))
	}
	if len(blocks) == 0 {
		return layout.Dimensions{}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, blocks...)
}

func (u *ui) onAccent(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		label := material.Body1(u.th, text)
		label.Color = u.palette.OnAccent
		return label.Layout(gtx)
	}
}

func (u *ui) fileConfirm(key string) *widget.Clickable {
	b := u.fileConfirms[key]
	if b == nil {
		b = new(widget.Clickable)
		u.fileConfirms[key] = b
	}
	return b
}

func rowCovers(row app.FolderRow, group []string) bool {
	if len(group) == 0 {
		return false
	}
	members := map[string]struct{}{}
	for _, member := range row.Members {
		members[filepath.Clean(member.Path)] = struct{}{}
	}
	for _, path := range group {
		if _, ok := members[filepath.Clean(path)]; !ok {
			return false
		}
	}
	return true
}

// dropLastCopy removes a stored confirmation that contains path.
// The caller holds u.mu.
func (u *ui) dropLastCopy(path string) {
	u.confirmed = app.WithoutLastCopy(u.confirmed, path)
}

func outlineRoots(root string, rows []app.FolderRow) []string {
	roots := []string{root}
	seen := map[string]bool{filepath.Clean(root): true}
	for _, row := range rows {
		folder := filepath.Clean(row.Folder)
		if folder == "" || seen[folder] || domain.PathInside(root, folder) {
			continue
		}
		seen[folder] = true
		roots = append(roots, folder)
	}
	return roots
}

func copyTotals(totals map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(totals))
	for path, size := range totals {
		out[path] = size
	}
	return out
}

func cloneGroups(groups [][]string) [][]string {
	out := make([][]string, len(groups))
	for i, group := range groups {
		out[i] = append([]string(nil), group...)
	}
	return out
}

type progressTrash struct {
	inner app.Trasher
	ui    *ui
}

func (p progressTrash) Trash(path string) error {
	p.ui.mu.Lock()
	p.ui.applying = path
	p.ui.mu.Unlock()
	p.ui.win.Invalidate()
	return p.inner.Trash(path)
}
