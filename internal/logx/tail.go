package logx

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// Tail returns the last n lines of the current log file.
func Tail(path string, n int) ([]string, error) {
	if n <= 0 {
		n = 50
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	ring := make([]string, 0, n)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if len(ring) == n {
			copy(ring, ring[1:])
			ring[n-1] = scanner.Text()
		} else {
			ring = append(ring, scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read log: %w", err)
	}
	return ring, nil
}

// TailHumanBytes formats a byte count.
func TailHumanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// FileLogFiles returns the current log file followed by its rotated siblings.
func FileLogFiles(path string, maxFiles int) []string {
	files := []string{path}
	for i := 1; i <= maxFiles; i++ {
		files = append(files, fmt.Sprintf("%s.%d", path, i))
	}
	return files
}

// TailStripANSI removes ANSI escape sequences from a line.
func TailStripANSI(s string) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	var b strings.Builder
	esc := false
	for _, r := range s {
		if esc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				esc = false
			}
			continue
		}
		if r == 0x1b {
			esc = true
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// RedactorReadLastLines returns the last n lines of the current log file.
func (r *Redactor) RedactorReadLastLines(n int) ([]string, error) {
	if n <= 0 {
		n = 50
	}
	f, err := os.Open(r.Rotator.Path())
	if err != nil {
		return nil, err
	}
	defer f.Close()

	ring := make([]string, 0, n)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if len(ring) == n {
			copy(ring, ring[1:])
			ring[n-1] = scanner.Text()
		} else {
			ring = append(ring, scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read log: %w", err)
	}
	return ring, nil
}

// TailFormatLogLine formats a log line with timestamp and level.
func TailFormatLogLine(level LogLevel, timestamp time.Time, message string) string {
	levelStr := level.String()
	if levelStr == "" {
		levelStr = "info"
	}
	return fmt.Sprintf("[%s] [%s] %s", timestamp.Format("2006-01-02T15:04:05"), levelStr, message)
}
