package presence

import (
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/stretchr/testify/require"
)

func TestPresence(t *testing.T) {
	p, now := New(), time.Now()
	p.now = func() time.Time { return now }
	ann, bob := comments.Person{ID: "a", Name: "Ann"}, comments.Person{ID: "b"}
	_, moved := p.Others("b")
	require.True(t, p.Put(Place{Person: ann, Window: "1", Path: "x.c", Point: &Spot{3, 4}, From: &Spot{1, 2}}))
	<-moved
	all, _ := p.Others("b")
	require.Len(t, all, 1)
	require.Equal(t, Spot{3, 4}, *all[0].Point)
	require.Nil(t, all[0].From, "half of a selection is none")
	all, _ = p.Others("a")
	require.Empty(t, all, "nobody sees themselves")
	require.True(t, p.Put(Place{Person: bob, Window: "2", Point: &Spot{-1, 0}}))
	p.Rename(comments.Person{ID: "b", Name: "Bob"})
	all, _ = p.Others("a")
	require.Equal(t, "Bob", all[0].Name)
	require.Nil(t, all[0].Point)
	p.Drop("b", "2")
	all, _ = p.Others("a")
	require.Empty(t, all)
	now = now.Add(gone + time.Second)
	all, _ = p.Others("b")
	require.Empty(t, all, "a window that says nothing is forgotten")
	for i := range most {
		require.True(t, p.Put(Place{Person: ann, Window: string(rune('a' + i))}))
	}
	require.False(t, p.Put(Place{Person: ann, Window: "one more"}))
}
