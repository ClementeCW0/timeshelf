package main

import (
	"encoding/json"
	"fmt"
	"github.com/ClementeCW0/timeshelf/src"
	"log"
	"os"

	"github.com/jroimartin/gocui"
)

type StopWatch struct {
	Name        string  `json:"name"`
	ElapsedTime float32 `json:"elapsed_time"`
	Running     bool    `json:"running"`
}

func create_sw(name string) {
	Sw := StopWatch(name, 0, false)
	json_data, err := os.ReadFile(parameters.JSON_FILE)
	json.Marshal(Sw)
}

func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()
	if v, err := g.SetView("hello", maxX/2-7, maxY/2, maxX/2+7, maxY/2+2); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		fmt.Fprintln(v, "Hello world!")
	}
	return nil
}

func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit
}

func main() {
	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		log.Panicln(err)
	}
	defer g.Close()

	g.SetManagerFunc(layout)

	if err := g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit); err != nil {
		log.Panicln(err)
	}

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		log.Panicln(err)
	}
}
