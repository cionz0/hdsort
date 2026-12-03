package gui

import (
	"io"
	"runtime"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/cionz0/hdsort/internal/app"
)

func (u *ui) aboutPanel(gtx layout.Context, offer app.ReleaseOffer) layout.Dimensions {
	lines := app.AboutLines(u.deps.Version, runtime.GOARCH, u.deps.Built, gtx.Now)
	if u.copyInfo.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{
			Type: "application/text",
			Data: io.NopCloser(strings.NewReader(app.AboutCopyText(u.deps.Version, runtime.GOARCH, u.deps.Built, gtx.Now))),
		})
	}
	if u.checkUpdate.Clicked(gtx) {
		u.checkUpdates()
	}
	if offer.Page != "" && u.downloadUpdate.Clicked(gtx) {
		_ = app.OpenRelease(u.deps.Launch, offer.Page)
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
			label := material.H4(u.th, lines[0])
			label.Alignment = text.Middle
			return label.Layout(gtx)
		}),
		layout.Rigid(aboutLine(u, lines[1])),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if len(lines) < 4 {
				return layout.Dimensions{}
			}
			return aboutLine(u, lines[2])(gtx)
		}),
		layout.Rigid(aboutLine(u, lines[len(lines)-1])),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(u.quietButton(&u.checkUpdate, "Check for Updates")),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(u.accentButton(&u.copyInfo, "Copy version info")),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if offer.Page == "" {
				return layout.Dimensions{}
			}
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(aboutLine(u, "Version "+offer.Version+" is available.")),
				layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
				layout.Rigid(u.accentButton(&u.downloadUpdate, "Download "+offer.Version)),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Rigid(u.quietButton(&u.closeAbout, "Close")),
	)
}

func aboutLine(u *ui, line string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		label := material.Body1(u.th, line)
		label.Color = u.palette.Secondary
		label.Alignment = text.Middle
		return label.Layout(gtx)
	}
}

func (u *ui) checkUpdates() {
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
		offer, ok := app.CheckLatestRelease(version, app.LatestReleaseURL, nil)
		u.mu.Lock()
		u.updateBusy = false
		if ok {
			u.offer = offer
		}
		u.mu.Unlock()
		u.win.Invalidate()
	}()
}
