package embed

import (
	"embed"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed bridge/*
var bridgeFS embed.FS

// ExtractBridge extracts the embedded bridge files to a unique temporary directory.
// Returns the directory path and a cleanup function that removes the directory.
//
// The extracted files include:
// - The compiled bridge JavaScript entry point
// - All node_modules dependencies
// - Any additional bridge assets
//
// Usage:
//
//	bridgeDir, cleanup, err := embed.ExtractBridge()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer cleanup()
//
//	// Use bridgeDir as the bridge path
//	bridgePath := filepath.Join(bridgeDir, "index.js")
func ExtractBridge() (bridgeDir string, cleanup func(), err error) {
	// Create a unique temporary directory
	tempDir, err := os.MkdirTemp("", "cc-bridge-*")
	if err != nil {
		return "", nil, err
	}

	// Create cleanup function that removes the directory
	cleanup = func() {
		os.RemoveAll(tempDir)
	}

	// Walk the embedded filesystem and copy files
	err = copyFS(bridgeFS, "bridge", tempDir)
	if err != nil {
		cleanup() // Clean up on error
		return "", nil, err
	}

	return tempDir, cleanup, nil
}

// copyFS recursively copies files from an embed.FS to a target directory.
func copyFS(fsys fs.FS, srcBase, dstBase string) error {
	return fs.WalkDir(fsys, srcBase, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Get the relative path from the source base
		relPath, err := filepath.Rel(srcBase, path)
		if err != nil {
			return err
		}

		// Skip the root directory
		if relPath == "." {
			return nil
		}

		// Compute the destination path
		dstPath := filepath.Join(dstBase, filepath.ToSlash(relPath))

		if d.IsDir() {
			// Create directory
			return os.MkdirAll(dstPath, 0755)
		}

		// Copy file
		srcFile, err := fsys.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		dstFile, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}
		defer dstFile.Close()

		_, err = io.Copy(dstFile, srcFile)
		return err
	})
}

// WalkDir walks the directory tree of the embedded filesystem.
// This is a convenience wrapper around fs.WalkDir.
func WalkDir(fn func(path string, d fs.DirEntry, err error) error) error {
	return fs.WalkDir(bridgeFS, "bridge", fn)
}
