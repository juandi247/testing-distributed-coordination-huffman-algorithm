package main

import (
	"bytes"
	"container/heap"
	"encoding/gob"
	"fmt"
	"maps"
	"os"
)

const (
	NUMBER_WORKERS = 3
)

func main() {

	fmt.Println("START READING FILE")
	path := "hello.txt"
	stats, err := os.Stat(path)

	if err != nil {
		fmt.Println("ERROR", err)
		return
	}

	fmt.Println("SIZE: ", stats.Size())

	var counter int64 = 0
	for i := 0; i < NUMBER_WORKERS; i++ {
		counter += readFile(i, stats.Size())
	}

	if counter != stats.Size() {
		fmt.Printf("counter %v y el size era: %v", counter, stats.Size())
		return

	}

	fmt.Println("TODO BIEN")

	content, err := os.ReadFile(path)

	if err != nil {
		panic("error leyendo")
	}

	mapita := make(map[byte]int)

	for _, v := range content {
		mapita[v]++
	}

	encodedMapa := encode(mapita)
	fmt.Println("TENEMOS el mapa serializado viendo algunos bytes: ", encodedMapa[:])
	finalMapa := decode(encodedMapa)

	if !compareMaps(mapita, finalMapa) {

		panic("NO SON IGUALES AAGGGGGG")
	}

	fmt.Println("TODO BIENNNN :) iguales bien")


	// we have our heap
	h := newHeap()
	fmt.Println("pysh test")
	for character, frequency := range mapita {
		heap.Push(h,
			&node{
				freq:  frequency,
				value: character,
				left:  nil,
				right: nil,
			})
	}



	root:= createTree(h)

	codeMap:= make(map[byte]string)
	traverseTRee(root, "", codeMap)


	fmt.Println("CODE MAP: ", codeMap)



	
// RESULT EXPECTED
// 00100001, 01100000

}

func encode(mapa map[byte]int) []byte {
	var buf bytes.Buffer

	encoderT := gob.NewEncoder(&buf)
	err := encoderT.Encode(mapa)

	if err != nil {
		panic("ERROR ENCODING MAPA")
	}
	return buf.Bytes()
}

func decode(serializedData []byte) map[byte]int {
	mapaFinal := make(map[byte]int)
	bufReader := bytes.NewBuffer(serializedData)

	decoderT := gob.NewDecoder(bufReader)

	decoderT.Decode(&mapaFinal)

	return mapaFinal
}

func compareMaps(initial, final map[byte]int) bool {
	return maps.Equal(initial, final)
}

func readFile(idx int, size int64) int64 {
	chunkSize := size / NUMBER_WORKERS
	start, end := calculateStartEnd(idx, size, chunkSize)
	fmt.Printf("CHUNK: %v desde: %v  hasta: %v DIFF %v \n ", idx, start, end, end-start)

	//freq := make(map[byte]int)
	var counter int64 = 0
	for i := start; i < end; i++ {
		//freq[content[i]]++
		counter++
	}
	return counter
}

func calculateStartEnd(idx int, size int64, chunkSize int64) (int64, int64) {

	start := int64(idx) * chunkSize
	var end int64
	if idx == NUMBER_WORKERS-1 {
		// the end number should be the LAST byte
		end = size
		return start, end
	}

	end = (int64(idx) + 1) * chunkSize
	// 0 - 256 bytes  INDEX 0
	// 267 - 512 bytes  INDEX 1

	//indice actual multiplicado por chunk size.
	// indice actual+1 multiplicado por chunksize

	return start, end

}
