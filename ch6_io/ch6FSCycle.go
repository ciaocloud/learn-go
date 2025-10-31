package main

import (
	"fmt"
	"os"
	"path/filepath"
)

var visited = map[string]int{}

func walkFunction(path string, info os.FileInfo, err error) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return err
	}
	fileInfo, _ = os.Lstat(path)
	mode := fileInfo.Mode()
	if mode.IsDir() {
		absPath, _ := filepath.Abs(path)
		_, ok := visited[absPath]
		if ok {
			fmt.Println("Found cycle", absPath)
			return nil
		}
		visited[absPath]++
		return nil
	}
	if fileInfo.Mode()&os.ModeSymlink != 0 {
		temp, err := os.Readlink(path)
		if err != nil {
			fmt.Println("os.Readlink():", err)
			return err
		}
		newPath, err := filepath.EvalSymlinks(temp)
		if err != nil {
			return err
		}
		linkFileInfo, err := os.Stat(newPath)
		if err != nil {
			return err
		}
		linkMode := linkFileInfo.Mode()
		if linkMode.IsDir() {
			fmt.Println("Following...", path, "-->", newPath)
			absPath, _ := filepath.Abs(newPath)
			_, ok := visited[absPath]
			if ok {
				fmt.Println("Found cycle!", absPath)
				return nil
			}
			visited[absPath]++
			err = filepath.Walk(newPath, walkFunction)
			if err != nil {
				return err
			}
			return nil
		}
	}
	return nil
}

func main() {
	if len(os.Args) ==1 {
		fmt.Println("args!")
		return
	}
	Path := os.Args[1]
	err := filepath.Walk(Path, walkFunction)
	if err != nil {
		fmt.Println(err)
	}
	for k, v := range visited {
		if v > 1 {
			fmt.Println(k, v)
		}
	}
}