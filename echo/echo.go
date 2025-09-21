package echo

import (
	"strings"
	"syscall"
)

// Echo implements Unix-like echo using syscall.Write.
func Echo(args []string) string {
	newline := true

	if len(args) > 0 && args[0] == "-n" {
		args = args[1:]
		newline = false
	}

	input := strings.Join(args, " ")
	var output strings.Builder

	for i := 0; i < len(input); i++ {
		c := input[i]
		if c == '\\' && i+1 < len(input) {
			i++
			next := input[i]
			switch next {
			case 'n':
				output.WriteByte('\n')
			case 't':
				output.WriteByte('\t')
			case '\\':
				output.WriteByte('\\')
			default:
				output.WriteByte('\\')
				output.WriteByte(next)
			}
		} else {
			output.WriteByte(c)
		}
	}

	if newline {
		output.WriteByte('\n')
	}

	syscall.Write(1, []byte(output.String()))
	return output.String()
}
