package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ResponseJson struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func Index(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Method, r.URL.String())
	if r.Method == "GET" {
		bytesData, _ := io.ReadAll(r.Body)
		fmt.Println(string(bytesData))
	}

	fmt.Println(r.Header)

	resp, _ := json.Marshal(ResponseJson{
		Code: 0,
		Msg:  "success",
		Data: map[string]any{},
	})

	w.Write(resp)
	w.WriteHeader(http.StatusOK)
}

func main() {
	// 监听端口
	http.HandleFunc("/index", Index)

	http.ListenAndServe("0.0.0.0:8080", nil)
}
