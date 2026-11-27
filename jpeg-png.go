package main

import (
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func jpeg2png(sciezka string) (czytelnyBlad, technicznyBlad error) {
	plik, err := os.Open(sciezka)
	if err != nil {
		return errors.New("Nie udało się otworzyć pliku"), err
	}
	defer plik.Close()

	obrazek, err := jpeg.Decode(plik)
	if err != nil {
		return errors.New("Nie udało się odczytać obrazka"), err
	}

	nazwaDocelowa := fmt.Sprintf("%v.png", strings.TrimSuffix(sciezka, filepath.Ext(sciezka)))

	plikDocelowy, err := os.Create(nazwaDocelowa)
	if err != nil {
		return errors.New("Nie udało się utworzyć pliku docelowego"), err
	}
	defer plikDocelowy.Close()

	err = png.Encode(plikDocelowy, obrazek)
	if err != nil {
		return errors.New("Wystąpił błąd podczas zapisu zawartości obrazka"), err
	}

	return nil, nil
}
