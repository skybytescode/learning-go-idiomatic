package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	// io.Reader and io.Writer — the core interfaces
	// Any source/dest that can read/write bytes

	// Reading from strings
	r := strings.NewReader("Hello, Gopher!")
	buf := make([]byte, 5)
	for {
		n, err := r.Read(buf)
		if err == io.EOF {
			break
		}
		fmt.Printf("%q\n", buf[:n])
	}

	// io.Copy — the universal pipe
	var out bytes.Buffer
	_, _ = io.Copy(&out, strings.NewReader("copied content"))
	fmt.Println(out.String())

	// bufio — buffered I/O for efficiency
	scanner := bufio.NewScanner(strings.NewReader("line1\nline2\nline3"))
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	// bufio.Writer — batch writes
	bw := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(bw, "buffered output")
	bw.Flush() // don't forget!

	// io.LimitReader — read at most N bytes
	limited := io.LimitReader(strings.NewReader("hello world"), 5)
	data, _ := io.ReadAll(limited)
	fmt.Println(string(data)) // hello

	// io.MultiWriter — write to multiple destinations
	var buf1, buf2 bytes.Buffer
	mw := io.MultiWriter(&buf1, &buf2)
	fmt.Fprintln(mw, "goes to both")
	fmt.Println(buf1.String(), buf2.String())
}
