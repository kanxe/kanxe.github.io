# 部署与回退

## 首次上线

1. 明确批准公开的文件清单。检查两个仓库的待推送历史、暂存区、图片及元数据。确认作者、日期、链接、署名顺序和所有附件。公开 PR、提交历史和 retained-assets 都可以被访问。清理草稿需在上传前完成。
2. 主站为 kanxe/kanxe.github.io，内容为 kanxe/content。允许 Actions、默认令牌只读、开启 squash。先上传已批准的主站代码。在两个仓库的 Settings → Pages 选择 GitHub Actions，确认 github-pages 环境的部署来源。content/main 上的 authors.yml、entries/ 或 retained-assets/ 发生变化时触发附件发布。仅更新工作流不会发布附件。
3. main 要求 PR，禁止强推和删除。内容库要求 check 成功并在合并前更新到最新主分支，主站要求 test 成功。检查实际运行后的任务名再设为必需。建议至少一名独立审阅者，尤其是工作流和可执行模块。只有一名维护者时先安排审阅人。CLI 无法绕过审批，首次作者试发使用 --review。
4. 默认无需跨仓库密钥。附件部署后提供 /content/kanxe-assets.json，主站按五分钟间隔检查并与 /kanxe-sync.json 比较，GitHub 调度可能延迟。无变化时跳过构建。需要立即检查时运行 Publish kanxe，留空输入框。确认 Publish attachments 完成，记录摘要的两个 SHA。在主站 Publish kanxe 输入内容的完整 40 位 SHA。若需要即时推送触发，优先采用仅安装在主站的 GitHub App，授予 Actions 写入，在 notify 作业签发短期安装令牌。现有工作流直接读取 content 的 KANXE_DISPATCH_TOKEN，可使用仅选主站且有期限的细粒度令牌，权限为 Actions 写入。切换 GitHub App 需改造 notify。不要使用个人管理员凭据。参见 [GitHub 工作流调度权限](https://docs.github.com/en/rest/actions/workflows#create-a-workflow-dispatch-event)。
5. 主站构建按 SHA 读取内容，检查远程图片和散列后部署。核对 https://kanxe.github.io/kanxe-release.json、RSS、所有文章和作者页、/content/assets/ 下的实际文件及模块交互。用手机和桌面复测，记录两次 Actions 链接和两个提交号。

## 回退

替换或删除图片前，把仍在线上和回退版本使用的带散列文件按 asset-dist 内相对路径存入 content/retained-assets/。回退时先确认旧附件仍在，再在 main 上使用旧内容 SHA 运行 Publish kanxe。主站会保存此时看到的附件标记，下一轮定时检查会保留回退结果，直到有新附件部署。要回退主站代码，先通过 PR 恢复对应版本，再手动发布。缺图时先恢复附件并保留当前页面所需文件，再回退主站。最后核对版本、图片和交互。

## CLI 发布

维护者注册 Device Flow 应用并启用设备授权，作者通过 GitHub 页面本人确认。仅分发 Client ID。详见 [GitHub 设备授权](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps#device-flow)。发布前核对变更和版本，批准后再推 cli-v0.1.0 或确认的新标签。检查五个平台的二进制、SHA256SUMS 和许可证。先在新目录用下载的正式程序做登录、初始化、草稿预览、检查、审阅 PR、合并、附件发布、主站版本确认及 sync，再验证默认合并受分支保护约束。未验证的系统单独记录。
