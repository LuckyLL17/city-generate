# 自定义模块删除归属与结果一致性问题

## Bug 是什么

城市自定义模块删除流程在目标模块不存在、模块不属于请求城市或请求用户无权访问城市时，仍可能返回删除成功。跨城市请求还可能误删实际存在的模块，导致权限结果、数据库状态和城市详情不一致。

## 如何触发

先准备一座当前用户的城市及其模块，再分别发送不存在模块、城市标识不匹配和无权城市的删除请求。缺陷版本未把城市归属和模块复合定位作为删除条件，也没有检查实际受影响记录，HTTP 层会把失败路径报告为成功。

## 根因

1. `internal/repository/city_repo.go` 的 `CityRepo.DeleteDetail` 只按模块标识删除，忽略城市标识和零行命中结果，无法保证删除目标属于请求城市。
2. `internal/service/city_service.go` 的 `CityService.DeleteCustomModule` 未在删除前校验当前用户拥有目标城市，使无权请求可以进入数据访问层。
3. `internal/handler/city_handler.go` 的 `CityHandler.DeleteModule` 将服务错误转换为成功响应，阻断了失败从数据访问层向 HTTP 层传播。

## 影响

缺失模块和归属错误的请求会被调用方当作成功处理，跨城市请求可能删除不应被触碰的模块；成功删除后的城市详情还必须与数据库状态保持一致，否则后续读取会继续显示残留数据。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCustomModuleDeleteOwnershipAndResult$' -count=1
```

## 错误信息

修复前，删除不存在的模块仍返回 HTTP 成功和“已删除”响应，验证用例因此失败。

## 错误堆栈

```text
=== RUN   TestCustomModuleDeleteOwnershipAndResult
    custom_module_delete_test.go:101: missing module delete unexpectedly succeeded: {"code":0,"data":null,"msg":"已删除"}
--- FAIL: TestCustomModuleDeleteOwnershipAndResult (0.12s)
FAIL
FAIL	city-generator/internal/handler	0.983s
FAIL
```
