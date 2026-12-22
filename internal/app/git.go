package app

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// gitCommand runs a git command that only reads (or writes locally) inside a
// project folder treated as untrusted content. A folder copied or unzipped
// (not cloned) keeps its own .git/config:
//   - core.fsmonitor there names a command that commands such as ls-files or
//     status would execute; it is forced off.
//   - If the index needs an object that is missing and the config declares a
//     promisor remote, git fetches it lazily and runs core.sshCommand or an
//     ext:: transport the config names. gitLocalOnlyEnv forbids every
//     transport and lazy fetch, so such a command fails instead.
//
// New git invocations must use this helper. The exceptions: a command that
// compares file contents (status, diff, worktree remove) uses
// gitContentCommand, reading origin's refs uses lsRemoteOrigin, and creating
// a worktree uses gitRemoteCommand. It also hides the console on Windows.
// (The rev-parse check in projects.go does not consult fsmonitor; the
// regression test in docs_test.go asserts that too.)
func gitCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := gitBase(ctx, dir, args...)
	cmd.Env = append(os.Environ(), gitLocalOnlyEnv...)
	return cmd
}

// gitRemoteCommand runs a git command inside the project that may talk to its
// remote: creating a worktree in a partial clone may need to fetch missing
// blobs. It keeps transports, and so the commands the project's config names
// for them, but never prompts for credentials. To read refs use
// lsRemoteOrigin, which does not load that config.
func gitRemoteCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := gitBase(ctx, dir, args...)
	cmd.Env = append(os.Environ(), remoteEnv...)
	return cmd
}

func gitBase(ctx context.Context, dir string, args ...string) *exec.Cmd {
	full := append([]string{"-c", "core.fsmonitor=false", "-C", dir}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	hideConsole(cmd)
	return cmd
}

// gitLocalOnlyEnv keeps a git command from reaching any remote or asking for
// credentials. GIT_ALLOW_PROTOCOL=none takes precedence over protocol.allow
// in the repository's config; GIT_NO_LAZY_FETCH (git 2.44+) also stops the
// lazy fetch itself on versions that know it. LC_ALL=C keeps the messages
// explainGitError looks for in English.
var gitLocalOnlyEnv = []string{"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=none", "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never", "LC_ALL=C"}

// remoteEnv keeps git from prompting for credentials: the app reads the
// remote with whatever access the user already has, or reports it cannot.
var remoteEnv = []string{"GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"}

// lsRemote lists the branch and tag heads of origin without fetching, so
// nothing under .git changes (v3.1 Corte 2 E3). Annotated tags resolve to
// the commit they point at.
func lsRemote(ctx context.Context, root string) (branches, tags map[string]string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := lsRemoteOrigin(ctx, root, []string{"--heads", "--tags"})
	if err != nil {
		return nil, nil, err
	}
	branches, tags = map[string]string{}, map[string]string{}
	peeled := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		sha, ref, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}
		switch {
		case strings.HasPrefix(ref, "refs/heads/"):
			branches[strings.TrimPrefix(ref, "refs/heads/")] = sha
		case strings.HasSuffix(ref, "^{}"):
			peeled[strings.TrimSuffix(strings.TrimPrefix(ref, "refs/tags/"), "^{}")] = sha
		case strings.HasPrefix(ref, "refs/tags/"):
			tags[strings.TrimPrefix(ref, "refs/tags/")] = sha
		}
	}
	for name, sha := range peeled {
		tags[name] = sha
	}
	return branches, tags, nil
}

// gitOutput runs a read-only git command in root and returns its output.
func gitOutput(ctx context.Context, root, stdin string, args ...string) (string, error) {
	cmd := gitCommand(ctx, root, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.Output()
	return string(out), err
}

// isShallow says whether root is a shallow clone, where a missing ancestor
// proves nothing.
func isShallow(ctx context.Context, root string) bool {
	out, err := gitOutput(ctx, root, "", "rev-parse", "--is-shallow-repository")
	return err == nil && strings.TrimSpace(out) == "true"
}

// localCommits returns which of shas are commits present in the clone, with
// their committer time, in a single git call.
func localCommits(ctx context.Context, root string, shas []string) (map[string]int64, error) {
	if len(shas) == 0 {
		return map[string]int64{}, nil
	}
	out, err := gitOutput(ctx, root, strings.Join(shas, "\n")+"\n", "cat-file", "--batch-check=%(objectname) %(objecttype)")
	if err != nil {
		return nil, err
	}
	var present []string
	for _, line := range strings.Split(out, "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == "commit" {
			present = append(present, f[0])
		}
	}
	times := map[string]int64{}
	if len(present) == 0 {
		return times, nil
	}
	out, err = gitOutput(ctx, root, "", append([]string{"show", "-s", "--format=%H %ct"}, present...)...)
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(out, "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			n, _ := strconv.ParseInt(f[1], 10, 64)
			times[f[0]] = n
		}
	}
	return times, nil
}

// reachable returns every commit reachable from sha: one rev-list per stage
// instead of one ancestry check per PR (v3.1 Corte 2 E4).
func reachable(ctx context.Context, root, sha string) (map[string]bool, error) {
	out, err := gitOutput(ctx, root, "", "rev-list", sha, "--")
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			set[line] = true
		}
	}
	return set, nil
}
