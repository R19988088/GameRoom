//go:build windows

package core

// The launcher is built with -H windowsgui, so it has no console: a crash that
// prints to stderr leaves nothing behind. Everything that explains one — which
// core was loaded, when it was unloaded, and the fault itself — is appended to
// 数据/logs/GameRoom.log, a path the app points here at boot.

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var (
	logMu   sync.Mutex
	logFile atomic.Value // string
)

// SetLogPath names the file the core's own lines go to. An empty path turns the
// logging off; a build that wants it silent can leave it unset.
func SetLogPath(p string) { logFile.Store(p) }

// Log appends one line, time first: the last lines before a fault are what say
// which game and which call it died in.
func Log(format string, args ...any) {
	p, _ := logFile.Load().(string)
	if p == "" {
		return
	}
	logMu.Lock()
	defer logMu.Unlock()
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, time.Now().Format("2006-01-02 15:04:05.000")+" "+format+"\n", args...)
}
