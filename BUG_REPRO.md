# 城市对比批量结果不完整

## Bug 是什么

城市对比请求携带两个合法且属于当前用户的城市标识时，接口返回的城市集合可能少于请求集合；同一批量查询链路还会把非法、无权或不存在的标识与可见城市混合处理，导致调用方收到部分结果而不是明确失败。

## 如何触发

准备同一用户拥有的两个城市，并通过城市对比入口同时提交这两个城市的标识。缺陷版本会丢失批量标识，导致正常请求也只能返回部分城市；含 Bug 版本的验证结果如下：

```text
=== RUN   TestCityCompareBatchOwnershipAndCompleteness
    city_compare_batch_test.go:110: 正常对比应返回两个城市，得到 [map[aliases: area: atmosphere: climate: created_at:2026-08-23T13:30:08.52702+08:00 current_conflicts: custom_notes: deleted_at:<nil> districts: economy: founded_year: history: id:1 landmarks: locked_fields: motto: name:对比城市1 population: residents: resources: rivers: seed:0 social_classes: style:modern tags: terrain: transport: updated_at:2026-08-23T13:30:08.52702+08:00 user_id:1]]
--- FAIL: TestCityCompareBatchOwnershipAndCompleteness (0.16s)
FAIL
FAIL	city-generator/internal/handler	1.026s
FAIL
```

## 根因

1. `internal/handler/city_handler.go` 的 `parseIDs` 对非法标识进行宽松处理，并可能静默截断请求集合，导致入口没有保留调用方的完整意图。
2. `internal/service/city_service.go` 的 `CityService.Compare` 对批量标识再次截断，服务层没有保证请求集合完整传递到仓储层。
3. `internal/repository/city_repo.go` 的 `CityRepo.FindMany` 只返回按用户过滤后的可见子集，未核对返回数量与请求数量，跨层错误传播因此被截断。

故障链路为：城市对比 HTTP 入口 → 批量标识解析 → 城市服务批量约束 → SQLite/GORM 用户归属查询 → 部分结果成功响应。

## 影响

所有请求标识均合法、真实存在且属于当前用户时，应按请求返回完整城市集合；任一标识非法、无权或不存在时，应整体失败，不能返回部分数据。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCityCompareBatchOwnershipAndCompleteness$' -count=1
```

## 错误信息

修复前，正常对比请求只返回一个城市而不是请求的两个城市，验证用例因此失败。

## 错误堆栈

```text
=== RUN   TestCityCompareBatchOwnershipAndCompleteness
    city_compare_batch_test.go:110: 正常对比应返回两个城市，得到 [map[aliases: area: atmosphere: climate: created_at:2026-08-23T13:30:08.52702+08:00 current_conflicts: custom_notes: deleted_at:<nil> districts: economy: founded_year: history: id:1 landmarks: locked_fields: motto: name:对比城市1 population: residents: resources: rivers: seed:0 social_classes: style:modern tags: terrain: transport: updated_at:2026-08-23T13:30:08.52702+08:00 user_id:1]]
--- FAIL: TestCityCompareBatchOwnershipAndCompleteness (0.16s)
FAIL
FAIL	city-generator/internal/handler	1.026s
FAIL
```
