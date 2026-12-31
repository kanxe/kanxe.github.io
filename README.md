# Kanxe 开发指南

主站仓库克隆为 site，内容仓库克隆为同级的 content。两边分别使用 main。作者只需要 [CLI 手册](cli/README.md)。维护者另见 [部署与回退](docs/deployment.md)、[故障排查](docs/troubleshooting.md)和 [独立实验](examples/README.md)。

## 启动与构建

在 site 内使用 Node 24 和 npm。先执行 npm ci，再执行 npm run dev。默认地址为 http://localhost:4321/ 。内容仓库需要 authors.yml 和 entries/，可用 CONTENT_ROOT 指向其他工作区。前台依赖 public 下的头像，发布前检查作者配置，包括未指定 avatar 时默认使用的 /avatar.svg。样刊图片和文稿需单独获准。

构建前先用 CLI 在写作工作区执行 kanxe render --published。没有模块时可跳过。运行 npm run build，确认 dist/、asset-dist/ 和模块目录，再运行 npm run preview。开发服务未挂载模块构建目录，混合文章请用构建预览。开发服务仍在运行时可追加 -- --port 4322。构建时 SITE_URL 控制 RSS 的域名，ASSET_BASE 控制带散列的附件地址。生产构建使用干净工作区，防止旧附件混入。

src/load.js 读取文章和作者，校验路径并复制附件。src/markdown.js 处理公式、代码、图注和模块标记。scripts/modules.js 整理已引用模块并记录内容版本。scripts/check-release.js --remote 比较附件内容。改动样式时同步检查 public/style.css 和 cli/preview/style.css。

## 验证

在 cli 内使用 Go 1.25 或以上运行 go test ./...、go vet ./... 和 go build -o kanxe.exe .。非 Windows 可改用 kanxe。测试使用模拟 GitHub 和钥匙串。真实登录、审批、合并和部署另行验收。

保留原始样刊的本地副本。使用 Python 3.10+ 在 site 内运行 python verification/rehearse.py。脚本依赖相邻 content 中的 pca-geometry 与 finite-groups 样例，临时复制两仓后检查 404、错误字节、保留旧附件及回退。正式内容替换后，在单独的临时目录恢复样刊再演练。

交接根目录保留作本地参考。今后更新本仓的 docs、examples、verification。历史文档中的 site/ 指本仓根目录，content/ 指同级仓库。公开前复核示例、历史说明及素材授权，禁止提交本地工作区、凭据或未确认资料。
