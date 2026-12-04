// Command gogpu-patch runs a Go build or run with the Windows close-veto fix.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	module  = "github.com/gogpu/gogpu"
	version = "v0.54.1"
)

func main() {
	if len(os.Args) < 3 || (os.Args[1] != "build" && os.Args[1] != "run") {
		log.Fatal("usage: gogpu-patch <build|run> [go arguments]")
	}
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	list := exec.CommandContext(ctx, "go", "list", "-m", "-json", module)
	list.Stderr = os.Stderr
	data, err := list.Output()
	if err != nil {
		return fmt.Errorf("resolve GoGPU: %w", err)
	}
	var selected struct {
		Version string
		Replace *struct{}
	}
	if err := json.Unmarshal(data, &selected); err != nil {
		return fmt.Errorf("read GoGPU module selection: %w", err)
	}
	if selected.Version != version || selected.Replace != nil {
		return fmt.Errorf("close-veto patch requires unreplaced GoGPU %s", version)
	}

	download := exec.CommandContext(ctx, "go", "mod", "download", "-json", module+"@"+version)
	download.Stderr = os.Stderr
	data, err = download.Output()
	if err != nil {
		return fmt.Errorf("download GoGPU %s: %w: %s", version, err, data)
	}
	var source struct{ Dir string }
	if err := json.Unmarshal(data, &source); err != nil {
		return fmt.Errorf("read GoGPU module directory: %w", err)
	}

	patch, err := filepath.Abs("patches/gogpu-" + version + "-windows-close-veto.patch")
	if err != nil {
		return err
	}
	scratch, err := os.MkdirTemp("", "goyui-gogpu-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)

	moduleCopy := filepath.Join(scratch, "gogpu")
	if err := os.CopyFS(moduleCopy, os.DirFS(source.Dir)); err != nil {
		return fmt.Errorf("copy GoGPU %s: %w", version, err)
	}

	apply := exec.CommandContext(ctx, "git", "apply", "--", patch)
	apply.Dir = moduleCopy
	apply.Stdout, apply.Stderr = os.Stdout, os.Stderr
	if err := apply.Run(); err != nil {
		return fmt.Errorf("apply GoGPU close-veto patch: %w", err)
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		contents, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(scratch, name), contents, 0600); err != nil {
			return err
		}
	}
	modfile := "-modfile=" + filepath.Join(scratch, "go.mod")
	edit := exec.CommandContext(ctx, "go", "mod", "edit", modfile, "-replace="+module+"="+moduleCopy)
	edit.Stderr = os.Stderr
	if err := edit.Run(); err != nil {
		return fmt.Errorf("select patched GoGPU: %w", err)
	}

	command := append([]string{args[0], modfile}, args[1:]...)
	build := exec.CommandContext(ctx, "go", command...)
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	build.Stdin, build.Stdout, build.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("go %s with GoGPU close-veto patch: %w", args[0], err)
	}
	return nil
}
