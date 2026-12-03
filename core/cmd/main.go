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
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func main() {
	var k = koanf.New(".")
	f := flag.NewFlagSet("config", flag.ContinueOnError)
	httpFiles := flag.String("files", ".", "Folder to find .http files")
	headless := flag.Bool("headless", false, "run all requests described in https files with no ui ")
	f.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <positional_arg>\n\nOptions:\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("error config loading file: %v", err)
		}
	}
	if err := k.Load(env.Provider(".", env.Opt{
		TransformFunc: func(k, v string) (string, any) {
			// Transform the key.
			k = strings.ToLower(k)
			k = strings.TrimSpace(k)

			return k, v
		},
	}), nil); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("error loading env vars: %v", err)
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
				log.Print("error on file ", f, err)
			} else {
				items = append(items, req...)

			}
		} else {
			log.Fatal("error on file ", f, err)
		}
		scanner.Reset()
	}
	var client = &http.Client{}
	if *headless {
		flows := make([]view.Flow, len(items))
		start := time.Now()
		var failures int
		for n, item := range items {
			r, err := core.ExecuteWithProps(item, client, 30*time.Second, func(name string) (string, bool) {

				if v := k.String(name); len(v) > 0 {
					return v, true
				}
				value, ok := scanner.Variables[name]
				return value, ok
			})

			flows[n] = view.Flow{Req: view.Request{Title: item.Title,
				Name: fmt.Sprintf("%s %s", item.Method, item.Url[:min(len(item.Url), 20)]),
			},
				Res: view.Response{
					Status:  r.Status,
					Headers: r.Headers,
					Data:    r.Data,
					Err:     err,
				},
			}
			if err != nil || !flows[n].OK() {
				failures++
			}

		}
		t := time.Now()
		elapsed := t.Sub(start)

		result := view.RenderHeadlessSummary("local", flows, elapsed, true)
		fmt.Print(result)
		if failures > 0 {
			os.Exit(1)
			return
		}
		return

	}
	viewItems := make([]view.Flow, len(items))
	for n, r := range items {
		viewItems[n] = view.Flow{Req: view.Request{Title: r.Title, Name: fmt.Sprintf("%s %s", r.Method, r.Url[:min(len(r.Url), 20)])}}
	}

	m := view.NewModel(viewItems, func(id int) view.Response {
		r, err := core.ExecuteWithProps(items[id], client, 30*time.Second, func(name string) (string, bool) {

			if v := k.String(name); len(v) > 0 {
				return v, true
			}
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
