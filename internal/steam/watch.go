package steam

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type watcher struct {
	path    string
	offset  int64
	running map[string]bool
}

// Watch calls onLaunch each time a game is launched. It blocks until ctx is cancelled or the steam
// log can't be read.
func Watch(ctx context.Context, onLaunch func()) error {
	steamDir, err := dir()
	if err != nil {
		return fmt.Errorf("finding steam directory: %w", err)
	}

	w, err := newWatcher(filepath.Join(steamDir, "logs", "gameprocess_log.txt"))
	if err != nil {
		return err
	}

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			launches, err := w.poll()
			if err != nil {
				return err
			}
			for range launches {
				onLaunch()
			}
		}
	}
}

func newWatcher(path string) (*watcher, error) {
	w := &watcher{path: path, running: map[string]bool{}}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return w, nil
	}
	if err != nil {
		return nil, fmt.Errorf("checking steam log: %w", err)
	}
	w.offset = info.Size()
	return w, nil
}

// poll reads the lines added since the last poll and returns the number of games launched.
func (w *watcher) poll() (int, error) {
	lines, err := w.readLines()
	if err != nil {
		return 0, fmt.Errorf("reading steam log: %w", err)
	}

	launches := 0
	for _, line := range lines {
		if w.isLaunch(line) {
			launches++
		}
	}
	return launches, nil
}

func (w *watcher) readLines() ([]string, error) {
	file, err := os.Open(w.path)
	if errors.Is(err, fs.ErrNotExist) {
		w.offset = 0
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	// steam rotates its logs, so a smaller file means it was replaced
	if info.Size() < w.offset {
		w.offset = 0
	}

	_, err = file.Seek(w.offset, io.SeekStart)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	// a trailing partial line is left for the next poll
	end := bytes.LastIndexByte(data, '\n') + 1
	w.offset += int64(end)
	return strings.Split(string(data[:end]), "\n"), nil
}

func (w *watcher) isLaunch(line string) bool {
	// logged when steam starts, clears games left over from a steam crash
	if strings.Contains(line, "Client version:") {
		clear(w.running)
		return false
	}

	closed := regexp.MustCompile(`Remove (\d+) from running list`).FindStringSubmatch(line)
	if closed != nil {
		delete(w.running, closed[1])
		return false
	}

	launched := regexp.MustCompile(`AppID (\d+) adding PID`).FindStringSubmatch(line)
	if launched == nil || w.running[launched[1]] {
		return false
	}
	w.running[launched[1]] = true
	return true
}
