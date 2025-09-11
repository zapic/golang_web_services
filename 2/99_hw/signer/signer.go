package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// сюда писать код

func ExecutePipeline(jobs ...job) {
	wg := &sync.WaitGroup{}
	chanNums := len(jobs) + 1

	chans := make([]chan interface{}, 0, chanNums)
	for i := 0; i < chanNums; i++ {
		chans = append(chans, make(chan interface{}))
	}

	for i, job := range jobs {
		wg.Add(1)

		in := chans[i*1]
		out := chans[(i*1)+1]
		go worker(job, in, out, wg)
	}

	wg.Wait()
}

func SingleHash(in chan interface{}, out chan interface{}) {
	wg := &sync.WaitGroup{}
	quotaCh := make(chan struct{}, 1)
	for value := range in {
		wg.Add(1)
		go singleHashWorker(value, quotaCh, out, wg)
	}
	wg.Wait()
}

func MultiHash(in chan interface{}, out chan interface{}) {
	wg := &sync.WaitGroup{}
	for value := range in {
		wg.Add(1)
		go multiHashWorker(value, out, wg)
	}
	wg.Wait()
}

func CombineResults(in chan interface{}, out chan interface{}) {
	results := make([]string, 0)
	for value := range in {
		results = append(results, fmt.Sprintf("%v", value))
	}
	sort.Strings(results)
	out <- strings.Join(results, "_")
}

func singleHashWorker(value interface{}, quotaCh chan struct{}, out chan interface{}, wg *sync.WaitGroup) {
	defer wg.Done()

	resultCh := make(chan string)
	valueStr := fmt.Sprintf("%v", value)

	go func(value string, resCh chan<- string) {
		resCh <- DataSignerCrc32(value)
	}(valueStr, resultCh)

	go func(value string, resCh chan<- string) {
		quotaCh <- struct{}{}
		md5Value := DataSignerMd5(value)
		<-quotaCh

		resCh <- DataSignerCrc32(md5Value)
	}(valueStr, resultCh)

	var result string
	for resValue := range resultCh {
		if result == "" {
			result = resValue
			continue
		}

		result += "~" + resValue
		close(resultCh)
	}
	out <- result
}

type indexedHash struct {
	i    int
	hash string
}

func multiHashWorker(value interface{}, out chan interface{}, wg *sync.WaitGroup) {
	defer wg.Done()

	hashes := [6]string{}
	hashCh := make(chan indexedHash)

	var hash string
	for i := 0; i < 6; i++ {
		go func(i int, resultCh chan indexedHash) {
			data := fmt.Sprintf("%d%s", i, value)
			resultCh <- indexedHash{i: i, hash: DataSignerCrc32(data)}
		}(i, hashCh)
	}

	loopIdx := 0
	for hashValue := range hashCh {
		hashes[hashValue.i] = hashValue.hash

		if loopIdx == 5 {
			close(hashCh)
		}
		loopIdx++
	}

	for _, hashValue := range hashes {
		hash += hashValue
	}
	out <- hash
}

func worker(job job, in chan interface{}, out chan interface{}, wg *sync.WaitGroup) {
	defer wg.Done()
	job(in, out)
	close(out)
}
