package template

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"strings"

	"github.com/botlabs-gg/yagpdb/v2/lib/template"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
)

const DefaultMaxOps = 10000
const DefaultMaxOutput = 4000

const DelimLeft = "{{"
const DelimRight = "}}"

type TemplateContext struct {
	name  string
	data  map[string]interface{}
	funcs map[string]interface{}

	MaxOps    int
	MaxOutput int64

	// Only parse templates, see CheckMessage.
	parseOnly bool
}

func NewContext(name string, maxOps int, providers ...ContextProvider) *TemplateContext {
	data := make(map[string]interface{}, len(standardDataMap))
	maps.Copy(data, standardDataMap)

	funcs := make(map[string]interface{}, len(standardFuncMap))
	maps.Copy(funcs, standardFuncMap)

	for _, provider := range providers {
		provider.ProvideData(data)
		provider.ProvideFuncs(funcs)
	}

	if maxOps == 0 {
		maxOps = DefaultMaxOps
	}

	return &TemplateContext{
		name:  name,
		data:  data,
		funcs: funcs,

		MaxOps:    maxOps,
		MaxOutput: DefaultMaxOutput,
	}
}

func (c *TemplateContext) ParseAndExecuteMessage(m *actions.MessageWithActions) error {
	return m.RenderText(c.ParseAndExecute)
}

func (c *TemplateContext) ParseAndExecute(text string) (string, error) {
	if text == "" || !strings.Contains(text, DelimLeft) {
		return text, nil
	}

	tmpl, err := c.Parse(text)
	if err != nil {
		return "", err
	}
	if c.parseOnly {
		return text, nil
	}

	return c.Execute(tmpl)
}

// CheckMessage parses every template of the message without running them. Running them could
// change KV entries, like a counter with kvIncrease.
func (c *TemplateContext) CheckMessage(m *actions.MessageWithActions) error {
	check := *c
	check.parseOnly = true
	return check.ParseAndExecuteMessage(m)
}

func (c *TemplateContext) Parse(text string) (*template.Template, error) {
	return template.New(c.name).
		Delims(DelimLeft, DelimRight).
		Funcs(c.funcs).
		Parse(text)
}

func (c *TemplateContext) Execute(tmpl *template.Template) (string, error) {
	tmpl = tmpl.MaxOps(c.MaxOps)

	var buf bytes.Buffer
	w := LimitWriter(&buf, c.MaxOutput)

	err := tmpl.Execute(w, c.data)
	if err != nil {
		if err == io.ErrShortWrite {
			err = fmt.Errorf("output exceeded %d characters", c.MaxOutput)
		}
		return "", err
	}

	res := buf.String()

	return res, nil
}

func (c *TemplateContext) Set(key string, value interface{}) {
	c.data[key] = value
}
