package main

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"github.com/R19988088/GameRoom/internal/library"
)

func main() {
	db, err := sql.Open("sqlite", os.Args[1])
	if err != nil {
		panic(err)
	}
	defer db.Close()
	var n int
	db.QueryRow("SELECT COUNT(*) FROM game").Scan(&n)
	fmt.Println("games", n)
	t := time.Now()
	added, err := library.Rescan(db, os.Args[2])
	fmt.Printf("Rescan: %v added=%d err=%v\n", time.Since(t), added, err)
	t = time.Now()
	lib, err := library.Load(db)
	if err != nil {
		fmt.Println("Load err", err)
		return
	}
	fmt.Printf("Load: %v games=%d platforms=%d sims=%d\n", time.Since(t), len(lib.Games), len(lib.Platforms), len(lib.Sims))
}
