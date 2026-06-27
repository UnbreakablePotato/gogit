package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"strconv"
)

type shaId interface {
	generateId()
}

func (b *blob) generateId() {
	h := sha256.New()
	h.Write([]byte(b.data))
	fmt.Printf("%v", h.Sum(nil))
	b.blobId = h.Sum(nil)

}

func initSha(init string) []byte {
	h := sha256.New()
	h.Write([]byte(init))
	//fmt.Printf("%v", h.Sum(nil))

	return h.Sum(nil)
}

func generateInitString() string {
	min := 10000
	max := 9999999999

	randInt := min + rand.Intn(max-min+1)

	res := strconv.Itoa(randInt)

	return res
}

type blob struct {
	blobId []byte
	data   []byte
}

type tree struct {
	entries map[string][]byte
}

type commit struct {
	id        []byte
	treeId    []byte
	parentIds [][]byte
	message   string
}

func main() {

	init_string := generateInitString()

	init_sha := initSha(init_string)

	testString := "Hello there"

	testBytes := []byte(testString)

	b := &blob{
		blobId: init_sha,
		data:   testBytes,
	}

	fmt.Printf("%x\n", b.blobId)

	fmt.Printf("%v\n", b.data)

}
