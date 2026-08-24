# DocIndex

DocIndex 是企业文档检索引擎：文档接入、分词、倒排索引段、段合并、删除墓碑、
刷新可见性与查询控制台，全部操作留审计。

## 功能

- 文档入库、更新、删除与清理
- 分词与倒排索引构建
- 索引段封存、提交与可见性刷新
- 段合并与删除墓碑携带
- 相关度评分与词频统计
- 容量配额检查
- 保留策略清理
- 控制台页面与 HTTP API

## 运行

```bash
go build -mod=vendor -o docindex ./cmd/server
./docindex -addr :8080 -data ./data
```

打开 http://localhost:8080/ 查看总览，/console/docs、/console/segments、
/console/search、/console/audit 分别查看文档、索引段、查询与审计页面。

## 测试

```bash
go test -mod=vendor ./...
```
