# go-slug

复制粘贴改格式改到手酸？这玩意儿一行就搞定。

把标题或中文文本转成 URL 友好的 slug。

```bash
go run . "Hello, 世界！Go 编程"
go run . -sep _ "My First Post"
go run . -lower false "Keep Case"
```

英文转小写、非字母数字换成分隔符；中文逐字保留（对中文 URL 友好）。分隔符和是否转小写都能调。

```
$ go run . "Hello, 世界！Go 编程"
hello-世界-go-编程
```

## 实现要点与踩坑

- 首尾分隔符用 `strings.TrimPrefix` / `TrimSuffix` 按**整串**裁剪，而不是 `strings.Trim(out, sep)`——后者会把 `sep` 当成一组字符集，一旦分隔符是多字符（如 `..`）或含字母数字，就会误删 slug 内容。
- 处理顺序：先把连续分隔符折叠成一个，再裁首尾，避免残留。
- 支持多字符分隔符（如 `-sep ..`）。

## 测试

`main_test.go` 覆盖：基础转换、中英文混合、自定义分隔符、保留大小写、首尾标点、连续分隔符折叠、多字符分隔符、纯标点（空结果）。

```bash
go test ./...
```
