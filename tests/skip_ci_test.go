package tests

import (
	"strings"
	"testing"

	"murasame/internal/states"
)

// Forgejo starts no workflow for a push whose head commit message asks to skip CI.
// The queue puts a PR's title in the message of its merge commit, so such a title
// must not keep CI from testing the batch.
func TestSkipCIInATitleDoesNotKeepTheBatchFromBeingTested(t *testing.T) {
	t.Parallel()
	for _, skip := range skipStrings {
		t.Run(skip, func(t *testing.T) {
			t.Parallel()
			f := NewFakeForge(t)
			f.OpenPR(1, map[string]string{"a.txt": "a\n"})
			f.OpenPR(2, map[string]string{"b.txt": "b\n"})
			f.pulls[2].Title = "fix typo " + skip
			q := NewQueue(t, f, baseConfig(f, ""))
			f.Approve(1)
			f.Approve(2)
			q.Tick()

			q.WantState(1, states.Merged)
			q.WantState(2, states.Merged)
			want := "fix typo (" + strings.Trim(skip, "[]") + ")"
			if msg := git(t, f.Bare, "log", "-1", "--format=%s", f.Main()); !strings.Contains(msg, want) {
				t.Fatalf("merge commit %q: want %q in it", msg, want)
			}
		})
	}
}
