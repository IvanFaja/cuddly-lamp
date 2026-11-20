package core

import (
	"bufio"
	"bytes"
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

type Parser interface {
	Next(line string) (Parser, error)
	IsCommandComplete(dataEnd bool) bool
	Build() Executor
}

type State int

const (
	StateFindComment State = iota // 0
	StateFindStart
	StateFindUrl
	StateFindHeaders
	StateFindBody
	StateDone
)

type CoreParser struct {
	complete     bool
	currentError error
	currentState State
	prevState    State
	data         RequestDefinition
}

type RequestDefinition struct {
	Title     string
	Method    string
	Url       string
	Headers   map[string]string
	writer    *bufio.Writer
	memBuffer bytes.Buffer
}

func (p RequestDefinition) Sink() *bufio.Reader {
	reader := bufio.NewReader(&p.memBuffer)
	return reader
}

func (r RequestDefinition) Clone() RequestDefinition {
	clone := RequestDefinition{
		Title:  r.Title,
		Method: r.Method,
		Url:    r.Url,
	}
	if r.Headers != nil {
		clone.Headers = maps.Clone(r.Headers)
	}
	clone.memBuffer.Write(r.memBuffer.Bytes())
	if r.writer != nil {
		clone.writer = bufio.NewWriter(&clone.memBuffer)
	}
	return clone
}
func (p RequestDefinition) Flush() error {
	return p.writer.Flush()
}

func NewRequestDefinition(title string, method string, url string) RequestDefinition {
	var memBuffer bytes.Buffer
	writer := bufio.NewWriter(&memBuffer)
	data := RequestDefinition{Title: title, Method: method, Url: url, Headers: make(map[string]string), writer: writer, memBuffer: memBuffer}
	return data
}

func NewScanner() *CoreParser {
	data := NewRequestDefinition("", "", "")
	return &CoreParser{data: data, currentState: StateFindComment, prevState: StateFindComment}
}

func (p *CoreParser) Data() RequestDefinition {
	return p.data.Clone()
}

func (p *CoreParser) Next(line string) (Parser, error) {
	line = strings.TrimSpace(line)
	switch p.currentState {
	case StateFindComment:
		return p.CommentsNext(line)
	case StateFindStart:
		return p.TitleNext(line)
	case StateFindUrl:
		return p.MethodNext(line)
	case StateFindBody:
		return p.BodyNext(line)
	case StateFindHeaders:
		return p.HeadersNext(line)

	}
	return p, fmt.Errorf("Unexpected token")
}

func (p *CoreParser) IsCommandComplete(dataEnd bool) bool {
	if dataEnd {
		return p.currentState == StateFindBody || (p.prevState == StateFindUrl && p.currentState == StateFindComment)
	}
	return p.currentState == StateDone
}
func (p *CoreParser) Build() Executor {
	return nil
}

func (p *CoreParser) TitleNext(line string) (Parser, error) {
	if "###" == line[:3] {
		p.data = NewRequestDefinition("", "", "")
		p.data.Title = strings.TrimSpace(line[3:])
		p.prevState, p.currentState = p.currentState, StateFindComment
		return p, nil
	}
	return nil, fmt.Errorf("No request definition found")
}

func (p *CoreParser) MethodNext(line string) (Parser, error) {
	fields := strings.Fields(line)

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
				return nil, fmt.Errorf("Expected url definition at %d", len(method))
			}
			match := requestLineRe.FindStringSubmatch(fields[1])
			if match == nil {
				return nil, fmt.Errorf("Unexpected character at %d", len(method))
			}
			urlIdx := requestLineRe.SubexpIndex("url")
			p.data.Method = method
			p.data.Url = match[urlIdx]
			p.prevState, p.currentState = p.currentState, StateFindComment
			return p, nil
		default:
			p.prevState, p.currentState = p.currentState, StateFindComment
			return p.Next(line)
		}
	}
	return nil, fmt.Errorf("No request definition found")
}

func (p *CoreParser) CommentsNext(line string) (Parser, error) {
	if len(line) == 0 {
		return p, nil
	}

	if len(line) > 2 && "###" == line[:3] {
		p.prevState, p.currentState = p.currentState, StateFindStart
		return p.Next(line)
	}
	if len(line) > 0 && "#" == line[:1] {
		return p, nil
	}
	switch p.prevState {
	case StateFindStart:
		p.prevState, p.currentState = p.currentState, StateFindUrl
		return p.Next(line)
	case StateFindUrl:
		p.prevState, p.currentState = p.currentState, StateFindHeaders
		return p.Next(line)
	case StateFindHeaders:

		p.prevState, p.currentState = p.currentState, StateFindHeaders
		return p.Next(line)
	}
	return p, fmt.Errorf("Unexpected Line")
}

func (p *CoreParser) HeadersNext(line string) (Parser, error) {
	if len(line) == 0 {
		p.prevState, p.currentState = p.currentState, StateFindBody
		return p, nil
	}

	if slices.Contains([]State{StateFindComment, StateFindUrl, StateFindHeaders}, p.prevState) == false {
		return p, fmt.Errorf("Unexpected Line")
	}
	name, value, found := strings.Cut(line, ":")
	if !found {
		return p, fmt.Errorf("Expected Header declaration")
	}
	p.data.Headers[strings.TrimSpace(name)] = strings.TrimSpace(value)
	p.prevState, p.currentState = p.currentState, StateFindHeaders
	return p, nil

}

func (p *CoreParser) BodyNext(line string) (Parser, error) {
	if len(line) > 2 && "###" == line[:3] {
		p.prevState, p.currentState = p.currentState, StateDone
	}
	p.data.writer.Write([]byte(line))
	return p, nil
}

type BufferedScanner struct {
	parser Parser
}

func NewBufferedScanner() *BufferedScanner {
	return &BufferedScanner{parser: NewScanner()}
}

func (p *BufferedScanner) ReadAll(in *bufio.Reader) ([]Executor, error) {
	scanner := bufio.NewScanner(in)
	executorList := make([]Executor, 100)
	parser, err := p.parser.Next("")
	if err != nil {
		log.Fatal("parser initialization failed", err)
	}
	for scanner.Scan() {
		line := scanner.Text()
		if parser, err = parser.Next(line); err != nil {
			if parser.IsCommandComplete(false) {
				executorList = append(executorList, parser.Build())
			}
		}

	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return executorList, nil
}
