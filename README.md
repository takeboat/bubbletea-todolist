# Bubbletea Todo List

一个使用 Bubbletea 框架构建的终端 Todo List 应用程序。

## 功能特性

- 添加新的 todo 项
- 标记 todo 为完成/未完成
- 删除 todo 项
- 使用光标键导航
- 美观的 TUI 界面，使用 Catppuccin Mocha 配色方案

## 快速开始

### 安装依赖

```bash
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/lipgloss
```

### 运行应用

```bash
go run main.go
```

或者先编译再运行：

```bash
go build -o todolist main.go
./todolist
```

## 操作说明

| 按键 | 功能 |
|------|------|
| `↑` / `k` | 向上移动光标 |
| `↓` / `j` | 向下移动光标 |
| `空格` | 切换当前 todo 的完成状态 |
| `a` | 添加新的 todo 项 |
| `d` / `x` | 删除当前选中的 todo 项 |
| `Enter` | 完成 todo 输入 |
| `Esc` | 取消 todo 输入 |
| `q` / `Ctrl+C` | 退出程序 |

## 技术栈

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI 框架
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - 样式库

## 开发

项目结构：

```
bubbletea-todolist/
├── main.go       # 主程序文件
├── go.mod        # Go 模块文件
├── go.sum        # Go 依赖锁定文件
└── README.md     # 项目说明文档
```

## 许可证

MIT License
