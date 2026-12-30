package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds"
)

var version = "dev"

// built adds the commit to the version of a program that is no release.
func built(version string) string {
	b, ok := debug.ReadBuildInfo()
	if version != "dev" || !ok {
		return version
	}
	of := map[string]string{}
	for _, s := range b.Settings {
		of[s.Key] = s.Value
	}
	if at := of["vcs.revision"]; len(at) > 9 {
		version += " " + at[:9] + " of " + of["vcs.time"]
	}
	if of["vcs.modified"] == "true" {
		version += ", changed"
	}
	return version
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	root, err := cmds.NewRootCommand(built(version))
	if err == nil {
		err = root.ExecuteContext(ctx)
	}
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "marginalia:", err)
		os.Exit(1)
	}
}
