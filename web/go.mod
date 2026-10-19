// 独立的空模块：让根模块的 `go build ./...` / `go test ./...` 跳过 web/（包括 node_modules 里偶尔出现的 .go 文件）。
module navpage/web
