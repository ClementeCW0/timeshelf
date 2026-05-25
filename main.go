package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	//"time"

	"github.com/ClementeCW0/timeshelf/src"
	//"golang.org/x/tools/go/analysis/passes/nilfunc"

	"github.com/jroimartin/gocui"
)

type StopWatch struct {
	ElapsedTime float32 `json:"elapsed_time"`
	Running     bool    `json:"running"`
}

type Store struct {
	// Save structures to memory
	StopWatches map[string]*StopWatch `json:"stopwatches"`
	path        string
}

func LoadStore(path string) (*Store, error) {
	// Vibe coded method, needs verification
	store := &Store{
		StopWatches: make(map[string]*StopWatch),
		path:        path,
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return store, nil
		}
		return nil, err
	}

	err = json.Unmarshal(data, store)
	if err != nil {
		print("path: ", path, "\n")
		return nil, err
	}
	return store, nil
}

func (s *Store) Save() error {
	// Vibe coded method, needs verification
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) CreateSW(name string) error {
	// Vibe coded method, needs verification
	if _, exists := s.StopWatches[name]; exists {
		return fmt.Errorf("timer already exists")
	}

	s.StopWatches[name] = &StopWatch{}

	return s.Save()
}

func (s *Store) DeleteSW(name string) error {
	// Vibe coded method, needs verification
	delete(s.StopWatches, name)
	return s.Save()
}

func (s *Store) StartTimer(name string) error {
	// Vibe coded method, needs verification
	timer, exists := s.StopWatches[name]
	if !exists {
		return fmt.Errorf("timer not found")
	}

	timer.Running = true

	return s.Save()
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
	store, err := LoadStore(parameters.JSON_FILE)
	if err != nil {
		panic(err)
	}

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
