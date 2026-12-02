package core

import (
	"errors"
	"os"
	"syscall"
)

// Bundle-write refusal classes. macOS App Management (and SIP / macl
// protection) refuses with EPERM; ordinary POSIX ownership refuses with
// EACCES; a read-only volume (disk image, translocated copy) with EROFS.
// Only the first can be fixed by switching IconCraft on in App Management,
// so the three must not share one message.
const (
	writeRefusedAppManagement = "app-management"
	writeRefusedOwnership     = "ownership"
	writeRefusedReadOnly      = "read-only"
	writeRefusedOther         = "other"
)

func classifyWriteRefusal(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, syscall.EROFS):
		return writeRefusedReadOnly
	case errors.Is(err, syscall.EACCES):
		return writeRefusedOwnership
	case errors.Is(err, syscall.EPERM):
		return writeRefusedAppManagement
	case errors.Is(err, os.ErrPermission) || permissionDenied(err):
		// No errno available (fakes, wrapped bridge text): keep the
		// historical App Management guidance.
		return writeRefusedAppManagement
	default:
		return writeRefusedOther
	}
}
