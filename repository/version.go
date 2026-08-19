package repository

import "fmt"

type RepoVersion struct {
	value uint64
}

func NewRepoVersion(value uint64) RepoVersion {
	return RepoVersion{value: value}
}

func (v RepoVersion) Uint64() uint64 {
	return v.value
}

func (v RepoVersion) String() string {
	return fmt.Sprintf("%d", v.value)
}

func (v RepoVersion) IsZero() bool {
	return v.value == 0
}
