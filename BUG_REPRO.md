# 自定义模块更新归属与结果一致性问题

## Bug 是什么

城市自定义模块更新接口在目标模块不存在或模块与请求城市不匹配时，仍可能返回成功响应。调用方会以为名称和内容已经保存，但读取结果仍是旧记录，导致接口结果与实际数据状态不一致。

## 如何触发

先创建一个属于当前用户的城市和自定义模块，再使用该城市标识请求一个不存在的模块标识。缺陷版本没有确认实际更新命中数，服务层也未完整校验城市归属，最终 HTTP 接口把失败路径伪装成成功。

## 根因

1. `internal/repository/city_repo.go` 的 `CityRepo.UpdateDetail` 仅按模块标识更新，未将城市标识加入复合条件，也未将零条记录受影响作为失败返回。
2. `internal/service/city_service.go` 的 `CityService.UpdateCustomModule` 没有先确认目标城市属于当前用户，模块更新请求可绕过城市归属约束。
3. `internal/handler/city_handler.go` 的 `CityHandler.UpdateModule` 在服务返回错误时仍发送成功响应，使数据访问层的失败无法沿调用链传播。

## 影响

失败请求会被调用方当作成功处理，随后页面或后续流程读取到未变化的模块数据。错误会跨越仓储、服务和 HTTP 响应层扩散，并可能掩盖城市与模块归属不一致的访问请求。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCustomModuleUpdateOwnershipAndResult$' -count=1
```

## 错误信息

修复前，缺失模块的更新请求返回 `code: 0` 和“已更新”，而接口并未命中任何可更新模块。

## 错误堆栈

```text
=== RUN   TestCustomModuleUpdateOwnershipAndResult
    custom_module_update_test.go:102: missing module update unexpectedly succeeded: {"code":0,"data":null,"msg":"已更新"}
--- FAIL: TestCustomModuleUpdateOwnershipAndResult (0.12s)
FAIL
FAIL	city-generator/internal/handler	1.093s
FAIL
```
