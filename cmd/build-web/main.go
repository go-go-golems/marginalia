// build-web builds the page in web/ and puts it where the program takes it from:
// internal/web/embed/public. Run it with "go generate ./internal/web".
//
// It works in a container (Dagger), so only Docker is needed. With BUILD_WEB_LOCAL=1,
// or without Docker, it uses the pnpm of this computer.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"dagger.io/dagger"
	"github.com/pkg/errors"
)

const image = "node:24"

var errNoDagger = errors.New("Dagger does not answer")

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "build-web:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	root, err := findRoot()
	if err != nil {
		return err
	}
	web := filepath.Join(root, "web")
	built, err := os.MkdirTemp("", "marginalia-web-")
	if err != nil {
		return errors.WithStack(err)
	}
	defer func() { _ = os.RemoveAll(built) }()
	if os.Getenv("BUILD_WEB_LOCAL") == "1" {
		err = local(ctx, web, built)
	} else if err = container(ctx, web, built); errors.Is(err, errNoDagger) {
		fmt.Fprintf(os.Stderr, "build-web: %v; now with the pnpm of this computer\n", err)
		err = local(ctx, web, built)
	}
	if err != nil {
		return err
	}
	// only when there is a new page, the old one goes
	to := filepath.Join(root, "internal", "web", "embed", "public")
	if err := os.RemoveAll(to); err != nil {
		return errors.WithStack(err)
	}
	return errors.Wrap(os.CopyFS(to, os.DirFS(built)), "copy the page")
}

func container(ctx context.Context, web, built string) error {
	pnpm, err := manager(web)
	if err != nil {
		return err
	}
	client, err := dagger.Connect(ctx, dagger.WithLogOutput(os.Stderr))
	if err != nil {
		return errors.Wrap(errNoDagger, err.Error())
	}
	defer func() { _ = client.Close() }()
	source := client.Host().Directory(web, dagger.HostDirectoryOpts{Exclude: []string{"dist", "node_modules"}})
	_, err = client.Container().From(image).
		WithEnvVariable("PNPM_HOME", "/pnpm").
		WithEnvVariable("COREPACK_ENABLE_DOWNLOAD_PROMPT", "0").
		WithMountedCache("/pnpm/store", client.CacheVolume("marginalia-pnpm-store")).
		WithDirectory("/web", source).
		WithWorkdir("/web").
		WithExec([]string{"npm", "install", "--global", pnpm}).
		WithExec([]string{"pnpm", "install", "--frozen-lockfile", "--store-dir", "/pnpm/store"}).
		WithExec([]string{"pnpm", "run", "build"}).
		Directory("dist").Export(ctx, built)
	return errors.Wrap(err, "build in a container")
}

func local(ctx context.Context, web, built string) error {
	for _, words := range [][]string{{"install", "--frozen-lockfile"}, {"run", "build", "--outDir", built, "--emptyOutDir"}} {
		c := exec.CommandContext(ctx, "pnpm", words...)
		c.Dir, c.Stdout, c.Stderr = web, os.Stderr, os.Stderr
		if err := c.Run(); err != nil {
			return errors.Wrap(err, "pnpm "+words[0])
		}
	}
	return nil
}

// manager is the version of pnpm that package.json asks for, such as "pnpm@10.15.1".
func manager(web string) (string, error) {
	var p struct {
		PackageManager string `json:"packageManager"`
	}
	b, err := os.ReadFile(filepath.Join(web, "package.json"))
	if err == nil {
		err = json.Unmarshal(b, &p)
	}
	if err == nil && !strings.HasPrefix(p.PackageManager, "pnpm@") {
		err = errors.New("package.json names no version of pnpm")
	}
	return p.PackageManager, err
}

func findRoot() (string, error) {
	d, err := os.Getwd()
	for err == nil {
		if _, no := os.Stat(filepath.Join(d, "go.mod")); no == nil {
			return d, nil
		}
		up := filepath.Dir(d)
		if up == d {
			err = errors.New("there is no go.mod above this folder")
		}
		d = up
	}
	return "", err
}
