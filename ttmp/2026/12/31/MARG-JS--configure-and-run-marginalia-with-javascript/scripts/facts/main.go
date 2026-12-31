//go:build ignore

// What the interpreter can do, what copying costs, and what cannot be stopped.
package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dlclark/regexp2/v2"
	"github.com/dop251/goja"
)

type entry struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Topics []string `json:"topics"`
	Date   string   `json:"date"`
}

func main() {
	vm := goja.New()
	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	es := []entry{}
	for i := range 2086 {
		es = append(es, entry{fmt.Sprint("A-", i), strings.Repeat("title ", 8), []string{"goja", "auth"}, fmt.Sprintf("2026-%02d-01", i%12+1)})
	}
	run := func(what, code string) {
		t := time.Now()
		v, err := vm.RunString(code)
		text := ""
		if err != nil {
			text = err.Error()
		} else if o, ok := v.(*goja.Object); ok {
			b, _ := o.MarshalJSON()
			text = string(b)
		} else {
			text = v.String()
		}
		fmt.Printf("%-34s %-9v %.70s\n", what, time.Since(t).Round(10*time.Microsecond), text)
	}
	b, _ := json.Marshal(es)
	_ = vm.Set("s", string(b))
	_ = vm.Set("reflected", es)
	run("read 2,086 entries as JSON", "var parsed = JSON.parse(s); parsed.length")
	run("freeze each of them", "const fr = o => { for (const x of Object.values(o)) if (x && typeof x === 'object') fr(x); return Object.freeze(o) }; fr(parsed).length")
	group := "(a => { const m = new Map(); for (const x of a) { const k = x.date.slice(5, 7); m.has(k) ? m.get(k).push(x) : m.set(k, [x]) } return m.size })"
	run("group the copies", group+"(parsed)")
	run("group Go's own structures", group+"(reflected)")
	run("change Go's own structure", "reflected[0].title = 'changed'")
	fmt.Println("   and in Go it is now", es[0].Title)
	for _, code := range []string{
		"'GLIM-12'.match(/(?<n>\\d+)/).groups.n", "(async function*(){})", "export default 1", "/(?<=PR )#(\\d+)/.exec('PR #12')[1]",
		"new Proxy({}, { get: (_, k) => k }).anything", "typeof structuredClone", "typeof Intl", "typeof Object.groupBy",
	} {
		run(code, code)
	}
	limit := func(what, code string) {
		vm.ClearInterrupt()
		t := time.AfterFunc(200*time.Millisecond, func() { vm.Interrupt("stopped after 200 ms") })
		run(what, code)
		t.Stop()
	}
	limit("an endless loop", "for (;;) {}")
	slow := "^(a+)+$"
	for _, n := range []int{20, 22, 24} {
		limit(fmt.Sprintf("/%s/ on %d letters", slow, n), fmt.Sprintf("/%s/.test('%sb')", slow, strings.Repeat("a", n)))
	}
	regexp2.DefaultMatchTimeout = 200 * time.Millisecond // of the library that goja uses for patterns
	limit("28 letters, with its own limit", fmt.Sprintf("/%s/.test('%sb')", slow, strings.Repeat("a", 28)))
	limit("a script that catches it", fmt.Sprintf("try { /%s/.test('%sb') } catch (e) { e.name }", slow, strings.Repeat("a", 28)))
	vm.ClearInterrupt()
	t := time.Now()
	regexp.MustCompile(slow).MatchString(strings.Repeat("a", 24) + "b")
	fmt.Printf("%-34s %v\n", "the same with Go's regexp", time.Since(t).Round(10*time.Microsecond))
}
