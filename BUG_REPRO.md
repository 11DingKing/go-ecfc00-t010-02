# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

网格 ID 传错时派单不报错，反而生成了脏数据，帮我修掉。

现象：

1. 调度员把网格 ID 填错（或者前端缓存了一个已经不存在的 ID）去派发任务单，接口直接 201 成功，返回一张 grid_id 指向不存在网格的任务单。
2. 这张任务单没人能用：巡护员认领时才报「网格不存在」，打卡和轨迹上传也一路失败。前台看到的是一张已派发的单子，却怎么都推不下去。
3. 更麻烦的是这些孤儿单一直算在「该网格的活动任务」里：同一个错 ID 再派一次会被判成「该网格本时段已有活动任务」而拒绝，等到这个 ID 真的被建成网格之后，这个网格就永远派不出单了。
4. 正常网格的派单、认领、开始、完成、以及「同一网格同时段只允许一名巡护员」的限制都是对的。

复现：不创建任何网格，直接用一个随便写的网格 ID 派发任务单，看接口是成功还是失败、系统里有没有留下任务单。

期望行为：
- 网格不存在时派单必须失败，并且把「网格不存在」这个原因如实报给调用方，让上层能按「找不到」处理；
- 失败的派单不能在系统里留下任何任务单，也不能让这个网格 ID 之后看起来有活动任务；
- 已注册网格的派单行为保持不变：同时段只允许一张活动任务单，巡护完成后网格重新可派。

修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t010-02
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t010-02.git
- parent SHA：db16f7572a10183740bd718c35739ccccfc054ce

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t010-02.git bug-repro
cd bug-repro
git checkout --detach db16f7572a10183740bd718c35739ccccfc054ce
go test -timeout=120s ./internal/service/ -run "TestDispatchTaskRejectsUnknownGrid|TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch|TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/service/ -run "TestDispatchTaskRejectsUnknownGrid|TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch|TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask" -count=1 -v
=== RUN   TestDispatchTaskRejectsUnknownGrid
    dispatch_grid_test.go:24: expected an error for an unknown grid, got task {ID:task-1 GridID:grid-never-registered OfficerID: Status:dispatched DispatchedAt:2026-03-01 09:00:00 +0000 UTC ConfirmedAt:0001-01-01 00:00:00 +0000 UTC StartedAt:0001-01-01 00:00:00 +0000 UTC CompletedAt:0001-01-01 00:00:00 +0000 UTC Route:[{Lat:38 Lng:100 Seq:1} {Lat:38.001 Lng:100.001 Seq:2}] CheckIns:[] Version:0}
--- FAIL: TestDispatchTaskRejectsUnknownGrid (0.00s)
=== RUN   TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch
    dispatch_grid_test.go:47: expected the dispatch against the unknown grid to be rejected
--- FAIL: TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch (0.00s)
=== RUN   TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask
--- PASS: TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask (0.00s)
FAIL
FAIL	github.com/qilian/patrol/internal/service	0.027s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/service/ -run "TestDispatchTaskRejectsUnknownGrid|TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch|TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask" -count=1 -v
=== RUN   TestDispatchTaskRejectsUnknownGrid
    dispatch_grid_test.go:24: expected an error for an unknown grid, got task {ID:task-1 GridID:grid-never-registered OfficerID: Status:dispatched DispatchedAt:2026-03-01 09:00:00 +0000 UTC ConfirmedAt:0001-01-01 00:00:00 +0000 UTC StartedAt:0001-01-01 00:00:00 +0000 UTC CompletedAt:0001-01-01 00:00:00 +0000 UTC Route:[{Lat:38 Lng:100 Seq:1} {Lat:38.001 Lng:100.001 Seq:2}] CheckIns:[] Version:0}
--- FAIL: TestDispatchTaskRejectsUnknownGrid (0.00s)
=== RUN   TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch
    dispatch_grid_test.go:47: expected the dispatch against the unknown grid to be rejected
--- FAIL: TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch (0.00s)
=== RUN   TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask
--- PASS: TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask (0.00s)
FAIL
FAIL	github.com/qilian/patrol/internal/service	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/service/ -run 'TestDispatchTaskRejectsUnknownGrid|TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch|TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask' -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为：派单返回的错误可被 errors.Is 识别为仓储的「实体不存在」哨兵（断言错误链与 sentinel，不断言错误文本）、失败后系统内任务单数量为 0、以及已注册网格上派单/认领/开始/完成与同时段唯一活动任务的规则不变
6. 不得通过修改或跳过测试、放宽断言使结果变绿
