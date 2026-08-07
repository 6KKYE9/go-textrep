package main

import "testing"

func TestReplaceAll(t *testing.T) {
	out, n := replaceAll("a-b-a-b", "a", "X")
	if n != 2 {
		t.Errorf("替换次数期望 2, 得到 %d", n)
	}
	if out != "X-b-X-b" {
		t.Errorf("结果不对: %q", out)
	}
}

func TestReplaceNone(t *testing.T) {
	out, n := replaceAll("hello", "z", "y")
	if n != 0 || out != "hello" {
		t.Errorf("无匹配应原样返回: %q %d", out, n)
	}
}

func TestReplaceEmptyTo(t *testing.T) {
	out, n := replaceAll("aAa", "a", "")
	if n != 2 || out != "A" {
		t.Errorf("删掉匹配期望 A, 得到 %q %d", out, n)
	}
}
