# 故障排查

| 现象 | 排查顺序 |
| --- | --- |
| 本地无法启动 | 在 site 执行 npm ci，核对 Node 24 和相邻 content/authors.yml、entries/。Windows 如遇 PowerShell 脚本限制可用 npm.cmd。 |
| 预览端口占用 | 主站和 CLI 默认都用 4321。CLI 使用 --port 0 自动选择端口，浏览器打开它打印的完整回环地址。 |
| 图片缺失 | 检查大小写、assets 相对路径及文件扩展名。远程校验失败先检查附件工作流和 ASSET_BASE，确认对应散列文件确实存在。不要跳过校验。 |
| 公式或模块不一致 | CLI 用 KaTeX，主站用 MathJax。模块标记单独成段，修改源文件后重新 render，刷新浏览器，再做主站构建预览。脚注和代码高亮以主站为准。 |
| Lean 首次构建很慢 | CLI 在临时目录构建，需访问 Lean 和 GitHub 下载源。检查 elan toolchain list 和模块的 lean-toolchain。重复构建也可能重新下载依赖。 |
| Windows MD4Lean 报 atomic 操作错误 | 使用已修复的 CLI。它只在启动 Lean 时排除 CPATH、C_INCLUDE_PATH 和 CPLUS_INCLUDE_PATH，避免 MinGW 头文件覆盖 Clang。独立运行 lake 时可在新的临时终端会话内清空这三个变量，关闭后恢复。 |
| 登录成功却权限不足 | 先检查 GH_TOKEN 是否已设置，它优先于钥匙串。不要打印其值。检查组织授权、仓库写权限和应用范围。空仓库没有 main 提交和 authors.yml，暂时不能在线初始化。 |
| sync 报冲突 | 备份当前目录，新工作区同步，再逐项合并修改。不要直接覆盖旧目录。 |
| PR 已创建但未发布 | 打开已有 PR 查看 check、审阅和分支状态。合并后查看 Publish attachments，再比对主站 kanxe-release.json。若工作流缺少跨仓库凭据，按部署手册手动触发。避免重复提交。 |

## Verso 4.22.0 的 Windows 路径

若导出在 -verso-search 或 KaTeX 字体处提示找不到文件，检查使用的 CLI 版本。本地修订版会在临时 Lake 副本中将 Verso 内嵌资源名转为正斜杠，仅匹配提交 5558ade33633c39dc3cadb5d056704ca2f3e0985。构建时可能出现 verso repository has local changes 提示。此处的更改只存在于临时副本。独立运行 examples/verso 中的 lake 命令不会自动应用补丁，Windows 上建议通过 CLI 模板构建。
