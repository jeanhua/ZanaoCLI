# ZanaoCLI

赞哦校园集市命令行工具，支持在终端浏览帖子、发帖、评论、舆情分析等操作。

## 安装

### 下载二进制

从 [Releases](https://github.com/jeanhua/ZanaoCLI/releases) 页面下载对应平台的二进制文件，重命名为 `zanao` 并放入 `PATH`。

### 从源码构建

需要 Go 1.25.0+

```bash
git clone https://github.com/jeanhua/ZanaoCLI.git
cd ZanaoCLI
make install   # 安装到 $GOPATH/bin
```

或仅构建：

```bash
make build     # 输出到 build/zanao
```

## 配置

### 登录（推荐）

支持微信授权登录与手机号/用户名 + 密码登录，登录态保存在本地配置文件（默认 `<用户配置目录>/zanao/config.json`，可用 `ZANAO_CONFIG` 指定），CLI 与 ZanaoMCP 共用：

**方式一：微信授权登录（推荐）**

```bash
zanao login --wechat --school scu
```

命令会输出形如 `weixin://dl/business/?t=...` 的登录链接及登录 code，并尝试用系统默认方式打开链接；在微信中打开该链接并确认授权后，命令会自动轮询 `/user/qq/logincheck` 完成登录。若微信小程序已提示登录成功但网页端 logincheck 仍返回等待，Windows 下会额外从本地微信小程序进程的登录响应中提取本次新 token，并自动识别学校别名；若登录链接无法拉起小程序，也可直接在微信中打开“赞哦校园集市”小程序。链接过期会自动重新生成。`--timeout` 可调整等待超时（默认 3 分钟）。

**方式二：手机号/用户名 + 密码登录**

调用 App 端 `/user/loginpost` 登录接口：

```bash
zanao login --username 13800000000 --school scu
# 密码会交互提示输入；也可用环境变量避免明文出现在命令历史：
ZANAO_PASSWORD=your_password zanao login --username 13800000000 --school scu
# 不传 --school 时会尝试通过账号自动识别学校别名
```

也可以直接导入抓包得到的 token：

```bash
zanao login --token <X-Sc-Od> --school scu
```

> 注意：官方 App / 小程序 / 网页端都没有“短信验证码登录”接口。已探测到的短信接口 `/tutor-api/sms/codesend`、`/tutor-api/sms/codeverify` 需要在已登录状态下调用，用于手机号验证，而不是登录。

查看登录状态 / 退出登录：

```bash
zanao login --status
zanao logout
```

### 环境变量（可选，优先级高于本地配置）

```bash
export ZANAO_TOKEN=<你的 token>
export ZANAO_SCHOOL_ALIAS=scu   # 四川大学，其他学校替换对应代码
# 可选：不保存 token，运行时自动用账号密码登录
export ZANAO_USERNAME=13800000000
export ZANAO_PASSWORD=your_password
```

**手动获取 Token**：运行 `zanao login --wechat` 自动获取，或登录赞哦微信小程序，用抓包工具（Fiddler、Charles、mitmproxy 均可）捕获任意请求，取请求头 `X-Sc-Od` 的值。

> Token 失效（errno=20）时，客户端会优先调用 App 端 `/app/checkuser` 返回的 `refresh_token` 自动续期；若设置了 `ZANAO_USERNAME` / `ZANAO_PASSWORD`，也会自动重新登录并重试请求。

## 用法

```
zanao [--json] <命令> [子命令] [参数]
```

`--json` 是全局 flag，任意命令加上后以 JSON 格式输出，方便脚本处理。

### 帖子

```bash
zanao posts list                                        # 最新帖子
zanao posts list --from <timestamp>                     # 从指定时间戳往前翻页
zanao posts hot                                         # 热门帖子
zanao posts search --keyword '二手书'                   # 搜索当前分类
zanao posts search --keyword '二手书' --page 2
zanao posts search-history --keyword '考研' --range 1m  # 历史搜索
# range 可选值：1d / 3d / 7d / 1m / 6m / 1y

zanao posts like   --thread <帖子ID>                    # 点赞
zanao posts unlike --thread <帖子ID>                    # 取消点赞

zanao posts create \
  --title '出二手雅思词汇书' \
  --content '九成新，磨子桥自取，100元' \
  --cate <分类ID>
# 可选：--img 'path1,path2' --contact-person --contact-phone --contact-qq --contact-wx --close-comments

zanao posts finish --thread <帖子ID>                    # 标记为已完成
```

### 评论

```bash
zanao comment list   --thread <帖子ID>                  # 查看评论
zanao comment post   --thread <帖子ID> --content '好帖' --anon   # 匿名评论
zanao comment post   --thread <帖子ID> --content '同问' \
  --reply <目标评论ID> --root <根评论ID> --anon          # 楼中楼回复
zanao comment like   --thread <帖子ID> --comment <评论ID>
zanao comment unlike --thread <帖子ID> --comment <评论ID>
zanao comment delete --thread <帖子ID> --comment <评论ID>
```

### 用户

```bash
zanao user info        # 当前用户信息
zanao user messages    # 消息通知
```

### 分类

```bash
zanao categories       # 查看所有分类及 ID（发帖时用）
```

### JSON 输出示例

```bash
zanao posts hot --json | jq '.[].title'
zanao posts hot --json | jq '.[].img_paths'          # 帖子图片（完整链接数组）
zanao comment list --thread 12345 --json | jq '.[].content'
```

帖子列表、热门、搜索、详情输出都会包含图片链接 `img_paths`（多张，已补全为完整 https 地址）、`headimgurl`（发帖人头像）；无图帖子 `img_paths` 为空数组。

图片链接末尾带 `@!common` 样式后缀，是图床要求（原图禁止访问，会 403），请勿去掉。该规格保留原始宽高比、长边最高 1080、不裁剪。

## 命令速查

| 命令 | 说明 |
|------|------|
| `login` | 微信授权登录（`--wechat`）或手机号/用户名 + 密码登录，保存本地登录态 |
| `logout` | 清除本地登录态 |
| `posts list` | 最新帖子列表 |
| `posts hot` | 热门帖子 |
| `posts search` | 实时搜索 |
| `posts search-history` | 历史搜索 |
| `posts info` | 帖子详情（含图片链接） |
| `posts like / unlike` | 点赞/取消点赞帖子 |
| `posts create` | 发布新帖子 |
| `posts finish` | 标记帖子完成 |
| `comment list` | 获取评论 |
| `comment post` | 发表评论 |
| `comment like / unlike` | 点赞/取消点赞评论 |
| `comment delete` | 删除评论 |
| `user info` | 用户信息 |
| `user messages` | 消息通知 |
| `categories` | 帖子分类列表 |

## 项目结构

```
ZanaoCLI/
├── main.go
├── Makefile
├── cmd/                  # 命令定义
│   ├── root.go           # 根命令、全局 flag、auth 校验
│   ├── login.go          # 登录/退出/登录状态
│   ├── posts.go
│   ├── comment.go
│   ├── user.go
│   └── categories.go
├── zanao/                # 赞哦 API 客户端
│   ├── zanao.go
│   ├── model.go
│   ├── header.go         # 小程序端请求头
│   ├── sign.go           # App 端请求签名（X-Sc-Ah）
│   ├── app.go            # App 端登录/刷新接口
│   ├── wechat.go         # 微信授权登录（授权链接 + 状态轮询）
│   ├── wechat_scan*.go   # Windows 下从微信小程序运行时提取登录 token 的兜底实现
│   └── auth.go           # 登录态解析与本地配置
├── internal/output/      # 输出格式化（文本/JSON）
│   └── output.go
└── skills/               # Claude Code Skill 工作流
    ├── zanao-guide/      # 入门与角色指南
    ├── zanao-post/       # 发帖工作流
    ├── zanao-comment/    # 评论工作流
    └── zanao-sentiment/  # 舆情分析工作流
```

## 免责声明

本项目为第三方开源项目，与赞哦官方无关。使用时请遵守赞哦平台使用条款及相关法律法规，作者不承担任何因使用本项目导致的问题。

## License

[MIT](LICENSE)
