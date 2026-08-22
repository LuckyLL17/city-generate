# 城市自定义模块更新归属问题

## Bug 是什么

自定义模块更新流程没有把城市标识与模块标识作为一个完整的归属关系进行校验。请求可以通过一个已属于当前用户的城市校验，却使用另一个城市的模块标识完成更新；模块标识不存在时，数据访问层的零行更新也没有向上层报告失败。

## 如何触发

用户先准备两个属于自己的城市，并在第二个城市中创建一个自定义模块。随后通过第一个城市的模块更新入口提交第二个城市的模块标识，接口会返回更新成功，第二个城市的模块内容被改写。

当请求使用不存在的模块标识时，城市归属检查仍然可以通过，数据库更新没有命中记录，但接口仍然返回成功。

## 根因

1. `internal/handler/city_handler.go` 的 `CityHandler.UpdateModule` 同时接收路径城市标识和请求体城市标识，并优先采用请求体中的城市标识，导致路径中的城市与模块标识失去绑定。
2. `internal/service/city_service.go` 的 `CityService.UpdateCustomModule` 只检查目标城市是否属于当前用户，没有确认模块标识是否属于该城市。
3. `internal/repository/city_repo.go` 的 `CityRepo.UpdateDetail` 只按模块主键执行更新，缺少城市归属条件；同时使用更新操作的错误值作为唯一结果，没有检查实际影响行数。
4. `internal/handler/city_handler.go` 在服务层返回空错误时直接报告成功，因此跨城市更新和不存在模块都会表现为成功响应。

这条跨层数据流把“城市归属校验”和“模块归属校验”拆开了。只要请求选择一个当前用户拥有的城市，仓储层就可能根据模块主键写入其他城市的记录；如果没有匹配记录，零行更新也会被当成成功，错误传播因此在数据访问层被截断。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCustomModuleUpdateBoundary$' -count=1
```

## 错误信息

目标行为在修复前未满足：跨城市模块更新返回成功，不存在模块更新也返回成功。

## 错误堆栈

```text
=== RUN   TestCustomModuleUpdateBoundary
=== RUN   TestCustomModuleUpdateBoundary/cross-city_module
    city_module_update_test.go:118: cross-city module update unexpectedly succeeded
=== RUN   TestCustomModuleUpdateBoundary/missing_module
    city_module_update_test.go:130: missing module unexpectedly succeeded
--- FAIL: TestCustomModuleUpdateBoundary (0.21s)
    --- FAIL: TestCustomModuleUpdateBoundary/cross-city_module (0.11s)
    --- FAIL: TestCustomModuleUpdateBoundary/missing_module (0.10s)
FAIL
FAIL	city-generator/internal/handler	0.421s
```
