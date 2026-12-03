package gui

import (
	"io"
	"runtime"
	"strings"
	"time"

	gioapp "gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/io/clipboard"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/cionz0/hdsort/internal/app"
)

func (u *ui) openAbout() {
	u.mu.Lock()
	if u.aboutWin != nil {
		u.mu.Unlock()
		return
	}
	w := new(gioapp.Window)
	u.aboutWin = w
	u.mu.Unlock()
	w.Option(gioapp.Title("About hdsort"), gioapp.Size(unit.Dp(440), unit.Dp(560)))
	go u.aboutLoop(w)
}

func (u *ui) aboutLoop(w *gioapp.Window) {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case gioapp.DestroyEvent:
			u.mu.Lock()
			if u.aboutWin == w {
				u.aboutWin = nil
			}
			u.mu.Unlock()
			return
		case gioapp.FrameEvent:
			gtx := gioapp.NewContext(&ops, e)
			u.layoutAbout(gtx, w, th)
			e.Frame(gtx.Ops)
		}
	}
}

func (u *ui) layoutAbout(gtx layout.Context, w *gioapp.Window, th *material.Theme) {
	appearance, colors := readSystem()
	pal := paintTheme(th, appearance, colors)
	u.mu.Lock()
	offer := u.offer
	notice := u.notice
	u.mu.Unlock()
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
	paint.Fill(gtx.Ops, pal.Background)
	layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return u.aboutPanel(gtx, w, th, pal, offer, notice)
	})
}

func (u *ui) aboutPanel(gtx layout.Context, w *gioapp.Window, th *material.Theme, pal app.Palette, offer app.ReleaseOffer, notice string) layout.Dimensions {
	lines := app.AboutLines(u.deps.Version, runtime.GOARCH, u.deps.Built, gtx.Now)
	if u.copyInfo.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{
			Type: "application/text",
			Data: io.NopCloser(strings.NewReader(app.AboutCopyText(u.deps.Version, runtime.GOARCH, u.deps.Built, gtx.Now))),
		})
	}
	if u.checkUpdate.Clicked(gtx) {
		u.checkUpdates(w)
	}
	if offer.Page != "" && u.downloadUpdate.Clicked(gtx) {
		_ = app.OpenRelease(u.deps.Launch, offer.Page)
	}
	if u.closeAbout.Clicked(gtx) {
		w.Perform(system.ActionClose)
	}
	return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(layout.Spacer{Height: unit.Dp(24)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !u.hasIcon {
				return layout.Dimensions{}
			}
			gtx.Constraints.Max.X = gtx.Dp(unit.Dp(72))
			gtx.Constraints.Max.Y = gtx.Dp(unit.Dp(72))
			return widget.Image{Src: u.appIcon, Fit: widget.Contain, Scale: 1}.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			label := material.H4(th, lines[0])
			label.Alignment = text.Middle
			return label.Layout(gtx)
		}),
		layout.Rigid(aboutLine(th, pal, lines[1])),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if len(lines) < 4 {
				return layout.Dimensions{}
			}
			return aboutLine(th, pal, lines[2])(gtx)
		}),
		layout.Rigid(aboutLine(th, pal, lines[len(lines)-1])),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(aboutButton(th, pal, &u.checkUpdate, "Check for Updates", false)),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(aboutButton(th, pal, &u.copyInfo, "Copy version info", true)),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if offer.Page != "" {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(aboutLine(th, pal, "Version "+offer.Version+" is available.")),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Rigid(aboutButton(th, pal, &u.downloadUpdate, "Download "+offer.Version, true)),
				)
			}
			if notice == "" {
				return layout.Dimensions{}
			}
			return aboutLine(th, pal, notice)(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Rigid(aboutButton(th, pal, &u.closeAbout, "Close", false)),
	)
}

func aboutLine(th *material.Theme, pal app.Palette, line string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		label := material.Body1(th, line)
		label.Color = pal.Secondary
		label.Alignment = text.Middle
		return label.Layout(gtx)
	}
}

func aboutButton(th *material.Theme, pal app.Palette, click *widget.Clickable, label string, accent bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		btn := material.Button(th, click, label)
		btn.CornerRadius = unit.Dp(8)
		if accent {
			btn.Background = pal.Accent
			btn.Color = pal.OnAccent
			return btn.Layout(gtx)
		}
		btn.Background = pal.Control
		btn.Color = pal.Text
		return widget.Border{
			Color:        pal.Separator,
			CornerRadius: unit.Dp(8),
			Width:        unit.Dp(1),
		}.Layout(gtx, btn.Layout)
	}
}

func (u *ui) checkUpdates(w *gioapp.Window) {
	u.mu.Lock()
	if u.updateBusy {
		u.mu.Unlock()
		return
	}
	u.updateBusy = true
	version := u.deps.Version
	if version == "" {
		version = "v0.0.0"
	}
	u.mu.Unlock()
	go func() {
		got := app.CheckLatestRelease(version, app.LatestReleaseURL, nil)
		u.mu.Lock()
		u.updateBusy = false
		if got.Offer.Page != "" {
			u.offer = got.Offer
			u.notice = ""
		} else if got.Notice != "" {
			u.notice = got.Notice
			u.offer = app.ReleaseOffer{}
		}
		u.mu.Unlock()
		w.Invalidate()
	}()
}
