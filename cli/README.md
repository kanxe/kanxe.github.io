# Kanxe CLI · 作者手册

## 五分钟试写

在下载包中选择系统对应的程序。Windows x64 使用 kanxe-windows-amd64.exe，Apple 芯片 Mac 使用 kanxe-darwin-arm64，Intel Mac 使用 kanxe-darwin-amd64，Linux 根据架构选择 amd64 或 arm64。把程序改名为 kanxe（Windows 用 kanxe.exe）并放在 PATH 目录。macOS 与 Linux 如需执行权限可运行 `chmod +x kanxe`。测试版没有系统签名，安装前核对 SHA256SUMS。仅在当前目录试用时用 ./kanxe 或 PowerShell 的 .\kanxe.exe 调用，切换目录后要相应调整路径。

只看示例可直接进入下载包里的 demo 目录，执行 `kanxe preview mixed-test`。滑块和证明已预先构建，无需额外工具。退出预览按 Ctrl+C。

新建自己的离线工作区：

```sh
kanxe init notes --author day
cd notes
kanxe new first-note --template math --title "第一次试写"
kanxe preview first-note
```

编辑 entries/first-note/index.md 并保存，浏览器读取本机回环地址并自动刷新。加 `--port 0` 可以自动选择空闲端口，`--no-open` 只打印地址。预览内置字体、站点基础样式、Goldmark 和 KaTeX，正式网站用 Astro 和 MathJax，公式、代码高亮和脚注可能有差别。初始草稿的摘要可以留空。检查完再填写 summary，把 draft 改为 false，确认日期和作者顺序。

```sh
kanxe list
kanxe edit first-note
kanxe check first-note
```

使用 `kanxe new` 可交互选择模板。Editor 或 EDITOR 设置为已安装的编辑器命令名或可执行路径，默认 code。用 `--open` 让非交互新建命令自动打开文件。进入 entries/first-note 后，preview、edit、check、publish 等命令默认使用当前文章。

## 模板与正文模块

| --template | 结果 |
|---|---|
| markdown | Markdown 草稿 |
| math | 含公式与证明标题 |
| quarto | Markdown 加投影实验 |
| lean | Markdown 加 Lean/Verso 证明 |
| mixed | 同时加入两种模块 |
| external | 独立 entry.yml，用 --url 指定完整地址 |

同一工作区的作者 ID 由 authors.yml 给出。给 new 加 `--authors day,lin` 可指定合著顺序。新增作者由维护者先更新远端 authors.yml，作者运行 sync。封面和插图放在文章目录下的 assets/ 中，使用 ./assets/figure.png。文章 ID 用小写字母、数字和中间的短横线，发表后请保持不变。

```sh
kanxe add quarto projection --id first-note
kanxe add lean theorem --id first-note
```

这会创建 modules/projection/index.qmd、modules/theorem/Proof.lean 及配套文件，并把下面的标记追加到正文末尾。可以剪切到正文任意段落之间。标记要独占一段，前后留空行。

```markdown
::quarto[projection]

改变角度，观察投影。

::lean[theorem]
```

无工具链时使用 `kanxe preview first-note` 看正文、缓存或占位提示。安装 Quarto 1.8.27 或 elan 后，用 `kanxe render first-note` 构建对应模块，也可用 `kanxe preview first-note --build`。更改模块源文件后重新 render 并刷新。Lean 示例使用 Lean 和 Verso v4.22.0，第一次会拉取依赖。复杂项目需要的 Python、R、Julia、Mathlib 等环境由项目自行准备。模块构建会执行项目代码，先审阅来源。主站对已发表文章按相同方式构建，独立部署的成果仍可通过 entry.yml 的 url 和 embed 接入。

## 同步和发布

正式使用需要维护者先完成下面的 GitHub 设置。用新目录连接已存在的内容库，避免把本地示例作者配置覆盖到远端。将 OWNER 和 CLIENT_ID 换成真实值。

```sh
kanxe login --client-id CLIENT_ID
kanxe init journal --repo OWNER/content --author day --editor code
cd journal
kanxe status
kanxe sync
kanxe new note --title "标题"
```

认证使用 GitHub Device Flow，请在 GitHub 页面输入一次性代码。凭据放在系统钥匙串，不写入 .kanxe.toml。也可由环境提供 GH_TOKEN，优先于钥匙串，适用于没有桌面钥匙串的系统。不要把令牌写进文章、脚本或仓库。工作区只同步 authors.yml 与 entries/，不需要本地 Git、网站源码、Node 或 Go。用 kanxe update 从配置的 Site 仓库下载最新正式 CLI 和内置模板，核验同一 Release 的 SHA256 后替换程序。只使用自己信任的 Site。

