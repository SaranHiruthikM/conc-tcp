package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func handleConn(conn net.Conn) {
	defer conn.Close()
	b := make([]byte, 1024)
	length, err := conn.Read(b)
	fmt.Println("Lenght: ", length)
	if err != nil {
		log.Println("Cannot read the client's request")
	}
	conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n"))
}

func startWorkerPool(n int, jobs chan net.Conn) {
	for i := 0; i < n; i++ {
		go func() {
			for {
				conn := <-jobs
				handleConn(conn)
				currentQueueSize.Dec()
			}
		}()
	}
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("Listener itself failed")
	}
	log.Println("Server started at port 8080")
	jobs := make(chan net.Conn, 100)
	startWorkerPool(100, jobs)

	r1 := NewRateLimiter(10, 5)
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		http.ListenAndServe(":9090", nil)
	}()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Accepting this conn got failed")
			continue
		}
		totalRequests.Inc()
		canAllow := r1.Allow()
		if !canAllow {
			go func() {
				rateLimitedRequest.Inc()
				conn.Write([]byte("HTTP/1.1 429 To much Requests\r\nContent-Length: 0\r\n\r\n"))
				conn.Close()
			}()
			continue
		}
		jobs <- conn
		currentQueueSize.Inc()
		// go handleConn(conn)
	}

}
