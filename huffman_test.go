package main

import (
	"fmt"
	"os"
	"slices"

	"testing"
)

func TestEncoding(t *testing.T) {
	mapa := map[byte]string{
		'e': "000",
		'h': "001",
		'l': "01",
		'o': "1",
	}

	content, err := os.ReadFile("hello.txt")

	if err != nil {
		t.Error("error reading file")

	}

	result, extra := buildBuffer(mapa, content)

	target := []byte{
		0b00100001,
		0b01100000,
	}

	if !slices.Equal(target, result) {
		t.Error("Slices NOT EQUAL")
		fmt.Println("target: ", target)
		fmt.Println("reslut: ", result)
	}

	if extra != 5 {
		t.Error("Extra bytes not equal")
	}

	fmt.Println("ALL GOOD")
}
