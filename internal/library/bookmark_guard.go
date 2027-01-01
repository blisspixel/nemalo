package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/blisspixel/nemalo/internal/safeio"
)

var ErrBookmarkConflict = errors.New("bookmark or library changed, review before saving again")

// BookmarkTarget belongs to one explicitly selected library in this process.
// Keep the original value through the reader session. Never rebuild it on retry.
type BookmarkTarget struct {
	directory string
	libraryID string
	parent    os.FileInfo
	lock      os.FileInfo
}

// BookmarkReceipt is an in-memory continuation of a successful bound save.
// It has no wire representation.
type BookmarkReceipt struct {
	target   BookmarkTarget
	mark     Bookmark
	revision int
}

func BindBookmarkTarget(ctx context.Context, directory, expectedID string) (BookmarkTarget, error) {
	if !filepath.IsAbs(directory) || filepath.Clean(directory) != directory || !validStateID(expectedID, "library") {
		return BookmarkTarget{}, ErrBookmarkConflict
	}
	abs, c, err := openBookmark(ctx, directory, false)
	if err != nil {
		return BookmarkTarget{}, err
	}
	defer c.close()
	id, _, err := lockedBookmarkView(c)
	if err != nil {
		return BookmarkTarget{}, err
	}
	if abs != directory || id != expectedID {
		return BookmarkTarget{}, ErrBookmarkConflict
	}
	return bookmarkIdentity(abs, id, c)
}

func bookmarkIdentity(directory, id string, c *control) (BookmarkTarget, error) {
	parent, err := safeio.OpenRoot(directory)
	if err != nil {
		return BookmarkTarget{}, err
	}
	defer parent.Close()
	dir, err := parent.Open(".")
	if err != nil {
		return BookmarkTarget{}, err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return BookmarkTarget{}, err
	}
	entry, err := parent.Lstat(".nemalo")
	if err != nil {
		return BookmarkTarget{}, err
	}
	opened, err := c.root.Stat(".")
	if err != nil {
		return BookmarkTarget{}, err
	}
	if !entry.IsDir() || !os.SameFile(entry, opened) {
		return BookmarkTarget{}, ErrBookmarkConflict
	}
	if err := sameEntry(c.root, lockName, c.lock); err != nil {
		return BookmarkTarget{}, err
	}
	lock, err := c.lock.Stat()
	if err != nil {
		return BookmarkTarget{}, err
	}
	return BookmarkTarget{directory: directory, libraryID: id, parent: info, lock: lock}, nil
}

func (t BookmarkTarget) Matches(directory, id string) bool {
	return t.parent != nil && t.lock != nil && directory == t.directory && id == t.libraryID
}

func (t BookmarkTarget) check(directory, id string, c *control) error {
	if !t.Matches(directory, id) {
		return ErrBookmarkConflict
	}
	now, err := bookmarkIdentity(directory, id, c)
	if err != nil {
		return err
	}
	if !os.SameFile(t.parent, now.parent) || !os.SameFile(t.lock, now.lock) {
		return ErrBookmarkConflict
	}
	return nil
}

func SaveBoundBookmark(ctx context.Context, target BookmarkTarget, directory string, loc BookmarkLocation) (Bookmark, BookmarkReceipt, error) {
	if !target.Matches(directory, target.libraryID) {
		return Bookmark{}, BookmarkReceipt{}, ErrBookmarkConflict
	}
	receipt := BookmarkReceipt{target: target}
	mark, err := saveBookmark(ctx, directory, loc, &receipt)
	if err != nil {
		return Bookmark{}, BookmarkReceipt{}, err
	}
	receipt.mark = mark
	return mark, receipt, nil
}

// SetBoundBookmarkNote takes its entire destination from the original save.
func SetBoundBookmarkNote(ctx context.Context, receipt BookmarkReceipt, note string) (Bookmark, error) {
	if receipt.revision <= 0 || !validStateID(receipt.mark.ID, "bookmark") {
		return Bookmark{}, ErrBookmarkConflict
	}
	return setBookmarkNote(ctx, receipt.target.directory, receipt.mark.AssetID, note, &receipt)
}
