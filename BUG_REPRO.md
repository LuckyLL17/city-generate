# 城市生成并发状态串扰问题

## Bug 是什么

城市生成请求复用了同一个带有可变随机源的 `Generator`。请求进入服务层后会先为共享生成器设置种子，随后才进行完整参数校验和模块生成；并发请求因此可能同时改写或读取同一随机源。

## 如何触发

让两个请求同时访问 `POST /api/v1/cities/generate`，分别携带不同种子。即使请求最终因城市名为空而提前失败，服务层仍会先写入共享生成器状态。并发执行时会稳定触发竞态；合法请求与其他生成请求交错时，还可能出现随机序列被另一请求消耗、结果依赖到达顺序的情况。

## 根因

1. `internal/handler/city_handler.go` 的 `CityHandler.Generate` 在入口处把缺省种子转成当前时间，并把请求继续送入共享的城市服务实例；请求级随机状态没有被封装在请求生命周期内。
2. `internal/service/city_service.go` 的 `CityService.Generate` 直接调用共享 `Generator.SetSeed`，而且发生在参数校验之前，使并发请求即使很快失败也会写入共同状态。
3. `internal/service/city_generator.go` 的 `Generator` 将 `*rand.Rand` 保存在服务对象中，`SetSeed` 和 `Generate` 对该字段交错读写；同一实例被多个 HTTP 请求复用时，随机源既不是请求隔离的，也没有并发保护。

这条跨层数据流把请求入口的种子、服务对象的生命周期和生成器的随机源绑定在了一起。并发写入会形成竞态，交错生成会让一个请求消耗另一个请求的随机序列；参数校验前的状态写入还会把失败请求带来的污染留给后续合法请求。

## 运行指令

```bash
go test ./internal/handler -race -count=20 -v -run '^TestConcurrentCityGenerationIsolation$'
go test ./internal/handler -race -count=20 -v -run '^TestCityGenerationNormalFlow$'
```

## 观察结果

目标场景在修复前稳定报告 `WARNING: DATA RACE`，失败位置位于共享 `Generator.SetSeed` 与并发生成请求之间；正常单请求流程保持通过。

## 错误信息

并发请求会在共享随机源上产生竞态，参数无效的请求也可能在返回失败前改写生成器状态；正常单请求仍返回成功。

```text
==================
WARNING: DATA RACE
Write at Generator.SetSeed
  city-generator/internal/service.(*CityService).Generate
  city-generator/internal/handler.(*CityHandler).Generate
Previous write at Generator.SetSeed
  city-generator/internal/service.(*CityService).Generate
  city-generator/internal/handler.(*CityHandler).Generate
--- FAIL: TestConcurrentCityGenerationIsolation
FAIL
```

## 错误堆栈

竞态报告显示 `Generator.SetSeed` 的并发写入来自 `CityService.Generate`，并与生成器模块读取共享随机源的调用交错；该错误沿 HTTP 生成入口向下传播。

```text
==================
WARNING: DATA RACE
Write at Generator.SetSeed
  city-generator/internal/service.(*CityService).Generate
  city-generator/internal/handler.(*CityHandler).Generate
Previous write at Generator.SetSeed
  city-generator/internal/service.(*CityService).Generate
  city-generator/internal/handler.(*CityHandler).Generate
--- FAIL: TestConcurrentCityGenerationIsolation
FAIL
```
