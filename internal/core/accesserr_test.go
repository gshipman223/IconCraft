package core

import (
	"context"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"testing"
)

func pathErr(errno syscall.Errno) error {
	return &fs.PathError{Op: "open", Path: "/Applications/X.app/.iconcraft-write-check-1", Err: errno}
}

func TestClassifyWriteRefusal(t *testing.T) {
	cases := map[string]error{
		writeRefusedAppManagement: pathErr(syscall.EPERM),
		writeRefusedOwnership:     pathErr(syscall.EACCES),
		writeRefusedReadOnly:      pathErr(syscall.EROFS),
	}
	for want, err := range cases {
		if got := classifyWriteRefusal(err); got != want {
			t.Errorf("%v: got %q want %q", err, got, want)
		}
	}
	if got := classifyWriteRefusal(os.ErrPermission); got != writeRefusedAppManagement {
		t.Errorf("bare ErrPermission should keep App Management guidance, got %q", got)
	}
}

// Regression for issues #10/#11: a root-owned app (EACCES) must not be
// reported as an App Management block that no toggle can clear.
func TestOwnershipRefusalIsNotAppManagement(t *testing.T) {
	e, n, a, asset := fixture(t)
	n.probeErr = pathErr(syscall.EACCES)
	_, err := e.Apply(context.Background(), a.ID, asset.ID)
	if err == nil {
		t.Fatal("expected apply failure")
	}
	if strings.Contains(err.Error(), "App Management protection") {
		t.Fatalf("EACCES must not be blamed on App Management: %s", err)
	}
	check, cerr := e.CheckAppAccess(context.Background(), "")
	if cerr != nil {
		t.Fatal(cerr)
	}
	if check.Status == "blocked" {
		t.Fatalf("setup check reported App Management block for an ownership refusal: %+v", check)
	}
	n.probeErr = pathErr(syscall.EPERM)
	check, _ = e.CheckAppAccess(context.Background(), "")
	if check.Status != "blocked" {
		t.Fatalf("EPERM should still report blocked, got %+v", check)
	}
}
