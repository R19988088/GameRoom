// Command relaunch runs one core on one rom, closes it, then starts another
// game the way the app does when a player goes back to the shelf and picks a
// second card. It exists to answer "does the second game kill the process",
// which the window can only answer by eye.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/R19988088/GameRoom/internal/core"
)

func main() {
	args := os.Args[1:]
	if len(args) < 4 {
		fmt.Println("usage: relaunch <retroarch dir> <coreA> <romA> <coreB> <romB> ... [seconds]")
		return
	}
	secs := 3.0
	if v, err := strconv.ParseFloat(args[len(args)-1], 64); err == nil {
		secs = v
		args = args[:len(args)-1]
	}
	// After the optional seconds, the args are the retroarch dir followed by
	// core/rom pairs: an odd count is what a well-formed run looks like.
	if len(args) < 5 || len(args)%2 == 0 {
		fmt.Println("usage: relaunch <retroarch dir> <coreA> <romA> <coreB> <romB> ... [seconds]")
		return
	}
	raDir := args[0]
	sysDir := filepath.Join(raDir, "system")
	if s := os.Getenv("GAMEROOM_PROBE_SYS"); s != "" {
		sysDir = s
	}
	for i := 0; i+1 < len(args); i += 2 {
		coreName, rom := args[i+1], args[i+2]
		corePath := filepath.Join(raDir, "cores", coreName+"_libretro.dll")
		fmt.Printf("== game %d core=%s rom=%s\n", i/2+1, coreName, rom)
		st := time.Now()
		s, err := core.Start(corePath, rom, sysDir)
		if err != nil {
			fmt.Println("START_FAIL", err)
			os.Exit(3)
		}
		fmt.Printf("started in %v\n", time.Since(st))
		// The app plays the core's sound through waveOut, which drains the
		// pipe: without a reader the core blocks inside its audio callback and
		// the run never returns a frame.
		go func(p *core.AudioPipe) {
			buf := make([]float32, 2048)
			for {
				if _, err := p.Read(buf); err != nil {
					return
				}
			}
		}(s.Audio())
		go s.Run()
		time.Sleep(time.Duration(secs * float64(time.Second)))
		fmt.Printf("ran frames=%d size=%v descs=%d\n", s.Frames(), s.Rotation(), len(s.InputDescs()))
		st = time.Now()
		s.Close()
		fmt.Printf("closed in %v\n", time.Since(st))
	}
	fmt.Println("RESULT OK")
}
