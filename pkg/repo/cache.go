package repo

import (
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// kept keeps the results of a function: for a time, or while a key stays the same.
type kept[K comparable, V any] struct {
	mu   sync.Mutex
	memo map[K]entry[V]
}

type entry[V any] struct {
	when time.Time
	key  string
	v    V
}

func (k *kept[K, V]) get(at K, f func(old entry[V], ok bool) (entry[V], bool)) V {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.memo == nil {
		k.memo = map[K]entry[V]{}
	}
	old, ok := k.memo[at]
	if e, fresh := f(old, ok); fresh {
		k.memo[at] = e
		return e.v
	}
	return old.v
}

// within: compute again after d.
func (k *kept[K, V]) within(at K, d time.Duration, f func() V) V {
	return k.get(at, func(old entry[V], ok bool) (entry[V], bool) {
		if ok && time.Since(old.when) < d {
			return old, false
		}
		v := f()
		return entry[V]{when: time.Now(), v: v}, true
	})
}

// while: compute again if key is another one.
func (k *kept[K, V]) while(at K, key string, f func() V) V {
	return k.get(at, func(old entry[V], ok bool) (entry[V], bool) {
		if ok && old.key == key {
			return old, false
		}
		return entry[V]{key: key, v: f()}, true
	})
}

// OnChange keeps one result until a file of the repository changes.
type OnChange[V any] struct{ k kept[struct{}, V] }

func (o *OnChange[V]) Get(r *Repo, f func() V) V {
	return o.k.while(struct{}{}, r.StampAll(), f)
}

// AtOnce is for how many files something is computed at the same time. The computer is
// used for other things, too.
const AtOnce = 4

// PerFile keeps what was found in each file until that file changes. It belongs to one
// question about the files as they are now, and is always asked with the complete list.
type PerFile[V any] struct {
	mu    sync.Mutex
	parts map[string]part[V]
}

type part[V any] struct {
	stamp string
	v     V
}

// All gives the results for these files, in their order. It reads only those that have
// changed, some at the same time, and forgets files that are not in the list. Nobody may
// change a result: later calls give it again. Requests that ask at once wait for each
// other.
func (k *PerFile[V]) All(r *Repo, paths []string, find func(path, text string) V) []V {
	k.mu.Lock()
	defer k.mu.Unlock()
	now, failed := make([]part[V], len(paths)), make([]bool, len(paths))
	var g errgroup.Group
	g.SetLimit(AtOnce)
	for i, p := range paths {
		// before it is read: a change in between gives another stamp the next time
		stamp := r.Stamp(p, "")
		if old, ok := k.parts[p]; ok && old.stamp == stamp {
			now[i] = old
			continue
		}
		g.Go(func() error {
			b, err := r.bytes(p, "")
			now[i], failed[i] = part[V]{stamp, find(p, tidy(b))}, err != nil
			return nil
		})
	}
	_ = g.Wait() // nothing in it fails
	out := make([]V, len(paths))
	k.parts = make(map[string]part[V], len(paths))
	for i, p := range paths {
		out[i] = now[i].v
		if !failed[i] {
			k.parts[p] = now[i]
		}
	}
	return out
}
