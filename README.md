# Feature Release Control Service

这是一个使用 Go 标准库实现的功能开关发布控制服务。它提供开关快照、规则刷新、变更应用、配置校验、异步导出、批量发布、重试状态管理和发布计划构建能力。

## 目录结构

```text
cmd/server/             HTTP 服务入口
internal/model/         领域对象
internal/store/         内存存储、事务和版本状态
internal/service/       发布流程编排
internal/pipeline/      规则流加载
internal/adapter/       下游适配器
internal/config/        配置加载
internal/validation/    规则校验
internal/parser/        事件解析
internal/cache/         载荷缓存
internal/resource/      批处理资源
internal/runtime/       后台任务生命周期
internal/builder/       发布计划构建
```

## 运行

```bash
go run ./cmd/server
```

服务默认监听 `:8080`，`GET /healthz` 返回健康状态，`GET /flags` 返回当前开关快照。

## 构建与测试

```bash
go build ./...
go test ./...
```
