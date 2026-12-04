// Package tui provides the interactive terminal calculator.
package tui

import (
	"strconv"

	"github.com/gdamore/tcell/v2"
	"github.com/lord-laminat/Lordulator/internal/calculator"
	"github.com/rivo/tview"
)

const columns = 6

type ui struct {
	app     *tview.Application
	input   *tview.InputField
	result  *tview.TextView
	status  *tview.TextView
	root    *tview.Flex
	small   *tview.TextView
	focus   []tview.Primitive
	buttons map[string]*tview.Button
	options calculator.EvaluateOptions
	memory  calculator.Memory
}

func Run() error { return newUI().app.Run() }

func newUI() *ui {
	u := &ui{app: tview.NewApplication(), buttons: make(map[string]*tview.Button)}
	u.input = tview.NewInputField().SetLabel("Выражение: ").SetFieldWidth(0)
	u.input.SetFormAttributes(0, tcell.ColorYellow, tcell.ColorDefault, tcell.ColorWhite, tcell.ColorDefault)
	u.input.SetFieldStyle(tcell.StyleDefault.Background(tcell.ColorDefault).Foreground(tcell.ColorWhite).Underline(true))
	u.input.SetBackgroundColor(tcell.ColorDefault)
	u.result = tview.NewTextView().SetText("Введите выражение и нажмите =")
	u.status = tview.NewTextView()
	u.result.SetBackgroundColor(tcell.ColorDefault)
	u.status.SetBackgroundColor(tcell.ColorDefault)
	u.refreshStatus()
	u.focus = append(u.focus, u.input)
	u.input.SetChangedFunc(func(string) { u.result.SetText("") })
	u.input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			u.calculate()
		}
	})
	grid := tview.NewGrid().SetColumns(0, 0, 0, 0, 0, 0).SetGap(1, 1)
	grid.SetBackgroundColor(tcell.ColorDefault)
	specs := allButtons()
	rows := make([]int, (len(specs)+columns-1)/columns)
	for i := range rows {
		rows[i] = 1
	}
	grid.SetRows(rows...)
	for i, spec := range specs {
		spec := spec
		button := tview.NewButton(spec.label).SetSelectedFunc(func() { u.press(spec); u.app.SetFocus(u.input) })
		// Use the terminal background so its configured opacity is preserved.
		button.SetStyle(tcell.StyleDefault.Background(tcell.ColorDefault).Foreground(tcell.ColorWhite))
		button.SetActivatedStyle(tcell.StyleDefault.Background(tcell.ColorWhite).Foreground(tcell.ColorBlack))
		// Treat a fast second click as another button activation.
		button.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
			if action == tview.MouseLeftDoubleClick {
				action = tview.MouseLeftClick
			}
			return action, event
		})
		button.SetBackgroundColor(tcell.ColorDefault)
		u.buttons[spec.label] = button
		u.focus = append(u.focus, button)
		span := 1
		if spec.label == "EXIT" {
			span = 2
		}
		grid.AddItem(button, i/columns, i%columns, 1, span, 0, 0, false)
	}
	help := tview.NewTextView().SetText("Tab/стрелки: кнопки · Enter: выбор / = · Esc: C\nCtrl+C: выход · дроби: точка · функции: имя(число)")
	help.SetBackgroundColor(tcell.ColorDefault)
	u.root = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(u.status, 1, 0, false).AddItem(u.input, 2, 0, true).
		AddItem(u.result, 2, 0, false).AddItem(grid, len(rows)*2-1, 0, false).
		AddItem(tview.NewBox().SetBackgroundColor(tcell.ColorDefault), 0, 1, false).AddItem(help, 2, 0, false)
	u.root.SetBackgroundColor(tcell.ColorDefault)
	u.root.SetBorder(true).SetTitle(" Lordulator ").SetBorderColor(tcell.ColorTeal).SetBorderPadding(1, 1, 2, 2)
	u.small = tview.NewTextView().SetTextAlign(tview.AlignCenter).SetText("Увеличьте терминал до 64 × 24\nCtrl+C — выход")
	u.small.SetBackgroundColor(tcell.ColorDefault)
	u.app.SetRoot(u.root, true).SetFocus(u.input).EnableMouse(true).EnablePaste(true)
	u.app.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		width, height := screen.Size()
		if width < 64 || height < 24 {
			u.small.SetRect(0, 0, width, height)
			u.small.Draw(screen)
			return true
		}
		u.root.SetRect(0, 0, width, height)
		return false
	})
	u.app.SetInputCapture(u.capture)
	return u
}

