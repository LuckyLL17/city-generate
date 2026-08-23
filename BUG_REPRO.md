# 城市灵感备注并发追加异常

## Bug 是什么

多个请求同时向同一城市追加灵感备注时，部分请求虽然返回成功，但后续城市详情中的备注集合不完整。并发请求还可能触发竞态，导致请求数据或城市快照互相污染。

## 如何触发

向同一城市并发发送多条备注追加请求，随后读取该城市详情并统计备注集合。单次追加流程仍应保持正常。

## 根因

1. `internal/handler/city_handler.go` 的 `CityHandler.AddNote` 原先复用了共享请求对象，多个 HTTP 请求在 JSON 绑定阶段会并发读写同一块请求状态。
2. `internal/service/city_service.go` 的 `CityService.AddNote` 原先对城市备注执行非串行的读改写，并通过共享的 `lastNote` 字段传递结果，造成数据竞争和读者覆盖写者。
3. `internal/repository/city_repo.go` 的 `CityRepo.Update` 原先按整行保存陈旧城市快照，并发追加时后写入的快照会覆盖先写入的备注。修复后由 `CityRepo.AppendNote` 在事务中读取当前备注并只更新 `custom_notes`，服务层按城市 ID 串行化追加。

## 运行指令

```text
go test ./internal/handler -v -race -run '^TestConcurrentNoteAppendPreservesAll$' -count=20
```

## 错误信息

并发追加测试反复出现备注数量少于并发请求数量，并由 race detector 报告竞态；单次追加查询回归保持通过。

## 错误堆栈

```text
city_notes_concurrency_test.go:180: concurrent append kept 2 notes, want 8: [{"title":"并发备注-02","body":"并发追加内容"},{"title":"并发备注-03","body":"并发追加内容"}]
testing.go:1865: race detected during execution of test
--- FAIL: TestConcurrentNoteAppendPreservesAll
FAIL
```
