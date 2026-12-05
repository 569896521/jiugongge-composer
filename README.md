# 九宫格拼图

把多张商品照片排成格子，导出一张完整大图，方便交给别的 AI 工具阅读，再沿白间隔切开、逐格精修。这是一个 Windows 10 / 11 64 位程序，只有一个 exe，双击就能打开。电脑上不需要再安装 Python、.NET 或其他运行库，使用时也不需要联网。

## 程序在哪里

源码在这个仓库里。编译好的 exe 不放进 git，需要时在本机生成：

```bash
scripts/build-windows.sh
```

生成的文件是 `artifacts/release/九宫格拼图.exe`（该目录已被忽略，不会提交）。把这个文件拷到 Windows 电脑上，双击运行。

也可以从 Releases 直接下载，不必自己编译：

https://github.com/569896521/jiugongge-composer/releases/download/v1.1.0/jiugongge.exe

下载后的文件名是 `jiugongge.exe`，和本地编译出的「九宫格拼图.exe」是同一个程序。

## 怎么用

1. 点「添加图片」，可以一次选很多张。支持 jpg、jpeg、png、webp、bmp、gif。把图片路径跟在程序后面启动，也会直接加入列表。
2. 在左侧列表里选中一张，用「上移」「下移」调整顺序，或按住每行左侧的「拖」上下拖动。右侧预览会马上跟着变。
3. 格子数量由行数和列数决定（各 1–10）。图不够时，空格是纯白（#FFFFFF）。图多了，按当前顺序只用前面的格子那么多张，其余标成「不导出」。
4. 尺寸有两种算法，选了预设之后仍可改：
   - 按整图宽高：默认 3000×3000，白间隔 36。宽和高在 16–8192 之间。
   - 按单格尺寸：整图 = 列数 × 单格宽 + 间隔，行数同理。
5. 均匀格子里，只要宽度能被列数整除、高度能被行数整除，按等分切开时切线会落在白间隔里。默认 3×3、3000×3000、间隔 36 就是这样。模块拼版（上下两排尺寸不同）不要等分整张图，沿白间隔切。
6. 填充方式：
   - 居中裁剪：照片铺满格子，超出的部分从中间裁掉。
   - 完整显示：整张照片都留在格子里，四周不够的地方是白边。
7. 点「导出 PNG」或「导出 JPG」。JPG 质量默认 92。「导出后打开所在文件夹」默认勾选，成功后会在 Windows 资源管理器里打开并选中该文件。这个开关会记住。没导出时也可以点「打开所在文件夹」，打开上一次的位置。

GIF 只取第一帧。手机拍的 JPEG 会按照片里的方向信息转正。

## 预设和官方尺寸

预设会填好行列、尺寸、间隔和倍数，填完仍可改。带「输出倍数」的模块按官方像素乘这个整数导出，界面上仍写明官方尺寸。倍数默认：短边较小的模块用 2，已经较大的用 1。

尺寸只采用下面能对上原文的数字。对不上的不写成官方尺寸。

### 主图 / 附图

来源：

- [How to take product photos](https://sell.amazon.com/blog/product-photos)（Sell on Amazon，2024-12-04）：最长边 500–10000 像素；建议大于 1000 才方便缩放；格式含 JPEG、TIFF、PNG、非动画 GIF。
- 亚马逊类目指南 PDF（例如 [Industrial & Scientific](https://m.media-amazon.com/images/G/01/01/help/images/Industrial__Scientific.pdf)、[Home, Garden & Pets](https://images-na.ssl-images-amazon.com/images/G/01/help/Pets-Style_Guide.pdf)）：主图纯白背景 RGB 255,255,255；这些旧指南写最长边最少 1000、最多 2000。

预设用正方形格子，推荐单格 2000×2000（在 500–10000 里，也没超过旧指南的 2000 上限）。亚马逊现行技术要求没有单独规定像素必须是正方形，方格是商品画廊的常见展示方式，不是一条新的官方像素规定。本程序也不把 2000 说成现行的全站上限。

### 品牌故事

来源：[A+ Brand Story Modules](https://developer-docs.amazon.com/sp-api/docs/a-plus-brand-story-modules)（Selling Partner API）。2021 年的 [A+ Brand Story Guide PDF](https://m.media-amazon.com/images/S/aplus-media-library-service-product-documents-media/AplusBrand/Aplus_Brand_Story_Guide_EN_US_20210227.pdf) 与这些最小尺寸一致。

| 预设 | 官方最小像素 |
| --- | --- |
| 背景横幅（桌面） | 1464×625 |
| 背景竖幅（手机） | 463×625 |
| 焦点图 | 362×453 |
| 品牌标志 | 315×145 |
| 四产品卡 | 166×182，一排四张 |
| 横幅加四产品 | 上面两行拼成一张图，中间是白间隔 |

「横幅加四产品」不是亚马逊的一个单独模块，只是把两个已公布的模块排进同一张导出图，方便一次交给 AI。

### 标准 A+

来源：[A+ Content Examples](https://developer-docs.amazon.com/sp-api/docs/a-plus-content-examples) 里写明的 Minimum image size。

| 预设 | 官方最小像素 |
| --- | --- |
| 公司标志 | 600×180 |
| 图片叠字通栏 | 970×300 |
| 标题大图 | 970×600 |
| 单图、三图一行 | 300×300 |
| 四图一行 | 220×200 |
| 四图象限 | 135×135 |
| 主图加侧栏 | 300×400 与 300×175 |
| 对比图六列 | 150×300 |
| 大图加四图 | 970×600 加四张 220×200 |

较旧的卖家模板 PDF（[Standard A+ Module Templates](https://m.media-amazon.com/images/G/35/sp-marketing-toolkit/Sellerfacingguides/BO/Standard_A_Module_Templates.pdf)）把四图写成 200×200，把侧栏写成 350×175。这和 SP-API 不一致。程序采用 SP-API 的 220×200 和 300×175，不把 PDF 里的那两个数当作现行官方尺寸。该 PDF 里的 Four Image Highlights 400×400 也没有出现在现行 SP-API 模块列表中，因此没有做成预设。

### 高级 A+

来源：[A+ Premium Modules](https://developer-docs.amazon.com/sp-api/docs/a-plus-premium-modules)，并与 2023-05-30 的 [Premium A+ Module Guide PDF](https://m.media-amazon.com/images/G/01/BX_Marketing/2023/AMZ_Guide_Premium_A_Module_05b.pdf) 核对。这些是最小尺寸：大于此尺寸时亚马逊会缩小，小于此尺寸时不会放大。

| 预设 | 官方最小像素 |
| --- | --- |
| 全宽大图（桌面） | 1464×600 |
| 全宽大图（手机） | 600×450 |
| 单图配文 | 800×600 |
| 双图 | 650×350 |
| 四图一行 | 300×225 |
| 大图加四图 | 1464×600 加四张 300×225 |
| 对比轮播图 | 488×700 |
| 对比滚动四图 | 每张 200×225 |

对比滚动模块没有规定必须是四张。预设排了四张，改行列后会变成均匀格子。

## 系统要求

- Windows 10 或 Windows 11，64 位
- 使用系统自带的 DirectX 11，不需要另外安装
- 不需要联网

## 重新编译

需要 Go 1.22 或更高版本（本仓库的 `go.mod` 会在需要时自动使用更新的 Go 工具链）：

```bash
scripts/build-windows.sh
```

界面字体是 Noto Sans SC（思源黑体简体子集），授权见 `fonts/OFL.txt`（SIL Open Font License 1.1）。
