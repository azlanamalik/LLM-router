package main

type httpTestsend struct {
	Name       string `json:"name"`
	SecondName string `json:"Sname"`
	Age        int    `json:"age"`
}

type httpTestresp struct {
	ContentLength string `json:"Content-Length"`
	ContentType   string `json:"Content-Type"`
}
