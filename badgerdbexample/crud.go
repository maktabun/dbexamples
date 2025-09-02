package badgerdbexample

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/dgraph-io/badger/v4"
)

// DB wraps a Badger instance.
type DB struct {
	db *badger.DB
}

// New opens (or creates) a new Badger DB in the given folder.
func New(dataDir string) *DB {
	opts := badger.DefaultOptions(filepath.Join(dataDir, "badger"))
	db, err := badger.Open(opts)
	if err != nil {
		log.Fatalf("failed to open Badger DB: %v", err)
	}
	return &DB{db: db}
}

// Close closes the database.
func (d *DB) Close() {
	_ = d.db.Close()
}

// CreateOrUpdate sets a value for a key.
func (d *DB) CreateOrUpdate(key, value string) error {
	return d.db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(key), []byte(value))
	})
}

// Read retrieves a value for a key.
func (d *DB) Read(key string) (string, error) {
	var valCopy []byte
	err := d.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(key))
		if err != nil {
			return err
		}
		valCopy, err = item.ValueCopy(nil)
		return err
	})
	if err != nil {
		return "", err
	}
	return string(valCopy), nil
}

// Delete removes a key.
func (d *DB) Delete(key string) error {
	return d.db.Update(func(txn *badger.Txn) error {
		return txn.Delete([]byte(key))
	})
}

// List prints all keys with a given prefix.
func (d *DB) List(prefix string) error {
	return d.db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		for it.Seek([]byte(prefix)); it.ValidForPrefix([]byte(prefix)); it.Next() {
			item := it.Item()
			k := item.Key()
			v, _ := item.ValueCopy(nil)
			fmt.Printf("%s => %s\n", k, v)
		}
		return nil
	})
}
