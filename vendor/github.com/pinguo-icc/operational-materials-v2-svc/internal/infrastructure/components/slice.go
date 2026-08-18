package components

func RemoveDuplicates[T RemoveDuplicatesParam](a []T) (ret []T) {
	for k, v := range a {
		if k > 0 && a[k-1] == a[k] {
			continue
		}

		ret = append(ret, v)
	}

	return
}

type RemoveDuplicatesParam interface {
	~int | ~int64 | ~string
}

func InSlice[T InSliceParam](s []T, c T) bool {
	for _, sc := range s {
		if sc == c {
			return true
		}
	}

	return false
}

type InSliceParam interface {
	~int | ~int64 | ~string | bool
}
