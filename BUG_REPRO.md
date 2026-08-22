# 锁定模块重生成保护失效

## Bug 是什么

城市锁定接口会把模块标识标准化后保存，而重生成入口使用请求中的另一种表示进行判断。这样同一个模块在锁定状态保存和保护检查之间可能出现表示不一致，导致已锁定内容仍被重生成覆盖。

## 如何触发

先通过城市生成入口创建一座城市，再通过锁定入口提交带有空白或大小写差异的 `history` 模块标识。随后对同一城市提交 `history` 重生成请求。缺陷版本会返回成功，并可能改变原本应保持不变的历史内容。

修复后，锁定接口与重生成接口使用一致的模块语义。无论请求中的标识包含空白、大小写差异还是重复项，已锁定模块都会返回失败；未锁定的有效模块仍可成功重生成。

## 根因

请求入口负责清理锁定字段并去重，字段转换层把规范模块名转换为持久化表示，锁定判断层读取持久化状态，城市服务层在重生成前执行保护检查。原有链路在这些层之间使用了不同的表示形式，导致保存的 `History` 无法命中重生成时传入的 `history`，保护判断被绕过。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCityLockRegenerationBoundary$' -count=1
```

## 错误信息

修复前，锁定边界场景未能阻止重生成，测试报告锁定模块被重新生成。

## 错误堆栈

```text
=== RUN   TestCityLockRegenerationBoundary
    city_lock_regeneration_test.go:161: locked history was regenerated for module "history"
--- FAIL: TestCityLockRegenerationBoundary (0.11s)
FAIL
FAIL    city-generator/internal/handler    0.314s
```
