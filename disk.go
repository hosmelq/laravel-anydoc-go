package anydoc

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"go.laravel.com/storage"
)

// Disk is a storage disk whose files convert. Reach one with
// [Converter.Disk] or [Converter.DefaultDisk].
type Disk struct {
	converter *Converter
	name      string
}

// Disk returns the configured storage disk named name. It panics if
// config.Filesystems.Disks doesn't define a disk with that name, as
// storage.From(ctx).Disk(name) does.
func (c *Converter) Disk(name string) *Disk {
	if _, ok := c.filesystems.Disks[name]; !ok {
		panic(fmt.Sprintf("anydoc: there's no disk named %s in config.Filesystems.Disks", name))
	}

	return &Disk{converter: c, name: name}
}

// DefaultDisk returns the default storage disk, which FILESYSTEM_DISK names.
func (c *Converter) DefaultDisk() *Disk {
	return c.Disk(c.filesystems.Default)
}

// File converts the file at path on d. Without [Input.Format], the format is
// detected from the content, then from the path's extension.
func (d *Disk) File(path string) *Input {
	return &Input{converter: d.converter, name: filepath.Base(path), read: func(ctx context.Context) ([]byte, error) {
		disk := storage.From(ctx).Disk(d.name)

		limit := d.converter.maxFileSize
		if limit == 0 {
			return disk.Get(ctx, path)
		}

		data, err := disk.GetWithLimit(ctx, path, limit)
		if errors.Is(err, storage.ErrTooLarge) {
			return nil, &TooLargeError{Limit: limit}
		}

		return data, err
	}, source: Source{Disk: d.name, Path: path}}
}
