package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type logicWriter struct {
}

func main() {
	resp, err := http.Get("https://www.youtube.com/")
	if err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}
	//fmt.Println(resp.Body)
	//bs := make([]byte, 99999)
	//arr := make([]int, 3, 3)
	//fmt.Println(arr)
	//resp.Body.Read(bs)
	//fmt.Println(string(bs))
	ls := logicWriter{}
	io.Copy(ls, resp.Body)
	io.Copy(os.Stdout, resp.Body)

}
func (lw logicWriter) Write(bs []byte) (n int, err error) {
	n = 1
	err = nil
	return
}
