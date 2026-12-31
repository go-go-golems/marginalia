package script

import "context"

// Folders is a list of entries, either as they are or divided into folders. An entry is
// a path: that of a text, or of the index.md of a ticket, because two tickets can have
// one name.
type Folders struct {
	Error   string   `json:"error,omitempty"` // then List has all of them
	Folders []Folder `json:"folders,omitempty"`
	List    []string `json:"list,omitempty"`
}

type Folder struct {
	Title string `json:"title"`
	About string `json:"about,omitempty"`
	To    string `json:"to"` // its address
	N     int    `json:"n"`  // how many entries
	Folders
}

// Count says how many folders there are, on all levels.
func (f Folders) Count() int {
	n := len(f.Folders)
	for _, x := range f.Folders {
		n += x.Count()
	}
	return n
}

// Folders gives the lists that the script describes, by the address of their page:
// /tickets, or that of the collection. They are computed once after a change.
func (s *Script) Folders(ctx context.Context) map[string]Folders {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.fresh(ctx)
	if err == nil && s.made.folders != nil {
		return s.made.folders
	}
	w, out := s.project.Work(), map[string]Folders{}
	for i, l := range s.rules.Lists {
		if l.Of == "tickets" {
			paths := []string{}
			for _, t := range w.Tickets {
				paths = append(paths, t.Index)
			}
			out["/tickets"] = s.divide(ctx, err, i, "/tickets", paths)
			continue
		}
		for _, c := range w.Collections {
			if c.Name != l.Name {
				continue
			}
			paths := []string{}
			for _, t := range c.Texts {
				paths = append(paths, t.Path)
			}
			out[c.Address] = s.divide(ctx, err, i, c.Below, paths)
		}
	}
	s.made.folders = out
	return out
}

// divide asks for one list. If a rule in it fails, the list has all entries and no folders.
func (s *Script) divide(ctx context.Context, err error, i int, address string, all []string) Folders {
	out := Folders{}
	if err == nil {
		err = s.rules.ask(ctx, limit, "folders", map[string]any{"n": i, "address": address}, &out)
	}
	if err != nil {
		log.Warn().Err(err).Str("list", address).Msg("this list has no folders")
		s.tired(err)
		return Folders{Error: err.Error(), List: all}
	}
	return out
}
