# 开发工具

本目录用于管理项目开发所需的外部工具依赖。

## 安装

首次克隆项目后，运行以下命令安装开发工具：

```bash
go generate ./tools/devtools.go
```

也可以分别安装：

```bash
go install github.com/go-delve/delve/cmd/dlv@latest
go install golang.org/x/tools/gopls@latest
go install honnef.co/go/tools/cmd/staticcheck@latest
```

工具版本通过 `go.mod` 锁定，以确保团队成员使用相同版本。
