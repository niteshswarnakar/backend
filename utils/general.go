package utils

func Pointer[T any](v T) *T {
	return &v
}

func RemovePointer[T any](v *T) T {
	if v == nil {
		return *new(T)
	}
	return *v
}
