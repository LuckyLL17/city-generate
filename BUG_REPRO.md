# 城市对比结果边界失效

## Bug 是什么

城市对比请求把用户提供的城市标识交给参数解析、业务服务和批量查询层处理，但各层没有共同保证“请求标识集合”和“实际返回集合”完全一致。无权访问或不存在的城市可能被过滤掉，接口仍会报告成功并返回剩余城市。

## 如何触发

创建两个不同用户的城市。使用第一个用户的令牌，把自己拥有的城市标识和第二个用户拥有的城市标识一起提交到城市对比入口；也可以把自己的城市标识与不存在的标识一起提交。缺陷版本会按当前用户过滤查询结果，返回部分城市并保持成功响应。

当请求超过允许的批量数量时，业务层还会截断请求集合；如果请求参数包含非法标识，入口层会跳过该标识而继续处理剩余值。这些路径都会使用户提交的集合与最终查询集合失去一致。

## 根因

根因涉及 `internal/handler/city_handler.go` 的 `CityHandler.Compare、parseIDs`、`internal/service/city_service.go` 的 `CityService.Compare`、`internal/repository/city_repo.go` 的 `CityRepo.FindMany`。入口层把解析失败的标识丢弃，服务层对过量标识进行截断，存储层只按当前用户和命中 ID 查询而不核对返回数量。三层串联后，权限过滤和不存在记录被表现为“部分成功”，没有向 HTTP 层传播失败。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCityCompareBoundary$' -count=1
```

## 错误信息

修复前，包含其他用户城市的对比请求返回成功，测试因此判定发生了越权的部分结果响应。

## 错误堆栈

```text
=== RUN   TestCityCompareBoundary
    city_compare_boundary_test.go:135: compare accepted a city outside the current user's ownership
--- FAIL: TestCityCompareBoundary (0.21s)
FAIL
FAIL    city-generator/internal/handler    0.415s
```
