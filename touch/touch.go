package touch

import (
	"os"
	"syscall"
)

func Touch() {
	args := os.Args[1:]
	if len(args) < 1 {
		syscall.Write(syscall.Stderr, []byte("Usage: touch <file1> [file2 ...]\n"))
		return
	}

	for _, fileName := range args {
		var st syscall.Stat_t
		err := syscall.Stat(fileName, &st)
		if err == nil {
			// File exists
			syscall.Write(syscall.Stdout, []byte(fileName+" already exists\n"))
			continue
		}

		fd, err := syscall.Open(fileName, syscall.O_CREAT|syscall.O_WRONLY, 0644)
		if err != nil {
			syscall.Write(syscall.Stderr, []byte("Error creating file: "+fileName+"\n"))
			continue
		}
		syscall.Close(fd)
		syscall.Write(syscall.Stdout, []byte(fileName+" created successfully\n"))
	}
}
