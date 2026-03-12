package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

// CloneRepo clones the given repository URL into the provided destination directory.
// The destination directory must already exist and be empty.
func CloneRepo(ctx context.Context, repoURL, destDir string) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("ensure dest dir: %w", err)
	}

	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", repoURL, ".")
	cmd.Dir = destDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git clone: %w", err)
	}
	return nil
}

