package bbolt_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	bolt "go.etcd.io/bbolt"
)

// BenchmarkWrite_Sequential_File measures sequential write performance in file mode.
func BenchmarkWrite_Sequential_File(b *testing.B) {
	db := mustOpenFileDB(b)
	defer db.Close()

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucket([]byte("bench"))
		return err
	}); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if err := db.Update(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("bench"))
			for j := 0; j < 1000; j++ {
				key := []byte(fmt.Sprintf("%08d", i*1000+j))
				val := make([]byte, 32)
				if err := bucket.Put(key, val); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWrite_Sequential_InMemory measures sequential write performance in in-memory mode.
func BenchmarkWrite_Sequential_InMemory(b *testing.B) {
	db := mustOpenInMemoryDB(b)
	defer db.Close()

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucket([]byte("bench"))
		return err
	}); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if err := db.Update(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("bench"))
			for j := 0; j < 1000; j++ {
				key := []byte(fmt.Sprintf("%08d", i*1000+j))
				val := make([]byte, 32)
				if err := bucket.Put(key, val); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWrite_Random_File measures random write performance in file mode.
func BenchmarkWrite_Random_File(b *testing.B) {
	db := mustOpenFileDB(b)
	defer db.Close()

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucket([]byte("bench"))
		return err
	}); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	var counter int
	for i := 0; i < b.N; i++ {
		if err := db.Update(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("bench"))
			for j := 0; j < 1000; j++ {
				counter++
				key := []byte(fmt.Sprintf("%08d", counter*31%1000000))
				val := make([]byte, 32)
				if err := bucket.Put(key, val); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWrite_Random_InMemory measures random write performance in in-memory mode.
func BenchmarkWrite_Random_InMemory(b *testing.B) {
	db := mustOpenInMemoryDB(b)
	defer db.Close()

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucket([]byte("bench"))
		return err
	}); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	var counter int
	for i := 0; i < b.N; i++ {
		if err := db.Update(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("bench"))
			for j := 0; j < 1000; j++ {
				counter++
				key := []byte(fmt.Sprintf("%08d", counter*31%1000000))
				val := make([]byte, 32)
				if err := bucket.Put(key, val); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWrite_Batch_File measures batch write performance in file mode.
func BenchmarkWrite_Batch_File(b *testing.B) {
	db := mustOpenFileDB(b)
	defer db.Close()

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucket([]byte("bench"))
		return err
	}); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := db.Batch(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("bench"))
			for j := 0; j < 1000; j++ {
				key := []byte(fmt.Sprintf("%08d", i*1000+j))
				val := make([]byte, 32)
				if err := bucket.Put(key, val); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWrite_Batch_InMemory measures batch write performance in in-memory mode.
func BenchmarkWrite_Batch_InMemory(b *testing.B) {
	db := mustOpenInMemoryDB(b)
	defer db.Close()

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucket([]byte("bench"))
		return err
	}); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := db.Batch(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("bench"))
			for j := 0; j < 1000; j++ {
				key := []byte(fmt.Sprintf("%08d", i*1000+j))
				val := make([]byte, 32)
				if err := bucket.Put(key, val); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

// mustOpenFileDB opens a file-based database for benchmarking.
func mustOpenFileDB(b testing.TB) *bolt.DB {
	path := filepath.Join(b.TempDir(), "bench.db")
	db, err := bolt.Open(path, 0600, &bolt.Options{
		NoFreelistSync: true,
	})
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		db.Close()
		os.Remove(path)
	})
	return db
}

// mustOpenInMemoryDB opens an in-memory database for benchmarking.
func mustOpenInMemoryDB(b testing.TB) *bolt.DB {
	db, err := bolt.Open("", 0600, &bolt.Options{
		InMemory:     true,
		NoFreelistSync: true,
	})
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		db.Close()
	})
	return db
}
