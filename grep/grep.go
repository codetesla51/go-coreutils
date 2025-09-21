package grep

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"github.com/fatih/color"
)

type GrepOption struct {
	CaseInsensitive bool
	CountLines      bool
	ShowNumbers     bool
	Invert          bool
	Recursive       bool
	ListFilesOnly   bool
}

func Grep() {
	args := os.Args[1:]
	if len(args) < 2 {
		fmt.Println("Not enough args: need pattern and at least one file")
		return
	}
	opt := GrepOption{}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "-i":
			opt.CaseInsensitive = true
		case "-n":
			opt.ShowNumbers = true
		case "-c":
			opt.CountLines = true
		case "-v":
			opt.Invert = true
		case "-r":
			opt.Recursive = true
		case "-l":
			opt.ListFilesOnly = true
		default:
			fmt.Println("invalid flag", args[0])
		}
		args = args[1:]
	}

	hasError := false
	pattern := args[0]
	fileNames := args[1:]
	grandTotal := 0
	for _, file := range fileNames {
		count, err := grepFile(pattern, file, opt)
		if err != nil {
			fmt.Println("Error processing file", file+":", err)
			hasError = true
			continue
		}
		if opt.CountLines {
			fmt.Printf("%s: %d\n", file, count)
			grandTotal += count
		}
	}
	if len(fileNames) > 1 {
		fmt.Println("Total matches across all files", grandTotal)
	}
	if hasError {
		os.Exit(1)
	}
}

func grepFile(pattern, fileName string, opts GrepOption) (int, error) {
	if opts.CaseInsensitive {
		pattern = "(?i)" + pattern
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return 0, fmt.Errorf("error compiling regex: %v", err)
	}

	info, err := os.Stat(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, fmt.Errorf("Path does not exist: %s", fileName)
		}
		return 0, fmt.Errorf("Error getting info for path %s: %v", fileName, err)
	}

	if info.IsDir() {
		if !opts.Recursive {
			fmt.Fprintf(os.Stderr, "%s: Is a directory\n", fileName)
			return 0, fmt.Errorf("%s is a directory", fileName)
		}

		entries, err := os.ReadDir(fileName)
		if err != nil {
			return 0, fmt.Errorf("error reading directory %s: %v", fileName, err)
		}

		total := 0
		for _, entry := range entries {
			path := filepath.Join(fileName, entry.Name())
			subCount, err := grepFile(pattern, path, opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: %v\n", err)
				continue
			}
			total += subCount
		}
		return total, nil
	}

	file, err := os.Open(fileName)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	bin, err := IsBinary(fileName)
	if err != nil {
		return 0, err
	}
	if bin {
		data, err := os.ReadFile(fileName)
		if err != nil {
			return 0, err
		}
		if re.Match(data) {
			if opts.ListFilesOnly {
				fmt.Println(fileName)
			} else {
				fmt.Printf("Binary file %s matches\n", fileName)
			}
			return 1, nil
		}
		return 0, nil
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0
	count := 0

	// color definitions
	fileColor := color.New(color.FgMagenta).SprintFunc()
	lineColor := color.New(color.FgGreen).SprintFunc()
	matchColor := color.New(color.FgRed).SprintFunc()

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		matched := re.MatchString(line)
		if opts.Invert {
			matched = !matched
		}
		if matched {
			count++
			if opts.ListFilesOnly {
				fmt.Printf("%s:\n", fileName)
				return count, nil
			}

			// highlight matches
			coloredLine := re.ReplaceAllStringFunc(line, func(m string) string {
				return matchColor(m)
			})

			if !opts.CountLines {
				if opts.ShowNumbers {
					if len(os.Args[2:]) > 1 || opts.Recursive {
						fmt.Printf("%s:%s:%s\n", fileColor(fileName), lineColor(lineNum), coloredLine)
					} else {
						fmt.Printf("%s:%s\n", lineColor(lineNum), coloredLine)
					}
				} else {
					if len(os.Args[2:]) > 1 || opts.Recursive {
						fmt.Printf("%s:%s\n", fileColor(fileName), coloredLine)
					} else {
						fmt.Println(coloredLine)
					}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return count, fmt.Errorf("Error during scanning: %v", err)
	}

	return count, nil
}

func IsBinary(filePath string) (bool, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return false, err
	}
	defer f.Close()

	buffer := make([]byte, 1024)
	n, err := f.Read(buffer)
	if err != nil && err != io.EOF {
		return false, err
	}

	if bytes.IndexByte(buffer[:n], 0) != -1 {
		return true, nil
	}

	return false, nil
}