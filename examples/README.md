# 独立科研成果接入

这两个目录是可单独构建的最小示例。正式使用时，每个项目在自己的仓库里构建并发布。主站只读取公开的 entry.yml，无须安装 Quarto 或 Lean。请自行创建成果索引并核对署名。

## Quarto

本次使用 Quarto CLI 1.8.27，在 quarto 目录执行以下命令。

```sh
quarto render index.qmd
```

将 index.html 与完整的 index_files/ 一起放到项目站点根目录。这里用 MathML 展示公式，原生滑块和 JavaScript 在浏览器里完成计算。方向角为 0°、53° 和 90° 时，投影长度应分别显示 3.000、5.000 和 4.000。该示例没有 Python 内核依赖。

## Lean 与 Verso

Lean 和 Verso 均使用 v4.22.0。通过 elan 安装对应 Lean 工具链，进入 verso 目录执行以下命令。

```sh
lake update
lake build +Proof:olean
lake env lean --run Main.lean --output build
python3 prepare.py
```

生成的 build/html-single/ 目录就是项目站点。保留它的完整层级和末尾斜杠，点击 constructor 应显示两个目标。此例只使用 Lean 核心逻辑，不依赖 Mathlib。示例通过后，把 lake-manifest.json 与 lean-toolchain 一起提交到独立项目中。

本次验收下载了 Verso 的 v4.22.0 源码及其清单中锁定的两个依赖，通过临时 Lake 路径依赖完成构建。MD4Lean 使用 b16338c5c66f57ef5510d4334eb6fa4e2c6c8cd8，SubVerso 使用 597aa7f6d1d4bc22c5bdef797797497b10bea1f4。交付的 lakefile.toml 采用同一版本的 Git 标签，在线拉取流程尚未实测。

prepare.py 只处理生成的 HTML。它加入触屏排版规则并把 Verso 引用的 Marked 11.1.1 改成本地文件。vendor/ 包含该脚本和许可证，打包前会对照 Verso 原始的 SHA-384 完整性值校验脚本。

## 登记到内容库

1. 在各自项目地址下直接刷新页面，检查相对路径、静态脚本和交互。对正式结果优先使用可长期访问的版本化地址。
2. 将对应的 entry.yml 放到 content/entries/<id>/ 下。目录名与 id 相同。使用真实署名、日期、标题和摘要，替换 example.org 地址。按需加入 source、pdf、doi。请勿将样刊数据当作真实署名或研究成果。
3. 从 site 目录执行 npm run build。文章页、作者页、站内搜索和 RSS 会同时收录成果，主站的永久地址保持为 /posts/<id>/。
4. 检查条目页的阅读入口是否直达成果。正式部署时分别记录项目提交号、主站提交号和内容提交号。

示例源码不随主站发布到 Pages。

## 让读者在原处操作

为需要内嵌的项目添加 embed 字段。值为完整的 HTTP(S) 地址，url 仍是完整版地址。没有 embed 的条目沿用原有阅读链接。请只登记允许主站嵌入的可信项目，并确认目标站点允许主站作为框架来源。

示例渲染完毕后，在 examples 目录运行下面的命令，给两份 HTML 加入紧凑布局和高度同步脚本。

```sh
python3 prepare_embed.py quarto verso/build/html-single
```

只构建其中一项时，传入该项目包含 index.html 的目录即可。发布时连同 embed.css、embed.js 和原有依赖一起上传。每次重新渲染后再运行一次。用本地的实际项目地址或部署地址替换下方示例中的 example.org。

```yaml
url: https://example.org/examples/verso/
embed: https://example.org/examples/verso/?kanxe=inline
```

目录只显示文章摘要，进入正文后直接加载交互实验或 Lean 证明。独立成果仍可通过原址访问。

父页面按实际嵌入来源发送主题，核对发送窗口与来源后再使用成果返回的高度。高度上限为 4096 像素，超长报告可用独立页面阅读。其他项目也能把 embed 指向专用交互页面，若需要随内容伸缩，可复用 embed.js 并按项目调整紧凑样式。