func (u *ui) refreshStatus() {
	mode := "RAD"
	if u.options.AngleMode == calculator.Degrees {
		mode = "DEG"
	}
	memory := "—"
	if value, stored := u.memory.Value(); stored {
		memory = strconv.FormatFloat(value, 'g', -1, 64)
	}
	u.status.SetText("Режим: " + mode + "    Память: " + memory)
}

func (u *ui) calculate() {
	value, err := calculator.Evaluate(u.input.GetText(), u.options)
	if err != nil {
		u.result.SetText("Ошибка: " + err.Error())
		return
	}
	if value == 0 {
		value = 0
	}
	u.result.SetText("= " + strconv.FormatFloat(value, 'g', -1, 64))
}

func (u *ui) insert(text string) {
	for _, r := range text {
		u.input.InputHandler()(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone), func(tview.Primitive) {})
	}
}

func (u *ui) press(spec buttonSpec) {
	switch spec.label {
	case "MC":
		u.memory.Clear()
		u.refreshStatus()
	case "MR":
		u.insert(u.memory.Recall())
	case "MS", "M+", "M-":
		var err error
		switch spec.label {
		case "MS":
			err = u.memory.Store(u.input.GetText(), u.options)
		case "M+":
			err = u.memory.Add(u.input.GetText(), u.options)
		case "M-":
			err = u.memory.Subtract(u.input.GetText(), u.options)
		}
		if err != nil {
			u.result.SetText("Ошибка: " + err.Error())
		} else {
			u.result.SetText("Память обновлена")
		}
		u.refreshStatus()
	case "RAD/DEG":
		if u.options.AngleMode == calculator.Radians {
			u.options.AngleMode = calculator.Degrees
		} else {
			u.options.AngleMode = calculator.Radians
		}
		u.refreshStatus()
		u.result.SetText("")
	case "=":
		u.calculate()
	case "C":
		u.input.SetText("")
		u.result.SetText("")
	case "DEL":
		u.input.InputHandler()(tcell.NewEventKey(tcell.KeyBackspace2, 0, tcell.ModNone), func(tview.Primitive) {})
	case "EXIT":
		u.app.Stop()
	default:
		u.insert(spec.text)
	}
}

func (u *ui) capture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyCtrlC:
		u.app.Stop()
		return nil
	case tcell.KeyEscape:
		u.press(buttonSpec{label: "C"})
		u.app.SetFocus(u.input)
		return nil
	case tcell.KeyTab:
		u.moveFocus(1)
		return nil
	case tcell.KeyBacktab:
		u.moveFocus(-1)
		return nil
	}
	if u.app.GetFocus() == u.input {
		switch event.Key() {
		case tcell.KeyDown:
			u.app.SetFocus(u.focus[1])
			return nil
		case tcell.KeyUp:
			u.app.SetFocus(u.focus[len(u.focus)-1])
			return nil
		}
	}
	if u.app.GetFocus() != u.input {
		switch event.Key() {
		case tcell.KeyLeft:
			u.moveFocus(-1)
			return nil
		case tcell.KeyRight:
			u.moveFocus(1)
			return nil
		case tcell.KeyUp:
			u.moveFocus(-columns)
			return nil
		case tcell.KeyDown:
			u.moveFocus(columns)
			return nil
		case tcell.KeyRune, tcell.KeyBackspace, tcell.KeyBackspace2, tcell.KeyDelete:
			u.app.SetFocus(u.input)
			if event.Rune() == '=' {
				u.calculate()
				return nil
			}
			return event
		}
	}
	if event.Key() == tcell.KeyRune && event.Rune() == '=' {
		u.calculate()
		return nil
	}
	return event
}

func (u *ui) moveFocus(delta int) {
	for i, item := range u.focus {
		if item == u.app.GetFocus() {
			index := (i + delta) % len(u.focus)
			if index < 0 {
				index += len(u.focus)
			}
			u.app.SetFocus(u.focus[index])
			return
		}
	}
	u.app.SetFocus(u.input)
}
