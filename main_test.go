package main

import (
	"path/filepath"
	"testing"
)

func TestExistingColumn(t *testing.T) {
	header, i := personalizationColumn([]string{"Компания", "Персонализация", "Сайт"})
	if i != 1 || len(header) != 3 {
		t.Fatal(header, i)
	}
	path := filepath.Join(t.TempDir(), "out.csv")
	if err := writeCSV(path, [][]string{header, {"тест", "описание", "example.org"}}); err != nil {
		t.Fatal(err)
	}
	rows, err := readCSV(path)
	if err != nil || rows[1][2] != "example.org" {
		t.Fatal(rows, err)
	}
	if truncate("Журнал", 3) != "Жур..." {
		t.Fatal("broken unicode")
	}
}
