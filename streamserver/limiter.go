package main

import "log"

type ConnLimiter struct {
	concurrentConn int
	bucket         chan int
}

// 通过 buffer channel 来限制并发连接数，buffer 的大小就是允许的最大并发连接数
func NewConnLimiter(cc int) *ConnLimiter {
	return &ConnLimiter{
		concurrentConn: cc,
		bucket:         make(chan int, cc),
	}
}

func (cl *ConnLimiter) GetConn() bool {
	if len(cl.bucket) >= cl.concurrentConn {
		log.Printf("Reached the rate limitation.")
		return false
	}

	cl.bucket <- 1
	log.Printf("New connction coming: %d", len(cl.bucket))
	return true
}

func (cl *ConnLimiter) ReleaseConn() {
	c := <-cl.bucket
	log.Printf("Connection released: %d %d ", len(cl.bucket), c)
}
