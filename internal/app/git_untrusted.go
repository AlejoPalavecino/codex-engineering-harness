package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// ErrMissingGitObject reports a local read that needs an object the clone
// has not downloaded. The app does not fetch it: doing so would run whatever
// the project's .git/config names as its transport.
var ErrMissingGitObject = errors.New("el clon es parcial y falta descargar un objeto de Git; la app no lo descarga porque eso puede ejecutar comandos definidos en el .git/config del proyecto. Si confiás en su origen, ejecutá git status en una terminal dentro del proyecto y volvé a intentar")

// explainGitError turns a read that failed for lack of a missing object into
// ErrMissingGitObject; it returns any other error as is.
func explainGitError(err error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) && bytes.Contains(exit.Stderr, []byte("from promisor remote")) {
		return fmt.Errorf("%w (%w)", ErrMissingGitObject, err)
	}
	return err
}

// gitListFiles lists, NUL-separated, the tracked and untracked files that Git
// does not ignore. --sparse keeps a sparse index from being expanded:
// expanding it needs every tree, and git 2.56 crashes when a missing one
// cannot be fetched. Git before 2.35 has no such option and rejects it with
// its usage status, 129; there the list is read without it.
func gitListFiles(ctx context.Context, root string, patterns ...string) ([]byte, error) {
	list := func(opts ...string) ([]byte, error) {
		args := append([]string{"ls-files", "-z"}, opts...)
		args = append(args, "--cached", "--others", "--exclude-standard", "--")
		return gitCommand(ctx, root, append(args, patterns...)...).Output()
	}
	out, err := list("--sparse")
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 129 {
		return list()
	}
	return out, err
}

// gitContentCommand is gitCommand for commands that compare file contents.
// Those run the clean filter that .gitattributes assigns to a changed file,
// and the project's own config can define it as any command. Filters the
// project defines are replaced by the person's own definition of the same
// name (Git LFS installed for the user), or turned off.
func gitContentCommand(ctx context.Context, dir string, args ...string) (*exec.Cmd, error) {
	overrides, err := projectFilterOverrides(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("no se pudieron revisar los filtros de Git del proyecto: %w", err)
	}
	cmd := gitCommand(ctx, dir, args...)
	// The environment, unlike -c, admits a filter name that contains "=".
	n, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	for _, kv := range overrides {
		cmd.Env = append(cmd.Env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", n, kv[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", n, kv[1]))
		n++
	}
	if len(overrides) > 0 {
		cmd.Env = append(cmd.Env, fmt.Sprintf("GIT_CONFIG_COUNT=%d", n))
	}
	return cmd, nil
}

func projectFilterOverrides(ctx context.Context, dir string) ([][2]string, error) {
	out, err := gitCommand(ctx, dir, "config", "--includes", "--show-scope", "-z", "--get-regexp", `^filter\.`).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return nil, nil // no filters at all
	}
	if err != nil {
		return nil, err
	}
	own := map[string]string{}
	var names []string
	fields := strings.Split(string(out), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		key, value, _ := strings.Cut(fields[i+1], "\n")
		dot := strings.LastIndexByte(key, '.')
		if dot < len("filter.") {
			continue
		}
		switch fields[i] {
		case "local", "worktree":
			if name := key[:dot]; !slices.Contains(names, name) {
				names = append(names, name)
			}
		default:
			own[key] = value
		}
	}
	var overrides [][2]string
	for _, name := range names {
		required := own[name+".required"]
		if required == "" {
			required = "false"
		}
		overrides = append(overrides,
			[2]string{name + ".clean", own[name+".clean"]},
			[2]string{name + ".smudge", own[name+".smudge"]},
			[2]string{name + ".process", own[name+".process"]},
			[2]string{name + ".required", required})
	}
	return overrides, nil
}

// lsRemoteOrigin runs ls-remote against the URL of origin from an empty
// folder outside the project. The project's config is not loaded there, so
// its core.sshCommand, credential helpers, uploadpack or protocol rules
// cannot run a command; the person's own Git configuration still applies.
func lsRemoteOrigin(ctx context.Context, root string, opts []string, patterns ...string) ([]byte, error) {
	out, err := gitCommand(ctx, root, "remote", "get-url", "origin").Output()
	if err != nil {
		return nil, err
	}
	url := strings.TrimRight(string(out), "\r\n")
	if isRelativeGitPath(url) {
		abs, err := filepath.Abs(filepath.Join(root, filepath.FromSlash(url)))
		if err != nil {
			return nil, err
		}
		url = abs
	}
	empty, err := os.MkdirTemp("", "chuli-ls-remote-*")
	if err != nil {
		return nil, fmt.Errorf("no se pudo preparar la lectura del remoto: %w", err)
	}
	defer os.RemoveAll(empty)
	args := append([]string{"-c", "protocol.ext.allow=never", "ls-remote"}, opts...)
	args = append(append(args, "--", url), patterns...)
	cmd := gitRemoteCommand(ctx, empty, args...)
	// The ceiling keeps git from finding a repository above the empty folder.
	// GIT_NO_LAZY_FETCH reaches the upload-pack of a remote that is a folder.
	cmd.Env = append(cmd.Env, "GIT_CEILING_DIRECTORIES="+filepath.Dir(empty), "GIT_NO_LAZY_FETCH=1")
	return cmd.Output()
}

// isRelativeGitPath reports whether a remote URL is a relative local path,
// by git's own rule: no scheme, and no colon before the first slash.
func isRelativeGitPath(url string) bool {
	if url == "" || filepath.IsAbs(url) || strings.HasPrefix(url, "/") || strings.HasPrefix(url, "~") {
		return false
	}
	if runtime.GOOS == "windows" && filepath.VolumeName(url) != "" {
		return false
	}
	colon, slash := strings.IndexByte(url, ':'), strings.IndexByte(url, '/')
	return colon < 0 || (slash >= 0 && slash < colon)
}
