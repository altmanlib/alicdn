# alicdn

阿里云 CDN 缓存刷新 CLI：文件/目录批量刷新、任务查询、多账号管理。

## 安装

```bash
# 预编译（推荐）
# https://github.com/altmanlib/alicdn/releases
# 产物: alicdn-<os>-<arch>[.exe]

go install github.com/altmanlib/alicdn@latest
```

## 使用

```bash
alicdn -add-account          # 名称区分账号；可勾选设为默认
alicdn -list-accounts        # 带 [default] 标记
alicdn -set-default jeep

alicdn -urls "https://example.com/a.jpg"                      # 用默认账号
alicdn -account arsk -urls "https://example.com/a.jpg"        # 指定账号
alicdn -account arsk -urls "https://example.com/static/" -type Directory
alicdn -query "<task-id>"
```

账号存在 `~/.config/alicdn/accounts.json`：`name` 只做区分，`default: true` 标记默认（全局仅一个）。无账号时可读 `ALI_ACCESS_KEY_ID` / `ALI_ACCESS_KEY_SECRET` / `ALI_REGION`。

## 许可

MIT
