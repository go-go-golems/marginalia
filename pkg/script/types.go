package script

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/pkg/errors"
)

//go:embed types.d.ts
var declarations string

// generics are for the builders whose rules get something that depends on the place.
var generics = map[string]string{
	"tickets":    "<T = Ticket>",
	"collection": "<T = Text>",
	"folder":     "<T>",
	"page":       "<Given extends unknown[] = [c: Context]>",
	"section":    "<Given extends unknown[]>",
	"card":       "<T, Given extends unknown[] = [thing: T, c: Context]>",
	"head":       "<Given extends unknown[] = [document: Document, c: Context]>",
	"search":     "<T>",
	"query":      "<T>",
}

// Types declares the words of a script for an editor. They come from the table in
// grammar.js, and what the rules get from the Go types that they are made of.
func Types(ctx context.Context) (string, error) {
	packs, err := Packs(ctx)
	if err != nil {
		return "", err
	}
	parts := []string{}
	for _, x := range packs[0].Parts {
		parts = append(parts, "'"+x.Name+"'")
	}
	vm := goja.New()
	host, err := ours(vm, "grammar.js", grammar, "exports", vm.NewObject())
	if err != nil {
		return "", err
	}
	v, err := call(host, "grammar")
	if err != nil {
		return "", err
	}
	var kinds []struct {
		Name  string      `json:"name"`
		Words [][3]string `json:"words"` // the word, the sentence, the arguments
	}
	if err := json.Unmarshal([]byte(v.String()), &kinds); err != nil {
		return "", errors.Wrap(err, "the grammar")
	}
	entries, builders := &strings.Builder{}, &strings.Builder{}
	for _, x := range []struct {
		name   string
		of     any
		fields bool // whether .field(…) can be about it, or about what it belongs to
	}{{"Ticket", ticket{}, true}, {"Text", text{}, true}, {"SourceSymbol", Symbol{}, false}, {"File", file{}, true}, {"Document", document{}, true},
		{"Section", section{}, false}, {"Word", Word{}, false}, {"Commit", Commit{}, false}} {
		fmt.Fprintf(entries, "  export interface %s {\n", x.name)
		fields(entries, reflect.TypeOf(x.of))
		if x.fields {
			entries.WriteString("    fields: Fields;\n")
		}
		entries.WriteString("  }\n")
	}
	for _, k := range kinds {
		name, gives := builderOf(k.Name), "this"
		if k.Name == "query" {
			name, gives = "Query", "Query<T>"
		}
		fmt.Fprintf(builders, "  export interface %s%s {\n", name, generics[k.Name])
		own := k.Name == "query" // whether use is another word here, or none
		for _, w := range k.Words {
			own = own || w[0] == "use"
			fmt.Fprintf(builders, "    /** %s */\n    %s%s: %s;\n", w[1], w[0], w[2], gives)
		}
		if !own {
			about, more := "a function that gets this builder, or a fragment", ""
			if k.Name == "site" {
				about, more = about+", or a pack or parts of one", " | Pack | PackPart"
			}
			fmt.Fprintf(builders, "    /** %s */\n    use(...parts: (((b: this) => unknown) | Fragment%s)[]): this;\n", about, more)
		}
		builders.WriteString("  }\n")
	}
	builders.WriteString("  export interface FragmentWords {\n")
	for _, k := range kinds {
		if k.Name != "query" {
			b := builderOf(k.Name)
			if g := generics[k.Name]; g != "" && !strings.HasPrefix(g, "<T = ") && !strings.HasPrefix(g, "<Given extends unknown[] = ") {
				b += "<any>" // what it is about has no usual value
			}
			fmt.Fprintf(builders, "    %s?: Record<string, (b: %s, ...args: any[]) => unknown>;\n", k.Name, b)
		}
	}
	builders.WriteString("  }\n")
	return strings.NewReplacer("  /*entries*/\n", entries.String(), "  /*builders*/\n", builders.String(),
		"/*states*/ string", "'"+strings.Join(comments.States, "' | '")+"'",
		"/*parts*/ string", strings.Join(parts, " | ")).Replace(declarations), nil
}

func builderOf(kind string) string { return strings.ToUpper(kind[:1]) + kind[1:] + "Builder" }

// fields writes those of a Go type, with the names that they have in a rule.
func fields(b *strings.Builder, t reflect.Type) {
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Anonymous {
			fields(b, f.Type)
			continue
		}
		fmt.Fprintf(b, "    %s: %s;\n", f.Tag.Get("json"), typeOf(f))
	}
}

func typeOf(f reflect.StructField) string {
	if f.Name == "Ticket" { // Go has its path, and the rule gets the ticket
		return "Ticket | null"
	}
	switch f.Type.Kind() { //nolint:exhaustive // the test compares all of them with a file
	case reflect.Int:
		return "number"
	case reflect.Map:
		return "Record<string, any>"
	case reflect.Slice:
		if f.Type.Elem().Kind() == reflect.Struct {
			return "Section[]"
		}
		return "string[]"
	}
	return "string"
}
