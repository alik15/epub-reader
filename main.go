package main

import (
	"fmt"
	"os"

	//"database/sql"
	//"log"
	"github.com/taylorskalyo/goreader/epub"
)

func main() {
	rc, err := epub.OpenReader(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer rc.Close()

	// The rootfile (content.opf) lists all of the contents of an epub file.
	// There may be multiple rootfiles, although typically there is only one.
	book := rc.Rootfiles[0]

	// Print book title.
	fmt.Println(book.Title)

	// List the IDs of files in the book's spine.
	for _, item := range book.Spine.Itemrefs {
		fmt.Println(item.ID)
	}

}
