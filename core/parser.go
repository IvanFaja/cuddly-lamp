package core

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
)

func main() {
	file, err := os.Open("/path/to/file.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

var requestLineRe = regexp.MustCompile(
	`^(?P<url>(?:\{\{[^}]+\}\}|\S)+)$`,
)

type Executor interface {
	Run(params map[string]string) (string, error)
}

type State int

const (
	StateFindStartToken State = iota // 0
	StateFindUrl
	StateFindHeaders
	StateFindBody
	StateDone
)

type CoreParser struct {
	currentError error
	currentState State
	prevState    State
	Variables    map[string]string
	data         RequestDefinition
	buffer       []RequestDefinition
}

type RequestDefinition struct {
	Title     string
	Method    string
	Url       string
	Headers   map[string]string
	memBuffer *bytes.Buffer
}

func (p RequestDefinition) Body() []byte {
	temp := p.memBuffer.Bytes()
	if temp != nil {
		return temp
	}
	return []byte{}
}

func (p RequestDefinition) Write(data []byte) error {
	p.memBuffer.Write(data)
	return nil
}

func (p RequestDefinition) Reset() {
	p.memBuffer.Reset()
}

func (r RequestDefinition) Clone() RequestDefinition {
	clone := NewRequestDefinition(r.Title, r.Method, r.Url)
	if r.Headers != nil {
		clone.Headers = maps.Clone(r.Headers)
	}
	clone.memBuffer.Write(r.memBuffer.Bytes())
	r.memBuffer.Reset()
	return clone
}

func NewRequestDefinition(title string, method string, url string) RequestDefinition {
	var memBuffer bytes.Buffer
	data := RequestDefinition{Title: title, Method: method, Url: url, Headers: make(map[string]string), memBuffer: &memBuffer}
	return data
}

func NewScanner() *CoreParser {
	data := NewRequestDefinition("", "", "")
	buffer := make([]RequestDefinition, 0, 10)
	return &CoreParser{data: data, buffer: buffer, Variables: map[string]string{}}
}

func (p *CoreParser) Data() RequestDefinition {
	return p.data.Clone()
}

func (p *CoreParser) Feed(line string) error {
	line = strings.TrimSpace(line)

	switch p.currentState {
	case StateDone:
		return p.BuildRequest(line)
	case StateFindStartToken:
		return p.RemoveEmptyLines(p.LoadVariables(p.RemoveComments(p.ParseTitle)))(line)
	case StateFindUrl:
		return p.RemoveEmptyLines(p.RemoveComments(p.ParseUrl))(line)
	case StateFindBody:
		return p.RemoveEmptyLines(p.RemoveComments(p.ParseBody))(line)
	case StateFindHeaders:
		return p.RemoveComments(p.ParseHeaders)(line)

	}
	return fmt.Errorf("Unexpected token")
}

func (p *CoreParser) IsCommandComplete(moreData bool) bool {
	if !moreData {
		return len(p.data.Method) != 0 && len(p.data.Url) != 0
	}
	return p.currentState == StateDone || p.prevState == StateDone
}

func (p *CoreParser) Reset() {
	p.data.Title = ""
	p.data.Method = ""
	p.data.Url = ""
	clear(p.data.Headers)
	p.data.Reset()
	p.currentState = 0
	p.prevState = 0

}

func (p *CoreParser) RemoveComments(callback func(string) error) func(string) error {
	bounded := func(line string) error {
		if len(line) > 0 && "#" == line[:1] && len(line) > 2 && "###" != line[:3] {
			return nil
		}
		return callback(line)
	}
	return bounded
}
func (p *CoreParser) RemoveEmptyLines(callback func(string) error) func(string) error {
	return func(line string) error {
		if len(line) == 0 {
			return nil
		}
		return callback(line)
	}
}
func (p *CoreParser) LoadVariables(callback func(string) error) func(string) error {
	return func(line string) error {
		if len(line) > 0 && line[:1] == "@" {
			name, value, found := strings.Cut(line[1:], "=")
			if !found {
				return fmt.Errorf("Expected Variable definition")
			}
			p.Variables[strings.TrimSpace(name)] = strings.TrimSpace(value)
			return nil
		}
		return callback(line)
	}
}
func (p *CoreParser) ParseTitle(line string) error {
	if "###" == line[:3] {
		p.data = NewRequestDefinition("", "", "")
		p.data.Title = strings.TrimSpace(line[3:])
		p.prevState, p.currentState = p.currentState, StateFindUrl
		return nil
	}

	return fmt.Errorf("Expected ### token ")
}

func (p *CoreParser) ParseUrl(line string) error {
	fields := strings.Fields(line)
	p.prevState, p.currentState = p.currentState, StateFindUrl
	if len(fields) > 0 {
		method := fields[0]
		switch method {
		case http.MethodGet,
			http.MethodHead,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodConnect,
			http.MethodOptions,
			http.MethodTrace:
			if len(fields) < 2 {
				return fmt.Errorf("Expected url definition at %d", len(method))
			}
			match := requestLineRe.FindStringSubmatch(fields[1])
			if match == nil {
				return fmt.Errorf("Unexpected character at %d", len(method))
			}
			urlIdx := requestLineRe.SubexpIndex("url")
			p.data.Method = method
			p.data.Url = match[urlIdx]
			p.prevState, p.currentState = p.currentState, StateFindHeaders
			return nil
		default:
			return fmt.Errorf("Invalid Method: %s", method)
		}

	}

	return fmt.Errorf("No request definition found")
}

func (p *CoreParser) FindComments(line string) error {
	if len(line) > 0 && "#" == line[:1] {
		return nil
	}
	p.prevState, p.currentState = p.currentState, p.prevState
	return nil

}

func (p *CoreParser) EmptyLine(line string) bool {
	return len(strings.TrimSpace(line)) == 0
}

func (p *CoreParser) BuildRequest(line string) error {
	p.buffer = append(p.buffer, p.Data())
	p.Reset()
	p.prevState, p.currentState = p.currentState, StateFindStartToken
	return p.Feed(line)
}

func (p *CoreParser) ParseHeaders(line string) error {
	if len(line) == 0 {
		p.prevState, p.currentState = p.currentState, StateFindBody
		return nil
	}
	if slices.Contains([]State{StateFindUrl, StateFindHeaders}, p.prevState) == false {
		return fmt.Errorf("Unexpected Line")
	}
	name, value, found := strings.Cut(line, ":")
	if !found {
		return fmt.Errorf("Expected Header declaration")
	}
	p.data.Headers[strings.TrimSpace(name)] = strings.TrimSpace(value)
	return nil

}

func (p *CoreParser) ParseBody(line string) error {
	if len(line) > 2 && "###" == line[:3] {
		p.prevState, p.currentState = p.currentState, StateDone
		return p.Feed(line)
	}
	p.data.Write([]byte(line))
	return nil
}
func (p *CoreParser) Load(lines string) ([]RequestDefinition, error) {
	for n, line := range strings.Split(strings.ReplaceAll(lines, "\r\n", "\n"), "\n") {
		if err := p.Feed(line); err != nil {
			return nil, errors.Join(fmt.Errorf("Error at line %d:", n), err)
		}
	}
	if p.IsCommandComplete(false) {
		p.buffer = append(p.buffer, p.Data())
	}
	temp := p.buffer
	p.buffer = make([]RequestDefinition, 0, 10)
	return temp, nil
}