写完在以下两条命令中选一条：

```sh
kanxe publish note --review
kanxe publish note
```

第一条创建 PR 并返回链接。第二条创建 PR、等待 check.yml、核对主分支和 PR 提交、请求 squash 合并、等待 assets.yml，并通过主站 kanxe-release.json 确认对应提交。受保护分支仍须满足审批要求。若等待超时或合并被拒，请在已有 PR 或 Actions 中继续，避免重复提交。审阅后由他人合并时运行 sync。仅修改文章时使用该命令，删除已发布文件、改名及作者资料变更需要单独在 GitHub 处理。

**公开范围**：发布会上传所选文章目录内的全部允许文件，包括未在正文引用的附件和模块源码。请提前移走私密材料。公开仓库的 PR 内容也公开。draft 仅防止 CLI 发布与网站收录。遇到冲突时不会自动覆盖本地编辑，可另建工作区拉取最新版，人工合并后发布。同步替换过的旧文件保存在 .kanxe/backups/。

## 维护者配置

1. 将 site 和 content 两个目录分别作为同一组织的 OWNER.github.io 和 content 仓库根目录，默认分支 main，启用 GitHub Actions 与 Pages，允许 squash 合并。先部署主站代码，再启用内容工作流。此版以公开仓库及默认组织域名为目标。
2. 在 GitHub OAuth App 开启 Device Flow，向作者分发公开 Client ID。设备流请求 public_repo。如使用 fine-grained GH_TOKEN，仅为 content 开启 Contents 和 Pull requests 读写、Actions 读取。不要给 CLI 提供管理员令牌。
3. 要在附件上线后立即同步主站，按[部署手册](../docs/deployment.md)在内容库仅允许 main 的 site-dispatch 环境中设置 KANXE_DISPATCH_TOKEN。主站也会定时检查附件版本。CLI 等待主站确认时若超时，请先核实合并和部署状态。
4. 为 main 配置 check 必须通过及必要审阅。PR 构建与主站编译使用只读作业，部署和跨仓库触发各自隔离。仅合并可信模块。替换附件前按部署手册的 retained-assets 规则保留旧版，回退时使用对应主站版本及内容 SHA。
5. 在 site/cli 使用 Go 1.25 运行 `go test ./...`、`go vet ./...`、`go build -o kanxe .`。推送 cli-v 开头的版本标签触发五个平台的 Release 和校验清单。样式、模块模板和 KaTeX 资源内置于程序，更新站点样式时同步 cli/preview/style.css。CLI 与主站版本独立。
6. 维护者本机联调时可在具有 .kanxe.toml 的工作区运行 `kanxe render --published`，然后在 site 中设置 CONTENT_ROOT 指向该工作区并运行 npm run build 和 npm run preview。后处理只复制已发表文章引用的构建结果，缺失时终止发布。

## 首次协作前的检查

确认维护者已在远端 main 建立 authors.yml，并且你的作者 ID 已登记。设备授权只需要公开的 Client ID，核对登录账号和应用名称。OAuth 的 [public_repo 范围](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/scopes-for-oauth-apps) 可访问账号有权操作的多个公开仓库。只想授权内容库时可用上文的细粒度令牌，通过安全环境注入。避免把管理员凭据用于写作。

先用 status 查看本地变化，再核对作者顺序、摘要、日期、图注和所有附件。首次发布建议使用 --review，并核对 PR 文件列表。合并后查看文章和模块，再运行 sync。排错见 [故障排查](../docs/troubleshooting.md)，站点发布见 [部署与回退](../docs/deployment.md)。

## 授权续期和公开同步

旧版本只保存访问令牌。升级后请运行一次 `kanxe login` 并在 GitHub 上完成设备授权。新版将访问令牌、刷新令牌和有效期一起保存在系统凭据管理器。使用临时凭据时，CLI 会在发出 API 请求前检查有效期，剩余不足一分钟时自动续期。遇到 401 最多续期并重试一次，403 不会触发续期。可用 `kanxe login --refresh` 验证轮换。刷新令牌过期或授权被撤销时需要重新登录。GH_TOKEN 优先于系统凭据，由提供方管理其有效期。

已初始化的公开仓库可用 `kanxe status --public` 和 `kanxe sync --public` 匿名读取，受 GitHub 未认证请求限额约束。同步会更新本地文件，仍会检查冲突。发布必须使用有权限的凭据。请勿同时运行多个登录或续期命令。
