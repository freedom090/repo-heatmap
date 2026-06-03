# repo-heatmap

生成 GitHub 风格的仓库日历热力图 SVG，可嵌入 README。

## 安装

```bash
go install github.com/freedom090/repo-heatmap@latest
```

## 使用

```bash
repo-heatmap > heatmap.svg
repo-heatmap --months 6 > heatmap.svg
repo-heatmap --output heatmap.svg
```

在 README 中嵌入：

```markdown
![commits](heatmap.svg)
```

## 选项

- `--months N` — 显示最近 N 个月，默认 12
- `--output FILE` — 输出到文件，默认 stdout
