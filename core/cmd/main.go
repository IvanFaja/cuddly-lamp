package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	core "github.com/IvanFaja/cuddly-lamp"
	"github.com/IvanFaja/cuddly-lamp/view"
	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func main() {
	var k = koanf.New(".")
	f := flag.NewFlagSet("config", flag.ContinueOnError)
	httpFiles := flag.String("files", ".", "Folder to find .http files")
	f.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <positional_arg>\n\nOptions:\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("error loading file: %v", err)
		}
	}
	var files []string
	filepath.Walk(*httpFiles, func(path string, f os.FileInfo, _ error) error {
		if !f.IsDir() && strings.EqualFold(filepath.Ext(f.Name()), ".http") {
			files = append(files, path)
		}
		return nil
	})
	fmt.Println(files)
	scanner := core.NewScanner()
	var items []core.RequestDefinition
	for _, f := range files {
		content, err := os.ReadFile(f)
		if err == nil {
			req, err := scanner.Load(string(content))
			if err != nil {
				log.Print("error on file {}: {}", f, err)
			} else {
				items = append(items, req...)

			}
		} else {
			log.Fatal("error on file ", f, err)
		}
	}
	viewItems := make([]view.Flow, len(items))
	for n, r := range items {
		viewItems[n] = view.Flow{Req: view.Request{Title: r.Title, Name: fmt.Sprintf("%s %s", r.Method, r.Url[:min(len(r.Url), 20)])}}
	}
	var client = &http.Client{}
	m := view.NewModel(viewItems, func(id int) view.Response {
		r, err := core.ExecuteWithProps(items[id], client, 30*time.Second, func(name string) (string, bool) {
			value, ok := scanner.Variables[name]
			return value, ok
		})
		if err != nil {
			return view.Response{Err: err}
		}
		return view.Response{Status: r.Status, Headers: r.Headers, Data: r.Data}
	})
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

}
