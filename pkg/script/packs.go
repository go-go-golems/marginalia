package script

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/pkg/errors"
)

// ---- the packs that come with the program. Each is a folder with an index.js, and is
// written with the same words as a script of a repository.

//go:embed packs
var packs embed.FS

// within the runtime, their files have absolute paths. Those of the repository never do
const inside = "/" + module + "/"

// packFile gives a file of a pack, which asks for it with an absolute path.
func packFile(p string) ([]byte, error) {
	b, err := packs.ReadFile("packs/" + strings.TrimPrefix(p, inside))
	if err != nil || !strings.HasPrefix(p, inside) {
		return nil, require.ModuleFileDoesNotExistError
	}
	return translated(p, b)
}

// PackNames are those that a script can load: marginalia/<name>
func PackNames() []string {
	out := []string{}
	all, _ := packs.ReadDir("packs")
	for _, e := range all {
		out = append(out, e.Name())
	}
	return out
}

// pack gives what the index.js of a pack exports.
func (r *rules) pack(vm *goja.Runtime, name string) (goja.Value, error) {
	v, err := r.runtime.Require.Require(inside + name + "/index.js")
	if err != nil {
		return nil, err
	}
	return v.ToObject(vm).Get("default"), nil
}

// A Pack has parts that a repository can use one by one.
type Pack struct {
	Name  string
	Parts []struct {
		Name  string `json:"name"`
		About string `json:"about"`
	}
}

// Packs are those that come with the program.
func Packs(ctx context.Context) ([]Pack, error) {
	r, err := open(&origin{read: map[string]string{}})
	if err != nil {
		return nil, err
	}
	defer r.close()
	out := []Pack{}
	for _, name := range PackNames() {
		said, err := r.call(ctx, limit, func(vm *goja.Runtime) (goja.Value, error) {
			host, err := r.prepare(vm)
			if err != nil {
				return nil, err
			}
			v, err := r.pack(vm, name)
			if err != nil {
				return nil, err
			}
			return call(host, "parts", v)
		})
		if err != nil {
			return nil, errors.Wrap(err, name)
		}
		p := Pack{Name: name}
		if err := json.Unmarshal([]byte(said), &p.Parts); err != nil {
			return nil, errors.Wrap(err, name)
		}
		out = append(out, p)
	}
	return out, nil
}

// Copied is a pack that belongs to the repository now.
type Copied struct {
	Files  []string // from the top of the repository
	Import string   // what a script writes to load it, from the file that it has or gets
	Begun  string   // the script that was made for it, if there was none
}

// CopyPack writes the files of a pack to a folder of the repository that does not exist
// yet. to can be "": then it is one in .marginalia.d, next to the script.
func CopyPack(root, name, to string) (*Copied, error) {
	if !slices.Contains(PackNames(), name) {
		return nil, errors.Errorf("there is no pack %q. There is: %s", name, strings.Join(PackNames(), ", "))
	}
	found, parts, err := look(root)
	if err != nil {
		return nil, err
	}
	home := FolderName // of the script that loads it
	if len(found) > 0 && found[0] != FolderName {
		if found[0] == config.Name {
			return nil, errors.Errorf("the settings are in %s, which cannot load a copy. Write them in a script first: marginalia help javascript", config.Name)
		}
		if home = "."; to == "" {
			return nil, errors.Errorf("there is %s, so %s cannot be used. Name another folder, such as --to tools/%s", Name, FolderName, name)
		}
	}
	if to == "" {
		to = path.Join(FolderName, name)
	}
	to = path.Clean(filepath.ToSlash(to))
	if !filepath.IsLocal(to) || to == FolderName || to == "." {
		return nil, errors.Errorf("%q is no folder of its own in the repository", to)
	}
	if _, err := os.Lstat(filepath.Join(root, to)); err == nil {
		return nil, errors.Errorf("%s is there already, and would be overwritten", to)
	}
	from, err := filepath.Rel(home, filepath.FromSlash(to))
	if err != nil {
		return nil, err
	}
	out := &Copied{Import: filepath.ToSlash(from) + "/index.js"}
	if !strings.HasPrefix(out.Import, "../") {
		out.Import = "./" + out.Import
	}
	write := func(p string, b []byte) error {
		out.Files = append(out.Files, p)
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			return err
		}
		return os.WriteFile(full, b, 0o644) // #nosec G306 -- source of the repository
	}
	all := path.Join("packs", name)
	err = fs.WalkDir(packs, all, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, err := packs.ReadFile(p)
		if err != nil {
			return err
		}
		return write(to+strings.TrimPrefix(p, all), b)
	})
	if err != nil || len(parts) > 0 {
		return out, err
	}
	out.Begun = FolderName + "/" + name + ".js"
	return out, write(out.Begun, fmt.Appendf(nil, "import %s from '%s';\n\nexport default s => s.use(%[1]s());\n", name, out.Import))
}
