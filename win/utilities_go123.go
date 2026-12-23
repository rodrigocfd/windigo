//go:build windows && go1.23

package win

import (
	"fmt"
	"iter"
	"time"

	"github.com/rodrigocfd/windigo/co"
)

// File information sent through [PathIter] and [PathIterRecursive].
type PathIterInfo struct {
	Path           string    // Full path of the file or directory.
	TimeCreated    time.Time // When the file was created.
	TimeLastAccess time.Time // When the file was last accessed.
	TimeLastWrite  time.Time // When the file was last written.
	Size           int       // File size in bytes. Zero if a directory.
	IsArchive      bool      // File has [co.FILE_ATTRIBUTE_ARCHIVE] flag.
	IsCompressed   bool      // File has [co.FILE_ATTRIBUTE_COMPRESSED] flag.
	IsDir          bool      // True if a directory. File has [co.FILE_ATTRIBUTE_DIRECTORY] flag.
	IsEncrypted    bool      // File has [co.FILE_ATTRIBUTE_ENCRYPTED] flag.
	IsHidden       bool      // File has [co.FILE_ATTRIBUTE_HIDDEN] flag.
	IsReadOnly     bool      // File has [co.FILE_ATTRIBUTE_READONLY] flag.
	IsSparse       bool      // File has [co.FILE_ATTRIBUTE_SPARSE_FILE] flag.
	IsSystem       bool      // File has [co.FILE_ATTRIBUTE_SYSTEM] flag.
	IsTemporary    bool      // File has [co.FILE_ATTRIBUTE_TEMPORARY] flag.
}

// Iterates over all files and folders within path.
//
// For a recursive iteration, use [PathIterRecursive].
//
// Calls:
//   - [FindFirstFile]
//   - [HFIND.FindNextFile]
//   - [HFIND.FindClose]
//
// Example:
//
//	for fileInfo, err := range win.PathIter("C:\\Temp") {
//		if err != nil {
//			panic(err.Error())
//		}
//		println(fileInfo.Path)
//	}
func PathIter(path string) iter.Seq2[*PathIterInfo, error] {
	return func(yield func(*PathIterInfo, error) bool) {
		path = PathCapitalize(PathTrimBackslash(path)) + "\\"
		if !PathExists(path) { // FindFirstFile won't deal well with that
			yield(nil, co.ERROR_PATH_NOT_FOUND)
			return
		}

		var wfd WIN32_FIND_DATA
		hFind, found, err := FindFirstFile(path+"*", &wfd)
		if err != nil {
			yield(nil, fmt.Errorf("PathEnum FindFirstFile: %w", err))
			return
		} else if !found {
			return // not an error: no files found
		}
		defer hFind.FindClose()

		var nfo PathIterInfo
		for found {
			fileNameFound := wfd.CFileName()
			if fileNameFound != ".." && fileNameFound != "." {
				att := wfd.DwFileAttributes
				isDir := att != co.FILE_ATTRIBUTE_INVALID && (att&co.FILE_ATTRIBUTE_DIRECTORY) != 0
				nfo = PathIterInfo{
					Path:           path + fileNameFound,
					TimeCreated:    wfd.FtCreationTime.ToTime(),
					TimeLastAccess: wfd.FtLastWriteTime.ToTime(),
					TimeLastWrite:  wfd.FtLastWriteTime.ToTime(),
					Size:           wfd.NFileSize(),
					IsArchive:      (att & co.FILE_ATTRIBUTE_ARCHIVE) != 0,
					IsCompressed:   (att & co.FILE_ATTRIBUTE_COMPRESSED) != 0,
					IsDir:          isDir,
					IsEncrypted:    (att & co.FILE_ATTRIBUTE_ENCRYPTED) != 0,
					IsHidden:       (att & co.FILE_ATTRIBUTE_HIDDEN) != 0,
					IsReadOnly:     !isDir && (att&co.FILE_ATTRIBUTE_READONLY) != 0,
					IsSparse:       (att & co.FILE_ATTRIBUTE_SPARSE_FILE) != 0,
					IsSystem:       (att & co.FILE_ATTRIBUTE_SYSTEM) != 0,
					IsTemporary:    (att & co.FILE_ATTRIBUTE_TEMPORARY) != 0,
				}
				if !yield(&nfo, nil) {
					return
				}
			}

			if found, err = hFind.FindNextFile(&wfd); err != nil {
				yield(nil, fmt.Errorf("PathEnum HFIND.FindNextFile: %w", err))
				return
			}
		}
	}
}

// Iterates over all files within path, recursively.
//
// For a non-recursive iteration, use [PathIter].
//
// Calls:
//   - [FindFirstFile]
//   - [HFIND.FindNextFile]
//   - [HFIND.FindClose]
//
// Example:
//
//	for fileInfo, err := range win.PathIterRecursive("C:\\Temp") {
//		if err != nil {
//			panic(err.Error())
//		}
//		println(fileInfo.Path)
//	}
func PathIterRecursive(path string) iter.Seq2[*PathIterInfo, error] {
	return func(yield func(*PathIterInfo, error) bool) {
		for pNfo, err := range PathIter(path) {
			if PathIsFolder(pNfo.Path) {
				for pNfo2, err2 := range PathIterRecursive(pNfo.Path) { // recursively
					if !yield(pNfo2, err2) || err != nil {
						return
					}
				}
			} else {
				if !yield(pNfo, err) || err != nil {
					return
				}
			}
		}
	}
}
