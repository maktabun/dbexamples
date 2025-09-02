package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/maktabun/dbexamples/badgerdbexample"
)

func main() {
	// Use ./data folder inside project root
	dataDir := filepath.Join(".", "data")
	_ = os.MkdirAll(dataDir, 0755)

	db := badgerdbexample.New(dataDir)
	defer db.Close()

	// --- Create ---
	fmt.Println("CREATE: user:1 -> Alice")
	if err := db.CreateOrUpdate("user:1", "Alice"); err != nil {
		log.Fatal(err)
	}

	// --- Read ---
	fmt.Println("READ user:1")
	val, err := db.Read("user:1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("  value =", val)

	// --- Update ---
	fmt.Println("UPDATE user:1 -> Alice Cooper")
	if err := db.CreateOrUpdate("user:1", "Alice Cooper"); err != nil {
		log.Fatal(err)
	}
	val, _ = db.Read("user:1")
	fmt.Println("  value =", val)

	// --- List ---
	fmt.Println("LIST all users:")
	if err := db.List("user:"); err != nil {
		log.Fatal(err)
	}

	// --- Delete ---
	fmt.Println("DELETE user:1")
	if err := db.Delete("user:1"); err != nil {
		log.Fatal(err)
	}

	fmt.Println("VERIFY deletion:")
	val, err = db.Read("user:1")
	if err != nil {
		fmt.Println("  not found (as expected)")
	} else {
		fmt.Println("  value =", val)
	}
}
