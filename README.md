# go-textrep

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

## 用法

```bash
cat file.txt | go-textrep -f foo -t bar     # 管道替换
go-textrep -f foo -t bar -i file.txt         # 就地改文件
go-textrep -f old -t new a.txt b.txt          # 一次处理多个
```

旧串为空会直接报错不执行，避免把全文清空。替换次数打到标准错误，不污染标准输出（管道模式方便再接下游）。
