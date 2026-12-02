# alicdn

| 项 | 说明 |
|---|---|
| module | `github.com/altmanlib/alicdn` |
| 入口 | `main.go`（`package main`） |
| SDK | `github.com/aliyun/alibaba-cloud-sdk-go` |
| 版本源 | `VERSION`（裸 `x.y.z`，无 `v`） |

## 配置落点

- 多账号：`~/.config/alicdn/accounts.json`
  - map key == `name`（名称只做区分）
  - `default: true` 标记默认账号（全局一个）；`-account` 省略时用它
  - 命令：`-add-account` / `-list-accounts` / `-set-default` / `-remove-account` / `-account`
  - 旧文件无 `default` 字段时：key 为 `default` 的条目，或仅有的唯一账号，启动时自动迁移并写回
- 回退：环境变量 `ALI_ACCESS_KEY_ID`、`ALI_ACCESS_KEY_SECRET`、`ALI_REGION`

## 构建

```bash
make build          # 当前平台 → build/alicdn
make release-dist   # 6 平台 → dist/ + checksums.txt
make install        # go install，注入 Version/BuildTime/GoVersion
make test vet tidy
```

`LDFLAGS` 写入 `main.Version`（形如 `v1.0.0`）、`main.BuildTime`、`main.GoVersion`。

## 发版

只从干净工作区发：

```bash
./scripts/release.sh        # patch +1
./scripts/release.sh 1.2.0  # 指定版本
```

流程：`go test` / `go vet` → 更新 `VERSION` 并 commit → annotated tag `vX.Y.Z` → push 分支与 tag。

tag 触发 `.github/workflows/release.yml`：

1. 校验 `GITHUB_REF_NAME`（去 `v`）== `VERSION`
2. `make release-dist VERSION=$tag`
3. `softprops/action-gh-release` 挂 `dist/*`

首次若 `VERSION` 已是目标版且尚无 tag：`./scripts/release.sh 1.0.0`（不 bump，只 tag + push）。

## 文档边界

- `README.md`：安装与常用命令，保持短
- 发版/构建/配置路径/CI 细节只写本文件
- 改公开行为时同步 `README.md` 示例；改发版机制时同步本文件与 `scripts/release.sh` / workflow
