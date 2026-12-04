package tui

import "github.com/rivo/tview"

func Run() error {
	app := tview.NewApplication()
	view := tview.NewTextView().SetText("Lordulator\nCtrl+C — выход")
	view.SetBorder(true).SetTitle("Lordulator")
	return app.SetRoot(view, true).Run()
}
