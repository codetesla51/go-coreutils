package cat

import (
	"os"
	"strconv"
	"syscall"
)

func Cat() {
	args := os.Args[1:]
	lineNumber := false

	// Handle -n flag
	if len(args) > 0 && args[0] == "-n" {
		lineNumber = true
		args = args[1:]
	}

	if len(args) < 1 {
		syscall.Write(syscall.Stderr, []byte("No files provided\n"))
		return
	}

	for _, fileName := range args {
		err := catFile(fileName, lineNumber)
		if err != nil {
			syscall.Write(syscall.Stderr, []byte("Error: "+err.Error()+"\n"))
		}
	}
}

func catFile(fileName string, lineNumber bool) error {
	fd, err := syscall.Open(fileName, syscall.O_RDONLY, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)

	buf := make([]byte, 1024)
	lineCount := 1
	atLineStart := true

	for {
		n, err := syscall.Read(fd, buf)
		if err != nil {
			return err
		}
		if n == 0 {
			break // EOF
		}

		out := []byte{}
		for i := 0; i < n; i++ {
			b := buf[i]
			if atLineStart && lineNumber {
				numStr := strconv.Itoa(lineCount) + "\t"
				out = append(out, []byte(numStr)...)
				atLineStart = false
			}
			out = append(out, b)
			if b == '\n' {
				atLineStart = true
				lineCount++
			}
		}
		syscall.Write(syscall.Stdout, out)
	}

	return nil
}
