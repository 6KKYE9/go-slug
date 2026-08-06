# go-slug

零依赖的 slug 生成器：把标题 / 中文文本转成 URL 友好的 slug。

## 功能

- 英文转小写、非字母数字替换为分隔符
- 中文逐字保留（对中文 URL 友好）
- 可自定义分隔符、是否转小写

## 用法

```bash
go run . "Hello, 世界！Go 编程"
go run . -sep _ "My First Post"
go run . -lower false "Keep Case"
```

## 示例输出

```
$ go run . "Hello, 世界！Go 编程"
hello-世界-go-编程
```
