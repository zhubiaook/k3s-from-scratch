package configfilearg

import (
	"log"
	"os"
	"slices"

	"go.yaml.in/yaml/v4"
)

var DefaultParser = &Parser{
	After:       []string{"server", "agent"},
	ConfigFlags: []string{"--config", "-c"},
}

type Parser struct {
	After       []string
	ConfigFlags []string
}

func (p *Parser) Parse(args []string) ([]string, error) {
	if len(args) < 4 || !slices.Contains(p.After, args[1]) {
		return args, nil
	}

	configPath := p.findConfigFileFlag(args[2:])
	if configPath == "" {
		return args, nil
	}

	configFile, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	config := make(map[string]string)
	if err := yaml.Load(configFile, config); err != nil {
		return nil, err
	}

	out := make([]string, 0, 2*len(config)+2)
	out = append(out, args[0], args[1])
	for k, v := range config {
		out = append(out, "--"+k, v)
	}

	return append(out, args[2:]...), nil
}

func (p *Parser) findConfigFileFlag(args []string) string {
	var i int
	for _, flag := range p.ConfigFlags {
		i = slices.Index(args, flag)
		if i != -1 {
			break
		}
	}

	if i != -1 && len(args) > i {
		return args[i+1]
	}
	return ""
}

func MustParse(args []string) []string {
	result, err := DefaultParser.Parse(args)
	if err != nil {
		log.Fatalf("parse args error: %v\n", err)
	}
	return result
}
