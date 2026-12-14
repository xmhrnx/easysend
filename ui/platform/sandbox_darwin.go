//go:build darwin && !ios

package platform

/*
#include <stdlib.h>
*/
import "C"

import (
	"log"
	"os"
	"unsafe"
)

// macOS can redirect HOME and TMPDIR when it initializes the App Sandbox.
// Go reads the original environment next to argv, while libc sees the
// redirected values. Use the container before opening settings, creating
// the TLS identity or acquiring Giode's single-instance lock.
func init() {
	if nativeEnv("APP_SANDBOX_CONTAINER_ID") == "" {
		return
	}
	for _, key := range []string{"APP_SANDBOX_CONTAINER_ID", "HOME", "TMPDIR"} {
		value := nativeEnv(key)
		if value == "" || value == os.Getenv(key) {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			log.Printf("Mac sandbox: setting %s: %v", key, err)
		}
	}
}

func nativeEnv(key string) string {
	name := C.CString(key)
	defer C.free(unsafe.Pointer(name))
	return C.GoString(C.getenv(name))
}
