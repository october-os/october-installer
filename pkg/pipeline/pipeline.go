package pipeline

import (
	"fmt"

	"github.com/october-os/october-installer/pkg/json_parser"
)

type Context struct {
	Config json_parser.Installation
}

type Step struct {
	Name string
	Run  func(ctx *Context) error
}

func Run(steps []Step, ctx *Context) error {
	for _, step := range steps {
		fmt.Printf("%s...\n", step.Name)
		if err := step.Run(ctx); err != nil {
			return fmt.Errorf("%s: %w", step.Name, err)
		}
		fmt.Printf("%s Done!\n", step.Name)
	}

	return nil
}
