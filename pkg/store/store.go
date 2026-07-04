package store

import "context"

type Store interface {
	CreateLibrary(ctx context.Context, name string) error
	DeleteLibrary(ctx context.Context, name string) error
	AddFileToLibrary(ctx context.Context, filePath, libraryName string) error
}
