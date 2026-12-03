package app

import (
	"context"
	"os/exec"
)

// gitCommand runs git inside a project folder treated as untrusted content.
// A folder copied or unzipped (not cloned) keeps its own .git/config, and
// core.fsmonitor there names a command that commands such as ls-files would
// execute; it is forced off. New git invocations must use this helper.
// (The rev-parse check in projects.go does not consult fsmonitor; the
// regression test in docs_test.go asserts that too.)
func gitCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	full := append([]string{"-c", "core.fsmonitor=false", "-C", dir}, args...)
	return exec.CommandContext(ctx, "git", full...)
}
