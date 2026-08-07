package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// 在文本里把 from 替换成 to，返回替换次数。
func replaceAll(text, from, to string) (string, int) {
	n := strings.Count(text, from)
	return strings.ReplaceAll(text, from, to), n
}

func main() {
	from, to := "", ""
	inPlace := false
	args := os.Args[1:]
	var files []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-f", "--from":
			if i+1 < len(args) {
				from = args[i+1]
				i++
			}
		case "-t", "--to":
			if i+1 < len(args) {
				to = args[i+1]
				i++
			}
		case "-i", "--in-place":
			inPlace = true
		case "-h", "--help":
			fmt.Println("go-textrep 文本替换")
			fmt.Println("用法: go-textrep -f <旧> -t <新> [-i] <文件> ...")
			fmt.Println("  不给文件就从标准输入读，结果打到标准输出")
			fmt.Println("  -i  就地替换（修改原文件）")
			return
		default:
			files = append(files, args[i])
		}
	}
	if from == "" {
		fmt.Println("至少给个 -f 旧串")
		return
	}

	process := func(r io.Reader, w io.Writer) int {
		data, _ := io.ReadAll(r)
		out, n := replaceAll(string(data), from, to)
		w.Write([]byte(out))
		return n
	}

	if len(files) == 0 {
		n := process(os.Stdin, os.Stdout)
		fmt.Fprintf(os.Stderr, "替换 %d 处\n", n)
		return
	}

	total := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		out, n := replaceAll(string(data), from, to)
		total += n
		if inPlace {
			os.WriteFile(f, []byte(out), 0644)
		} else {
			fmt.Print(out)
		}
	}
	fmt.Fprintf(os.Stderr, "共替换 %d 处\n", total)
	_ = bufio.NewScanner
}
