package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"strconv"
	"time"
)

func main() {
	st := time.Now()
	fmt.Println("Started at ", st)
	if len(os.Args) != 2 {
		log.Fatalf("Usage: ips <file>")
	}
	filename := os.Args[1]
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open %s: %v", filename, err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Fatalf("Failed to close %s: %v", filename, err)
		}
	}()
	//https://medium.com/golangspec/in-depth-introduction-to-bufio-scanner-in-golang-55483bb689b4
	//https://github.com/golang/go/blob/13cfb15cb18a8c0c31212c302175a4cb4c050155/src/bufio/scan.go#L76
	scanner := bufio.NewScanner(file)
	//~30 sec faster buffered on ip_addresses
	scanner.Buffer(make([]byte, 0, 64*1024), math.MaxInt32)
	const ta = (1<<32 + 63) / 64
	bits := make([]uint64, ta)
	uc := uint64(0)
	tp := uint64(0)
	uc, tp, err = countIps(scanner, bits, uc, tp)
	if err != nil {
		log.Fatalf("Program failed to scan IPs: %v", err)
	}
	fmt.Println("Total unique count: ", uc)
	fmt.Println("Total parsed: ", tp)

	//learn()
	et := time.Since(st)
	fmt.Println("Time elapsed: ", et)
}

func countIps(scanner *bufio.Scanner, bits []uint64, uc uint64, tp uint64) (uint64, uint64, error) {
	for scanner.Scan() {
		//https://stackoverflow.com/questions/64638136/performance-issues-while-reading-a-file-line-by-line-with-bufio-newscanner
		//ip := net.ParseIP(scanner.Text())
		ip := net.ParseIP(string(scanner.Bytes()))
		if ip == nil {
			continue
		}
		//fmt.Println(ip)
		p4 := ip.To4()
		//fmt.Println(p4)
		if p4 == nil {
			continue
		}
		value := uint64(p4[0])<<24 | uint64(p4[1])<<16 | uint64(p4[2])<<8 | uint64(p4[3])
		//fmt.Println(value)
		idx := value / 64
		offset := value % 64
		mask := uint64((1) << offset)
		if bits[idx]&mask == 0 {
			bits[idx] |= mask
			uc++
		}
		tp++
	}
	if err := scanner.Err(); err != nil {
		return uc, tp, fmt.Errorf("scanner error: %v", err)
	}
	return uc, tp, nil
}

func learn() {
	for i := 0; i < 256; i++ {
		fmt.Println(i)
		fmt.Println(strconv.FormatUint(uint64(i), 2))
		mi := i << 24
		fmt.Println(strconv.FormatUint(uint64(mi), 2))

	}
	fmt.Println(strconv.FormatUint(uint64(4294967295), 2))
}
