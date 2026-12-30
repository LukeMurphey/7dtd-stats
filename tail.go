package main

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LogDir returns %APPDATA%\7DaysToDie\logs.
func LogDir() string {
	return filepath.Join(os.Getenv("APPDATA"), "7DaysToDie", "logs")
}

// NewestLog returns the most recently modified client log file, or "".
func NewestLog(dir string) string {
	matches, _ := filepath.Glob(filepath.Join(dir, "output_log_*.txt"))
	type fi struct {
		path string
		mod  int64
	}
	var files []fi
	for _, m := range matches {
		if st, err := os.Stat(m); err == nil {
			files = append(files, fi{m, st.ModTime().UnixNano()})
		}
	}
	if len(files) == 0 {
		return ""
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod > files[j].mod })
	return files[0].path
}

// Tailer reads new complete lines from a file that another process is still
// writing. The file is opened only briefly on each read; Go opens files on
// Windows with FILE_SHARE_READ|FILE_SHARE_WRITE, so the game can keep writing.
type Tailer struct {
	Path    string
	offset  int64
	partial string
}

// ReadNew returns any complete lines appended since the last call.
func (t *Tailer) ReadNew() ([]string, error) {
	f, err := os.Open(t.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if st.Size() < t.offset { // file was truncated; start over
		t.offset, t.partial = 0, ""
	}
	if st.Size() == t.offset {
		return nil, nil
	}
	if _, err := f.Seek(t.offset, io.SeekStart); err != nil {
		return nil, err
	}
	buf, err := io.ReadAll(io.LimitReader(f, st.Size()-t.offset))
	if err != nil {
		return nil, err
	}
	t.offset += int64(len(buf))

	data := t.partial + string(buf)
	last := strings.LastIndexByte(data, '\n')
	if last < 0 {
		t.partial = data
		return nil, nil
	}
	t.partial = data[last+1:]
	return strings.Split(data[:last], "\n"), nil
}
