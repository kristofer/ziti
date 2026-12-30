package ziti

import (
	"testing"

	termbox "github.com/nsf/termbox-go"
	"github.com/stretchr/testify/assert"
)

func TestMouseClickOnTildeRowEmptyBuffer(t *testing.T) {
	e := editor{}
	e.initEditor()
	e.screenrows = 20
	e.screencols = 80

	assert.NotPanics(t, func() {
		e.editorProcessEvent(termbox.Event{
			Type:   termbox.EventMouse,
			MouseX: 10,
			MouseY: 5,
		})
	})
	assert.Equal(t, 0, e.cb.point.r)
	assert.Equal(t, 0, e.cb.point.c)
	assert.Equal(t, 0, e.cb.point.ro)
	assert.Equal(t, 0, e.cb.point.co)
}

func TestMouseClickOnTildeRowAfterCursorPastLastLine(t *testing.T) {
	e := editor{}
	e.initEditor()
	e.screenrows = 20
	e.screencols = 80
	e.editorInsertRow(e.cb.numrows, "first line with some text")
	e.editorInsertRow(e.cb.numrows, "end")

	// Move cursor onto the virtual line after the last row (a ~ row).
	e.editorMoveCursor(ArrowDown)
	e.editorMoveCursor(ArrowDown)
	assert.Equal(t, 2, e.cb.point.r)

	assert.NotPanics(t, func() {
		e.setPointForMouse(15, 10)
	})
	assert.Equal(t, 1, e.cb.point.r)
	assert.Equal(t, 3, e.cb.point.c)
}

func TestMouseClickOnTildeRowClampsColumnToLastRow(t *testing.T) {
	e := editor{}
	e.initEditor()
	e.screenrows = 20
	e.screencols = 80
	e.editorInsertRow(e.cb.numrows, "a very long first line of text")
	e.editorInsertRow(e.cb.numrows, "hi")

	e.setPointForMouse(20, 8)
	assert.Equal(t, 1, e.cb.point.r)
	assert.Equal(t, 2, e.cb.point.c)
}

func TestMouseClickOnTildeRowWhenScrolled(t *testing.T) {
	e := editor{}
	e.initEditor()
	e.screenrows = 10
	e.screencols = 80
	for i := 0; i < 12; i++ {
		e.editorInsertRow(e.cb.numrows, "line")
	}
	e.editorInsertRow(e.cb.numrows, "last")
	// Scroll so file rows 8..12 appear at screen rows 0..4 and rows 5..9 are ~.
	e.cb.point.ro = 8
	e.cb.point.r = 2

	assert.NotPanics(t, func() {
		e.setPointForMouse(10, 7)
		e.setPointForMouse(10, 7)
	})
	assert.Equal(t, 8, e.cb.point.ro)
	assert.Equal(t, 4, e.cb.point.r)
	assert.Equal(t, 4, e.cb.point.c)
}

func TestMouseClickClampsToScreenRowsAndMapsRow(t *testing.T) {
	e := editor{}
	e.initEditor()
	e.screenrows = 3
	e.screencols = 80
	e.editorInsertRow(e.cb.numrows, "zero")
	e.editorInsertRow(e.cb.numrows, "\tab")
	e.editorInsertRow(e.cb.numrows, "two")
	e.editorInsertRow(e.cb.numrows, "three")

	e.setPointForMouse(1, 1)
	assert.Equal(t, 1, e.cb.point.r)
	assert.Equal(t, 0, e.cb.point.c)

	e.setPointForMouse(2, 10)
	assert.Equal(t, 2, e.cb.point.r)
	assert.Equal(t, 2, e.cb.point.c)

	e.setPointForMouse(-1, -1)
	assert.Equal(t, 0, e.cb.point.r)
	assert.Equal(t, 0, e.cb.point.c)
}
