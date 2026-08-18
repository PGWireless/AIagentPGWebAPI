package version

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SemVer Semantic Versioning {@link: https://semver.org/}
type SemVer int64

func Compare(a, b string) (int, error) {
	i, err1 := Parse(a)
	j, err2 := Parse(b)
	if err1 != nil {
		return 0, err1
	} else if err2 != nil {
		return 0, err2
	}

	if i == j {
		return 0, nil
	} else if i > j {
		return 1, nil
	}

	return -1, nil
}

// Parse parse version string to SemVer
func Parse(v string) (SemVer, error) {
	v = strings.TrimPrefix(v, "v")

	parts := strings.SplitN(v, ".", 3)
	if len(parts) != 3 {
		return 0, errors.New("invalid param")
	}

	for i := range parts {
		if strings.HasPrefix(parts[i], "-") {
			return 0, errors.New("invalid param")
		}
	}

	var (
		preVal = 99

		major, minor, patch int
		err                 error
	)

	major, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid param %w", err)
	}
	minor, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("invalid param %w", err)
	}

	if strings.ContainsRune(parts[2], '-') {
		s := strings.SplitN(parts[2], "-", 2)
		if len(s) != 2 {
			return 0, errors.New("invalid param")
		}
		parts[2] = s[0]
		if preVal, err = parsePreRelease(s[1]); err != nil {
			return 0, err
		}
	}

	patch, err = strconv.Atoi(parts[2])
	if err != nil {
		return 0, fmt.Errorf("invalid param %w", err)
	}

	if major == 0 && minor == 0 && patch == 0 {
		return 0, errors.New("invalid param")
	}

	if minor > 999 || patch > 999 {
		return 0, fmt.Errorf("invalid param, too big")
	}

	const (
		m  = 1e8
		mi = 1e5
		p  = 100
	)

	ver := major*m + minor*mi + patch*p + preVal

	return SemVer(ver), nil
}

func (s SemVer) String() string {
	if s < 100 { // invalid
		return ""
	}
	const (
		m  = 1e8
		mi = 1e5
		p  = 100
	)

	var (
		major = s / m
		minor = s / mi % 1000
		patch = s / p % 1000
		pre   = s % 100
	)

	ver := fmt.Sprintf("%d.%d.%d", major, minor, patch)
	if preStr := preReleaseToString(int(pre)); preStr != "" {
		return ver + "-" + preStr
	}

	return ver
}

func (s SemVer) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (s *SemVer) UnmarshalText(v []byte) error {
	str := string(v)
	if str == "" || str == "0" {
		return nil
	}

	ver, err := Parse(str)
	if err != nil {
		return err
	}
	*s = ver
	return nil
}

var preRelease = [...]string{"alpha", "beta", "rc"}

func parsePreRelease(v string) (int, error) {
	v = strings.ToLower(v)
	var (
		preIdx = -1
		r      string
		ri     int
	)
	for i, s := range preRelease {
		if strings.HasPrefix(v, s) {
			preIdx = i
			r = strings.TrimPrefix(v, s)
			r = strings.TrimPrefix(r, ".")
			break
		}
	}

	if preIdx == -1 {
		return 0, errors.New("invalid param")
	}
	if r != "" {
		var err error
		if ri, err = strconv.Atoi(r); err != nil {
			return 0, fmt.Errorf("invalid param %w", err)
		}
		if ri < 0 || ri > 9 {
			return 0, errors.New("invalid param")
		}
	}

	return (preIdx+1)*10 + ri, nil
}

func preReleaseToString(v int) string {
	if v == 99 {
		return ""
	}
	i, j := v/10, v%10
	if i > len(preRelease) {
		return ""
	}
	return preRelease[i] + "." + strconv.Itoa(j)
}
