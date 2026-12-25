package command

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com"
	"go.laravel.com/console"

	"github.com/mehdi-fathi/eloquent-filter/helpers"
)

//go:embed modelfilter.stub
var modelFilterStub string

// MakeEloquentFilter writes a sample model filter file.
type MakeEloquentFilter struct {
	Namespace string
}

func (*MakeEloquentFilter) Name() string { return "eloquent-filter:filter" }
func (*MakeEloquentFilter) Description() string {
	return "Create a model filter"
}

func (*MakeEloquentFilter) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "name", Description: "The filter name", Required: true},
		{Name: "path", Description: "Directory to write the filter file", Required: false},
	}
}

func (c *MakeEloquentFilter) Run(ctx context.Context, cons *console.Console) error {
	_ = ctx
	if len(cons.Args) == 0 {
		return fmt.Errorf("name is required")
	}
	name := cons.Args[0]
	dir := ""
	if len(cons.Args) > 1 {
		dir = cons.Args[1]
	}
	className, file, err := c.classPath(name, dir)
	if err != nil {
		return err
	}
	if _, err := os.Stat(file); err == nil {
		return fmt.Errorf("%s Already Exists!", file)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
		return err
	}
	parts := strings.Split(className, `\`)
	base := parts[len(parts)-1]
	ns := strings.TrimSuffix(className, `\`+base)
	body := strings.ReplaceAll(modelFilterStub, "{{class}}", base)
	body = strings.ReplaceAll(body, "{{namespace}}", ns)
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		return err
	}
	cons.Success(base + " Created Successfully!")
	return nil
}

func (c *MakeEloquentFilter) classPath(name, dir string) (string, string, error) {
	parts := strings.Split(name, `\`)
	for i, part := range parts {
		parts[i] = helpers.Studly(part)
	}
	className := parts[len(parts)-1]
	nsParts := parts[:len(parts)-1]
	namespace := `App\ModelFilters\`
	if c.Namespace != "" {
		namespace = c.Namespace
	}
	fq := namespace + strings.Join(nsParts, `\`)
	if len(nsParts) > 0 {
		fq += `\`
	}
	fq += className
	if !strings.HasSuffix(fq, "Filter") {
		fq += "Filter"
	}
	fileName := fq
	if i := strings.LastIndex(fq, `\`); i >= 0 {
		fileName = fq[i+1:]
	}
	rel := fileName
	if dir != "" {
		rel = filepath.Join(dir, fileName)
	} else {
		rel = strings.ReplaceAll(strings.TrimSuffix(fq, `\`+fileName), `\`, string(filepath.Separator))
		rel = filepath.Join(rel, fileName)
	}
	return fq, rel + ".go", nil
}
