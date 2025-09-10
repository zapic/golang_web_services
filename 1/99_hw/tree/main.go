package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

type pathLink struct {
	root *pathLink
	next *pathLink
	last bool
}

func getFileSize(entry os.DirEntry, withFiles bool) (string, error) {
	if entry.IsDir() {
		return "", nil
	}

	if !withFiles {
		return "", nil
	}

	fileInfo, err := entry.Info()
	if err != nil {
		return "", err
	}

	if fileInfo.Size() > 0 {
		return fmt.Sprintf(" (%db)", fileInfo.Size()), nil
	}
	return " (empty)", nil
}

func getFileName(entry os.DirEntry, withFiles bool) (string, error) {
	fileSize, err := getFileSize(entry, withFiles)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%s", entry.Name(), fileSize), nil
}

func getGraphicLine(pathlink *pathLink) string {
	const gridLine = "│"
	const nextFileLine = "├───"
	const endFileLine = "└───"

	if pathlink == nil || pathlink.root == nil {
		return nextFileLine
	}

	var graphicLine string
	for p := pathlink.root; p != nil; p = p.next {
		if p.next == nil {
			if p.last {
				graphicLine += endFileLine
			} else {
				graphicLine += nextFileLine
			}
			continue
		}

		if p.last {
			graphicLine += "\t"
		} else {
			graphicLine += gridLine + "\t"
		}
	}
	return graphicLine
}

func printRow(writer io.Writer, entry os.DirEntry, withFiles bool, pathlink *pathLink) error {
	if !entry.IsDir() && !withFiles {
		return nil
	}

	fileName, err := getFileName(entry, withFiles)
	if err != nil {
		return err
	}

	graphicLine := getGraphicLine(pathlink)
	_, err = fmt.Fprintf(writer, "%s%s\n", graphicLine, fileName)
	if err != nil {
		return err
	}
	return nil
}

func lastEntry(entries []os.DirEntry, index int, withFiles bool) bool {
	for i := index + 1; i < len(entries); i++ {
		if entries[i].IsDir() {
			return false
		}

		if withFiles {
			return false
		}
	}
	return true
}

func walkDir(writer io.Writer, path string, withFiles bool, pathlink *pathLink) (err error) {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}

	defer func() {
		errClose := dir.Close()
		if errClose != nil {
			err = errClose
		}
	}()

	entries, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for i := 0; i < len(entries); i++ {
		last := lastEntry(entries, i, withFiles)
		newPathLink := &pathLink{
			last: last,
		}

		if pathlink != nil {
			newPathLink.root = pathlink.root
			pathlink.next = newPathLink
		} else {
			newPathLink.root = newPathLink
		}

		entry := entries[i]
		err := printRow(writer, entry, withFiles, newPathLink)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			newPath := filepath.Join(path, entry.Name())
			err := walkDir(writer, newPath, withFiles, newPathLink)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func dirTree(writer io.Writer, path string, withFiles bool) error {
	return walkDir(writer, path, withFiles, nil)
}

func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}
}
