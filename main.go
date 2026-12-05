package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		obsluzBlad(errors.New("Nie załączono pliku!"), nil)
	}

	for _, sciezkaZdjecia := range os.Args[1:] {

		format := strings.ToLower(filepath.Ext(sciezkaZdjecia))
		switch format {
		case ".png":
			ludzki, err := png2jpeg(sciezkaZdjecia)
			if err != nil {
				obsluzBlad(ludzki, err)
			}
			fmt.Println("Konwersja udana!")
		case ".jpeg", ".jpg":
			ludzki, err := jpeg2png(sciezkaZdjecia)
			if err != nil {
				obsluzBlad(ludzki, err)
			}
			fmt.Println("Konwersja udana!")
		default:
			obsluzBlad(errors.New("Niepoprawny format załączonego pliku!"), nil)
		}

	}
}
