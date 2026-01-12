package main

import (
	"fmt"
	"path/filepath"
)

func main() {
	fmt.Println(filepath.Join("dir1", "../dir1/dir2", "dir3", "temp.txt"))
	fmt.Println(filepath.Join("dir1", "dir2", "dir3", "temp.txt"))
	fmt.Println(filepath.Join("dir2", "../dir1/dir2", "dir3", "temp.txt"))
	fmt.Println(filepath.Join("dir2", "../dir1/dir2//", "dir3", "../dir3/temp.txt"))
}
