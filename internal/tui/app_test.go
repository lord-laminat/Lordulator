package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type frame struct {
	explicitBackgroundCells              int
	input, result, status, screen, focus string
	buttons                              map[string][4]int
}

type terminalTest struct {
	t      *testing.T
	u      *ui
	screen tcell.SimulationScreen
	frames chan frame
	done   chan error
	last   frame
	exited bool
}

func startTerminal(t *testing.T) *terminalTest {
	t.Helper()
	h := &terminalTest{t: t, u: newUI(), screen: tcell.NewSimulationScreen("UTF-8"), frames: make(chan frame, 32), done: make(chan error, 1)}
	h.u.app.SetScreen(h.screen)
	h.screen.SetSize(80, 24)
	captureFrame := func(screen tcell.Screen) {
		f := frame{input: h.u.input.GetText(), result: h.u.result.GetText(false), status: h.u.status.GetText(false), buttons: make(map[string][4]int)}
		if h.u.input.HasFocus() {
			f.focus = "input"
		}
		for label, button := range h.u.buttons {
			x, y, w, height := button.GetRect()
			f.buttons[label] = [4]int{x, y, w, height}
			if button.HasFocus() {
				f.focus = label
			}
		}
		var text strings.Builder
		width, height := screen.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				r, _, style, _ := screen.GetContent(x, y)
				_, background, _ := style.Decompose()
				if background != tcell.ColorDefault {
					f.explicitBackgroundCells++
				}
				text.WriteRune(r)
			}
			text.WriteByte('\n')
		}
		f.screen = text.String()
		h.frames <- f
	}
	h.u.app.SetAfterDrawFunc(captureFrame)
	beforeDraw := h.u.app.GetBeforeDrawFunc()
	h.u.app.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		skipped := beforeDraw(screen)
		if skipped {
			captureFrame(screen)
		}
		return skipped
	})
	go func() { h.done <- h.u.app.Run() }()
	t.Cleanup(func() {
		if h.exited {
			return
		}
		h.u.app.Stop()
		select {
		case err := <-h.done:
			if err != nil {
				t.Errorf("terminal: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("terminal did not stop")
		}
	})
	h.read()
	return h
}

func (h *terminalTest) read() frame {
	h.t.Helper()
	select {
	case h.last = <-h.frames:
		return h.last
	case <-time.After(3 * time.Second):
		h.t.Fatal("terminal did not redraw")
		return frame{}
	}
}

func (h *terminalTest) key(key tcell.Key, r rune) frame {
	h.t.Helper()
	h.u.app.QueueEvent(tcell.NewEventKey(key, r, tcell.ModNone))
	return h.read()
}

func (h *terminalTest) typeText(text string) frame {
	h.t.Helper()
	for _, r := range text {
		h.key(tcell.KeyRune, r)
	}
	return h.last
}

func (h *terminalTest) click(label string) frame {
	h.t.Helper()
	rect, ok := h.last.buttons[label]
	if !ok {
		h.t.Fatalf("missing button %s", label)
	}
	x, y := rect[0]+rect[2]/2, rect[1]
	h.u.app.QueueEvent(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
	h.read()
	h.u.app.QueueEvent(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
	return h.read()
}

func TestTerminalKeyboardAndMouse(t *testing.T) {
	h := startTerminal(t)
	if !strings.Contains(h.last.screen, "Lordulator") || !strings.Contains(h.last.screen, "floor") {
		t.Fatal("keypad was not drawn")
	}
	h.typeText("2+3*4")
	if f := h.key(tcell.KeyEnter, 0); f.result != "= 14" {
		t.Fatalf("got %q", f.result)
	}
	h.key(tcell.KeyEscape, 0)
	h.typeText("1/0")
	if f := h.key(tcell.KeyEnter, 0); !strings.Contains(f.result, "Ошибка:") {
		t.Fatalf("got %q", f.result)
	}
	h.key(tcell.KeyBackspace2, 0)
	h.typeText("2")
	if f := h.key(tcell.KeyRune, '='); f.result != "= 0.5" {
		t.Fatalf("got %q", f.result)
	}
	h.click("C")
	for _, label := range []string{"sqrt", "9", ")", "="} {
		h.click(label)
	}
	if h.last.result != "= 3" {
		t.Fatalf("mouse calculation: %+v", h.last)
	}
	h.click("MS")
	h.click("C")
	if f := h.click("MR"); f.input != "(3)" || !strings.Contains(f.status, "Память: 3") {
		t.Fatalf("memory: %+v", f)
	}
	h.click("MC")
	h.click("C")
	h.click("RAD/DEG")
	for _, label := range []string{"sin", "9", "0", ")", "="} {
		h.click(label)
	}
	if h.last.result != "= 1" || !strings.Contains(h.last.status, "DEG") {
		t.Fatalf("degree calculation: %+v", h.last)
	}
	h.key(tcell.KeyEscape, 0)
	if f := h.key(tcell.KeyTab, 0); f.focus != "MC" {
		t.Fatalf("Tab focus: %s", f.focus)
	}
	if f := h.key(tcell.KeyDown, 0); f.focus != "sin" {
		t.Fatalf("Down focus: %s", f.focus)
	}
	if f := h.key(tcell.KeyEnter, 0); f.input != "sin(" || f.focus != "input" {
		t.Fatalf("button activation: %+v", f)
	}
	h.key(tcell.KeyEscape, 0)
	h.key(tcell.KeyTab, 0)
	if f := h.typeText("2"); f.input != "2" || f.focus != "input" {
		t.Fatalf("typing from button: %+v", f)
	}
	h.typeText("3")
	h.key(tcell.KeyLeft, 0)
	if f := h.click("+"); f.input != "2+3" {
		t.Fatalf("button ignored cursor: %s", f.input)
	}
}

func TestTerminalResize(t *testing.T) {
	h := startTerminal(t)
	h.typeText("1+2")
	h.u.app.QueueUpdateDraw(func() { h.screen.SetSize(40, 10) })
	if f := h.read(); !strings.Contains(f.screen, "Увеличьте терминал") {
		t.Fatalf("small terminal warning missing: %s", f.screen)
	}
	h.u.app.QueueUpdateDraw(func() { h.screen.SetSize(80, 24) })
	if f := h.read(); f.input != "1+2" || !strings.Contains(f.screen, "Lordulator") || strings.Contains(f.screen, "Увеличьте терминал") {
		t.Fatalf("resize recovery: %+v", f)
	}
	if f := h.key(tcell.KeyEnter, 0); f.result != "= 3" {
		t.Fatalf("expression lost after resize: %q", f.result)
	}
}

func (h *terminalTest) waitForExit() {
	h.t.Helper()
	select {
	case err := <-h.done:
		h.exited = true
		if err != nil {
			h.t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		h.t.Fatal("exit did not stop terminal")
	}
}

func TestTerminalPasteAndQuit(t *testing.T) {
	h := startTerminal(t)
	h.u.app.QueueEvent(tcell.NewEventPaste(true))
	for _, r := range "(2+3)*4" {
		h.u.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
	h.u.app.QueueEvent(tcell.NewEventPaste(false))
	if f := h.read(); f.input != "(2+3)*4" {
		t.Fatalf("paste: %q", f.input)
	}
	if f := h.key(tcell.KeyEnter, 0); f.result != "= 20" {
		t.Fatalf("paste result: %q", f.result)
	}
	h.u.app.QueueEvent(tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModNone))
	h.waitForExit()
}

func TestTerminalExitButton(t *testing.T) {
	h := startTerminal(t)
	rect := h.last.buttons["EXIT"]
	x, y := rect[0]+rect[2]/2, rect[1]
	h.u.app.QueueEvent(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
	h.read()
	h.u.app.QueueEvent(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
	h.waitForExit()
}

// Default background is what lets terminal emulators apply their configured opacity.
func TestTerminalBackground(t *testing.T) {
	h := startTerminal(t)
	if h.last.explicitBackgroundCells != 0 {
		t.Fatalf("opaque cells at startup: %d", h.last.explicitBackgroundCells)
	}
	if f := h.key(tcell.KeyTab, 0); f.explicitBackgroundCells == 0 {
		t.Fatal("focused button should remain highlighted")
	}
	if f := h.typeText("2"); f.explicitBackgroundCells != 0 {
		t.Fatalf("opaque cells after returning to input: %d", f.explicitBackgroundCells)
	}
}
