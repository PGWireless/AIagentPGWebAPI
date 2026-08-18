package pdebug

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var enabled = false

func Enable(on bool) {
	enabled = on
}

func Printf(format string, args ...interface{}) {
	if !enabled {
		return
	}

	cf, cl := callfile(2)
	title := fmt.Sprintf("********** %s:%d **********", cf, cl)

	fmt.Printf("\033[1;42m%s\033[0;42m\n", title)
	fmt.Printf(format, args...)
	fmt.Printf("\n%s\033[0m\n", strings.Repeat("*", len(title)))
}

func PrintAsJSON(v interface{}, format ...bool) {
	if !enabled {
		return
	}

	var (
		buf []byte
		err error
	)
	if len(format) > 0 && format[0] {
		buf, err = json.MarshalIndent(v, "", "  ")
	} else {
		buf, err = json.Marshal(v)
	}
	if err != nil {
		return
	}
	cf, cl := callfile(2)
	title := fmt.Sprintf("********** %s:%d **********", cf, cl)

	fmt.Printf("\033[1;42m%s\033[0;42m\n%s\n", title, buf)
	fmt.Printf("%s\033[0m\n", strings.Repeat("*", len(title)))
}

func callfile(skip int) (string, int) {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "", 0
	}

	return filepath.Base(file), line
}
