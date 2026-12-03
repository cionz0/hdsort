//go:build darwin

package gui

/*
#cgo darwin LDFLAGS: -framework Cocoa
extern void hdsortInstallAboutItem(void);
*/
import "C"

func installAboutMenu(open func()) {
	aboutMenuOpen = open
	C.hdsortInstallAboutItem()
}

var aboutMenuOpen func()

//export hdsortAboutClicked
func hdsortAboutClicked() {
	if aboutMenuOpen != nil {
		aboutMenuOpen()
	}
}
