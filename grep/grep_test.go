package grep
import (
  "os"
  "path/filepath"
  "testing"
  "time"
  "fmt"
  )
func TestGrepFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	os.WriteFile(path, []byte("foo\nbar\nbaz\n"), 0644)
start := time.Now()
	opt := GrepOption{}
	count, err :=   grepFile("foo", path, opt)
	if err != nil {
		t.Fatal(err)
	}
	elapsed:= time.Since(start)
	if count != 1 {
		t.Fatalf("expected 1 match, got %d", count)
		
	}
	fmt.Printf("Elapsed time: %s\n", elapsed)
}