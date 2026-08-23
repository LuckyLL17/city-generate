# 城市生成并发隔离问题

## Bug 是什么

多个请求同时进入城市生成接口时，请求参数和生成器运行状态可能被其他请求覆盖，导致返回城市的名称、风格、种子或模块内容与原始请求不一致，并在竞态检测下暴露数据竞争。

## 如何触发

使用不同用户或不同请求体，同时调用城市生成接口，分别提交不同的城市名、风格和固定种子。缺陷版本可能出现响应字段串扰、相同输入因到达顺序变化而得到不同结果，或数据库中保存的城市与请求参数不匹配。单请求生成通常能够成功，因此并发请求和真实持久化链路是必要条件。

## 根因

1. `internal/handler/city_handler.go` 的 `CityHandler.Generate` 将请求体保存到处理器实例字段，多个 HTTP 请求共享同一结构体，绑定和读取过程会互相覆盖。
2. `internal/service/city_service.go` 的 `CityService.Generate` 将本次生成参数写入服务实例字段，服务对象被多个请求共享时，参数传递不再具有请求隔离。
3. `internal/service/city_generator.go` 的 `Generator.Generate` 和 `RegenerateModule` 将随机源及当前生成上下文保存在生成器实例字段，多个调用会同时读写同一随机状态，造成数据竞争和结果污染。

## 影响

问题沿着 HTTP 入口、城市服务、生成器和城市仓储传播。异常结果可能出现在接口响应、生成模块内容和持久化记录中；请求失败或请求顺序变化也可能影响其他并发请求。单请求和无竞争的正常流程通常不触发该问题。

## 运行指令

```bash
go test ./internal/handler -v -race -run '^TestConcurrentGenerationIsolation$' -count=20 -failfast
```

## 错误信息

修复前，并发生成验证会发现请求返回的城市信息与各自提交的名称、风格或种子不一致，并由竞态检测报告共享状态访问冲突。

## 错误堆栈

```text
testing.go:1865: race detected during execution of test
--- FAIL: TestConcurrentGenerationIsolation (1.32s)
runtime error: index out of range [-1]
city_generator.go:534
city_handler.go:43
city_generation_concurrency_test.go:111
```
